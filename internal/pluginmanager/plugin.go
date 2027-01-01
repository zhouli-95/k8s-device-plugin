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
	"fmt"
	"net"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pluginapi "k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"
)

type endpoint struct {
	listener *net.UnixListener
	server   *grpc.Server
	done     chan error
}

func listen(path string) (*endpoint, error) {
	// A single instance owns this path. Remove sockets left by an unclean exit.
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("remove stale plugin socket: %w", err)
		}
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, fmt.Errorf("bind plugin endpoint: %w", err)
	}
	return &endpoint{listener: listener, server: grpc.NewServer(), done: make(chan error, 1)}, nil
}

func (e *endpoint) serve(p pluginapi.DevicePluginServer) {
	pluginapi.RegisterDevicePluginServer(e.server, p)
	go func() { e.done <- e.server.Serve(e.listener) }()
}

// On cancellation, let ListAndWatch send the final empty device list to kubelet.
func (e *endpoint) gracefulStop() {
	force := time.AfterFunc(5*time.Second, e.server.Stop)
	defer force.Stop()
	e.server.GracefulStop()
	e.listener.Close()
}

func (e *endpoint) stop() {
	e.server.Stop()
	e.listener.Close()
}

func register(ctx context.Context, path string, req *pluginapi.RegisterRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := grpc.NewClient("unix://"+path, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = pluginapi.NewRegistrationClient(conn).Register(ctx, req)
	return err
}
