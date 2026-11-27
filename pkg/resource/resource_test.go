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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigValidatesComputeDevices(t *testing.T) {
	tests := []struct {
		name        string
		config      string
		wantIndexes []int
		wantErr     string
	}{
		{
			name: "valid in-range indexes",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "index": 1, "hostPath": "/dev/a"},
						{"id": "device-b", "index": 0, "hostPath": "/dev/b"}
					]
				}
			}`,
			wantIndexes: []int{1, 0},
		},
		{
			name: "missing index defaults to zero",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "hostPath": "/dev/a"}
					]
				}
			}`,
			wantIndexes: []int{0},
		},
		{
			name: "negative index",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "index": -1, "hostPath": "/dev/a"}
					]
				}
			}`,
			wantErr: "has invalid index -1",
		},
		{
			name: "index exceeds device count",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "index": 0, "hostPath": "/dev/a"},
						{"id": "device-b", "index": 2, "hostPath": "/dev/b"}
					]
				}
			}`,
			wantErr: "has invalid index 2",
		},
		{
			name: "duplicate index",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "index": 0, "hostPath": "/dev/a"},
						{"id": "device-b", "index": 0, "hostPath": "/dev/b"}
					]
				}
			}`,
			wantErr: "uses duplicate index 0",
		},
		{
			name: "duplicate id",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "index": 0, "hostPath": "/dev/a"},
						{"id": "device-a", "index": 1, "hostPath": "/dev/b"}
					]
				}
			}`,
			wantErr: `has duplicate id "device-a"`,
		},
		{
			name: "missing index conflicts with explicit zero",
			config: `{
				"domain": "example.com",
				"resource": {
					"name": "dev",
					"computeDevices": [
						{"id": "device-a", "hostPath": "/dev/a"},
						{"id": "device-b", "index": 0, "hostPath": "/dev/b"}
					]
				}
			}`,
			wantErr: "uses duplicate index 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(configPath, []byte(tt.config), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			err := LoadConfig(configPath)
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
			if len(devices) != len(tt.wantIndexes) {
				t.Fatalf("compute device count = %d, want %d", len(devices), len(tt.wantIndexes))
			}
			for i, want := range tt.wantIndexes {
				if got := devices[i].Index; got != want {
					t.Fatalf("compute device %d index = %d, want %d", i, got, want)
				}
			}
		})
	}
}
