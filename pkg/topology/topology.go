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

package topology

const (
	LinkTransportPCIe     = "pcie"
	LinkTransportEthernet = "ethernet"
	LinkTransportOther    = "other"
)

const (
	PCIeNodeTypeSwitch = "switch"
)

type Topology struct {
	Northbound *NorthboundTopology `json:"northbound,omitempty"`
	Southbound *SouthboundTopology `json:"southbound,omitempty"`
}

type NorthboundTopology struct {
	DeviceLocations []*DeviceLocation `json:"deviceLocations,omitempty"`
}

type DeviceLocation struct {
	DeviceID string `json:"deviceId"`
	Index    int32  `json:"index"`
	NUMANode int64  `json:"numaNode"`
	// PCIePath is ordered from the device to the host.
	PCIePath []*PCIePathNode `json:"pciePath,omitempty"`
}

type PCIePathNode struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type SouthboundTopology struct {
	Links []*DeviceLink `json:"links,omitempty"`
}

type DeviceLink struct {
	From      int32  `json:"from"`
	To        int32  `json:"to"`
	Transport string `json:"transport"`
	Bandwidth int32  `json:"bandwidth"`
	Count     int32  `json:"count"`
}
