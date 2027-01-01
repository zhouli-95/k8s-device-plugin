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
	"os"
	"os/exec"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"test/utils"
)

var _ = Describe("Device Plugin Manager", Label("plugin-manager"), Ordered, Serial, func() {
	var worker string
	BeforeAll(func() {
		var err error
		worker, err = utils.GetTestWorkerNodeName(kubeClient)
		Expect(err).NotTo(HaveOccurred())
		Expect(utils.Deploy()).To(Succeed())
		DeferCleanup(func() {
			Expect(utils.UnDeploy()).To(Succeed())
			Eventually(func() error { return utils.CheckNodeResources(kubeClient, DefaultResourceName, 0) }, DefaultWaitTimeout, DefaultPollingInterval).Should(Succeed())
		})
		Expect(utils.WaitForDaemonSetReady(kubeClient, "device-plugin", PluginNamespace, DefaultWaitTimeout)).To(Succeed())
	})

	It("registers after the plugin Pod is recreated", func(ctx SpecContext) {
		old := waitForPlugin(ctx, worker, nil)
		uid := old.UID
		Expect(kubeClient.CoreV1().Pods(PluginNamespace).Delete(ctx, old.Name, metav1.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &uid}})).To(Succeed())
		next := waitForPlugin(ctx, worker, old)
		Expect(next.Status.ContainerStatuses[0].ContainerID).NotTo(Equal(old.Status.ContainerStatuses[0].ContainerID))
		verifyDeviceAllocation(ctx, worker)
	}, SpecTimeout(DefaultSpecTimeout))

	It("re-registers without restarting the plugin after kubelet restart", Label("kubelet-restart"), func(ctx SpecContext) {
		node, err := kubeClient.CoreV1().Nodes().Get(ctx, worker, metav1.GetOptions{})
		Expect(err).NotTo(HaveOccurred())
		provider, ok := strings.CutPrefix(node.Spec.ProviderID, "kind://docker/")
		if !ok {
			Skip("kubelet restart requires a Docker-backed Kind worker")
		}
		cluster, name, _ := strings.Cut(provider, "/")
		Expect(cluster).NotTo(BeEmpty())
		Expect(name).To(Equal(worker))
		if expected := os.Getenv("KIND_CLUSTER_NAME"); expected != "" {
			Expect(cluster).To(Equal(expected), "unexpected Kind cluster")
		}
		old := waitForPlugin(ctx, worker, nil)
		registrations := func() (int, error) {
			logs, err := utils.GetPodLogs(kubeClient, PluginNamespace, old.Name, "device-plugin")
			return strings.Count(logs, "Registered device plugin"), err
		}
		before, err := registrations()
		Expect(err).NotTo(HaveOccurred())
		Expect(before).To(BeNumerically(">", 0))
		restartKubelet(ctx, cluster, worker)
		Eventually(ctx, registrations, DefaultWaitTimeout, DefaultPollingInterval).Should(BeNumerically(">", before))
		next := waitForPlugin(ctx, worker, nil)
		Expect(next.UID).To(Equal(old.UID))
		prev, current := old.Status.ContainerStatuses[0], next.Status.ContainerStatuses[0]
		Expect(current.ContainerID).To(Equal(prev.ContainerID))
		Expect(current.RestartCount).To(Equal(prev.RestartCount))
		verifyDeviceAllocation(ctx, worker)
	}, SpecTimeout(180*time.Second))

	JustAfterEach(func(ctx SpecContext) {
		if !CurrentSpecReport().Failed() {
			return
		}
		for _, args := range [][]string{
			{"get", "node", worker, "-o", "wide"},
			{"get", "pods", "-n", PluginNamespace, "-o", "wide"},
			{"logs", "-n", PluginNamespace, "-l", "app=device-plugin", "--tail=80"},
			{"get", "events", "-n", TestNamespace, "--field-selector", "involvedObject.name=manager-device-check"},
		} {
			out, err := exec.CommandContext(ctx, "kubectl", args...).CombinedOutput()
			GinkgoWriter.Printf("kubectl %v (%v)\n%s\n", args, err, out)
		}
	}, NodeTimeout(30*time.Second))
})

func waitForPlugin(ctx context.Context, worker string, previous *corev1.Pod) *corev1.Pod {
	GinkgoHelper()
	var ready *corev1.Pod
	Eventually(ctx, func() error {
		node, err := kubeClient.CoreV1().Nodes().Get(ctx, worker, metav1.GetOptions{})
		if err != nil {
			return err
		}
		nodeReady := false
		for _, c := range node.Status.Conditions {
			if c.Type == corev1.NodeReady {
				nodeReady = c.Status == corev1.ConditionTrue
			}
		}
		if !nodeReady {
			return fmt.Errorf("node %s is not ready", worker)
		}
		pods, err := kubeClient.CoreV1().Pods(PluginNamespace).List(ctx, metav1.ListOptions{LabelSelector: "app=device-plugin", FieldSelector: "spec.nodeName=" + worker})
		if err != nil {
			return err
		}
		for i := range pods.Items {
			p := &pods.Items[i]
			if p.DeletionTimestamp != nil || (previous != nil && p.UID == previous.UID) {
				continue
			}
			for _, s := range p.Status.ContainerStatuses {
				if s.Name == "device-plugin" && s.Ready && s.ContainerID != "" {
					logs, err := utils.GetPodLogs(kubeClient, PluginNamespace, p.Name, s.Name)
					if err != nil {
						return err
					}
					if !strings.Contains(logs, "Registered device plugin") {
						return fmt.Errorf("waiting for %s to register", p.Name)
					}
					ready = p
					return utils.CheckNodeResources(kubeClient, DefaultResourceName, DefaultResourceNum)
				}
			}
		}
		return fmt.Errorf("no ready plugin on %s", worker)
	}, DefaultWaitTimeout, time.Second).Should(Succeed())
	return ready
}

func restartKubelet(ctx context.Context, cluster, worker string) {
	GinkgoHelper()
	docker := func(args ...string) string {
		out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "docker %v: %s", args, out)
		return strings.TrimSpace(string(out))
	}
	labels := docker("inspect", "--format", `{{index .Config.Labels "io.x-k8s.kind.cluster"}} {{index .Config.Labels "io.x-k8s.kind.role"}}`, worker)
	Expect(labels).To(Equal(cluster + " worker"))
	pid := func() string {
		return docker("exec", worker, "systemctl", "show", "kubelet", "--property=MainPID", "--value")
	}
	old := pid()
	Expect(old).To(MatchRegexp("^[1-9][0-9]*$"))
	docker("exec", worker, "systemctl", "restart", "kubelet")
	Eventually(ctx, pid, DefaultWaitTimeout, time.Second).Should(And(MatchRegexp("^[1-9][0-9]*$"), Not(Equal(old))))
	Expect(docker("exec", worker, "systemctl", "is-active", "kubelet")).To(Equal("active"))
}

func verifyDeviceAllocation(ctx context.Context, worker string) {
	GinkgoHelper()
	const name = "manager-device-check"
	_, err := utils.CreatePodWithDevice(kubeClient, TestNamespace, name, DefaultResourceName, "1", []string{"bash", "-c", "ls /dev/compute-device*"}, utils.WithNodeName(worker))
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() {
		Expect(utils.DeletePodAndWait(kubeClient, TestNamespace, name, DefaultWaitTimeout)).To(Succeed())
	})
	Eventually(ctx, func() bool { return utils.PodCompleted(kubeClient, TestNamespace, name) }, DefaultWaitTimeout, time.Second).Should(BeTrue())
	logs, err := utils.GetPodLogs(kubeClient, TestNamespace, name, "app")
	Expect(err).NotTo(HaveOccurred())
	Expect(logs).To(ContainSubstring("/dev/compute-device"))
}
