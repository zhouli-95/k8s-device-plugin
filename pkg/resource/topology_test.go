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

package resource

import (
	"strings"
	"testing"
)

func TestTopologyValidate(t *testing.T) {
	tests := []struct {
		name     string
		topology *Topology
		wantErr  string
	}{
		{
			name:     "nil topology",
			topology: nil,
		},
		{
			name: "valid topology",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{
							From:      0,
							To:        1,
							Transport: LinkTransportEthernet,
							Bandwidth: 1000,
							Count:     1,
						},
					},
				},
			},
		},
		{
			name: "northbound only",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
			},
		},
		{
			name: "missing northbound",
			topology: &Topology{
				Southbound: &SouthboundTopology{},
			},
			wantErr: "must contain northbound topology",
		},
		{
			name: "null device location",
			topology: &Topology{
				Northbound: &NorthboundTopology{DeviceLocations: []*DeviceLocation{nil}},
			},
			wantErr: "northbound: deviceLocations[0] must not be null",
		},
		{
			name: "empty device id",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{{DeviceID: " "}},
				},
			},
			wantErr: "deviceLocations[0].deviceId must not be empty",
		},
		{
			name: "negative device index",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{{DeviceID: "device-a", Index: -1}},
				},
			},
			wantErr: "deviceLocations[0].index must be non-negative",
		},
		{
			name: "negative numa node is allowed",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{{DeviceID: "device-a", NUMANode: -1}},
				},
			},
		},
		{
			name: "duplicate device id",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{DeviceID: "device-a", Index: 0},
						{DeviceID: "device-a", Index: 1},
					},
				},
			},
			wantErr: `deviceLocations[1] has duplicate deviceId "device-a"`,
		},
		{
			name: "duplicate device index",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{DeviceID: "device-a", Index: 0},
						{DeviceID: "device-b", Index: 0},
					},
				},
			},
			wantErr: "deviceLocations[1] has duplicate index 0",
		},
		{
			name: "null pcie path node",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{DeviceID: "device-a", PCIePath: []*PCIePathNode{nil}},
					},
				},
			},
			wantErr: "deviceLocations[0].pciePath[0] must not be null",
		},
		{
			name: "empty pcie path node id",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{
							DeviceID: "device-a",
							PCIePath: []*PCIePathNode{
								{ID: "", Type: PCIeNodeTypeSwitch},
							},
						},
					},
				},
			},
			wantErr: "deviceLocations[0].pciePath[0].id must not be empty",
		},
		{
			name: "invalid pcie path node type",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{
							DeviceID: "device-a",
							PCIePath: []*PCIePathNode{
								{ID: "switch-0", Type: "root-port"},
							},
						},
					},
				},
			},
			wantErr: `deviceLocations[0].pciePath[0].type "root-port" is invalid`,
		},
		{
			name: "host bridge at end of pcie path",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{
							DeviceID: "device-a",
							PCIePath: []*PCIePathNode{
								{ID: "switch-0", Type: PCIeNodeTypeSwitch},
								{ID: "host-bridge-0", Type: PCIeNodeTypeHostBridge},
							},
						},
					},
				},
			},
		},
		{
			name: "host bridge before end of pcie path",
			topology: &Topology{
				Northbound: &NorthboundTopology{
					DeviceLocations: []*DeviceLocation{
						{
							DeviceID: "device-a",
							PCIePath: []*PCIePathNode{
								{ID: "switch-0", Type: PCIeNodeTypeSwitch},
								{ID: "host-bridge-0", Type: PCIeNodeTypeHostBridge},
								{ID: "switch-1", Type: PCIeNodeTypeSwitch},
							},
						},
					},
				},
			},
			wantErr: `deviceLocations[0].pciePath[1].type "hostBridge" must be the last PCIe path node`,
		},
		{
			name: "null link",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{Links: []*DeviceLink{nil}},
			},
			wantErr: "southbound: links[0] must not be null",
		},
		{
			name: "self link",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 0, Transport: LinkTransportPCIe, Bandwidth: 1, Count: 1},
					},
				},
			},
			wantErr: "links[0] must connect two different devices",
		},
		{
			name: "link from unknown device index",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 2, To: 1, Transport: LinkTransportPCIe, Bandwidth: 1, Count: 1},
					},
				},
			},
			wantErr: "southbound: links[0].from references unknown device index 2",
		},
		{
			name: "link to unknown device index",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 2, Transport: LinkTransportPCIe, Bandwidth: 1, Count: 1},
					},
				},
			},
			wantErr: "southbound: links[0].to references unknown device index 2",
		},
		{
			name: "links with empty northbound",
			topology: &Topology{
				Northbound: &NorthboundTopology{},
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 1, Transport: LinkTransportPCIe, Bandwidth: 1, Count: 1},
					},
				},
			},
			wantErr: "southbound: links[0].from references unknown device index 0",
		},
		{
			name: "invalid transport",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 1, Transport: "infiniband", Bandwidth: 1, Count: 1},
					},
				},
			},
			wantErr: `links[0].transport "infiniband" is invalid`,
		},
		{
			name: "invalid bandwidth",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 1, Transport: LinkTransportPCIe},
					},
				},
			},
			wantErr: "links[0].bandwidth must be greater than zero",
		},
		{
			name: "invalid count",
			topology: &Topology{
				Northbound: validNorthboundTopology(),
				Southbound: &SouthboundTopology{
					Links: []*DeviceLink{
						{From: 0, To: 1, Transport: LinkTransportPCIe, Bandwidth: 1},
					},
				},
			},
			wantErr: "links[0].count must be greater than zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.topology.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Validate() error = nil, want validation error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() error = %q, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func validNorthboundTopology() *NorthboundTopology {
	return &NorthboundTopology{
		DeviceLocations: []*DeviceLocation{
			{
				DeviceID: "device-a",
				Index:    0,
				NUMANode: 0,
				PCIePath: []*PCIePathNode{
					{ID: "switch-0", Type: PCIeNodeTypeSwitch},
				},
			},
			{
				DeviceID: "device-b",
				Index:    1,
				NUMANode: 1,
			},
		},
	}
}
