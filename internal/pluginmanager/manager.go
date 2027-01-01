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

package pluginmanager

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"github.com/zhouli-95/k8s-device-plugin/internal/option"
	"github.com/zhouli-95/k8s-device-plugin/internal/plugin"
)

var HealthInterval = 10 * time.Second

type Factory func(context.Context, <-chan struct{}, *option.Options) plugin.Plugin

type PluginManager struct {
	plugins         map[string]Factory
	devicePluginDir string
}

func NewPluginManager(modes map[string]Factory) *PluginManager {
	return &PluginManager{plugins: modes, devicePluginDir: pluginapi.DevicePluginPath}
}

// Run owns one plugin instance until cancellation or a fatal error.
func (m *PluginManager) Run(ctx context.Context, opts *option.Options, domain string) (err error) {
	factory := m.plugins[opts.PluginMode]
	if factory == nil || opts.PluginMode == "" {
		return fmt.Errorf("unknown plugin mode %q", opts.PluginMode)
	}
	health := make(chan struct{}, 1)
	p := factory(ctx, health, opts)
	name := p.Name()
	if name == "" || filepath.Base(name) != name {
		return fmt.Errorf("invalid plugin resource name %q", name)
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create kubelet watcher: %w", err)
	}
	defer watcher.Close()
	if err := watcher.Add(m.devicePluginDir); err != nil {
		return fmt.Errorf("watch device plugin directory: %w", err)
	}
	path := filepath.Join(m.devicePluginDir, name+"-device-plugin.sock")
	ep, err := listen(path)
	if err != nil {
		return err
	}
	r := &registration{
		plugin:      p,
		endpoint:    ep,
		socketPath:  path,
		kubeletPath: filepath.Join(m.devicePluginDir, filepath.Base(pluginapi.KubeletSocket)),
	}
	defer func() {
		if ctx.Err() != nil {
			r.endpoint.gracefulStop()
		} else {
			r.endpoint.stop()
		}
		err = errors.Join(err, p.Stop())
	}()
	if err := p.Start(); err != nil {
		return fmt.Errorf("start plugin %q: %w", name, err)
	}
	options, err := p.GetDevicePluginOptions(ctx, &pluginapi.Empty{})
	if err != nil {
		return fmt.Errorf("get plugin options: %w", err)
	}
	r.request = &pluginapi.RegisterRequest{
		Version:      pluginapi.Version,
		Endpoint:     filepath.Base(path),
		ResourceName: domain + "/" + name,
		Options:      options,
	}
	ep.serve(p)
	return r.run(ctx, watcher, health)
}

// registration tracks the active endpoint across kubelet restarts.
type registration struct {
	plugin      pluginapi.DevicePluginServer
	endpoint    *endpoint
	socketPath  string
	kubeletPath string
	request     *pluginapi.RegisterRequest
}

func (r *registration) run(ctx context.Context, watcher *fsnotify.Watcher, health chan<- struct{}) error {
	ticker := time.NewTicker(HealthInterval)
	defer ticker.Stop()
	retry := time.NewTimer(0)
	defer retry.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-r.endpoint.done:
			return fmt.Errorf("device service stopped: %w", err)
		case err, ok := <-watcher.Errors:
			if !ok {
				return errors.New("kubelet watcher closed")
			}
			return fmt.Errorf("watch kubelet socket: %w", err)
		case event, ok := <-watcher.Events:
			if !ok {
				return errors.New("kubelet watcher closed")
			}
			if event.Name != r.kubeletPath || event.Op&fsnotify.Create == 0 {
				continue
			}
			klog.InfoS("Kubelet socket created, re-registering plugin")
			retry.Reset(0)
		case <-retry.C:
			if err := r.tryRegister(ctx, retry); err != nil || ctx.Err() != nil {
				return err
			}
		case <-ticker.C:
			// Coalesce ticks while no ListAndWatch stream is consuming them.
			select {
			case health <- struct{}{}:
			default:
			}
		}
	}
}

func (r *registration) tryRegister(ctx context.Context, retry *time.Timer) error {
	if err := r.ensureEndpoint(); err != nil {
		return err
	}
	err := register(ctx, r.kubeletPath, r.request)
	if ctx.Err() != nil {
		return nil
	}
	if status.Code(err) == codes.InvalidArgument {
		return fmt.Errorf("register %s: %w", r.request.ResourceName, err)
	}
	if err != nil {
		klog.ErrorS(err, "Registration failed, retrying", "resource", r.request.ResourceName)
		retry.Reset(time.Second)
		return nil
	}
	klog.InfoS("Registered device plugin", "resource", r.request.ResourceName)
	return nil
}

// Kubelet may remove the plugin socket during startup.
func (r *registration) ensureEndpoint() error {
	_, err := os.Lstat(r.socketPath)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check plugin socket: %w", err)
	}
	r.endpoint.stop()
	next, err := listen(r.socketPath)
	if err != nil {
		return err
	}
	r.endpoint = next
	r.endpoint.serve(r.plugin)
	return nil
}
