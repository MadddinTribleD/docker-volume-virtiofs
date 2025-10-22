package main

import (
	"log/slog"

	"github.com/docker/go-plugins-helpers/volume"
)

func main() {
	slog.Info("starting docker volume virtiofs plugin")

	driver := newDriver(volume.DefaultDockerRootDirectory)

	h := volume.NewHandler(driver)
	err := h.ServeUnix("virtiofs", 0)

	if err != nil {
		slog.Error("failed to serve unix socket", slog.Any("err", err))
	}
}
