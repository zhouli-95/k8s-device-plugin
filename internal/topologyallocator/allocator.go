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

package topologyallocator

import (
	"slices"
	"sort"

	"github.com/zhouli-95/k8s-device-plugin/pkg/resource"
)

const (
	northboundPIXScore  = int64(50)
	northboundPXBScore  = int64(40)
	northboundPHBScore  = int64(30)
	northboundNODEScore = int64(20)
	northboundSYSScore  = int64(10)
)

type Selection struct {
	DeviceIDs []string
	BestScore int64
}

type Allocator struct {
	northboundScore map[devicePair]int64
	southboundScore map[devicePair]int64
	deviceIndex     map[string]int32
}

type devicePair struct {
	from int32
	to   int32
}

func New(topology *resource.Topology) *Allocator {
	allocator := &Allocator{
		northboundScore: make(map[devicePair]int64),
		southboundScore: make(map[devicePair]int64),
		deviceIndex:     make(map[string]int32),
	}

	if topology == nil {
		return allocator
	}
	if topology.Northbound != nil {
		locations := make([]*resource.DeviceLocation, 0, len(topology.Northbound.DeviceLocations))
		for _, location := range topology.Northbound.DeviceLocations {
			if location == nil {
				continue
			}
			allocator.deviceIndex[location.DeviceID] = location.Index
			locations = append(locations, location)
		}
		for i, left := range locations {
			for _, right := range locations[i+1:] {
				allocator.northboundScore[newDevicePair(left.Index, right.Index)] =
					northboundPairScore(left, right)
			}
		}
	}

	if topology.Southbound != nil {
		for _, link := range topology.Southbound.Links {
			if link == nil {
				continue
			}
			allocator.southboundScore[newDevicePair(link.From, link.To)] =
				southboundPairScore(link)
		}
	}

	return allocator
}

func (a *Allocator) Select(available []string, mustInclude []string, size int) Selection {
	if len(a.northboundScore) == 0 && len(a.southboundScore) == 0 {
		return Selection{}
	}

	available = append([]string(nil), available...)
	a.sortDeviceIDs(available)

	bestScore := int64(-1)
	bestSelectedScore := int64(-1)
	var bestDevices []string
	for _, devices := range CombinationsSlice(available, size) {
		if !containsAll(devices, mustInclude) {
			continue
		}
		selectedScore := a.selectionScore(devices)
		score := selectedScore +
			a.selectionScore(remainingDevices(available, devices))
		if score > bestScore ||
			(score == bestScore && selectedScore > bestSelectedScore) {
			bestScore = score
			bestSelectedScore = selectedScore
			bestDevices = devices
		}
	}

	if bestDevices == nil || bestScore <= 0 {
		return Selection{}
	}

	return Selection{
		DeviceIDs: bestDevices,
		BestScore: bestScore,
	}
}

func containsAll(devices, required []string) bool {
	for _, deviceID := range required {
		if !slices.Contains(devices, deviceID) {
			return false
		}
	}
	return true
}

func remainingDevices(available, selected []string) []string {
	selectedSet := make(map[string]struct{}, len(selected))
	for _, deviceID := range selected {
		selectedSet[deviceID] = struct{}{}
	}

	remaining := make([]string, 0, len(available)-len(selected))
	for _, deviceID := range available {
		if _, exists := selectedSet[deviceID]; !exists {
			remaining = append(remaining, deviceID)
		}
	}
	return remaining
}

func (a *Allocator) selectionScore(devices []string) int64 {
	var score int64
	for i, left := range devices {
		leftIndex, leftExists := a.deviceIndex[left]
		if !leftExists {
			continue
		}
		for _, right := range devices[i+1:] {
			rightIndex, rightExists := a.deviceIndex[right]
			if !rightExists {
				continue
			}
			pair := newDevicePair(leftIndex, rightIndex)
			score += a.northboundScore[pair] + a.southboundScore[pair]
		}
	}
	return score
}

func (a *Allocator) sortDeviceIDs(deviceIDs []string) {
	sort.Slice(deviceIDs, func(i, j int) bool {
		return a.deviceIndex[deviceIDs[i]] < a.deviceIndex[deviceIDs[j]]
	})
}

func newDevicePair(from, to int32) devicePair {
	if from > to {
		from, to = to, from
	}
	return devicePair{from: from, to: to}
}

func southboundPairScore(link *resource.DeviceLink) int64 {
	return int64(link.Bandwidth) * int64(link.Count)
}

func northboundPairScore(left, right *resource.DeviceLocation) int64 {
	if !hasPCIePath(left) || !hasPCIePath(right) {
		return northboundSYSScore
	}

	if isPCIeSwitch(left.PCIePath[0]) &&
		isPCIeSwitch(right.PCIePath[0]) &&
		left.PCIePath[0].ID == right.PCIePath[0].ID {
		return northboundPIXScore
	}
	if sharePCIeNode(left.PCIePath, right.PCIePath, resource.PCIeNodeTypeSwitch) {
		return northboundPXBScore
	}
	if sharePCIeNode(left.PCIePath, right.PCIePath, resource.PCIeNodeTypeHostBridge) {
		return northboundPHBScore
	}
	if left.NUMANode >= 0 && left.NUMANode == right.NUMANode {
		return northboundNODEScore
	}
	return northboundSYSScore
}
