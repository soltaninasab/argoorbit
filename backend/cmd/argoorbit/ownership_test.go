package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const applicationReply = `{"metadata":{"name":"api","namespace":"argocd","uid":"app-uid"},"spec":{"project":"ops","destination":{"name":"east","namespace":"apps"}}}`
const clusterReply = `{"name":"east","server":"SERVER"}`
const namespaceReply = `{"metadata":{"name":"kube-system","uid":"cluster-uid"}}`
const treeReply = `{"nodes":[{"kind":"Pod","namespace":"apps","name":"pod","uid":"uid1"}]}`
const podReply = `{"metadata":{"name":"pod","namespace":"apps","uid":"uid1","annotations":{"argocd.argoproj.io/tracking-id":"api:/Pod:apps/pod"}}}`

func TestAuthoritativeLogScope(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		status, calls    int
		afterProvider    bool
	}{
		{name: "verified", status: 200, calls: 1},
		{"recreated app", "app", strings.Replace(applicationReply, "app-uid", "new-uid", 1), 403, 0, false},
		{"changed project", "app", strings.Replace(applicationReply, "ops", "other", 1), 403, 0, false},
		{"changed namespace", "app", strings.Replace(applicationReply, "apps", "other", 1), 403, 0, false},
		{"changed destination", "app", strings.Replace(applicationReply, "east", "west", 1), 403, 0, false},
		{"server destination", "app", strings.Replace(applicationReply, `"name":"east"`, `"name":"east","server":"https://other"`, 1), 403, 0, false},
		{"deleted app", "app", strings.Replace(applicationReply, `"uid":"app-uid"`, `"uid":"app-uid","deletionTimestamp":"now"`, 1), 403, 0, false},
		{"unavailable app", "app", "", 403, 0, false},
		{"redirected app", "app", "REDIRECT", 403, 0, false},
		{"rebound alias", "cluster", strings.Replace(clusterReply, "SERVER", "https://other", 1), 403, 0, false},
		{"replaced cluster", "namespace", strings.Replace(namespaceReply, "cluster-uid", "other-uid", 1), 403, 0, false},
		{"unavailable cluster", "namespace", "", 403, 0, false},
		{"missing pod tree", "tree", `{"nodes":[]}`, 403, 0, false},
		{"other pod namespace", "tree", strings.Replace(treeReply, "apps", "else", 1), 403, 0, false},
		{"duplicate pod tree node", "tree", `{"nodes":[{"kind":"Pod","namespace":"apps","name":"pod","uid":"uid1"},{"kind":"Pod","namespace":"apps","name":"pod","uid":"uid1"}]}`, 403, 0, false},
		{"wrong group", "tree", strings.Replace(treeReply, `"kind":"Pod"`, `"kind":"Pod","group":"other"`, 1), 403, 0, false},
		{"unavailable tree", "tree", "", 403, 0, false},
		{"oversized tree", "tree", treeReply + strings.Repeat(" ", maxAuthorityBytes), 403, 0, false},
		{"replacement pod", "pod", strings.Replace(podReply, "uid1", "uid2", 1), 403, 0, false},
		{"deleted pod", "pod", "", 403, 0, false},
		{"deleting pod", "pod", strings.Replace(podReply, `"uid":"uid1"`, `"uid":"uid1","deletionTimestamp":"now"`, 1), 403, 0, false},
		{"different tracking", "pod", strings.Replace(podReply, "api:/Pod", "other:/Pod", 1), 403, 0, false},
		{"copied tracking", "pod", strings.Replace(podReply, "apps/pod", "apps/other", 1), 403, 0, false},
		{"other installation", "pod", strings.Replace(podReply, `"annotations":{`, `"annotations":{"argocd.argoproj.io/installation-id":"other",`, 1), 403, 0, false},
		{"controller owned", "pod", strings.Replace(podReply, `"annotations":{`, `"ownerReferences":[{"kind":"ReplicaSet","uid":"rs"}],"annotations":{`, 1), 403, 0, false},
		{"ownership lost during search", "pod", strings.Replace(podReply, "api:/Pod", "other:/Pod", 1), 403, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path, token, body := "", "", ""
				switch r.URL.RequestURI() {
				case "/api/v1/applications/api?appNamespace=argocd":
					path, token, body = "app", "argo-token", applicationReply
				case "/api/v1/applications/api/resource-tree?appNamespace=argocd":
					path, token, body = "tree", "argo-token", treeReply
				case "/api/v1/clusters/east?id.type=name":
					path, token, body = "cluster", "argo-token", strings.Replace(clusterReply, "SERVER", "https://"+r.Host, 1)
				case "/api/v1/namespaces/kube-system":
					path, token, body = "namespace", "kube-token", namespaceReply
				case "/api/v1/namespaces/apps/pods/pod":
					path, token, body = "pod", "kube-token", podReply
				case "/logs/_search":
					calls.Add(1)
					if r.Header.Get("Authorization") != "ApiKey provider-key" {
						t.Error("unexpected provider credential")
					}
					var query map[string]any
					if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
						t.Error(err)
					}
					filters := query["query"].(map[string]any)["bool"].(map[string]any)["filter"].([]any)
					if filters[0].(map[string]any)["term"].(map[string]any)["cluster"] != "cluster-uid" {
						t.Error("provider cluster filter was not immutable")
					}
					w.Write([]byte(`{"timed_out":false,"_shards":{"failed":0},"hits":{"hits":[{"fields":{"message":["private-record"]}}]}}`))
					return
				default:
					t.Errorf("unexpected authority request %s", r.URL.RequestURI())
					w.WriteHeader(404)
					return
				}
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+token {
					t.Error("incorrect scoped authority request")
					w.WriteHeader(403)
					return
				}
				if path == tc.path && (!tc.afterProvider || calls.Load() > 0) {
					body = tc.body
				}
				if body == "REDIRECT" {
					http.Redirect(w, r, "/should-not-follow", http.StatusFound)
					return
				}
				if body == "" {
					w.WriteHeader(503)
					return
				}
				w.Write([]byte(body))
			}))
			defer upstream.Close()
			endpoint := upstream.URL
			s := testLogServer(upstream)
			s.apiKey = "provider-key"
			s.config.ArgoCDURL = endpoint
			s.config.ArgoCDNamespace = "argocd"
			s.config.Clusters = map[string]Cluster{"east": {Server: endpoint, UID: "cluster-uid", TokenEnv: "ARGOORBIT_KUBE_TOKEN_EAST"}}
			t.Setenv("ARGOORBIT_ARGOCD_READ_TOKEN", "argo-token")
			t.Setenv("ARGOORBIT_KUBE_TOKEN_EAST", "kube-token")
			resolver, err := newOwnershipResolver(s.config, s.client)
			if err != nil {
				t.Fatal(err)
			}
			s.verifyOwnership = resolver.verify
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/v1/logs", nil)
			r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
			r.Header.Set("Argocd-Application-Name", "argocd:api")
			r.Header.Set("Argocd-Project-Name", "ops")
			r.Header.Set("Argocd-Target-Cluster-Name", "east")
			s.logs(w, r)
			if w.Code != tc.status || int(calls.Load()) != tc.calls || len(s.slots) != 0 {
				t.Fatalf("status=%d calls=%d slots=%d, want status=%d calls=%d", w.Code, calls.Load(), len(s.slots), tc.status, tc.calls)
			}
			if strings.Contains(w.Body.String(), "private-record") != (tc.status == 200) {
				t.Errorf("unexpected record disclosure or absence: %s", w.Body.String())
			}
		})
	}
}

func TestOwnershipConfig(t *testing.T) {
	t.Setenv("ARGOORBIT_ARGOCD_READ_TOKEN", "argo-token")
	t.Setenv("ARGOORBIT_KUBE_TOKEN_EAST", "kube-token")
	for _, tc := range []struct {
		name   string
		mutate func(*Config, *Scope, *Cluster)
	}{
		{"valid", nil},
		{"legacy static grant", func(_ *Config, s *Scope, _ *Cluster) { s.ApplicationUID = ""; s.ClusterUID = "" }},
		{"missing application UID", func(_ *Config, s *Scope, _ *Cluster) { s.ApplicationUID = "" }},
		{"mismatched cluster UID", func(_ *Config, _ *Scope, c *Cluster) { c.UID = "other" }},
		{"invalid cluster endpoint", func(_ *Config, _ *Scope, c *Cluster) { c.Server = "http://example.invalid" }},
		{"authority URL with userinfo", func(c *Config, _ *Scope, _ *Cluster) { c.ArgoCDURL = "https://user@example.invalid" }},
		{"authority URL with path", func(c *Config, _ *Scope, _ *Cluster) { c.ArgoCDURL += "/other" }},
		{"different application namespace", func(c *Config, _ *Scope, _ *Cluster) { c.ArgoCDNamespace = "other" }},
		{"unapproved token variable", func(_ *Config, _ *Scope, c *Cluster) { c.TokenEnv = "ELASTIC_API_KEY" }},
		{"missing cluster token", func(_ *Config, _ *Scope, c *Cluster) { c.TokenEnv = "ARGOORBIT_KUBE_TOKEN_NOT_SET" }},
		{"missing pod UIDs", func(_ *Config, s *Scope, _ *Cluster) { s.PodUIDs = nil }},
		{"duplicate pod UID", func(_ *Config, s *Scope, _ *Cluster) { s.PodUIDs = []string{"uid1", "uid1"} }},
		{"too many pod UIDs", func(_ *Config, s *Scope, _ *Cluster) { s.PodUIDs = make([]string, maxGrantedPods+1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := testLogServer(&httptest.Server{URL: "https://example.invalid"})
			c := server.config
			c.ArgoCDURL = "https://argocd.example.invalid"
			c.ArgoCDNamespace = "argocd"
			scope := c.Applications["argocd:api"]
			cluster := Cluster{Server: "https://kube.example.invalid", UID: "cluster-uid", TokenEnv: "ARGOORBIT_KUBE_TOKEN_EAST"}
			if tc.mutate != nil {
				tc.mutate(&c, &scope, &cluster)
			}
			c.Applications["argocd:api"] = scope
			c.Clusters = map[string]Cluster{"east": cluster}
			_, err := newOwnershipResolver(c, &http.Client{})
			if (err != nil) != (tc.mutate != nil) {
				t.Fatalf("unexpected configuration result: %v", err)
			}
		})
	}
}

const deploymentTree = `{"nodes":[{"kind":"Pod","namespace":"apps","name":"pod","uid":"uid1"},{"group":"apps","kind":"ReplicaSet","namespace":"apps","name":"rs","uid":"rs-uid"},{"group":"apps","kind":"Deployment","namespace":"apps","name":"dep","uid":"dep-uid"}]}`
const controlledPod = `{"metadata":{"name":"pod","namespace":"apps","uid":"uid1","ownerReferences":[{"apiVersion":"apps/v1","kind":"ReplicaSet","name":"rs","uid":"rs-uid","controller":true}]}}`
const ownedReplicaSet = `{"metadata":{"name":"rs","namespace":"apps","uid":"rs-uid","ownerReferences":[{"apiVersion":"apps/v1","kind":"Deployment","name":"dep","uid":"dep-uid","controller":true}]}}`
const trackedDeployment = `{"metadata":{"name":"dep","namespace":"apps","uid":"dep-uid","annotations":{"argocd.argoproj.io/tracking-id":"api:apps/Deployment:apps/dep"}}}`

func TestDeploymentOwnedLogScope(t *testing.T) {
	for _, tc := range []struct {
		name, path, body string
		allowed          bool
	}{
		{name: "verified chain", allowed: true},
		{"missing parent in tree", "tree", treeReply, false},
		{"wrong replica set tree namespace", "tree", strings.Replace(deploymentTree, `"namespace":"apps","name":"rs"`, `"namespace":"other","name":"rs"`, 1), false},
		{"foreign owner UID", "pod", strings.Replace(controlledPod, "rs-uid", "foreign", 1), false},
		{"wrong controller type", "pod", strings.Replace(controlledPod, "ReplicaSet", "Job", 1), false},
		{"not controller", "pod", strings.Replace(controlledPod, "true", "false", 1), false},
		{"ambiguous controllers", "pod", strings.Replace(controlledPod, `"ownerReferences":[`, `"ownerReferences":[{"kind":"Other","uid":"other"},`, 1), false},
		{"wrong api version", "pod", strings.Replace(controlledPod, "apps/v1", "other/v1", 1), false},
		{"stale replica set UID", "rs", strings.Replace(ownedReplicaSet, "rs-uid", "new-uid", 1), false},
		{"stale replica set owner", "rs", strings.Replace(ownedReplicaSet, "dep-uid", "new-uid", 1), false},
		{"unavailable replica set", "rs", "", false},
		{"stale deployment UID", "dep", strings.Replace(trackedDeployment, "dep-uid", "new-uid", 1), false},
		{"unavailable deployment", "dep", "", false},
		{"deleting deployment", "dep", strings.Replace(trackedDeployment, `"uid":"dep-uid"`, `"uid":"dep-uid","deletionTimestamp":"now"`, 1), false},
		{"different application", "dep", strings.Replace(trackedDeployment, "api:apps", "other:apps", 1), false},
		{"nonself tracking root", "dep", strings.Replace(trackedDeployment, "apps/dep", "apps/other", 1), false},
		{"conflicting child tracking", "pod", strings.Replace(controlledPod, `"ownerReferences":`, `"annotations":{"argocd.argoproj.io/tracking-id":"other:/Pod:apps/pod"},"ownerReferences":`, 1), false},
		{"inherited root tracking", "pod", strings.Replace(controlledPod, `"ownerReferences":`, `"annotations":{"argocd.argoproj.io/tracking-id":"api:apps/Deployment:apps/dep"},"ownerReferences":`, 1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path, token, body := "", "", ""
				switch r.URL.RequestURI() {
				case "/api/v1/applications/api?appNamespace=argocd":
					path, token, body = "app", "argo-token", applicationReply
				case "/api/v1/applications/api/resource-tree?appNamespace=argocd":
					path, token, body = "tree", "argo-token", deploymentTree
				case "/api/v1/clusters/east?id.type=name":
					path, token, body = "cluster", "argo-token", strings.Replace(clusterReply, "SERVER", "https://"+r.Host, 1)
				case "/api/v1/namespaces/kube-system":
					path, token, body = "namespace", "kube-token", namespaceReply
				case "/api/v1/namespaces/apps/pods/pod":
					path, token, body = "pod", "kube-token", controlledPod
				case "/apis/apps/v1/namespaces/apps/replicasets/rs":
					path, token, body = "rs", "kube-token", ownedReplicaSet
				case "/apis/apps/v1/namespaces/apps/deployments/dep":
					path, token, body = "dep", "kube-token", trackedDeployment
				case "/logs/_search":
					calls.Add(1)
					w.Write([]byte(`{"timed_out":false,"_shards":{"failed":0},"hits":{"hits":[{"fields":{"message":["private-record"]}}]}}`))
					return
				default:
					t.Errorf("unexpected authority request %s", r.URL.RequestURI())
					w.WriteHeader(404)
					return
				}
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+token {
					t.Error("incorrect scoped authority request")
					w.WriteHeader(403)
					return
				}
				if tc.path == path {
					body = tc.body
				}
				if body == "" {
					w.WriteHeader(503)
					return
				}
				w.Write([]byte(body))
			}))
			defer upstream.Close()
			s := testLogServer(upstream)
			s.config.ArgoCDURL = upstream.URL
			s.config.ArgoCDNamespace = "argocd"
			s.config.Clusters = map[string]Cluster{"east": {Server: upstream.URL, UID: "cluster-uid", TokenEnv: "ARGOORBIT_KUBE_TOKEN_EAST"}}
			t.Setenv("ARGOORBIT_ARGOCD_READ_TOKEN", "argo-token")
			t.Setenv("ARGOORBIT_KUBE_TOKEN_EAST", "kube-token")
			resolver, err := newOwnershipResolver(s.config, s.client)
			if err != nil {
				t.Fatal(err)
			}
			s.verifyOwnership = resolver.verify
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/v1/logs", nil)
			r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
			r.Header.Set("Argocd-Application-Name", "argocd:api")
			r.Header.Set("Argocd-Project-Name", "ops")
			r.Header.Set("Argocd-Target-Cluster-Name", "east")
			s.logs(w, r)
			status, count := 403, int32(0)
			if tc.allowed {
				status, count = 200, 1
			}
			if w.Code != status || calls.Load() != count || len(s.slots) != 0 {
				t.Fatalf("status=%d calls=%d slots=%d, want status=%d calls=%d", w.Code, calls.Load(), len(s.slots), status, count)
			}
			if strings.Contains(w.Body.String(), "private-record") != tc.allowed {
				t.Errorf("unexpected record disclosure or absence: %s", w.Body.String())
			}
		})
	}
}

func TestOwnershipRejectsSharedClusterIdentity(t *testing.T) {
	t.Setenv("ARGOORBIT_ARGOCD_READ_TOKEN", "argo-token")
	t.Setenv("ARGOORBIT_KUBE_TOKEN_EAST", "east-token")
	t.Setenv("ARGOORBIT_KUBE_TOKEN_WEST", "west-token")
	for _, tc := range []struct {
		name, uid, tokenEnv string
	}{
		{"duplicate immutable identity", "east-uid", "ARGOORBIT_KUBE_TOKEN_WEST"},
		{"shared credential variable", "west-uid", "ARGOORBIT_KUBE_TOKEN_EAST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{
				ArgoCDURL: "https://argocd.example.invalid", ArgoCDNamespace: "argocd",
				Clusters: map[string]Cluster{
					"east": {Server: "https://east.example.invalid", UID: "east-uid", TokenEnv: "ARGOORBIT_KUBE_TOKEN_EAST"},
					"west": {Server: "https://west.example.invalid", UID: tc.uid, TokenEnv: tc.tokenEnv},
				},
				Applications: map[string]Scope{
					"argocd:api":   {Project: "ops", Cluster: "east", Namespace: "apps", ApplicationUID: "app-uid", ClusterUID: "east-uid", PodUIDs: []string{"uid1"}},
					"argocd:other": {Project: "ops", Cluster: "west", Namespace: "apps", ApplicationUID: "other-uid", ClusterUID: tc.uid, PodUIDs: []string{"uid2"}},
				},
			}
			if _, err := newOwnershipResolver(c, &http.Client{}); err == nil {
				t.Fatal("distinct endpoints shared identity or token variable")
			}
		})
	}
}

func TestOwnershipCancellation(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(500)
	}))
	defer upstream.Close()
	s := testLogServer(upstream)
	s.config.ArgoCDURL = upstream.URL
	s.config.ArgoCDNamespace = "argocd"
	s.config.Clusters = map[string]Cluster{"east": {Server: upstream.URL, UID: "cluster-uid", TokenEnv: "ARGOORBIT_KUBE_TOKEN_EAST"}}
	t.Setenv("ARGOORBIT_ARGOCD_READ_TOKEN", "argo-token")
	t.Setenv("ARGOORBIT_KUBE_TOKEN_EAST", "kube-token")
	resolver, err := newOwnershipResolver(s.config, s.client)
	if err != nil {
		t.Fatal(err)
	}
	s.verifyOwnership = resolver.verify
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/v1/logs", nil).WithContext(ctx)
	r.Header.Set("X-ArgoOrbit-Proxy-Key", "proxy-key")
	r.Header.Set("Argocd-Application-Name", "argocd:api")
	r.Header.Set("Argocd-Project-Name", "ops")
	r.Header.Set("Argocd-Target-Cluster-Name", "east")
	s.logs(w, r)
	if w.Code != 403 || calls.Load() != 0 || len(s.slots) != 0 {
		t.Fatalf("canceled request: status=%d calls=%d slots=%d", w.Code, calls.Load(), len(s.slots))
	}
}
