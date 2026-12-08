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

import "github.com/zhouli-95/k8s-device-plugin/pkg/resource"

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

func hasPCIePath(location *resource.DeviceLocation) bool {
	if location == nil {
		return false
	}
	for _, node := range location.PCIePath {
		if node != nil {
			return true
		}
	}
	return false
}

func isPCIeSwitch(node *resource.PCIePathNode) bool {
	return node != nil && node.Type == resource.PCIeNodeTypeSwitch
}

type devicePairKey struct {
	nodeType string
	nodeID   string
}

func sharePCIeNode(left, right []*resource.PCIePathNode, nodeType string) bool {
	leftNodes := make(map[devicePairKey]struct{}, len(left))
	for _, node := range left {
		if node != nil && node.Type == nodeType {
			leftNodes[devicePairKey{nodeType: node.Type, nodeID: node.ID}] = struct{}{}
		}
	}
	for _, node := range right {
		if node == nil || node.Type != nodeType {
			continue
		}
		if _, exists := leftNodes[devicePairKey{nodeType: node.Type, nodeID: node.ID}]; exists {
			return true
		}
	}
	return false
}
