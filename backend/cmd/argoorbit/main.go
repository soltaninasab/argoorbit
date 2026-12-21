package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Each entry is explicitly granted by an operator. Pod UIDs prevent name reuse
// from granting access to the next workload deployed under the same name.
type Scope struct {
	Project, Cluster, Namespace string
	ApplicationUID, ClusterUID  string
	PodUIDs                     []string
}
type Config struct {
	Endpoint, Index, TimeField, MessageField, ClusterField, NamespaceField, PodUIDField string
	Applications                                                                        map[string]Scope
	ArgoCDURL, ArgoCDNamespace, ArgoCDInstallationID                                    string
	Clusters                                                                            map[string]Cluster
}
type server struct {
	config          Config
	client          *http.Client
	token, apiKey   string
	slots           chan struct{}
	verifyOwnership func(context.Context, string, Scope) bool
}
type Entry struct {
	Time    []string `json:"time"`
	Message []string `json:"message"`
}

const (
	maxLogEntries    = 100
	maxProviderBytes = 2 << 20
)

func singleHeader(headers http.Header, name string) string {
	values := headers.Values(name)
	if len(values) != 1 {
		return ""
	}
	return values[0]
}

func (s *server) logs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if subtle.ConstantTimeCompare([]byte(singleHeader(r.Header, "X-ArgoOrbit-Proxy-Key")), []byte(s.token)) != 1 {
		http.Error(w, "forbidden", 403)
		return
	}
	c := s.config
	app := singleHeader(r.Header, "Argocd-Application-Name")
	scope, ok := c.Applications[app]
	// Static scopes apply only to named destinations. A server URL cannot
	// establish the cluster name, even when both destination headers arrive.
	if !ok || len(r.Header.Values("Argocd-Target-Cluster-URL")) != 0 ||
		scope.Cluster != singleHeader(r.Header, "Argocd-Target-Cluster-Name") ||
		scope.Project != singleHeader(r.Header, "Argocd-Project-Name") {
		http.Error(w, "forbidden", 403)
		return
	}
	term := r.URL.Query().Get("q")
	if len(term) > 256 {
		http.Error(w, "query too long", 400)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "busy", 429)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if s.verifyOwnership == nil || !s.verifyOwnership(ctx, app, scope) {
		http.Error(w, "forbidden", 403)
		return
	}
	type M = map[string]any
	filters := []M{{"term": M{c.ClusterField: scope.ClusterUID}}, {"term": M{c.NamespaceField: scope.Namespace}}, {"terms": M{c.PodUIDField: scope.PodUIDs}}, {"range": M{c.TimeField: M{"gte": "now-1h", "lte": "now"}}}}
	if term != "" {
		filters = append(filters, M{"match_phrase": M{c.MessageField: term}})
	}
	body, _ := json.Marshal(M{"query": M{"bool": M{"filter": filters}}, "_source": false, "fields": []string{c.TimeField, c.MessageField}, "size": maxLogEntries, "sort": []M{{c.TimeField: "desc"}}, "timeout": "5s", "track_total_hits": false})
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(c.Endpoint, "/")+"/"+c.Index+"/_search", bytes.NewReader(body))
	if err != nil {
		http.Error(w, "invalid provider configuration", 503)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		req.Header.Set("Authorization", "ApiKey "+s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		http.Error(w, "log provider unavailable", 502)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		http.Error(w, "log provider rejected request", 502)
		return
	}
	var result struct {
		TimedOut        *bool                 `json:"timed_out"`
		TerminatedEarly bool                  `json:"terminated_early"`
		Shards          struct{ Failed *int } `json:"_shards"`
		Hits            struct {
			Hits []*struct{ Fields map[string][]string }
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProviderBytes+1))
	if err != nil || len(data) > maxProviderBytes || json.Unmarshal(data, &result) != nil ||
		result.TimedOut == nil || *result.TimedOut || result.TerminatedEarly ||
		result.Shards.Failed == nil || *result.Shards.Failed != 0 ||
		result.Hits.Hits == nil || len(result.Hits.Hits) > maxLogEntries {
		http.Error(w, "incomplete provider response", 502)
		return
	}
	entries := make([]Entry, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		if hit == nil {
			http.Error(w, "incomplete provider response", 502)
			return
		}
		entries = append(entries, Entry{hit.Fields[c.TimeField], hit.Fields[c.MessageField]})
	}
	if !s.verifyOwnership(ctx, app, scope) {
		http.Error(w, "forbidden", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}
func run() error {
	data, err := os.ReadFile(os.Getenv("ARGOORBIT_CONFIG"))
	if err != nil {
		return err
	}
	var c Config
	if err = json.Unmarshal(data, &c); err != nil {
		return err
	}
	u, err := url.Parse(c.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !regexp.MustCompile("^[a-z0-9][a-z0-9_.*-]*$").MatchString(c.Index) {
		return errors.New("invalid Elasticsearch endpoint or index")
	}
	for _, f := range []string{c.TimeField, c.MessageField, c.ClusterField, c.NamespaceField, c.PodUIDField} {
		if !regexp.MustCompile("^[@a-zA-Z0-9_.-]+$").MatchString(f) {
			return errors.New("invalid field name")
		}
	}
	token := os.Getenv("ARGOORBIT_PROXY_KEY")
	if len(token) < 32 {
		return errors.New("proxy key requires 32 or more bytes")
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resolver, err := newOwnershipResolver(c, client)
	if err != nil {
		return err
	}
	s := server{config: c, client: client, token: token, apiKey: os.Getenv("ELASTIC_API_KEY"), slots: make(chan struct{}, 8), verifyOwnership: resolver.verify}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/logs", s.logs)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	httpServer := http.Server{Addr: ":8443", Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- httpServer.ListenAndServeTLS(os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE")) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdown)
	}
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("server stopped", "error", fmt.Sprint(err))
		os.Exit(1)
	}
}
