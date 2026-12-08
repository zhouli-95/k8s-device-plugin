/*
Copyright 2026 zhouli-95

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

package native

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"github.com/zhouli-95/k8s-device-plugin/internal/topologyallocator"
	deviceconfig "github.com/zhouli-95/k8s-device-plugin/pkg/config"
	"github.com/zhouli-95/k8s-device-plugin/pkg/resource"
)

func TestMain(m *testing.M) {
	tempDir, err := os.MkdirTemp("", "device-plugin-native-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.json")
	config := `{
		"domain": "example.com",
		"resource": {"name": "dev"},
		"topology": {
			"northbound": {
				"deviceLocations": [
					{"deviceId": "device-a", "index": 0}
				]
			}
		}
	}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		panic(err)
	}
	if err := deviceconfig.LoadConfig(configPath); err != nil {
		panic(err)
	}

	os.Exit(m.Run())
}

func TestGetPreferredAllocation(t *testing.T) {
	tests := []struct {
		name      string
		allocator *topologyallocator.Allocator
		requests  []*pluginapi.ContainerPreferredAllocationRequest
		want      [][]string
	}{
		{
			name:      "returns one response per container",
			allocator: testTopologyAllocator(),
			requests: []*pluginapi.ContainerPreferredAllocationRequest{
				{
					AvailableDeviceIDs: []string{"device-a", "device-b", "device-c"},
					AllocationSize:     2,
				},
				{
					AvailableDeviceIDs:   []string{"device-b", "device-c", "device-d"},
					MustIncludeDeviceIDs: []string{"device-d"},
					AllocationSize:       2,
				},
			},
			want: [][]string{
				{"device-a", "device-c"},
				{"device-c", "device-d"},
			},
		},
		{
			name:      "returns empty responses without topology",
			allocator: topologyallocator.New(nil),
			requests: []*pluginapi.ContainerPreferredAllocationRequest{
				{
					AvailableDeviceIDs: []string{"device-a"},
					AllocationSize:     1,
				},
				{
					AvailableDeviceIDs: []string{"device-b"},
					AllocationSize:     1,
				},
			},
			want: [][]string{nil, nil},
		},
		{
			name:      "returns preferred allocation with northbound topology only",
			allocator: testNorthboundAllocator(),
			requests: []*pluginapi.ContainerPreferredAllocationRequest{
				{
					AvailableDeviceIDs: []string{"device-a", "device-b", "device-c", "device-d"},
					AllocationSize:     2,
				},
			},
			want: [][]string{{"device-a", "device-c"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin := &DevicePlugin{topologyAllocator: tt.allocator}
			response, err := plugin.GetPreferredAllocation(
				context.Background(),
				&pluginapi.PreferredAllocationRequest{ContainerRequests: tt.requests},
			)
			if err != nil {
				t.Fatalf("GetPreferredAllocation() error = %v", err)
			}
			if len(response.ContainerResponses) != len(tt.want) {
				t.Fatalf(
					"container response count = %d, want %d",
					len(response.ContainerResponses),
					len(tt.want),
				)
			}
			for i, containerResponse := range response.ContainerResponses {
				if !reflect.DeepEqual(containerResponse.DeviceIDs, tt.want[i]) {
					t.Fatalf(
						"response %d device IDs = %v, want %v",
						i,
						containerResponse.DeviceIDs,
						tt.want[i],
					)
				}
			}
		})
	}
}

func testTopologyAllocator() *topologyallocator.Allocator {
	return topologyallocator.New(&resource.Topology{
		Northbound: &resource.NorthboundTopology{
			DeviceLocations: []*resource.DeviceLocation{
				{DeviceID: "device-a", Index: 0},
				{DeviceID: "device-b", Index: 1},
				{DeviceID: "device-c", Index: 2},
				{DeviceID: "device-d", Index: 3},
			},
		},
		Southbound: &resource.SouthboundTopology{
			Links: []*resource.DeviceLink{
				{
					From:      0,
					To:        2,
					Transport: resource.LinkTransportPCIe,
					Bandwidth: 100,
					Count:     1,
				},
				{
					From:      1,
					To:        2,
					Transport: resource.LinkTransportPCIe,
					Bandwidth: 50,
					Count:     1,
				},
				{
					From:      2,
					To:        3,
					Transport: resource.LinkTransportPCIe,
					Bandwidth: 20,
					Count:     1,
				},
			},
		},
	})
}

func testNorthboundAllocator() *topologyallocator.Allocator {
	return topologyallocator.New(&resource.Topology{
		Northbound: &resource.NorthboundTopology{
			DeviceLocations: []*resource.DeviceLocation{
				{
					DeviceID: "device-a",
					Index:    0,
					NUMANode: 0,
					PCIePath: []*resource.PCIePathNode{
						{ID: "switch-0", Type: resource.PCIeNodeTypeSwitch},
					},
				},
				{
					DeviceID: "device-b",
					Index:    1,
					NUMANode: 0,
					PCIePath: []*resource.PCIePathNode{
						{ID: "switch-1", Type: resource.PCIeNodeTypeSwitch},
					},
				},
				{
					DeviceID: "device-c",
					Index:    2,
					NUMANode: 0,
					PCIePath: []*resource.PCIePathNode{
						{ID: "switch-0", Type: resource.PCIeNodeTypeSwitch},
					},
				},
				{
					DeviceID: "device-d",
					Index:    3,
					NUMANode: 0,
					PCIePath: []*resource.PCIePathNode{
						{ID: "switch-1", Type: resource.PCIeNodeTypeSwitch},
					},
				},
			},
		},
	})
}
