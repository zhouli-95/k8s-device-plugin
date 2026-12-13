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
	"strconv"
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
			wantScore: 190,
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
			wantScore: 121,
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
			wantIDs:   []string{"device-c", "device-d"},
			wantScore: 89,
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
			wantScore: 330,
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
			wantScore:   210,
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
			wantScore: 40,
		},
		{
			name:      "chooses stable optimal group from cube topology",
			topology:  testCubeTopology(deviceIDs),
			available: deviceIDs,
			size:      4,
			wantIDs:   deviceIDs[:4],
			wantScore: 872,
		},
		{
			name:      "chooses NUMA 1 group from cube topology after one device is occupied",
			topology:  testCubeTopology(deviceIDs),
			available: deviceIDs[1:],
			size:      4,
			wantIDs:   deviceIDs[4:],
			wantScore: 654,
		},
		{
			name:      "chooses NUMA 1 group from cube topology after two devices are occupied",
			topology:  testCubeTopology(deviceIDs),
			available: deviceIDs[2:],
			size:      4,
			wantIDs:   deviceIDs[4:],
			wantScore: 550,
		},
		{
			name:      "chooses complete group from 2fc4 topology",
			topology:  testTwoByFourTopology(deviceIDs),
			available: deviceIDs,
			size:      4,
			wantIDs:   deviceIDs[:4],
			wantScore: 1128,
		},
		{
			name:      "chooses one PCIe root group from northbound topology",
			topology:  testNorthboundTreeTopology(deviceIDs),
			available: deviceIDs,
			size:      4,
			wantIDs:   deviceIDs[:4],
			wantScore: 520,
		},
		{
			name:      "preserves northbound topology after first PCIe leaf is occupied",
			topology:  testNorthboundTreeTopology(deviceIDs),
			available: deviceIDs[2:],
			size:      4,
			wantIDs:   deviceIDs[4:],
			wantScore: 310,
		},
		{
			name:      "chooses closest remaining pair after first PCIe root group is occupied",
			topology:  testNorthboundTreeTopology(deviceIDs),
			available: deviceIDs[4:],
			size:      2,
			wantIDs:   deviceIDs[4:6],
			wantScore: 100,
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
			wantScore:   80,
		},
		{
			name: "selects nearby northbound group",
			topology: testTopologyWithLocations(
				testLocation("device-a", 0, 0, testSwitch("switch-0")),
				testLocation("device-b", 1, 0, testSwitch("switch-1")),
				testLocation("device-c", 2, 0, testSwitch("switch-0")),
				testLocation("device-d", 3, 0, testSwitch("switch-1")),
			),
			available: []string{"device-a", "device-b", "device-c", "device-d"},
			size:      2,
			wantIDs:   []string{"device-a", "device-c"},
			wantScore: 100,
		},
		{
			name: "adds northbound and southbound scores directly",
			topology: testTopologyWithLocationsAndLinks(
				[]*resource.DeviceLocation{
					testLocation("device-a", 0, 0, testSwitch("switch-0")),
					testLocation("device-b", 1, 0, testSwitch("switch-1")),
					testLocation("device-c", 2, 0, testSwitch("switch-0")),
					testLocation("device-d", 3, 0, testSwitch("switch-1")),
				},
				testLink(0, 1, 100, 1),
				testLink(2, 3, 100, 1),
				testLink(0, 2, 50, 1),
				testLink(1, 3, 50, 1),
			),
			available: []string{"device-a", "device-b", "device-c", "device-d"},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 240,
		},
		{
			name: "uses northbound score to preserve remaining topology",
			topology: testTopologyWithLocations(
				testLocation("device-a", 0, 0, testSwitch("switch-0")),
				testLocation("device-b", 1, 0, testSwitch("switch-0")),
				testLocation("device-c", 2, 0, testSwitch("switch-0")),
				testLocation("device-d", 3, 0, testSwitch("switch-1")),
				testLocation("device-e", 4, 0, testSwitch("switch-1")),
				testLocation("device-f", 5, 0, testSwitch("switch-1")),
			),
			available: []string{
				"device-a", "device-b", "device-c", "device-d", "device-e", "device-f",
			},
			size:      2,
			wantIDs:   []string{"device-a", "device-b"},
			wantScore: 260,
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
			wantScore: 110,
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

func TestSelectTieBreaksByHigherSelectedScore(t *testing.T) {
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
	topology := testTopologyWithLocations(
		testLocation(deviceIDs[0], 0, 0, testSwitch("switch-0")),
		testLocation(deviceIDs[1], 1, 0, testSwitch("switch-0")),
		testLocation(deviceIDs[2], 2, 0, testSwitch("switch-1")),
		testLocation(deviceIDs[3], 3, 0, testSwitch("switch-1")),
		testLocation(deviceIDs[4], 4, 1, testSwitch("switch-2")),
		testLocation(deviceIDs[5], 5, 1, testSwitch("switch-2")),
		testLocation(deviceIDs[6], 6, 1, testSwitch("switch-3")),
		testLocation(deviceIDs[7], 7, 1, testSwitch("switch-3")),
	)
	topology.Southbound = &resource.SouthboundTopology{Links: []*resource.DeviceLink{
		testLink(0, 1, 64, 1),
		testLink(2, 3, 64, 1),
		testLink(4, 5, 64, 2),
		testLink(6, 7, 64, 1),
	}}

	selection := New(topology).Select(deviceIDs, nil, 2)

	assertSelection(t, selection, deviceIDs[4:6], 680)
}

func TestNorthboundPairScore(t *testing.T) {
	tests := []struct {
		name  string
		left  *resource.DeviceLocation
		right *resource.DeviceLocation
		want  int64
	}{
		{
			name: "pix shares nearest switch",
			left: testLocation(
				"device-a", 0, 0,
				testSwitch("switch-0"),
				testSwitch("switch-root"),
				testHostBridge("host-bridge-0"),
			),
			right: testLocation(
				"device-b", 1, 0,
				testSwitch("switch-0"),
				testSwitch("switch-root"),
				testHostBridge("host-bridge-0"),
			),
			want: northboundPIXScore,
		},
		{
			name: "pix takes precedence over numa",
			left: testLocation(
				"device-a", 0, 0,
				testSwitch("switch-0"),
				testHostBridge("host-bridge-0"),
			),
			right: testLocation(
				"device-b", 1, 1,
				testSwitch("switch-0"),
				testHostBridge("host-bridge-1"),
			),
			want: northboundPIXScore,
		},
		{
			name: "pxb shares deeper switch",
			left: testLocation(
				"device-a", 0, 0,
				testSwitch("switch-0"),
				testSwitch("switch-root"),
				testHostBridge("host-bridge-0"),
			),
			right: testLocation(
				"device-b", 1, 0,
				testSwitch("switch-1"),
				testSwitch("switch-root"),
				testHostBridge("host-bridge-0"),
			),
			want: northboundPXBScore,
		},
		{
			name: "phb shares host bridge",
			left: testLocation(
				"device-a", 0, 0,
				testSwitch("switch-0"),
				testHostBridge("host-bridge-0"),
			),
			right: testLocation(
				"device-b", 1, 0,
				testSwitch("switch-1"),
				testHostBridge("host-bridge-0"),
			),
			want: northboundPHBScore,
		},
		{
			name:  "node shares numa without pcie ancestor",
			left:  testLocation("device-a", 0, 0, testSwitch("switch-0")),
			right: testLocation("device-b", 1, 0, testSwitch("switch-1")),
			want:  northboundNODEScore,
		},
		{
			name:  "node requires matching node types",
			left:  testLocation("device-a", 0, 0, testSwitch("shared-id")),
			right: testLocation("device-b", 1, 0, testHostBridge("shared-id")),
			want:  northboundNODEScore,
		},
		{
			name:  "sys crosses numa without pcie ancestor",
			left:  testLocation("device-a", 0, 0, testSwitch("switch-0")),
			right: testLocation("device-b", 1, 1, testSwitch("switch-1")),
			want:  northboundSYSScore,
		},
		{
			name:  "sys when pcie path is missing",
			left:  testLocation("device-a", 0, 0),
			right: testLocation("device-b", 1, 0),
			want:  northboundSYSScore,
		},
		{
			name:  "sys when numa is unknown",
			left:  testLocation("device-a", 0, -1, testSwitch("switch-0")),
			right: testLocation("device-b", 1, -1, testSwitch("switch-1")),
			want:  northboundSYSScore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := northboundPairScore(tt.left, tt.right); got != tt.want {
				t.Fatalf("northboundPairScore() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSouthboundPairScore(t *testing.T) {
	tests := []struct {
		name      string
		bandwidth int32
		count     int32
		want      int64
	}{
		{name: "uses bandwidth directly", bandwidth: 999, count: 1, want: 999},
		{name: "supports one thousand bandwidth", bandwidth: 1_000, count: 1, want: 1_000},
		{name: "includes link count", bandwidth: 64_000, count: 2, want: 128_000},
		{name: "preserves bandwidth remainder", bandwidth: 1_999, count: 1, want: 1_999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			link := testLink(0, 1, tt.bandwidth, tt.count)
			if got := southboundPairScore(link); got != tt.want {
				t.Fatalf("southboundPairScore() = %d, want %d", got, tt.want)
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

func testTopologyWithLocations(
	locations ...*resource.DeviceLocation,
) *resource.Topology {
	topology := testTopology()
	topology.Northbound.DeviceLocations = locations
	return topology
}

func testTopologyWithLocationsAndLinks(
	locations []*resource.DeviceLocation,
	links ...*resource.DeviceLink,
) *resource.Topology {
	topology := testTopologyWithLocations(locations...)
	topology.Southbound = &resource.SouthboundTopology{Links: links}
	return topology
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
		links = append(links, testLink(edge[0], edge[1], 64, 1))
	}
	topology := testTopologyWithLinks(ids, links...)
	topology.Northbound.DeviceLocations = testNUMAAndSwitchLocations(ids)
	return topology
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
		links = append(links, testLink(edge[0], edge[1], 64, 1))
	}
	topology := testTopologyWithLinks(ids, links...)
	topology.Northbound.DeviceLocations = testNUMAAndSwitchLocations(ids)
	return topology
}

func testNorthboundTreeTopology(ids []string) *resource.Topology {
	locations := make([]*resource.DeviceLocation, 0, len(ids))
	for i, deviceID := range ids {
		locations = append(locations, testLocation(
			deviceID,
			int32(i),
			int64(i/4),
			testSwitch("switch-"+strconv.Itoa(i/2)),
			testSwitch("switch-root-"+strconv.Itoa(i/4)),
			testHostBridge("host-bridge-"+strconv.Itoa(i/4)),
		))
	}
	return testTopologyWithLocations(locations...)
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

func testLocation(
	deviceID string,
	index int32,
	numaNode int64,
	pciePath ...*resource.PCIePathNode,
) *resource.DeviceLocation {
	return &resource.DeviceLocation{
		DeviceID: deviceID,
		Index:    index,
		NUMANode: numaNode,
		PCIePath: pciePath,
	}
}

func testNUMAAndSwitchLocations(ids []string) []*resource.DeviceLocation {
	locations := make([]*resource.DeviceLocation, 0, len(ids))
	for i, deviceID := range ids {
		locations = append(locations, testLocation(
			deviceID,
			int32(i),
			int64(i/4),
			testSwitch("switch-"+strconv.Itoa(i/2)),
		))
	}
	return locations
}

func testSwitch(id string) *resource.PCIePathNode {
	return &resource.PCIePathNode{
		ID:   id,
		Type: resource.PCIeNodeTypeSwitch,
	}
}

func testHostBridge(id string) *resource.PCIePathNode {
	return &resource.PCIePathNode{
		ID:   id,
		Type: resource.PCIeNodeTypeHostBridge,
	}
}
