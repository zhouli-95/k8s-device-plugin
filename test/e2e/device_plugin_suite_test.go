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
	"context"
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"test/utils"
)

var DefaultPollingInterval = 5 * time.Second
var DefaultWaitTimeout = 60 * time.Second
var DefaultSpecTimeout = 120 * time.Second

// topologyDeviceReleaseDelay gives kubelet time to release devices allocated by
// the last topology scenario before the device plugin overlay is removed.
// TODO: Replace this fixed delay by waiting for the relevant PodResources entries
// to disappear, once the e2e test has a portable node-local probe.
var topologyDeviceReleaseDelay = 15 * time.Second

var TestNamespace = "default"
var PluginNamespace = "device-plugin"
var DefaultResourceName = "example.com/dev"
var DefaultResourceNum = int64(8)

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

var _ = Describe("Device Plugin Basic", Label("basic"), Ordered, func() {

	BeforeAll(func() {
		By("deploy device plugin")
		err := utils.Deploy()
		Expect(err, BeNil())

		By("wait for daemonset ready")
		err = utils.WaitForDaemonSetReady(kubeClient, "device-plugin", PluginNamespace, DefaultWaitTimeout)
		Expect(err, BeNil())

		By("wait for pod running")
		Eventually(func() bool {
			pods, err := kubeClient.CoreV1().Pods(PluginNamespace).List(context.TODO(), metav1.ListOptions{})
			Expect(err).To(BeNil())
			for _, pod := range pods.Items {
				if pod.Labels["app"] != "device-plugin" {
					continue
				}
				if pod.Status.Phase != corev1.PodRunning {
					return false
				}
			}
			return true
		}).
			WithPolling(DefaultPollingInterval).
			WithTimeout(DefaultWaitTimeout).
			Should(BeTrue())
	})

	AfterAll(func() {
		By("delete device plugin")
		err := utils.UnDeploy()
		Expect(err, BeNil())

		By("wait for node resource cleanup")
		Eventually(func() bool {
			err := utils.CheckNodeResources(kubeClient, DefaultResourceName, 0)
			return err == nil
		}).WithPolling(DefaultPollingInterval).
			WithTimeout(DefaultWaitTimeout).
			Should(BeTrue())
	})

	When("register node resource", func() {
		It("resource should existed", func(ctx SpecContext) {
			Eventually(func() bool {
				err := utils.CheckNodeResources(kubeClient, DefaultResourceName, DefaultResourceNum)
				GinkgoLogr.Info("check resource", "error", err)
				return err == nil

			}).WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())
		}, SpecTimeout(DefaultSpecTimeout))
	})

	When("create pod with device", func() {
		It("control device should existed", func(ctx SpecContext) {
			podName := "test-pod-dev"
			cmds := []string{"bash", "-c", "ls -l /dev/control-device"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "1", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())

			GinkgoLogr.Info("pod logs", "log", logs)
			Expect(logs).To(ContainSubstring("/dev/control-device"))

		}, SpecTimeout(DefaultSpecTimeout))

		It("compute device should existed", func(ctx SpecContext) {
			podName := "test-pod-dev"
			cmds := []string{"bash", "-c", "ls -l /dev/compute-device*"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "1", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())

			GinkgoLogr.Info("pod logs", "log", logs)
			Expect(logs).To(ContainSubstring("/dev/compute-device"))

		}, SpecTimeout(DefaultSpecTimeout))

		It("env should existed", func(ctx SpecContext) {
			podName := "test-pod-env"
			cmds := []string{"bash", "-c", "env"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "1", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())
			GinkgoLogr.Info(logs)
			Expect(logs).To(ContainSubstring("DEVICE"))

		}, SpecTimeout(DefaultSpecTimeout))
	})

	When("create pod with multi-device", func() {
		It("control device should existed", func(ctx SpecContext) {
			podName := "test-pod-dev"
			cmds := []string{"bash", "-c", "ls -l /dev/control-device* | wc -l"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "2", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())

			GinkgoLogr.Info("pod logs", "log", logs)
			Expect(logs).To(ContainSubstring("1"))

		}, SpecTimeout(DefaultSpecTimeout))

		It("compute device should existed", func(ctx SpecContext) {
			podName := "test-pod-dev"
			cmds := []string{"bash", "-c", "ls -l /dev/compute-device* | wc -l"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "2", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).
				Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())

			GinkgoLogr.Info("pod logs", "log", logs)
			Expect(logs).To(ContainSubstring("2"))

		}, SpecTimeout(DefaultSpecTimeout))

		It("env should existed", func(ctx SpecContext) {
			podName := "test-pod-env"
			cmds := []string{"bash", "-c", "env"}

			_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "2", cmds)
			Expect(err).To(BeNil())

			DeferCleanup(func() {
				utils.RemovePod(kubeClient, TestNamespace, podName)
			})

			By("check pod completed")
			Eventually(func() bool {
				return utils.PodCompleted(kubeClient, TestNamespace, podName)
			}).
				WithPolling(DefaultPollingInterval).
				WithTimeout(DefaultWaitTimeout).Should(BeTrue())

			logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
			Expect(err).To(BeNil())
			GinkgoLogr.Info(logs)
			Expect(logs).To(ContainSubstring("DEVICE"))

		}, SpecTimeout(DefaultSpecTimeout))
	})
})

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
			scenarioIndex := scenarioIndex
			scenario := scenario

			It(scenario.name, func(ctx SpecContext) {
				for stepIndex, step := range scenario.steps {
					stepIndex := stepIndex
					step := step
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

var _ = Describe("Device Plugin Config", Label("config"), Ordered, func() {

	type Config struct {
		domain         string
		resourceName   string
		deviceStrategy string
		kustomizeDir   string
	}

	DescribeTableSubtree("device strategy", Label("device-strategy"),
		func(config Config) {

			BeforeAll(func() {
				By("deploy device plugin")
				err := utils.Deploy(utils.WithKustomizeDir(config.kustomizeDir))
				Expect(err, BeNil())

				By("wait for daemonset ready")
				err = utils.WaitForDaemonSetReady(kubeClient, "device-plugin", PluginNamespace, DefaultWaitTimeout)
				Expect(err, BeNil())

				By("wait for pod running")
				Eventually(func() bool {
					pods, err := kubeClient.CoreV1().Pods(PluginNamespace).List(context.TODO(), metav1.ListOptions{})
					Expect(err).To(BeNil())
					for _, pod := range pods.Items {
						if pod.Labels["app"] != "device-plugin" {
							continue
						}
						if pod.Status.Phase != corev1.PodRunning {
							return false
						}
					}
					return true
				}).
					WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())

				By("wait for node resource")
				Eventually(func() bool {
					err := utils.CheckNodeResources(kubeClient, DefaultResourceName, DefaultResourceNum)
					GinkgoLogr.Info("check resource", "error", err)
					return err == nil
				}).WithTimeout(DefaultWaitTimeout).
					WithPolling(DefaultPollingInterval).
					Should(BeTrue())
			})

			AfterAll(func() {
				By("delete device plugin")
				err := utils.UnDeploy(utils.WithKustomizeDir(config.kustomizeDir))
				Expect(err, BeNil())

				By("wait for node resource cleanup")
				Eventually(func() bool {
					err := utils.CheckNodeResources(kubeClient, DefaultResourceName, 0)
					return err == nil
				}).WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())
			})

			Context("with device", func() {
				It("device should existed", func(ctx SpecContext) {
					podName := "test-pod-dev"
					cmds := []string{"bash", "-c", "ls -l /dev/compute-device*"}

					_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "1", cmds)
					Expect(err).To(BeNil())

					DeferCleanup(func() {
						utils.RemovePod(kubeClient, TestNamespace, podName)
					})

					By("check pod completed")
					Eventually(func() bool {
						GinkgoLogr.Info("check pod", "status", utils.BashRun("kubectl get po -owide"))
						return utils.PodCompleted(kubeClient, TestNamespace, podName)
					}).
						WithPolling(DefaultPollingInterval).
						WithTimeout(DefaultWaitTimeout).
						Should(BeTrue())

					logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
					Expect(err).To(BeNil())

					GinkgoLogr.Info("pod logs", "log", logs)
					Expect(logs).To(ContainSubstring("/dev/compute-device"))

				}, SpecTimeout(DefaultSpecTimeout))

				It("env should existed", func(ctx SpecContext) {
					podName := "test-pod-env"
					cmds := []string{"bash", "-c", "env"}

					_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, DefaultResourceName, "1", cmds)
					Expect(err).To(BeNil())

					DeferCleanup(func() {
						utils.RemovePod(kubeClient, TestNamespace, podName)
					})

					By("check pod completed")
					Eventually(func() bool {
						return utils.PodCompleted(kubeClient, TestNamespace, podName)
					}).WithPolling(DefaultPollingInterval).
						WithTimeout(DefaultWaitTimeout).
						Should(BeTrue())

					logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
					Expect(err).To(BeNil())
					GinkgoLogr.Info(logs)
					Expect(logs).To(ContainSubstring(fmt.Sprintf("DEVICE_STRATEGY=%s", config.deviceStrategy)))

				}, SpecTimeout(DefaultSpecTimeout))
			})

		},

		Entry("native", Config{deviceStrategy: "native"}),
		Entry("cdi-annotation", Config{deviceStrategy: "cdi-annotation", kustomizeDir: "cdi-annotation"}),
		Entry("cdi-cri", Config{deviceStrategy: "cdi-cri", kustomizeDir: "cdi-cri"}),
	)

	DescribeTableSubtree("custom domain and resource name", Label("custom-domain-resource"),
		func(config Config) {

			BeforeAll(func() {
				By("deploy device plugin")
				err := utils.Deploy(utils.WithKustomizeDir(config.kustomizeDir))
				Expect(err, BeNil())

				By("wait for daemonset ready")
				err = utils.WaitForDaemonSetReady(kubeClient, "device-plugin", PluginNamespace, DefaultWaitTimeout)
				Expect(err, BeNil())

				By("wait for pod running")
				Eventually(func() bool {
					pods, err := kubeClient.CoreV1().Pods(PluginNamespace).List(context.TODO(), metav1.ListOptions{})
					Expect(err).To(BeNil())
					for _, pod := range pods.Items {
						if pod.Labels["app"] != "device-plugin" {
							continue
						}
						if pod.Status.Phase != corev1.PodRunning {
							return false
						}
					}
					return true
				}).WithTimeout(DefaultWaitTimeout).
					WithPolling(DefaultPollingInterval).
					Should(BeTrue())

				By("wait for node resource")
				Eventually(func() bool {
					err := utils.CheckNodeResources(kubeClient, config.resourceName, DefaultResourceNum)
					GinkgoLogr.Info("check resource", "resource name", config.resourceName, "error", err)
					return err == nil
				}).WithTimeout(DefaultWaitTimeout).
					WithPolling(DefaultPollingInterval).
					Should(BeTrue())
			})

			AfterAll(func() {
				By("delete device plugin")
				err := utils.UnDeploy(utils.WithKustomizeDir(config.kustomizeDir))
				Expect(err, BeNil())

				By("wait for node resource cleanup")
				Eventually(func() bool {
					err := utils.CheckNodeResources(kubeClient, DefaultResourceName, 0)
					return err == nil
				}).WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())
			})

			It("compute device should existed", func(ctx SpecContext) {
				podName := "test-pod-custom-dev"
				cmds := []string{"bash", "-c", "ls -l /dev/compute-device*"}

				_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, config.resourceName, "1", cmds)
				Expect(err).To(BeNil())

				DeferCleanup(func() {
					utils.RemovePod(kubeClient, TestNamespace, podName)
				})

				By("check pod completed")
				Eventually(func() bool {
					return utils.PodCompleted(kubeClient, TestNamespace, podName)
				}).
					WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())

				logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
				Expect(err).To(BeNil())

				GinkgoLogr.Info("pod logs", "log", logs)
				Expect(logs).To(ContainSubstring("/dev/compute-device"))

			}, SpecTimeout(DefaultSpecTimeout))

			It("control device should existed", func(ctx SpecContext) {
				podName := "test-pod-custom-ctrl"
				cmds := []string{"bash", "-c", "ls -l /dev/control-device"}

				_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, config.resourceName, "1", cmds)
				Expect(err).To(BeNil())

				DeferCleanup(func() {
					utils.RemovePod(kubeClient, TestNamespace, podName)
				})

				By("check pod completed")
				Eventually(func() bool {
					return utils.PodCompleted(kubeClient, TestNamespace, podName)
				}).
					WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())

				logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
				Expect(err).To(BeNil())

				GinkgoLogr.Info("pod logs", "log", logs)
				Expect(logs).To(ContainSubstring("/dev/control-device"))

			}, SpecTimeout(DefaultSpecTimeout))

			It("env should existed", func(ctx SpecContext) {
				podName := "test-pod-custom-env"
				cmds := []string{"bash", "-c", "env"}

				_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, podName, config.resourceName, "1", cmds)
				Expect(err).To(BeNil())

				DeferCleanup(func() {
					utils.RemovePod(kubeClient, TestNamespace, podName)
				})

				By("check pod completed")
				Eventually(func() bool {
					return utils.PodCompleted(kubeClient, TestNamespace, podName)
				}).
					WithPolling(DefaultPollingInterval).
					WithTimeout(DefaultWaitTimeout).
					Should(BeTrue())

				logs, err := utils.GetPodLogs(kubeClient, TestNamespace, podName, "app")
				Expect(err).To(BeNil())
				GinkgoLogr.Info("pod logs", "log", logs)
				Expect(logs).To(ContainSubstring("DEVICE_STRATEGY"))

			}, SpecTimeout(DefaultSpecTimeout))
		},

		Entry("custom domain and resource", Config{
			kustomizeDir: "custom-domain-resource",
			resourceName: "test.io/resource",
		}),
	)
})
