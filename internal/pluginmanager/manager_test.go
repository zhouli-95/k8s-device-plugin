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
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"github.com/zhouli-95/k8s-device-plugin/internal/option"
	"github.com/zhouli-95/k8s-device-plugin/internal/plugin"
)

type testPlugin struct {
	pluginapi.UnimplementedDevicePluginServer
	starts, stops int
	startErr      error
}

func (p *testPlugin) Name() string { return "accel" }
func (p *testPlugin) Start() error { p.starts++; return p.startErr }
func (p *testPlugin) Stop() error  { p.stops++; return nil }
func (p *testPlugin) GetDevicePluginOptions(context.Context, *pluginapi.Empty) (*pluginapi.DevicePluginOptions, error) {
	return &pluginapi.DevicePluginOptions{GetPreferredAllocationAvailable: true}, nil
}

func testManager(t *testing.T, p *testPlugin) *PluginManager {
	m := NewPluginManager(map[string]Factory{
		"test": func(context.Context, <-chan struct{}, *option.Options) plugin.Plugin { return p },
	})
	m.devicePluginDir = t.TempDir()
	return m
}

func TestStartupErrors(t *testing.T) {
	for _, tc := range []struct {
		name, mode, want string
		starts           int
	}{
		{"unknown mode", "bad", "unknown plugin mode", 0},
		{"occupied path", "test", "bind plugin endpoint", 0},
		{"failed initialization", "test", "initialization failed", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &testPlugin{startErr: errors.New("initialization failed")}
			m := testManager(t, p)
			path := filepath.Join(m.devicePluginDir, "accel-device-plugin.sock")
			occupied := tc.name == "occupied path"
			if occupied {
				if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			err := m.Run(t.Context(), &option.Options{PluginMode: tc.mode}, "example.com")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unexpected error: %v", err)
			}
			if p.starts != tc.starts || p.stops != tc.starts {
				t.Fatalf("starts=%d stops=%d", p.starts, p.stops)
			}
			data, err := os.ReadFile(path)
			if occupied && string(data) != "keep" || !occupied && !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected path contents %q: %v", data, err)
			}
		})
	}
}

type testKubelet struct {
	pluginapi.UnimplementedRegistrationServer
	requests chan *pluginapi.RegisterRequest
	retried  atomic.Bool
}

func (k *testKubelet) Register(ctx context.Context, r *pluginapi.RegisterRequest) (*pluginapi.Empty, error) {
	select {
	case k.requests <- r:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if !k.retried.Swap(true) {
		return nil, status.Error(codes.Unavailable, "starting")
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestRegistrationRetryAndCancel(t *testing.T) {
	p := &testPlugin{}
	m := testManager(t, p)
	listener, err := net.Listen("unix", filepath.Join(m.devicePluginDir, "kubelet.sock"))
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	defer server.Stop()
	k := &testKubelet{requests: make(chan *pluginapi.RegisterRequest)}
	pluginapi.RegisterRegistrationServer(server, k)
	go server.Serve(listener)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- m.Run(ctx, &option.Options{PluginMode: "test"}, "example.com") }()
	for attempt := 1; attempt <= 2; attempt++ {
		select {
		case r := <-k.requests:
			if r.ResourceName != "example.com/accel" || r.Endpoint != "accel-device-plugin.sock" ||
				r.Version != pluginapi.Version || r.Options == nil || !r.Options.GetPreferredAllocationAvailable {
				t.Fatalf("registration: %v", r)
			}
		case err := <-done:
			t.Fatalf("stopped before attempt %d: %v", attempt, err)
		case <-time.After(3 * time.Second):
			t.Fatalf("registration attempt %d timed out", attempt)
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown blocked")
	}
	if p.starts != 1 || p.stops != 1 {
		t.Fatalf("starts=%d stops=%d", p.starts, p.stops)
	}
	if _, err := os.Stat(filepath.Join(m.devicePluginDir, "accel-device-plugin.sock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("socket cleanup: %v", err)
	}
}
