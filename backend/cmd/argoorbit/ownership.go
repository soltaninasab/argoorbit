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
	serversByUID := map[string]string{}
	serversByToken := map[string]string{}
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
		if server, exists := serversByUID[cluster.UID]; exists && server != cluster.Server {
			return nil, errors.New("cluster UID is shared by distinct authority endpoints")
		}
		if server, exists := serversByToken[cluster.TokenEnv]; exists && server != cluster.Server {
			return nil, errors.New("Kubernetes read token is shared by distinct authority endpoints")
		}
		serversByUID[cluster.UID] = cluster.Server
		serversByToken[cluster.TokenEnv] = cluster.Server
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
	OwnerReferences      []ownerReference
}

type ownerReference struct {
	APIVersion, Kind, Name, UID string
	Controller                  bool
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
	nodes := make(map[string]treeNode, len(tree.Nodes))
	for _, node := range tree.Nodes {
		if _, exists := nodes[node.UID]; exists {
			// A repeated UID makes identity ambiguous.
			nodes[node.UID] = treeNode{}
		} else {
			nodes[node.UID] = node
		}
	}
	for _, uid := range scope.PodUIDs {
		node := nodes[uid]
		if !node.matches("", "Pod", scope.Namespace, node.Name, uid) ||
			!o.verifyPod(ctx, cluster, name, scope, nodes, node) {
			return false
		}
	}
	return ctx.Err() == nil
}

func (n treeNode) matches(group, kind, namespace, name, uid string) bool {
	return n.Group == group && n.Kind == kind && n.Namespace == namespace &&
		n.Name == name && dnsName.MatchString(name) && n.UID == uid && identity.MatchString(uid)
}

func (o *ownershipResolver) readObject(ctx context.Context, cluster Cluster, scope Scope, node treeNode, collection string) (objectMeta, bool) {
	var object struct{ Metadata objectMeta }
	path := collection + "/" + url.PathEscape(node.Name)
	if !o.get(ctx, cluster.Server, path, o.kubeTokens[scope.Cluster], &object) {
		return objectMeta{}, false
	}
	meta := object.Metadata
	return meta, meta.Name == node.Name && meta.Namespace == scope.Namespace && meta.UID == node.UID &&
		meta.DeletionTimestamp == nil
}

func (m objectMeta) controller(kind string) (ownerReference, bool) {
	if len(m.OwnerReferences) != 1 {
		return ownerReference{}, false
	}
	owner := m.OwnerReferences[0]
	return owner, owner.Controller && owner.APIVersion == "apps/v1" && owner.Kind == kind &&
		dnsName.MatchString(owner.Name) && identity.MatchString(owner.UID)
}

func trackingID(app, group, kind, namespace, name string) string {
	return app + ":" + group + "/" + kind + ":" + namespace + "/" + name
}

func (o *ownershipResolver) tracked(meta objectMeta, tracking string) bool {
	return meta.Annotations["argocd.argoproj.io/tracking-id"] == tracking &&
		meta.Annotations["argocd.argoproj.io/installation-id"] == o.config.ArgoCDInstallationID
}

// A child can inherit its root's non-self-referencing tracking annotation.
// Reject any annotation that conflicts with the verified root or installation.
func (o *ownershipResolver) consistentChild(meta objectMeta, rootTracking string) bool {
	tracking := meta.Annotations["argocd.argoproj.io/tracking-id"]
	installation := meta.Annotations["argocd.argoproj.io/installation-id"]
	return (tracking == "" || tracking == rootTracking) &&
		(installation == "" || installation == o.config.ArgoCDInstallationID)
}

func (o *ownershipResolver) verifyPod(ctx context.Context, cluster Cluster, app string, scope Scope, nodes map[string]treeNode, node treeNode) bool {
	podCollection := "/api/v1/namespaces/" + url.PathEscape(scope.Namespace) + "/pods"
	pod, ok := o.readObject(ctx, cluster, scope, node, podCollection)
	if !ok {
		return false
	}
	if len(pod.OwnerReferences) == 0 {
		return o.tracked(pod, trackingID(app, "", "Pod", scope.Namespace, node.Name))
	}
	// The first controller path is bounded to Pod -> ReplicaSet -> Deployment.
	// Each UID and name must agree between the cached tree and a live read.
	rsOwner, ok := pod.controller("ReplicaSet")
	rsNode := nodes[rsOwner.UID]
	if !ok || !rsNode.matches("apps", "ReplicaSet", scope.Namespace, rsOwner.Name, rsOwner.UID) {
		return false
	}
	prefix := "/apis/apps/v1/namespaces/" + url.PathEscape(scope.Namespace)
	rs, ok := o.readObject(ctx, cluster, scope, rsNode, prefix+"/replicasets")
	if !ok {
		return false
	}
	depOwner, ok := rs.controller("Deployment")
	depNode := nodes[depOwner.UID]
	if !ok || !depNode.matches("apps", "Deployment", scope.Namespace, depOwner.Name, depOwner.UID) {
		return false
	}
	dep, ok := o.readObject(ctx, cluster, scope, depNode, prefix+"/deployments")
	rootTracking := trackingID(app, "apps", "Deployment", scope.Namespace, depNode.Name)
	return ok && len(dep.OwnerReferences) == 0 && o.tracked(dep, rootTracking) &&
		o.consistentChild(rs, rootTracking) && o.consistentChild(pod, rootTracking)
}
