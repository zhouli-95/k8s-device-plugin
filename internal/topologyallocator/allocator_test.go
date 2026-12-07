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
	"reflect"
	"testing"

	"github.com/zhouli-95/k8s-device-plugin/pkg/resource"
)

func TestSelect(t *testing.T) {
	deviceIDs := []string{
		"device-000",
		"device-001",
		"device-002",
		"device-003",
		"device-004",
		"device-005",
		"device-006",
		"device-007",
	}
	tests := []struct {
		name        string
		topology    *resource.Topology
		available   []string
		mustInclude []string
		size        int
		wantIDs     []string
		wantScore   int64
	}{
		{
			name: "maximizes southbound bandwidth for three devices",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c", "device-d"},
				testLink(0, 1, 10, 1),
				testLink(0, 2, 100, 1),
				testLink(1, 2, 50, 1),
				testLink(2, 3, 20, 1),
				testLink(0, 3, 1, 1),
				testLink(1, 3, 1, 1),
			),
			available: []string{"device-a", "device-b", "device-c", "device-d"},
			size:      3,
			wantIDs:   []string{"device-a", "device-b", "device-c"},
			wantScore: 160,
		},
		{
			name: "maximizes southbound bandwidth for two devices",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c", "device-d"},
				testLink(0, 1, 10, 1),
				testLink(0, 2, 100, 1),
				testLink(1, 2, 50, 1),
				testLink(2, 3, 20, 1),
				testLink(0, 3, 1, 1),
				testLink(1, 3, 1, 1),
			),
			available: []string{"device-a", "device-b", "device-c", "device-d"},
			size:      2,
			wantIDs:   []string{"device-a", "device-c"},
			wantScore: 101,
		},
		{
			name: "adds selected and remaining scores when choosing",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c", "device-d"},
				testLink(0, 1, 10, 1),
				testLink(1, 0, 15, 2),
				testLink(2, 3, 39, 1),
			),
			available: []string{"device-a", "device-b", "device-c", "device-d"},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 69,
		},
		{
			name: "prioritizes remaining topology when selected scores differ",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c", "device-d", "device-e", "device-f"},
				testLink(0, 1, 10, 1),
				testLink(2, 3, 100, 1),
				testLink(4, 5, 100, 1),
				testLink(2, 4, 50, 1),
			),
			available: []string{
				"device-a", "device-b", "device-c", "device-d", "device-e", "device-f",
			},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 260,
		},
		{
			name: "finds global optimum with must include",
			topology: testTopologyWithLinks(
				[]string{"device-x", "device-a", "device-b", "device-c"},
				testLink(0, 1, 100, 1),
				testLink(0, 2, 60, 1),
				testLink(0, 3, 60, 1),
				testLink(2, 3, 60, 1),
			),
			available:   []string{"device-x", "device-a", "device-b", "device-c"},
			mustInclude: []string{"device-x"},
			size:        3,
			wantIDs:     []string{"device-x", "device-b", "device-c"},
			wantScore:   180,
		},
		{
			name: "uses stable topology order for ties",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c", "device-d"},
				testLink(0, 1, 10, 1),
				testLink(2, 3, 10, 1),
			),
			available: []string{"device-d", "device-c", "device-b", "device-a"},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 20,
		},
		{
			name:      "chooses stable optimal group from cube topology",
			topology:  testCubeTopology(deviceIDs),
			available: deviceIDs,
			size:      4,
			wantIDs:   deviceIDs[:4],
			wantScore: 8 * 64_000,
		},
		{
			name:      "chooses complete group from 2fc4 topology",
			topology:  testTwoByFourTopology(deviceIDs),
			available: deviceIDs,
			size:      4,
			wantIDs:   deviceIDs[:4],
			wantScore: 12 * 64_000,
		},
		{
			name: "supports must include",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b", "device-c"},
				testLink(0, 1, 50, 1),
			),
			available:   []string{"device-a", "device-b", "device-c"},
			mustInclude: []string{"device-c"},
			size:        3,
			wantIDs:     []string{"device-a", "device-b", "device-c"},
			wantScore:   50,
		},
		{
			name:      "does not express preference without topology",
			available: []string{"device-a", "device-b"},
			size:      1,
		},
		{
			name:      "does not express preference without southbound links",
			topology:  testTopology("device-a", "device-b"),
			available: []string{"device-a", "device-b"},
			size:      1,
		},
		{
			name:      "does not express preference for one device",
			topology:  topologyWithLink(),
			available: []string{"device-a"},
			size:      1,
		},
		{
			name: "ignores unmapped device IDs when scoring",
			topology: testTopologyWithLinks(
				[]string{"device-a", "device-b"},
				testLink(0, 1, 100, 1),
			),
			available: []string{"device-b", "device-c"},
			size:      2,
		},
		{
			name:      "does not mutate available IDs",
			topology:  topologyWithLink(),
			available: []string{"device-b", "device-a"},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalAvailable := append([]string(nil), tt.available...)
			selection := New(tt.topology).Select(tt.available, tt.mustInclude, tt.size)

			assertSelection(t, selection, tt.wantIDs, tt.wantScore)
			if !reflect.DeepEqual(tt.available, originalAvailable) {
				t.Fatalf("available IDs = %v, want original order %v", tt.available, originalAvailable)
			}
		})
	}
}

func TestCombinationsSlice(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		need  int
		want  [][]int
	}{
		{
			name:  "two of three",
			input: []int{1, 2, 3},
			need:  2,
			want:  [][]int{{1, 2}, {1, 3}, {2, 3}},
		},
		{
			name:  "one of three",
			input: []int{1, 2, 3},
			need:  1,
			want:  [][]int{{1}, {2}, {3}},
		},
		{
			name:  "all elements",
			input: []int{1, 2, 3},
			need:  3,
			want:  [][]int{{1, 2, 3}},
		},
		{
			name:  "zero elements requested",
			input: []int{1, 2, 3},
			need:  0,
		},
		{
			name:  "negative elements requested",
			input: []int{1, 2, 3},
			need:  -1,
		},
		{
			name:  "more than input length",
			input: []int{1, 2, 3},
			need:  4,
		},
		{
			name: "empty input",
			need: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CombinationsSlice(tt.input, tt.need)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("CombinationsSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func assertSelection(t *testing.T, selection Selection, wantIDs []string, wantScore int64) {
	t.Helper()
	if !reflect.DeepEqual(selection.DeviceIDs, wantIDs) {
		t.Fatalf("DeviceIDs = %v, want %v", selection.DeviceIDs, wantIDs)
	}
	if selection.BestScore != wantScore {
		t.Fatalf(
			"BestScore = %d, want %d",
			selection.BestScore,
			wantScore,
		)
	}
}

func testTopology(ids ...string) *resource.Topology {
	locations := make([]*resource.DeviceLocation, 0, len(ids))
	for i, id := range ids {
		locations = append(locations, &resource.DeviceLocation{
			DeviceID: id,
			Index:    int32(i),
		})
	}
	return &resource.Topology{
		Northbound: &resource.NorthboundTopology{DeviceLocations: locations},
		Southbound: &resource.SouthboundTopology{},
	}
}

func testTopologyWithLinks(
	ids []string,
	links ...*resource.DeviceLink,
) *resource.Topology {
	topology := testTopology(ids...)
	topology.Southbound = &resource.SouthboundTopology{Links: links}
	return topology
}

func testCubeTopology(ids []string) *resource.Topology {
	edges := [][2]int32{
		{0, 4},
		{1, 5},
		{2, 6},
		{3, 7},
		{0, 2},
		{1, 3},
		{4, 6},
		{5, 7},
		{0, 1},
		{2, 3},
		{4, 5},
		{6, 7},
	}
	links := make([]*resource.DeviceLink, 0, len(edges))
	for _, edge := range edges {
		links = append(links, testLink(edge[0], edge[1], 64_000, 1))
	}
	return testTopologyWithLinks(ids, links...)
}

func testTwoByFourTopology(ids []string) *resource.Topology {
	edges := [][2]int32{
		{0, 1},
		{0, 2},
		{0, 3},
		{1, 2},
		{1, 3},
		{2, 3},
		{4, 5},
		{4, 6},
		{4, 7},
		{5, 6},
		{5, 7},
		{6, 7},
	}
	links := make([]*resource.DeviceLink, 0, len(edges))
	for _, edge := range edges {
		links = append(links, testLink(edge[0], edge[1], 64_000, 1))
	}
	return testTopologyWithLinks(ids, links...)
}

func topologyWithLink() *resource.Topology {
	return testTopologyWithLinks(
		[]string{"device-a", "device-b"},
		testLink(0, 1, 100, 1),
	)
}

func testLink(from, to, bandwidth, count int32) *resource.DeviceLink {
	return &resource.DeviceLink{
		From:      from,
		To:        to,
		Transport: resource.LinkTransportPCIe,
		Bandwidth: bandwidth,
		Count:     count,
	}
}
