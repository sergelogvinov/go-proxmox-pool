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

import "errors"

var (
	// ErrClustersNotFound is returned when no cluster configuration was
	// given to NewProxmoxPool.
	ErrClustersNotFound = errors.New("clusters not found")
	// ErrClusterNotFound is returned when a cluster name has no
	// configured client in the pool.
	ErrClusterNotFound = errors.New("cluster not found")
	// ErrInvalidClusterURL is returned when a ClusterConfig.URL using the
	// "<scheme>+srv://" convention does not encode a valid
	// _service._proto.domain SRV name.
	ErrInvalidClusterURL = errors.New("invalid cluster URL")
	// ErrHAGroupNotFound is returned when a node belongs to no HA group.
	ErrHAGroupNotFound = errors.New("ha-group not found")
	// ErrInstanceNotFound is returned when a VM/LXC instance is not found.
	ErrInstanceNotFound = errors.New("instance not found")
	// ErrNodeInaccessible is returned when a Proxmox node cannot be
	// reached or accessed.
	ErrNodeInaccessible = errors.New("node is inaccessible")
	// ErrResourceNotFound is returned by Cluster.Get when no resource
	// matches id — any ResourceKind, not just a VM/LXC instance (see
	// ErrInstanceNotFound for that narrower, guest-specific case).
	ErrResourceNotFound = errors.New("resource not found")
	// ErrAmbiguousNode is returned (wrapped) by Cluster.Get(ResourceKindNode,
	// name) and Cluster.GetNodeHAGroups when name has no exact match but
	// matches more than one cluster node case-insensitively (e.g. "Node1"
	// against nodes "node1" and "NODE1").
	ErrAmbiguousNode = errors.New("ambiguous node name")
	// ErrZoneNotFound is returned when a zone is not found in the Proxmox
	// cluster. Currently unused by any exported method; carried forward
	// for compatibility with prior copies of this package.
	ErrZoneNotFound = errors.New("zone not found")
)
