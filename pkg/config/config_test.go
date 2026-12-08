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

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhouli-95/k8s-device-plugin/pkg/resource"
)

func TestLoadConfigValidatesComputeDevices(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantIDs []string
		wantErr string
	}{
		{
			name: "valid compute devices",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "hostPath": "/dev/a"},
						{"id": "device-b", "hostPath": "/dev/b"}
					]
				}
			}`,
			wantIDs: []string{"device-a", "device-b"},
		},
		{
			name: "duplicate id",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "hostPath": "/dev/a"},
						{"id": "device-a", "hostPath": "/dev/b"}
					]
				}
			}`,
			wantErr: `has duplicate id "device-a"`,
		},
		{
			name: "null device",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [null]
				}
			}`,
			wantErr: "computeDevices[0] must not be null",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := LoadConfig(writeConfig(t, tt.config))
			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("LoadConfig() error = nil, want validation error")
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("LoadConfig() error = %q, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadConfig() error = %v", err)
			}
			devices := GetComputeDeviceList()
			if len(devices) != len(tt.wantIDs) {
				t.Fatalf("compute device count = %d, want %d", len(devices), len(tt.wantIDs))
			}
			for i, want := range tt.wantIDs {
				if got := devices[i].ID; got != want {
					t.Fatalf("compute device %d ID = %q, want %q", i, got, want)
				}
			}
		})
	}
}

func TestLoadConfigTopology(t *testing.T) {
	configPath := writeConfig(t, configWithTopology(`{
		"northbound": {
			"deviceLocations": [
				{
					"deviceId": "device-a",
					"index": 0,
					"numaNode": 0,
					"pciePath": [
						{"type": "switch", "id": "sw-0"},
						{"type": "switch", "id": "sw-1"},
						{"type": "hostBridge", "id": "hb-0"}
					]
				},
				{
					"deviceId": "device-b",
					"index": 1,
					"numaNode": 0,
					"pciePath": [
						{"type": "switch", "id": "sw-2"},
						{"type": "switch", "id": "sw-1"},
						{"type": "hostBridge", "id": "hb-0"}
					]
				}
			]
		},
		"southbound": {
			"links": [
				{
					"from": 0,
					"to": 1,
					"transport": "pcie",
					"bandwidth": 64000,
					"count": 1
				}
			]
		}
	}`))

	if err := LoadConfig(configPath); err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	topologyConfig := GetTopology()
	if topologyConfig == nil {
		t.Fatal("GetTopology() = nil, want topology")
	}
	if topologyConfig.Northbound == nil || len(topologyConfig.Northbound.DeviceLocations) != 2 {
		t.Fatalf("device locations = %#v, want 2 locations", topologyConfig.Northbound)
	}
	firstLocation := topologyConfig.Northbound.DeviceLocations[0]
	if firstLocation.Index != 0 {
		t.Fatalf("first device index = %d, want 0", firstLocation.Index)
	}
	if len(firstLocation.PCIePath) != 3 {
		t.Fatalf("PCIe path length = %d, want 3", len(firstLocation.PCIePath))
	}
	if got, want := firstLocation.PCIePath[0].Type, resource.PCIeNodeTypeSwitch; got != want {
		t.Fatalf("first PCIe path type = %q, want %q", got, want)
	}
	if got, want := firstLocation.PCIePath[0].ID, "sw-0"; got != want {
		t.Fatalf("first PCIe switch = %q, want nearest switch %q", got, want)
	}
	if got, want := firstLocation.PCIePath[1].Type, resource.PCIeNodeTypeSwitch; got != want {
		t.Fatalf("last PCIe path type = %q, want %q", got, want)
	}
	if got, want := firstLocation.PCIePath[1].ID, "sw-1"; got != want {
		t.Fatalf("last PCIe switch = %q, want %q", got, want)
	}
	if got, want := firstLocation.PCIePath[2].Type, resource.PCIeNodeTypeHostBridge; got != want {
		t.Fatalf("last PCIe path type = %q, want %q", got, want)
	}
	if got, want := firstLocation.PCIePath[2].ID, "hb-0"; got != want {
		t.Fatalf("host bridge = %q, want %q", got, want)
	}
	if topologyConfig.Southbound == nil || len(topologyConfig.Southbound.Links) != 1 {
		t.Fatalf("southbound links = %#v, want 1 link", topologyConfig.Southbound)
	}
	link := topologyConfig.Southbound.Links[0]
	if link.Transport != resource.LinkTransportPCIe ||
		link.Bandwidth != 64000 ||
		link.Count != 1 {
		t.Fatalf("unexpected link: %#v", link)
	}
}

func TestLoadConfigValidatesTopology(t *testing.T) {
	configPath := writeConfig(t, configWithTopology(`{
		"northbound": {
			"deviceLocations": [
				{"deviceId": "device-a", "index": 0},
				{"deviceId": "device-b", "index": 1}
			]
		},
		"southbound": {
			"links": [
				{
					"from": 0,
					"to": 1,
					"transport": "infiniband",
					"bandwidth": 64000,
					"count": 1
				}
			]
		}
	}`))

	err := LoadConfig(configPath)
	if err == nil {
		t.Fatal("LoadConfig() error = nil, want topology validation error")
	}
	wantErr := `invalid config: topology: southbound: links[0].transport "infiniband" is invalid`
	if !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("LoadConfig() error = %q, want invalid topology transport", err)
	}
}

func configWithTopology(topologyConfig string) string {
	return `{
		"domain": "example.com",
		"resource": {
			"name": "dev",
			"computeDevices": [
				{"id": "device-a", "hostPath": "/dev/a"},
				{"id": "device-b", "hostPath": "/dev/b"}
			]
		},
		"topology": ` + topologyConfig + `
	}`
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	configPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return configPath
}
