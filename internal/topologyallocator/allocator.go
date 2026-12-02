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

type Selection struct {
	DeviceIDs []string
	BestScore int64
}

type Allocator struct {
	linkScore   map[devicePair]int64
	deviceIndex map[string]int32
}

type devicePair struct {
	from int32
	to   int32
}

func New(topology *resource.Topology) *Allocator {
	allocator := &Allocator{
		linkScore:   make(map[devicePair]int64),
		deviceIndex: make(map[string]int32),
	}

	if topology == nil {
		return allocator
	}
	if topology.Northbound != nil {
		for _, location := range topology.Northbound.DeviceLocations {
			allocator.deviceIndex[location.DeviceID] = location.Index
		}
	}

	if topology.Southbound != nil {
		for _, link := range topology.Southbound.Links {
			allocator.linkScore[newDevicePair(link.From, link.To)] =
				int64(link.Bandwidth) * int64(link.Count)
		}
	}

	return allocator
}

func (a *Allocator) Select(available []string, mustInclude []string, size int) Selection {
	if len(a.linkScore) == 0 {
		return Selection{}
	}

	available = append([]string(nil), available...)
	a.sortDeviceIDs(available)

	bestScore := int64(-1)
	var bestDevices []string
	for _, devices := range CombinationsSlice(available, size) {
		if !containsAll(devices, mustInclude) {
			continue
		}
		score := a.selectionScore(devices) +
			a.selectionScore(remainingDevices(available, devices))
		if score > bestScore {
			bestScore = score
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
			score += a.linkScore[newDevicePair(leftIndex, rightIndex)]
		}
	}
	return score
}

func CombinationsSlice[T any](arr []T, need int) [][]T {
	n := len(arr)
	if need <= 0 || need > n {
		return nil
	}
	var result [][]T
	combo := make([]T, need)

	var dfs func(start, chosen int)
	dfs = func(start, chosen int) {
		if chosen == need {
			buf := make([]T, need)
			copy(buf, combo)
			result = append(result, buf)
			return
		}
		remain := need - chosen
		for i := start; i <= n-remain; i++ {
			combo[chosen] = arr[i]
			dfs(i+1, chosen+1)
		}
	}
	dfs(0, 0)
	return result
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
