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

package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/urfave/cli/v2"
	"k8s.io/klog/v2"

	"github.com/zhouli-95/k8s-device-plugin/internal/config"
	"github.com/zhouli-95/k8s-device-plugin/internal/native"
	"github.com/zhouli-95/k8s-device-plugin/internal/option"
	"github.com/zhouli-95/k8s-device-plugin/internal/pluginmanager"
	"github.com/zhouli-95/k8s-device-plugin/internal/share"
	deviceconfig "github.com/zhouli-95/k8s-device-plugin/pkg/config"
)

var (
	version = "0.0.1"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	c := cli.NewApp()
	o := option.New()
	c.Name = "K8S Device Plugin"
	c.Version = versionString()
	c.Action = func(ctx *cli.Context) error {
		// Initialize configuration before starting the plugin.
		if err := deviceconfig.LoadConfig(o.ConfigPath); err != nil {
			return err
		}
		return start(o)
	}

	c.Flags = []cli.Flag{
		&cli.StringFlag{
			Name:        "plugin-mode",
			Value:       config.PluginModeNative,
			Destination: &o.PluginMode,
			EnvVars:     []string{"PLUGIN_MODE"},
		},
		&cli.StringFlag{
			Name:        "config-path",
			Value:       config.DefaultConfigPath,
			Destination: &o.ConfigPath,
			EnvVars:     []string{"CONFIG_PATH"},
		},
		&cli.StringFlag{
			Name:        "device-strategy",
			Value:       config.DeviceStrategyNative,
			Destination: &o.DeviceStrategy,
			EnvVars:     []string{"DEVICE_STRATEGY"},
		},
		&cli.IntFlag{
			Name:        "share-number",
			Value:       option.DefaultShareNumber,
			Destination: &o.ShareOption.ShareNumber,
			EnvVars:     []string{"SHARE_NUMBER"},
		},
	}

	err := c.Run(os.Args)
	if err != nil {
		klog.Error(err)
		os.Exit(1)
	}
}

func start(opt *option.Options) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	modes := map[string]pluginmanager.Factory{
		config.PluginModeNative: native.NewDevicePlugin,
		config.PluginModeShare:  share.NewDevicePlugin,
	}
	manager := pluginmanager.NewPluginManager(modes)
	return manager.Run(ctx, opt, deviceconfig.Domain())
}

func versionString() string {
	v := []string{version}
	v = append(v, "commit: "+commit)
	v = append(v, "date: "+date)
	return strings.Join(v, "\n")
}
