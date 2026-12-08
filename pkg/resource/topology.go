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
	"fmt"
	"strings"
)

const (
	LinkTransportPCIe     = "pcie"
	LinkTransportEthernet = "ethernet"
	LinkTransportOther    = "other"
)

const (
	PCIeNodeTypeSwitch     = "switch"
	PCIeNodeTypeHostBridge = "hostBridge"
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

func (t *Topology) Validate() error {
	if t == nil {
		return nil
	}
	if t.Northbound == nil {
		return fmt.Errorf("must contain northbound topology")
	}
	if err := t.Northbound.validate(); err != nil {
		return fmt.Errorf("northbound: %w", err)
	}
	if t.Southbound != nil {
		if err := t.Southbound.validate(); err != nil {
			return fmt.Errorf("southbound: %w", err)
		}
		if err := t.validateSouthboundReferences(); err != nil {
			return fmt.Errorf("southbound: %w", err)
		}
	}
	return nil
}

func (n *NorthboundTopology) validate() error {
	deviceIDs := make(map[string]int, len(n.DeviceLocations))
	indexes := make(map[int32]int, len(n.DeviceLocations))
	for i, location := range n.DeviceLocations {
		field := fmt.Sprintf("deviceLocations[%d]", i)
		if location == nil {
			return fmt.Errorf("%s must not be null", field)
		}
		if strings.TrimSpace(location.DeviceID) == "" {
			return fmt.Errorf("%s.deviceId must not be empty", field)
		}
		if location.Index < 0 {
			return fmt.Errorf("%s.index must be non-negative", field)
		}
		if previous, exists := deviceIDs[location.DeviceID]; exists {
			return fmt.Errorf(
				"%s has duplicate deviceId %q already used by deviceLocations[%d]",
				field,
				location.DeviceID,
				previous,
			)
		}
		deviceIDs[location.DeviceID] = i
		if previous, exists := indexes[location.Index]; exists {
			return fmt.Errorf(
				"%s has duplicate index %d already used by deviceLocations[%d]",
				field,
				location.Index,
				previous,
			)
		}
		indexes[location.Index] = i

		for j, node := range location.PCIePath {
			nodeField := fmt.Sprintf("%s.pciePath[%d]", field, j)
			if node == nil {
				return fmt.Errorf("%s must not be null", nodeField)
			}
			if strings.TrimSpace(node.ID) == "" {
				return fmt.Errorf("%s.id must not be empty", nodeField)
			}
			switch node.Type {
			case PCIeNodeTypeSwitch:
			case PCIeNodeTypeHostBridge:
				if j != len(location.PCIePath)-1 {
					return fmt.Errorf(
						"%s.type %q must be the last PCIe path node",
						nodeField,
						node.Type,
					)
				}
			default:
				return fmt.Errorf(
					"%s.type %q is invalid, must be %q or %q",
					nodeField,
					node.Type,
					PCIeNodeTypeSwitch,
					PCIeNodeTypeHostBridge,
				)
			}
		}
	}
	return nil
}

func (s *SouthboundTopology) validate() error {
	for i, link := range s.Links {
		field := fmt.Sprintf("links[%d]", i)
		if link == nil {
			return fmt.Errorf("%s must not be null", field)
		}
		if link.From < 0 {
			return fmt.Errorf("%s.from must be non-negative", field)
		}
		if link.To < 0 {
			return fmt.Errorf("%s.to must be non-negative", field)
		}
		if link.From == link.To {
			return fmt.Errorf("%s must connect two different devices", field)
		}
		switch link.Transport {
		case LinkTransportPCIe, LinkTransportEthernet, LinkTransportOther:
		default:
			return fmt.Errorf(
				"%s.transport %q is invalid",
				field,
				link.Transport,
			)
		}
		if link.Bandwidth <= 0 {
			return fmt.Errorf("%s.bandwidth must be greater than zero", field)
		}
		if link.Count <= 0 {
			return fmt.Errorf("%s.count must be greater than zero", field)
		}
	}
	return nil
}

func (t *Topology) validateSouthboundReferences() error {
	deviceIndexes := make(map[int32]struct{}, len(t.Northbound.DeviceLocations))
	for _, location := range t.Northbound.DeviceLocations {
		deviceIndexes[location.Index] = struct{}{}
	}

	for i, link := range t.Southbound.Links {
		field := fmt.Sprintf("links[%d]", i)
		if _, exists := deviceIndexes[link.From]; !exists {
			return fmt.Errorf("%s.from references unknown device index %d", field, link.From)
		}
		if _, exists := deviceIndexes[link.To]; !exists {
			return fmt.Errorf("%s.to references unknown device index %d", field, link.To)
		}
	}
	return nil
}
