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
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	proxmoxrest "github.com/sergelogvinov/go-proxmox-rest"
)

func TestIsHAGroupsMigrated(t *testing.T) {
	assert.True(t, isHAGroupsMigrated(&proxmoxrest.APIError{
		StatusCode: http.StatusInternalServerError,
		Message:    "500 cannot index groups: ha groups have been migrated to rules",
	}))

	// Message casing shouldn't matter.
	assert.True(t, isHAGroupsMigrated(&proxmoxrest.APIError{
		StatusCode: http.StatusInternalServerError,
		Message:    "HA GROUPS HAVE BEEN MIGRATED TO RULES",
	}))

	// Wrapped errors must still be recognized.
	wrapped := errors.Join(errors.New("context"), &proxmoxrest.APIError{
		StatusCode: http.StatusInternalServerError,
		Message:    "ha groups have been migrated to rules",
	})
	assert.True(t, isHAGroupsMigrated(wrapped))

	// Any other 500 is a real error, not a migration signal.
	assert.False(t, isHAGroupsMigrated(&proxmoxrest.APIError{
		StatusCode: http.StatusInternalServerError,
		Message:    "some other failure",
	}))

	// A matching message on the wrong status code doesn't count.
	assert.False(t, isHAGroupsMigrated(&proxmoxrest.APIError{
		StatusCode: http.StatusNotFound,
		Message:    "ha groups have been migrated to rules",
	}))

	assert.False(t, isHAGroupsMigrated(errors.New("plain error")))
	assert.False(t, isHAGroupsMigrated(nil))
}

func TestNodeInNodesList(t *testing.T) {
	cluster := []string{"pve1", "pve2", "pve3"}

	assert.True(t, nodeInNodesList("pve1", "pve1", cluster))
	assert.True(t, nodeInNodesList("pve1", "pve1:2,pve2:1", cluster))
	assert.True(t, nodeInNodesList("pve2", "pve1:2,pve2:1", cluster))
	assert.False(t, nodeInNodesList("pve3", "pve1:2,pve2:1", cluster))
	assert.False(t, nodeInNodesList("pve1", "", cluster))

	// Listed names resolve like Cluster.Get: case-insensitive.
	cluster = []string{"SW-HCA-01", "pve1"}
	assert.True(t, nodeInNodesList("SW-HCA-01", "sw-hca-01", cluster))
	assert.True(t, nodeInNodesList("SW-HCA-01", "pve1:2,sw-hca-01:1", cluster))

	// With nodes differing only in case, a listed name means its exact
	// match, and an ambiguous one means neither.
	cluster = []string{"node1", "NODE1"}
	assert.True(t, nodeInNodesList("node1", "node1", cluster))
	assert.False(t, nodeInNodesList("NODE1", "node1", cluster))
	assert.False(t, nodeInNodesList("node1", "Node1:1", cluster))
	assert.False(t, nodeInNodesList("NODE1", "Node1:1", cluster))

	// Without a node list to resolve against, names compare
	// case-insensitively, and an empty name matches nothing.
	assert.True(t, nodeInNodesList("pve-new", "pve1:1,PVE-NEW:2", nil))
	assert.False(t, nodeInNodesList("pve9", "pve1:1,PVE-NEW:2", nil))
	assert.False(t, nodeInNodesList("", "", nil))
	assert.False(t, nodeInNodesList("", "pve1,", nil))
}

func TestResolveNodeName(t *testing.T) {
	nodes := []string{"SW-HCA-01", "pve2", "node1", "NODE1"}

	for name, want := range map[string]string{
		"SW-HCA-01": "SW-HCA-01",
		"sw-hca-01": "SW-HCA-01",
		"Sw-Hca-01": "SW-HCA-01",
		"PVE2":      "pve2",
		"node1":     "node1",
		"NODE1":     "NODE1",
	} {
		got, err := resolveNodeName(name, nodes)
		assert.Nil(t, err, name)
		assert.Equal(t, want, got, name)
	}

	_, err := resolveNodeName("Node1", nodes)
	assert.ErrorIs(t, err, ErrAmbiguousNode)

	_, err = resolveNodeName("pve9", nodes)
	assert.ErrorIs(t, err, ErrResourceNotFound)

	_, err = resolveNodeName("", nodes)
	assert.ErrorIs(t, err, ErrResourceNotFound)
}
