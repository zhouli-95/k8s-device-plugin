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
	"encoding/json"
	"fmt"
	"os"

	"github.com/zhouli-95/k8s-device-plugin/pkg/resource"
	"github.com/zhouli-95/k8s-device-plugin/pkg/topology"
)

var config *Config

type Config struct {
	Domain   string             `json:"domain"`
	Resource resource.Resource  `json:"resource"`
	Topology *topology.Topology `json:"topology,omitempty"`
}

func LoadConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var conf Config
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

func validateConfig(conf *Config) error {
	if err := validateResource(&conf.Resource); err != nil {
		return err
	}
	if conf.Topology != nil {
		if err := conf.Topology.Validate(); err != nil {
			return fmt.Errorf("topology: %w", err)
		}
	}
	return nil
}

func validateResource(res *resource.Resource) error {
	devices := res.ComputeDevices
	idSet := make(map[string]int, len(devices))
	for i, dev := range devices {
		if dev == nil {
			return fmt.Errorf("computeDevices[%d] must not be null", i)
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
	}
	return nil
}

func Domain() string {
	return config.Domain
}

func GetResourceName() string {
	return config.Resource.Name
}

func GetControlDeviceList() []*resource.ControlDevice {
	return config.Resource.ControlDevices
}

func GetComputeDeviceList() []*resource.ComputeDevice {
	return config.Resource.ComputeDevices
}

func GetTopology() *topology.Topology {
	return config.Topology
}
