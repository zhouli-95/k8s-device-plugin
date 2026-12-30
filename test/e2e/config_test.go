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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"test/utils"
)

type deviceStrategyConfig struct {
	deviceStrategy string
	kustomizeDir   string
}

var _ = DescribeTableSubtree("Device Plugin Device Strategy", Label("config", "device-strategy"), Ordered,
	func(config deviceStrategyConfig) {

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

	Entry("native", deviceStrategyConfig{deviceStrategy: "native"}),
	Entry("cdi-annotation", deviceStrategyConfig{deviceStrategy: "cdi-annotation", kustomizeDir: "cdi-annotation"}),
	Entry("cdi-cri", deviceStrategyConfig{deviceStrategy: "cdi-cri", kustomizeDir: "cdi-cri"}),
)

type customDomainResourceConfig struct {
	resourceName string
	kustomizeDir string
}

var _ = DescribeTableSubtree("Device Plugin Custom Domain and Resource Name", Label("config", "custom-domain-resource"), Ordered,
	func(config customDomainResourceConfig) {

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

	Entry("custom domain and resource", customDomainResourceConfig{
		kustomizeDir: "custom-domain-resource",
		resourceName: "test.io/resource",
	}),
)
