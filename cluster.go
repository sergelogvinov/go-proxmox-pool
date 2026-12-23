/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package proxmoxpool

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	proxmoxrest "github.com/sergelogvinov/go-proxmox-rest"
	pxcluster "github.com/sergelogvinov/go-proxmox-rest/cluster"
)

// Cluster is a pool-bound handle scoped to one Proxmox cluster. It is cheap
// to create — Cluster(name) does no I/O — and holds no state of its own;
// the pool owns the underlying REST client and cache, so cache entries
// persist across separately-obtained Cluster values for the same name.
type Cluster struct {
	pool *ProxmoxPool
	name string
}

// Check probes the cluster's connectivity and permissions: it fetches the
// Proxmox version and lists VM resources, the same check today's
// CheckClusters performed per cluster.
func (c *Cluster) Check(ctx context.Context) error {
	px, err := c.client()
	if err != nil {
		return err
	}

	if _, err := px.Version(ctx); err != nil {
		return fmt.Errorf("cluster %s: failed to get version: %w", c.name, err)
	}

	if _, err := px.Cluster().Resources().List(ctx, pxcluster.ListFilter{Type: pxcluster.ResourceTypeVM}); err != nil {
		return fmt.Errorf("cluster %s: failed to list VMs: %w", c.name, err)
	}

	return nil
}

// List returns this cluster's kind-scoped resource listing, narrowed by
// opts. The underlying (kind, cluster) listing is cached per the pool's
// WithCacheTTL configuration for kind; opts are applied client-side against
// whatever the cache (or a live fetch, if caching is disabled) returned.
func (c *Cluster) List(ctx context.Context, kind ResourceKind, opts ...ListOption) ([]pxcluster.Resource, error) {
	px, err := c.client()
	if err != nil {
		return nil, err
	}

	var o listOptions

	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}

	filter := kind.listFilter()

	all, err := c.pool.cache.entry(cacheKey{kind: kind, cluster: c.name}).get(
		c.pool.cache.ttlFor(kind),
		func() ([]pxcluster.Resource, error) {
			return px.Cluster().Resources().List(ctx, filter)
		},
	)
	if err != nil {
		return nil, err
	}

	candidates := make([]pxcluster.Resource, 0, len(all))

	for i := range all {
		rs := &all[i]

		if o.vmid != 0 && rs.VMID != o.vmid {
			continue
		}

		if o.storageID != "" && rs.Storage != o.storageID {
			continue
		}

		if o.skipTemplates && rs.Template == 1 {
			continue
		}

		if o.match != nil {
			ok, err := o.match(rs)
			if err != nil {
				return nil, err
			}

			if !ok {
				continue
			}
		}

		candidates = append(candidates, *rs)
	}

	if o.uuid != "" && kind == ResourceKindVM {
		return resolveByUUID(ctx, c, px, o.uuid, all, candidates)
	}

	return candidates, nil
}

// Get returns the single resource identified by id within kind: id is the
// VMID for ResourceKindVM/ResourceKindLXC, the storage ID for
// ResourceKindStorage, or the node name for ResourceKindNode. A VMID that
// doesn't parse as an integer returns ErrResourceNotFound.
//
// Node names are matched case-insensitively (they are DNS hostnames,
// RFC 4343), while Proxmox's /nodes/<node> API paths are case-sensitive:
// use the returned Resource.Node, which carries the node's own spelling,
// to build such paths. An exact-case match always wins; if there is none
// and several nodes match case-insensitively, Get returns ErrAmbiguousNode.
func (c *Cluster) Get(ctx context.Context, kind ResourceKind, id string) (*pxcluster.Resource, error) {
	var opts []ListOption

	switch kind {
	case ResourceKindVM, ResourceKindLXC:
		vmid, err := strconv.Atoi(id)
		if err != nil {
			return nil, ErrResourceNotFound
		}

		opts = []ListOption{WithVMID(vmid), SkipTemplates()}
	case ResourceKindStorage:
		opts = []ListOption{WithStorageID(id)}
	case ResourceKindNode:
		return c.getNode(ctx, id)
	default:
		return nil, ErrResourceNotFound
	}

	resources, err := c.List(ctx, kind, opts...)
	if err != nil {
		return nil, err
	}

	if len(resources) == 0 {
		return nil, ErrResourceNotFound
	}

	return &resources[0], nil
}

// getNode resolves name to the cluster node it names, by resolveNodeName's
// rules.
func (c *Cluster) getNode(ctx context.Context, name string) (*pxcluster.Resource, error) {
	nodes, err := c.List(ctx, ResourceKindNode)
	if err != nil {
		return nil, err
	}

	resolved, err := resolveNodeName(name, nodeNamesOf(nodes))
	if err != nil {
		return nil, err
	}

	for i := range nodes {
		if nodes[i].Node == resolved {
			return &nodes[i], nil
		}
	}

	return nil, ErrResourceNotFound
}

// nodeNames returns the names of the cluster's nodes, from the (cached)
// ResourceKindNode listing.
func (c *Cluster) nodeNames(ctx context.Context) ([]string, error) {
	nodes, err := c.List(ctx, ResourceKindNode)
	if err != nil {
		return nil, err
	}

	return nodeNamesOf(nodes), nil
}

// nodeNamesOf returns each node resource's Node name, in order.
func nodeNamesOf(nodes []pxcluster.Resource) []string {
	names := make([]string, len(nodes))
	for i := range nodes {
		names[i] = nodes[i].Node
	}

	return names
}

// resolveNodeName returns the entry of nodes that name refers to. Node
// names are DNS hostnames and so case-insensitive (RFC 4343), but PVE
// allows names that differ only in case: an exact-case match always wins;
// failing that, a single case-insensitive match is returned, and several
// are ErrAmbiguousNode rather than a guess. No match is ErrResourceNotFound.
//
// This is the one place the package decides which node a name means:
// Cluster.Get and Cluster.GetNodeHAGroups both go through it.
func resolveNodeName(name string, nodes []string) (string, error) {
	if name == "" {
		return "", ErrResourceNotFound
	}

	var matches []string

	for _, n := range nodes {
		if n == name {
			return n, nil
		}

		if strings.EqualFold(n, name) {
			matches = append(matches, n)
		}
	}

	switch len(matches) {
	case 0:
		return "", ErrResourceNotFound
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("%w: %q matches %d nodes", ErrAmbiguousNode, name, len(matches))
	}
}

// client resolves the handle's underlying REST client, surfacing
// ErrClusterNotFound if the cluster was never configured.
func (c *Cluster) client() (*proxmoxrest.Client, error) {
	return c.pool.Get(c.name)
}
