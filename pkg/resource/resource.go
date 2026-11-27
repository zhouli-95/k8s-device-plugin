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
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/klog/v2"
)

var config *ResourceConfig

type ResourceConfig struct {
	Domain   string   `json:"domain"`
	Resource Resource `json:"resource"`
}

type Resource struct {
	Name           string           `json:"name"`
	ControlDevices []*ControlDevice `json:"controlDevices,omitempty"`
	ComputeDevices []*ComputeDevice `json:"computeDevices,omitempty"`
}

type ControlDevice struct {
	HostPath      string `json:"hostPath"`
	ContainerPath string `json:"containerPath,omitempty"`
}

type ComputeDevice struct {
	ID            string `json:"id"`
	Index         int    `json:"index"`
	HostPath      string `json:"hostPath"`
	ContainerPath string `json:"containerPath,omitempty"`
}

func LoadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var conf ResourceConfig
	err = json.Unmarshal(data, &conf)
	if err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}
	if err := validateConfig(&conf); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	config = &conf
	return nil
}

func validateConfig(conf *ResourceConfig) error {
	devices := conf.Resource.ComputeDevices
	indexSet := make(map[int]string, len(devices))
	idSet := make(map[string]int, len(devices))
	for i, dev := range devices {
		if dev == nil {
			return fmt.Errorf("computeDevices[%d] must not be null", i)
		}
		if dev.Index < 0 || dev.Index >= len(devices) {
			return fmt.Errorf("computeDevices[%d] (%q) has invalid index %d", i, dev.ID, dev.Index)
		}
		if idx, existed := idSet[dev.ID]; existed {
			return fmt.Errorf(
				"computeDevices[%d] has duplicate id %q already used by computeDevices[%d]",
				i,
				dev.ID,
				idx,
			)
		}
		idSet[dev.ID] = i
		if id, existed := indexSet[dev.Index]; existed {
			return fmt.Errorf(
				"computeDevices[%d] uses duplicate index %d already assigned to device %q",
				i,
				dev.Index,
				id,
			)
		}
		indexSet[dev.Index] = dev.ID
	}
	return nil
}

func Domain() string {
	return config.Domain
}

func GetResourceName() string {
	return config.Resource.Name
}

func GetControlDeviceList() []*ControlDevice {
	return config.Resource.ControlDevices
}

func GetComputeDeviceList() []*ComputeDevice {
	return config.Resource.ComputeDevices
}

func (d *ComputeDevice) Healthy() bool {
	return true
}

func (d *ComputeDevice) Reset() error {
	klog.Infof("Device %s reset", d.ID)
	return nil
}
