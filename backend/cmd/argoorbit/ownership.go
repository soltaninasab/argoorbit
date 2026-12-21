package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	maxGrantedPods    = 16
	maxAuthorityBytes = 2 << 20
	ownershipTimeout  = 3 * time.Second
)

var (
	dnsName      = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)
	identity     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,127}$`)
	tokenEnvName = regexp.MustCompile(`^ARGOORBIT_KUBE_TOKEN_[A-Z0-9_]+$`)
)

type Cluster struct {
	Server, UID, TokenEnv string
}

type ownershipResolver struct {
	config     Config
	client     *http.Client
	argoToken  string
	kubeTokens map[string]string
}

func validAuthorityURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" &&
		u.User == nil && u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == ""
}

func newOwnershipResolver(c Config, client *http.Client) (*ownershipResolver, error) {
	authorityClient := *client
	authorityClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resolver := &ownershipResolver{config: c, client: &authorityClient, kubeTokens: map[string]string{}}
	if len(c.Applications) == 0 {
		return resolver, nil
	}
	if !validAuthorityURL(c.ArgoCDURL) || !dnsName.MatchString(c.ArgoCDNamespace) {
		return nil, errors.New("invalid Argo CD ownership authority")
	}
	resolver.argoToken = os.Getenv("ARGOORBIT_ARGOCD_READ_TOKEN")
	if resolver.argoToken == "" {
		return nil, errors.New("missing Argo CD ownership read token")
	}
	for app, scope := range c.Applications {
		namespace, name, found := strings.Cut(app, ":")
		cluster, clusterFound := c.Clusters[scope.Cluster]
		if !found || namespace != c.ArgoCDNamespace || !dnsName.MatchString(name) ||
			!dnsName.MatchString(scope.Project) || !dnsName.MatchString(scope.Namespace) || !dnsName.MatchString(scope.Cluster) ||
			!identity.MatchString(scope.ApplicationUID) || !identity.MatchString(scope.ClusterUID) ||
			!clusterFound || cluster.UID != scope.ClusterUID || !validAuthorityURL(cluster.Server) ||
			!tokenEnvName.MatchString(cluster.TokenEnv) || len(scope.PodUIDs) == 0 || len(scope.PodUIDs) > maxGrantedPods {
			return nil, errors.New("incomplete authoritative application grant")
		}
		seen := map[string]bool{}
		for _, uid := range scope.PodUIDs {
			if !identity.MatchString(uid) || seen[uid] {
				return nil, errors.New("invalid granted Pod UID")
			}
			seen[uid] = true
		}
		token := os.Getenv(cluster.TokenEnv)
		if token == "" {
			return nil, errors.New("missing Kubernetes ownership read token")
		}
		resolver.kubeTokens[scope.Cluster] = token
	}
	return resolver, nil
}

type objectMeta struct {
	Name, Namespace, UID string
	DeletionTimestamp    *string
	Annotations          map[string]string
	OwnerReferences      []json.RawMessage
}

type applicationIdentity struct {
	Metadata objectMeta
	Spec     struct {
		Project     string
		Destination struct{ Name, Server, Namespace string }
	}
}

type treeNode struct {
	Group, Kind, Namespace, Name, UID string
}

func (o *ownershipResolver) get(ctx context.Context, endpoint, path, token string, target any) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+path, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := o.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAuthorityBytes+1))
	return err == nil && len(data) <= maxAuthorityBytes && json.Unmarshal(data, target) == nil
}

func (o *ownershipResolver) verify(parent context.Context, app string, scope Scope) bool {
	ctx, cancel := context.WithTimeout(parent, ownershipTimeout)
	defer cancel()
	namespace, name, _ := strings.Cut(app, ":")
	cluster := o.config.Clusters[scope.Cluster]
	if !validAuthorityURL(cluster.Server) || o.kubeTokens[scope.Cluster] == "" || o.argoToken == "" {
		return false
	}
	appPath := "/api/v1/applications/" + url.PathEscape(name)
	appQuery := "?appNamespace=" + url.QueryEscape(namespace)
	var current applicationIdentity
	if !o.get(ctx, o.config.ArgoCDURL, appPath+appQuery, o.argoToken, &current) ||
		current.Metadata.Name != name || current.Metadata.Namespace != namespace ||
		current.Metadata.UID != scope.ApplicationUID || current.Metadata.DeletionTimestamp != nil ||
		current.Spec.Project != scope.Project || current.Spec.Destination.Name != scope.Cluster ||
		current.Spec.Destination.Server != "" || current.Spec.Destination.Namespace != scope.Namespace {
		return false
	}
	var destination struct{ Name, Server string }
	if !o.get(ctx, o.config.ArgoCDURL, "/api/v1/clusters/"+url.PathEscape(scope.Cluster)+"?id.type=name", o.argoToken, &destination) ||
		destination.Name != scope.Cluster || destination.Server != cluster.Server {
		return false
	}
	var clusterNamespace struct{ Metadata objectMeta }
	if !o.get(ctx, cluster.Server, "/api/v1/namespaces/kube-system", o.kubeTokens[scope.Cluster], &clusterNamespace) ||
		clusterNamespace.Metadata.Name != "kube-system" || clusterNamespace.Metadata.UID != scope.ClusterUID ||
		clusterNamespace.Metadata.DeletionTimestamp != nil {
		return false
	}
	var tree struct{ Nodes []treeNode }
	if !o.get(ctx, o.config.ArgoCDURL, appPath+"/resource-tree"+appQuery, o.argoToken, &tree) {
		return false
	}
	granted := make(map[string]treeNode, len(scope.PodUIDs))
	for _, uid := range scope.PodUIDs {
		granted[uid] = treeNode{}
	}
	for _, node := range tree.Nodes {
		if previous, ok := granted[node.UID]; ok {
			if previous.UID != "" || node.Group != "" || node.Kind != "Pod" ||
				node.Namespace != scope.Namespace || !dnsName.MatchString(node.Name) {
				return false
			}
			granted[node.UID] = node
		}
	}
	for _, uid := range scope.PodUIDs {
		node := granted[uid]
		if node.UID == "" || !o.verifyPod(ctx, cluster, name, scope, node) {
			return false
		}
	}
	return ctx.Err() == nil
}

// The first resolver qualifies directly tracked Pods. A controller-owned Pod
// needs a separate live owner-chain verification before it can be granted.
func (o *ownershipResolver) verifyPod(ctx context.Context, cluster Cluster, app string, scope Scope, node treeNode) bool {
	var pod struct{ Metadata objectMeta }
	path := "/api/v1/namespaces/" + url.PathEscape(scope.Namespace) + "/pods/" + url.PathEscape(node.Name)
	if !o.get(ctx, cluster.Server, path, o.kubeTokens[scope.Cluster], &pod) {
		return false
	}
	meta := pod.Metadata
	return meta.Name == node.Name && meta.Namespace == scope.Namespace && meta.UID == node.UID &&
		meta.DeletionTimestamp == nil && len(meta.OwnerReferences) == 0 &&
		meta.Annotations["argocd.argoproj.io/tracking-id"] == app+":/Pod:"+scope.Namespace+"/"+node.Name &&
		meta.Annotations["argocd.argoproj.io/installation-id"] == o.config.ArgoCDInstallationID
}
