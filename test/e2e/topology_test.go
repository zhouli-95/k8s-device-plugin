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

package e2e

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"test/utils"
)

// topologyDeviceReleaseDelay gives kubelet time to release devices allocated by
// the last topology scenario before the device plugin overlay is removed.
// TODO: Replace this fixed delay by waiting for the relevant PodResources entries
// to disappear, once the e2e test has a portable node-local probe.
var topologyDeviceReleaseDelay = 15 * time.Second

type allocationStep struct {
	deviceCount     int
	wantDevicePaths []string
}

type allocationScenario struct {
	name  string
	steps []allocationStep
}

type topologyConfig struct {
	name         string
	kustomizeDir string
	scenarios    []allocationScenario
}

func computeDevicePaths(deviceNumbers ...int) []string {
	paths := make([]string, 0, len(deviceNumbers))
	for _, deviceNumber := range deviceNumbers {
		paths = append(paths, fmt.Sprintf("/dev/compute-device%03d", deviceNumber))
	}
	return paths
}

func expectPodDevices(podName string, wantDevicePaths []string) {
	want := make([]any, 0, len(wantDevicePaths))
	for _, devicePath := range wantDevicePaths {
		want = append(want, devicePath)
	}

	Eventually(func() []string {
		logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
		if err != nil {
			return nil
		}
		return strings.Fields(logs)
	}).WithPolling(DefaultPollingInterval).
		WithTimeout(DefaultWaitTimeout).
		Should(ConsistOf(want...))
}

var _ = DescribeTableSubtree("Device Plugin Topology", Label("topology"), Ordered,
	func(config topologyConfig) {
		var topologyNodeName string

		BeforeAll(func() {
			By("deploy device plugin topology overlay")
			err := utils.Deploy(utils.WithKustomizeDir(config.kustomizeDir))
			Expect(err).To(BeNil())

			By("wait for daemonset ready")
			err = utils.WaitForDaemonSetReady(kubeClient, "device-plugin", PluginNamespace, DefaultWaitTimeout)
			Expect(err).To(BeNil())

			By("wait for node resource")
			Eventually(func() bool {
				err := utils.CheckNodeResources(kubeClient, DefaultResourceName, DefaultResourceNum)
				GinkgoLogr.Info("check resource", "error", err)
				return err == nil
			}).WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())

			topologyNodeName, err = utils.GetTestWorkerNodeName(kubeClient)
			Expect(err).NotTo(HaveOccurred())
		})

		AfterAll(func() {
			By("wait for kubelet to release topology devices")
			time.Sleep(topologyDeviceReleaseDelay)

			By("delete device plugin topology overlay")
			err := utils.UnDeploy(utils.WithKustomizeDir(config.kustomizeDir))
			Expect(err).To(BeNil())

			By("wait for node resource cleanup")
			Eventually(func() bool {
				err := utils.CheckNodeResources(kubeClient, DefaultResourceName, 0)
				return err == nil
			}).WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())
		})

		for scenarioIndex, scenario := range config.scenarios {
			It(scenario.name, func(ctx SpecContext) {
				for stepIndex, step := range scenario.steps {
					isFinalStep := stepIndex == len(scenario.steps)-1
					podName := fmt.Sprintf(
						"test-pod-%s-%d-%d",
						config.name,
						scenarioIndex,
						stepIndex,
					)
					cmds := []string{"bash", "-c", "ls -1 /dev/compute-device*"}
					if !isFinalStep {
						cmds = []string{"bash", "-c", "ls -1 /dev/compute-device*; sleep 3600"}
					}

					By(fmt.Sprintf("allocate %d devices in pod %s", step.deviceCount, podName))
					_, err := utils.CreatePodWithDevice(
						kubeClient,
						TestNamespace,
						podName,
						DefaultResourceName,
						fmt.Sprintf("%d", step.deviceCount),
						cmds,
						utils.WithNodeName(topologyNodeName),
					)
					Expect(err).To(BeNil())

					DeferCleanup(func() {
						Expect(
							utils.DeletePodAndWait(
								kubeClient,
								TestNamespace,
								podName,
								DefaultWaitTimeout,
							),
						).To(Succeed())
					})

					Eventually(func() bool {
						if isFinalStep {
							return utils.PodCompleted(kubeClient, TestNamespace, podName)
						}
						return utils.PodRunning(kubeClient, TestNamespace, podName)
					}).
						WithPolling(DefaultPollingInterval).
						WithTimeout(DefaultWaitTimeout).
						Should(BeTrue())

					expectPodDevices(podName, step.wantDevicePaths)
				}
			}, SpecTimeout(time.Duration(len(scenario.steps)+1)*DefaultSpecTimeout))
		}
	},
	Entry("cube", topologyConfig{
		name:         "cube",
		kustomizeDir: "topology-cube",
		scenarios: []allocationScenario{
			{
				name: "selects four devices from NUMA 0 when empty",
				steps: []allocationStep{
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(1, 2, 3, 4)},
				},
			},
			{
				name: "selects NUMA 1 group after one device is occupied",
				steps: []allocationStep{
					{deviceCount: 1, wantDevicePaths: computeDevicePaths(1)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "selects NUMA 1 group after two devices are occupied",
				steps: []allocationStep{
					{deviceCount: 2, wantDevicePaths: computeDevicePaths(1, 2)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "selects NUMA 1 when only one device remains on NUMA 0",
				steps: []allocationStep{
					{deviceCount: 3, wantDevicePaths: computeDevicePaths(1, 2, 3)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "releases remaining NUMA 1 topology after full NUMA 0 allocation",
				steps: []allocationStep{
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(1, 2, 3, 4)},
					{deviceCount: 1, wantDevicePaths: computeDevicePaths(5)},
					{deviceCount: 3, wantDevicePaths: computeDevicePaths(6, 7, 8)},
				},
			},
		},
	}),
	Entry("2fc4", topologyConfig{
		name:         "2fc4",
		kustomizeDir: "topology-2fc4",
		scenarios: []allocationScenario{
			{
				name: "selects four devices from the first group when empty",
				steps: []allocationStep{
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(1, 2, 3, 4)},
				},
			},
			{
				name: "selects the other group after one device is occupied",
				steps: []allocationStep{
					{deviceCount: 1, wantDevicePaths: computeDevicePaths(1)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "selects the other group after two devices are occupied",
				steps: []allocationStep{
					{deviceCount: 2, wantDevicePaths: computeDevicePaths(1, 2)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "does not cross groups to fill the last device",
				steps: []allocationStep{
					{deviceCount: 3, wantDevicePaths: computeDevicePaths(1, 2, 3)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
			{
				name: "allocates the remaining group in order",
				steps: []allocationStep{
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(1, 2, 3, 4)},
					{deviceCount: 1, wantDevicePaths: computeDevicePaths(5)},
					{deviceCount: 3, wantDevicePaths: computeDevicePaths(6, 7, 8)},
				},
			},
		},
	}),
	Entry("2cpu4sw", topologyConfig{
		name:         "2cpu4sw",
		kustomizeDir: "topology-2cpu4sw",
		scenarios: []allocationScenario{
			{
				name: "selects one complete PCIe root group when empty",
				steps: []allocationStep{
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(1, 2, 3, 4)},
				},
			},
			{
				name: "fills one PCIe root group before moving to the other",
				steps: []allocationStep{
					{deviceCount: 2, wantDevicePaths: computeDevicePaths(1, 2)},
					{deviceCount: 2, wantDevicePaths: computeDevicePaths(3, 4)},
					{deviceCount: 4, wantDevicePaths: computeDevicePaths(5, 6, 7, 8)},
				},
			},
		},
	}),
)
