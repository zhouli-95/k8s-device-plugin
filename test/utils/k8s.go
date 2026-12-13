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

package utils

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
)

// podDeviceReleaseDelay gives kubelet time to finish asynchronous pod cleanup and
// release devices from DeviceManager after the Pod is gone from the API server.
// TODO: Replace this fixed delay by polling the kubelet PodResources API for the
// target Pod's device allocation to disappear.
const podDeviceReleaseDelay = 5 * time.Second

func WaitForDaemonSetReady(k8sClient kubernetes.Interface, name, ns string, timeout time.Duration) error {
	return wait.PollUntilContextTimeout(context.TODO(), 2*time.Second, timeout, true, func(ctx context.Context) (bool, error) {
		ds, err := k8sClient.AppsV1().DaemonSets(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return false, err
		}

		if ds.Status.NumberReady == ds.Status.DesiredNumberScheduled {
			return true, nil
		}
		return false, nil
	})
}

func RemovePod(k8sClient kubernetes.Interface, ns, podName string) error {
	gracePeriodSeconds := int64(0)
	err := k8sClient.CoreV1().Pods(ns).Delete(context.TODO(), podName, metav1.DeleteOptions{
		GracePeriodSeconds: &gracePeriodSeconds,
	})
	if err != nil && apierrors.IsNotFound(err) {
		return nil
	}
	return err
}

func DeletePodAndWait(k8sClient kubernetes.Interface, ns, podName string, timeout time.Duration) error {
	if err := RemovePod(k8sClient, ns, podName); err != nil {
		return err
	}

	return wait.PollUntilContextTimeout(
		context.TODO(),
		2*time.Second,
		timeout,
		true,
		func(ctx context.Context) (bool, error) {
			_, err := k8sClient.CoreV1().Pods(ns).Get(ctx, podName, metav1.GetOptions{})
			if apierrors.IsNotFound(err) {
				// Pod deletion is asynchronous: NotFound does not guarantee that
				// kubelet has released this Pod's devices yet.
				time.Sleep(podDeviceReleaseDelay)
				return true, nil
			}
			return false, err
		},
	)
}

func PodExisted(k8sClient kubernetes.Interface, ns, podName string) bool {
	_, err := k8sClient.CoreV1().Pods(ns).Get(context.TODO(), podName, metav1.GetOptions{})
	if err != nil && apierrors.IsNotFound(err) {
		return false
	}
	return true
}

func PodRunning(client kubernetes.Interface, ns, podName string) bool {
	pod, err := client.CoreV1().Pods(ns).Get(context.TODO(), podName, metav1.GetOptions{})
	if err != nil {
		return false
	}
	return pod.Status.Phase == corev1.PodRunning
}

func PodCompleted(client kubernetes.Interface, ns, podName string) bool {
	pod, err := client.CoreV1().Pods(ns).Get(context.TODO(), podName, metav1.GetOptions{})
	if err != nil {
		return false
	}
	return pod.Status.Phase == corev1.PodSucceeded
}

func GetPodLogs(c kubernetes.Interface, namespace, podName, containerName string) (string, error) {
	request := c.CoreV1().RESTClient().Get().
		Resource("pods").
		Namespace(namespace).
		Name(podName).SubResource("log").
		Param("container", containerName)

	logs, err := request.Do(context.TODO()).Raw()
	if err != nil {
		return "", err
	}

	return string(logs), err
}
