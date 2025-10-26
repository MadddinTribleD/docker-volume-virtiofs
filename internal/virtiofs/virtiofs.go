package virtiofs

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/madddintribled/docker-volume-virtiofs/internal/cmd"
	"github.com/madddintribled/docker-volume-virtiofs/internal/utils"
)

const (
	DefaultFolderPermission = 0644
)

type Mounter interface {
	Mount(tag, mountpoint string) error
	Unmount(tag string) error
}

func NewMounter() Mounter {
	return virtiofsMounter{}
}

type virtiofsMounter struct{}

func (virtiofsMounter) Mount(tag, mountpoint string) error {
	slog.Info("Mounting virtiofs", slog.String("tag", tag), slog.String("mountpoint", mountpoint))

	if err := os.MkdirAll(mountpoint, DefaultFolderPermission); err != nil {
		return fmt.Errorf("failed to create mountpoint: %w", err)
	}

	result, err := cmd.ExecAndCaptureOutput("mount", "-t", "virtiofs", tag, mountpoint)
	if err != nil || !result.Success() {
		slog.Error("Failed to mount virtiofs", slog.String("tag", tag), slog.String("mountpoint", mountpoint), slog.Any("result", result))
		return fmt.Errorf("%w %+v: %w", utils.ErrFailedToMount, result, err)
	}

	slog.Info("Virtiofs mounted successfully", slog.String("tag", tag), slog.String("mountpoint", mountpoint))
	return nil
}

func (virtiofsMounter) Unmount(tag string) error {
	slog.Info("Unmounting virtiofs", slog.String("tag", tag))

	result, err := cmd.ExecAndCaptureOutput("umount", tag)

	if err != nil || !result.Success() {
		slog.Error("Failed to unmount virtiofs", slog.String("tag", tag), slog.Any("result", result))
		return fmt.Errorf("failed to unmount virtiofs volume %+v: %w", result, err)
	}

	slog.Info("Virtiofs unmounted successfully", slog.String("tag", tag))
	return nil
}
