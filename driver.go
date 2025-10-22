package main

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"

	"github.com/docker/go-plugins-helpers/volume"
)

func newDriver(root string) virtiofsDriver {
	return virtiofsDriver{
		mutex: &sync.Mutex{},
	}
}

type virtiofsDriver struct {
	root string

	mountpoints map[string]struct{}

	mutex *sync.Mutex
}

var _ volume.Driver = virtiofsDriver{}

// Capabilities implements volume.Driver.
func (v virtiofsDriver) Capabilities() *volume.CapabilitiesResponse {
	return &volume.CapabilitiesResponse{
		Capabilities: volume.Capability{
			// No clue if this is correct
			// The docs don't say much about it
			// https://github.com/docker/go-plugins-helpers/blob/main/volume/api.go#L91
			Scope: "local",
		},
	}
}

// builds the buildMountpoint path for a volume
func (v virtiofsDriver) buildMountpoint(name string) string {
	return filepath.Join(v.root, name)
}

// Create implements volume.Driver.
func (v virtiofsDriver) Create(req *volume.CreateRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	mountpoint := v.buildMountpoint(req.Name)
	slog.Info("Creating volume (fake)", slog.String("name", req.Name), slog.Any("mountpoint", mountpoint))

	if _, exists := v.mountpoints[req.Name]; exists {
		slog.Info("Volume already exists", slog.String("name", req.Name))
		return nil
	}

	ok, err := checkTagExists(req.Name)
	if err != nil {
		slog.Error("Error checking tag", slog.String("tag", req.Name), slog.String("error", err.Error()))
		return err
	}

	if !ok {
		return fmt.Errorf("Virtiofs tag does not exist: %s", req.Name)
	}

	return nil
}

// Get implements volume.Driver.
func (v virtiofsDriver) Get(req *volume.GetRequest) (*volume.GetResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	mountpoint := v.buildMountpoint(req.Name)
	slog.Info("Getting volume", slog.String("name", req.Name), slog.String("mountpoint", mountpoint))

	_, exists := v.mountpoints[req.Name]
	if !exists {
		return nil, fmt.Errorf("volume not found: %s", req.Name)
	}

	return &volume.GetResponse{
		Volume: &volume.Volume{
			Name:       req.Name,
			Mountpoint: mountpoint,
		},
	}, nil
}

// List implements volume.Driver.
func (v virtiofsDriver) List() (*volume.ListResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	slog.Info("Listing volumes")

	volumes := make([]*volume.Volume, 0, len(v.mountpoints))
	for name := range v.mountpoints {
		mountpoint := v.buildMountpoint(name)
		volumes = append(volumes, &volume.Volume{
			Name:       name,
			Mountpoint: mountpoint,
		})
	}

	return &volume.ListResponse{
		Volumes: volumes,
	}, nil
}

// Mount implements volume.Driver.
func (v virtiofsDriver) Mount(req *volume.MountRequest) (*volume.MountResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	mountpoint := v.buildMountpoint(req.Name)
	slog.Info("Mounting volume", slog.String("name", req.Name), slog.String("mountpoint", mountpoint))

	if _, exists := v.mountpoints[req.Name]; exists {
		slog.Info("Volume already exists", slog.String("name", req.Name))
		return &volume.MountResponse{
			Mountpoint: mountpoint,
		}, nil
	}

	if err := mountTag(req.Name, mountpoint); err != nil {
		slog.Error("Error mounting tag", slog.String("tag", req.Name), slog.String("error", err.Error()))
		return nil, err
	}

	v.mountpoints[req.Name] = struct{}{}

	return &volume.MountResponse{
		Mountpoint: mountpoint,
	}, nil
}

// Path implements volume.Driver.
func (v virtiofsDriver) Path(req *volume.PathRequest) (*volume.PathResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	mountpoint := v.buildMountpoint(req.Name)

	return &volume.PathResponse{
		Mountpoint: mountpoint,
	}, nil
}

// Remove implements volume.Driver.
func (v virtiofsDriver) Remove(req *volume.RemoveRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	// We will never delete the virtiofs tag itself as it's managed by the hypervisor/host
	// So just pretend we did
	slog.Info("Removing volume (fake)", slog.String("name", req.Name))
	return nil
}

// Unmount implements volume.Driver.
func (v virtiofsDriver) Unmount(req *volume.UnmountRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Unmounting volume", slog.String("name", req.Name))

	if _, exists := v.mountpoints[req.Name]; !exists {
		slog.Info("Volume does not exist", slog.String("name", req.Name))
		return nil
	}

	if err := unmount(req.Name); err != nil {
		slog.Error("Error unmounting tag", slog.String("tag", req.Name), slog.String("error", err.Error()))
		return err
	}

	delete(v.mountpoints, req.Name)

	return nil
}
