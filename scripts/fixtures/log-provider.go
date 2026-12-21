// The disposable integration fixture exposes one synthetic Elasticsearch record.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"time"
)

const expectedQuery = `{
  "query":{"bool":{"filter":[
    {"term":{"cluster":"CLUSTER_UID"}},
    {"term":{"namespace":"default"}},
    {"terms":{"pod_uid":["POD_UID","MANAGED_UID"]}},
    {"range":{"timestamp":{"gte":"now-1h","lte":"now"}}},
    {"match_phrase":{"message":"scope-probe"}}
  ]}},
  "_source":false,"fields":["timestamp","message"],"size":100,
  "sort":[{"timestamp":"desc"}],"timeout":"5s","track_total_hits":false
}`

func main() {
	if len(os.Args) == 3 && os.Args[1] == "check-ingress" {
		if err := checkIngress(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		log.Print("Control connection succeeded and backend ingress timed out")
		return
	}
	key := os.Getenv("ELASTIC_API_KEY")
	if key == "" {
		log.Fatal("missing fixture API key")
	}
	var expected any
	if err := json.Unmarshal([]byte(strings.NewReplacer("CLUSTER_UID", os.Getenv("FIXTURE_CLUSTER_UID"), "POD_UID", os.Getenv("FIXTURE_POD_UID"), "MANAGED_UID", os.Getenv("FIXTURE_MANAGED_UID")).Replace(expectedQuery)), &expected); err != nil {
		log.Fatal(err)
	}
	var calls atomic.Uint64
	mux := http.NewServeMux()
	// This read-only Git repository contains only synthetic workload manifests.
	mux.Handle("GET /repo/", http.StripPrefix("/repo/", http.FileServer(http.Dir("/repo"))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /fixture-count", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(calls.Load())
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/fixture-logs/_search" || r.Header.Get("Authorization") != "ApiKey "+key {
			http.Error(w, "unexpected fixture request", http.StatusBadRequest)
			return
		}
		var query any
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&query); err != nil || !reflect.DeepEqual(query, expected) {
			http.Error(w, "unexpected fixture query", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"timed_out":false,"_shards":{"failed":0},"hits":{"hits":[{"fields":{"timestamp":["2026-01-01T00:00:00Z"],"message":["scope-probe fixture record"],"ignored":["must not be returned"]}}]}}`))
	})
	server := &http.Server{Addr: ":8443", Handler: mux, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServeTLS("/tls/tls.crt", "/tls/tls.key"))
}

func checkIngress(backendIP string) error {
	if net.ParseIP(backendIP) == nil {
		return errors.New("expected the fixture backend Pod IP")
	}
	control, err := net.DialTimeout("tcp", "fixture-log-provider.argocd.svc:443", 3*time.Second)
	if err != nil {
		return fmt.Errorf("fixture control connection: %w", err)
	}
	_ = control.Close()
	backend, err := net.DialTimeout("tcp", net.JoinHostPort(backendIP, "8443"), 3*time.Second)
	if err == nil {
		_ = backend.Close()
		return errors.New("fixture backend accepted unauthorized ingress")
	}
	var networkError net.Error
	if !errors.As(err, &networkError) || !networkError.Timeout() {
		return fmt.Errorf("expected policy drop: %w", err)
	}
	return nil
}
