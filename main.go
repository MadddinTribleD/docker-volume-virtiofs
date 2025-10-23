package main

import (
	"log/slog"
	"os"

	"github.com/docker/go-plugins-helpers/volume"
	"github.com/madddintribled/docker-volume-virtiofs/internal"
)

func main() {
	slog.Info("starting docker volume virtiofs plugin")

	// driver := newDriver(volume.DefaultDockerRootDirectory)

	root := "/docker-virtiofs-volumes"

	if err := os.MkdirAll(root, 0700); err != nil {
		slog.Error("failed to create root directory", slog.Any("err", err))
		os.Exit(1)
	}

	// driver := newDriver(volume.DefaultDockerRootDirectory)
	driver, err := internal.NewDriver(root)
	if err != nil {
		slog.Error("failed to create driver", slog.Any("err", err))
		os.Exit(1)
	}

	h := volume.NewHandler(driver)
	err = h.ServeUnix("virtiofs", 0)
	if err != nil {
		slog.Error("failed to serve unix socket", slog.Any("err", err))
		os.Exit(1)
	}
}
