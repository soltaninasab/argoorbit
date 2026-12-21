package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLogScope(t *testing.T) {
	var providerCalls atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerCalls.Add(1)
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		filters := body["query"].(map[string]any)["bool"].(map[string]any)["filter"].([]any)
		want := []any{
			map[string]any{"term": map[string]any{"cluster": "cluster-uid"}},
			map[string]any{"term": map[string]any{"namespace": "apps"}},
			map[string]any{"terms": map[string]any{"uid": []any{"uid1"}}},
			map[string]any{"range": map[string]any{"time": map[string]any{"gte": "now-1h", "lte": "now"}}},
			map[string]any{"match_phrase": map[string]any{"message": "error"}},
		}
		if !reflect.DeepEqual(filters, want) {
			t.Errorf("filters = %v, want %v", filters, want)
		}
		w.Write([]byte(`{"timed_out":false,"_shards":{"failed":0},"hits":{"hits":[{"fields":{"message":["hello"],"private":["sensitive"]}}]}}`))
	}))
	defer upstream.Close()
	s := testLogServer(upstream)
	for _, tc := range []struct {
		name, header string
		values       []string
		code         int
	}{
		{name: "authorized name destination", code: http.StatusOK},
		{"missing proxy key", "X-ArgoOrbit-Proxy-Key", nil, http.StatusForbidden},
		{"duplicate proxy key", "X-ArgoOrbit-Proxy-Key", []string{"proxy-key", "other"}, http.StatusForbidden},
		{"other application", "Argocd-Application-Name", []string{"other:api"}, http.StatusForbidden},
		{"duplicate application", "Argocd-Application-Name", []string{"argocd:api", "other:api"}, http.StatusForbidden},
		{"other project", "Argocd-Project-Name", []string{"other"}, http.StatusForbidden},
		{"duplicate project", "Argocd-Project-Name", []string{"ops", "other"}, http.StatusForbidden},
		{"missing cluster name", "Argocd-Target-Cluster-Name", nil, http.StatusForbidden},
		{"other cluster", "Argocd-Target-Cluster-Name", []string{"west"}, http.StatusForbidden},
		{"duplicate cluster name", "Argocd-Target-Cluster-Name", []string{"east", "east"}, http.StatusForbidden},
		{"conflicting destination headers", "Argocd-Target-Cluster-URL", []string{"https://cluster.example"}, http.StatusForbidden},
		{"empty destination URL header", "Argocd-Target-Cluster-URL", []string{""}, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := providerCalls.Load()
			r := httptest.NewRequest("GET", "/v1/logs?q=error", nil)
			r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
			r.Header.Set("Argocd-Application-Name", "argocd:api")
			r.Header.Set("Argocd-Project-Name", "ops")
			r.Header.Set("Argocd-Target-Cluster-Name", "east")
			r.Header.Del(tc.header)
			for _, value := range tc.values {
				r.Header.Add(tc.header, value)
			}
			w := httptest.NewRecorder()
			s.logs(w, r)
			if w.Code != tc.code || strings.Contains(w.Body.String(), "sensitive") {
				t.Errorf("status %d body %s", w.Code, w.Body.String())
			}
			wantCalls := int32(0)
			if tc.code == http.StatusOK {
				wantCalls = 1
				if !strings.Contains(w.Body.String(), "hello") {
					t.Errorf("authorized log missing from body %s", w.Body.String())
				}
			}
			if calls := providerCalls.Load() - before; calls != wantCalls {
				t.Errorf("provider calls = %d, want %d", calls, wantCalls)
			}
		})
	}
}

func TestLogProviderResponse(t *testing.T) {
	const prefix = `{"timed_out":false,"_shards":{"failed":0},"hits":{"hits":`
	const suffix = `}}`
	hit := `{"fields":{"time":["2026-01-01T00:00:00Z"],"message":["hello"]}}`
	hits := func(n int) string {
		return prefix + "[" + strings.TrimSuffix(strings.Repeat(hit+",", n), ",") + "]" + suffix
	}
	for _, tc := range []struct {
		name, body  string
		code, count int
	}{
		{"empty", prefix + `[]` + suffix, 200, 0},
		{"one", hits(1), 200, 1},
		{"limit", hits(maxLogEntries), 200, maxLogEntries},
		{"too many", hits(maxLogEntries + 1), 502, 0},
		{"missing hits", `{"timed_out":false,"_shards":{"failed":0}}`, 502, 0},
		{"missing array", `{"timed_out":false,"_shards":{"failed":0},"hits":{}}`, 502, 0},
		{"null array", prefix + `null` + suffix, 502, 0},
		{"null hit", prefix + `[null]` + suffix, 502, 0},
		{"missing timeout", `{"_shards":{"failed":0},"hits":{"hits":[]}}`, 502, 0},
		{"timeout", `{"timed_out":true,"_shards":{"failed":0},"hits":{"hits":[]}}`, 502, 0},
		{"terminated early", `{"timed_out":false,"terminated_early":true,"_shards":{"failed":0},"hits":{"hits":[]}}`, 502, 0},
		{"missing shard status", `{"timed_out":false,"hits":{"hits":[]}}`, 502, 0},
		{"failed shard", `{"timed_out":false,"_shards":{"failed":1},"hits":{"hits":[]}}`, 502, 0},
		{"negative shard count", `{"timed_out":false,"_shards":{"failed":-1},"hits":{"hits":[]}}`, 502, 0},
		{"wrong field type", prefix + `[{"fields":{"message":42}}]` + suffix, 502, 0},
		{"malformed", prefix + `[`, 502, 0},
		{"oversized", prefix + `[]` + suffix + strings.Repeat(" ", maxProviderBytes), 502, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte(tc.body))
			}))
			defer upstream.Close()
			s := testLogServer(upstream)
			r := httptest.NewRequest("GET", "/v1/logs", nil)
			r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
			r.Header.Set("Argocd-Application-Name", "argocd:api")
			r.Header.Set("Argocd-Project-Name", "ops")
			r.Header.Set("Argocd-Target-Cluster-Name", "east")
			w := httptest.NewRecorder()
			s.logs(w, r)
			if w.Code != tc.code {
				t.Fatalf("status %d, want %d", w.Code, tc.code)
			}
			if w.Code == http.StatusOK {
				var entries []Entry
				if err := json.Unmarshal(w.Body.Bytes(), &entries); err != nil || entries == nil || len(entries) != tc.count {
					t.Fatalf("expected %d decoded entries, got %d: %v", tc.count, len(entries), err)
				}
			} else if w.Body.String() != "incomplete provider response\n" {
				t.Errorf("unexpected provider failure body: %q", w.Body.String())
			}
			if len(s.slots) != 0 {
				t.Error("provider slot was not released")
			}
		})
	}
}

func testLogServer(upstream *httptest.Server) server {
	return server{
		config: Config{
			Endpoint: upstream.URL, Index: "logs", TimeField: "time", MessageField: "message",
			ClusterField: "cluster", NamespaceField: "namespace", PodUIDField: "uid",
			Applications: map[string]Scope{"argocd:api": {
				Project: "ops", Cluster: "east", Namespace: "apps", ClusterUID: "cluster-uid",
				ApplicationUID: "app-uid", PodUIDs: []string{"uid1"},
			}},
		},
		client: upstream.Client(), token: "proxy-key", slots: make(chan struct{}, 1),
		verifyOwnership: func(context.Context, string, Scope) bool { return true },
	}
}
