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
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	proxmoxrest "github.com/sergelogvinov/go-proxmox-rest"
	"github.com/sergelogvinov/go-proxmox-rest/cluster/ha"
)

// haGroupsMigratedMessage is the substring Proxmox's
// GET /cluster/ha/groups returns (as a 500) once HA groups have been
// migrated to HA rules, e.g. "cannot index groups: ha groups have been
// migrated to rules".
const haGroupsMigratedMessage = "ha groups have been migrated to rules"

// isHAGroupsMigrated reports whether err is the 500 Proxmox returns from
// GET /cluster/ha/groups once the cluster's HA groups have been migrated to
// HA rules.
func isHAGroupsMigrated(err error) bool {
	var apiErr *proxmoxrest.APIError

	return errors.As(err, &apiErr) &&
		apiErr.StatusCode == http.StatusInternalServerError &&
		strings.Contains(strings.ToLower(apiErr.Message), haGroupsMigratedMessage)
}

// GetNodeHAGroups returns the sorted list of HA groups the given node
// belongs to, or ErrHAGroupNotFound if it belongs to none. HA groups aren't
// a cluster.Resources() shape, so this calls the HA API directly rather
// than going through Cluster.List/the resource cache.
//
// Proxmox 9 replaced HA groups with HA rules: clusters that have been
// migrated reject GET /cluster/ha/groups with a 500 (see
// isHAGroupsMigrated), so on that specific error this falls back to
// listing "node-affinity" HA rules instead, which are the migrated
// equivalent of groups (Rule.Rule/Rule.Nodes standing in for
// Group.Group/Group.Nodes).
//
// The migration is one-way, so once a cluster has answered with that 500
// the pool remembers it and later calls for that cluster go straight to
// the HA rules, without first asking for HA groups again.
//
// node, and every name in a group's or rule's node list, is resolved
// against the cluster's nodes by the same rules as Cluster.Get (see
// resolveNodeName): matching is case-insensitive, an exact-case match wins,
// and a node name that matches several cluster nodes is ErrAmbiguousNode.
// A node missing from the node listing, which may be stale, is still looked
// up in the HA groups or rules, by case-insensitive name comparison.
//
// +proxmox:rbac:feature=hagroup
func (c *Cluster) GetNodeHAGroups(ctx context.Context, node string) ([]string, error) {
	px, err := c.client()
	if err != nil {
		return nil, err
	}

	clusterNodes, err := c.nodeNames(ctx)
	if err != nil {
		return nil, err
	}

	if node == "" {
		return nil, ErrHAGroupNotFound
	}

	resolved, err := resolveNodeName(node, clusterNodes)

	switch {
	case err == nil:
		node = resolved
	case errors.Is(err, ErrResourceNotFound):
		// The node listing may be stale (it is served from cache, even past
		// a failed refresh), so a node missing from it is not proof the node
		// is in no group: ask the HA API anyway, comparing names
		// case-insensitively without the listing.
		clusterNodes = nil
	default:
		return nil, err
	}

	if _, migrated := c.pool.haGroupsMigrated.Load(c.name); migrated {
		return nodeHARules(ctx, px, node, clusterNodes)
	}

	haGroups, err := px.Cluster().HA().Groups().List(ctx)
	switch {
	case err == nil:
	case isHAGroupsMigrated(err):
		c.pool.haGroupsMigrated.Store(c.name, struct{}{})

		return nodeHARules(ctx, px, node, clusterNodes)
	default:
		return nil, fmt.Errorf("error get ha-groups %w", err)
	}

	groups := []string{}

	for _, g := range haGroups {
		if g.Type != "group" {
			continue
		}

		if nodeInNodesList(node, g.Nodes, clusterNodes) {
			groups = append(groups, g.Group)
		}
	}

	return sortedHAGroups(groups)
}

// nodeHARules returns the sorted names of the "node-affinity" HA rules
// that node belongs to, or ErrHAGroupNotFound if it belongs to none. It is
// GetNodeHAGroups' lookup for clusters whose HA groups have been migrated
// to HA rules.
func nodeHARules(ctx context.Context, px *proxmoxrest.Client, node string, clusterNodes []string) ([]string, error) {
	haRules, err := px.Cluster().HA().Rules().List(ctx, ha.RuleTypeNodeAffinity, "")
	if err != nil {
		return nil, fmt.Errorf("error get ha-rules %w", err)
	}

	groups := []string{}

	for _, r := range haRules {
		if r.Type != string(ha.RuleTypeNodeAffinity) {
			continue
		}

		if nodeInNodesList(node, r.Nodes, clusterNodes) {
			groups = append(groups, r.Rule)
		}
	}

	return sortedHAGroups(groups)
}

// sortedHAGroups sorts groups in place and returns it, or
// ErrHAGroupNotFound if it is empty.
func sortedHAGroups(groups []string) ([]string, error) {
	if len(groups) == 0 {
		return nil, ErrHAGroupNotFound
	}

	slices.Sort(groups)

	return groups, nil
}

// nodeInNodesList reports whether node, a cluster node's own name, appears
// in nodes, a comma-separated property-string list of node names with
// optional ":priority" suffixes (e.g. "node1:2,node2:1"), as used by both
// Group.Nodes and Rule.Nodes. Each listed name is resolved against
// clusterNodes with resolveNodeName, so it refers to the same node it would
// for Cluster.Get; a name that resolves to no node, or ambiguously, matches
// nothing. With a nil clusterNodes (no usable node listing), listed names
// are compared with node case-insensitively instead. An empty node never
// matches.
func nodeInNodesList(node, nodes string, clusterNodes []string) bool {
	if node == "" {
		return false
	}

	for n := range strings.SplitSeq(nodes, ",") {
		name, _, _ := strings.Cut(n, ":")

		if clusterNodes == nil {
			if strings.EqualFold(name, node) {
				return true
			}

			continue
		}

		if resolved, err := resolveNodeName(name, clusterNodes); err == nil && resolved == node {
			return true
		}
	}

	return false
}
