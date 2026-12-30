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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"test/utils"
)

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
