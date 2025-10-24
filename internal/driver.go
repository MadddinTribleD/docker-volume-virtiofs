package internal

import (
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/docker/go-plugins-helpers/volume"
	"github.com/madddintribled/docker-volume-virtiofs/internal/virtiofs"
)

var _ volume.Driver = &virtiofsDriver{}

type virtiofsDriver struct {
	root string

	tags map[string]TagInfo

	mutex *sync.Mutex
}

func NewDriver(root string) (*virtiofsDriver, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &virtiofsDriver{
		root:  root,
		tags:  map[string]TagInfo{},
		mutex: &sync.Mutex{},
	}, nil
}

// Capabilities implements volume.Driver.
func (v *virtiofsDriver) Capabilities() *volume.CapabilitiesResponse {
	return &volume.CapabilitiesResponse{
		Capabilities: volume.Capability{
			// For scope details, see:
			// https://docs.docker.com/engine/extend/plugins_volume/#volumedrivercapabilities
			Scope: "local",
		},
	}
}

func (v *virtiofsDriver) tempMount(name string) error {
	slog.Info("Tempmount: mounting tag temporarily", slog.String("name", name))

	tag := NewTagInfo(name, v.root)

	if err := virtiofs.Mount(name, tag.MountPath); err != nil {
		slog.Error("Tempmount: failed to mount virtiofs volume", slog.String("tag", name), slog.Any("err", err))
		return err
	}

	defer func() {
		slog.Info("Tempmount: unmounting tag after temporary mount", slog.String("tag", name))
		if err := virtiofs.Unmount(name); err != nil {
			slog.Error("Tempmount: failed to unmount virtiofs volume after temporary mount", slog.String("tag", name), slog.Any("err", err))
		}

		tag.Mounted = false
		v.tags[name] = tag
	}()

	tag.Mounted = true
	v.tags[name] = tag

	return nil
}

// Create implements volume.Driver.
func (v *virtiofsDriver) Create(req *volume.CreateRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Create: creating volume", slog.String("name", req.Name))

	tag, exists := v.tags[req.Name]

	// if does not exist or is not mounted, mount it temporarily
	if !exists || !tag.Mounted {
		tag = NewTagInfo(req.Name, v.root)

		if err := v.tempMount(req.Name); err != nil {
			slog.Error("Create: failed to temporarily mount virtiofs volume", slog.String("tag", req.Name), slog.Any("err", err))
			return err
		}

		return nil
	}

	slog.Info("Create: volume already exists", slog.String("name", req.Name))
	return nil
}

// Get implements volume.Driver.
func (v *virtiofsDriver) Get(req *volume.GetRequest) (*volume.GetResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Get: getting volume", slog.String("name", req.Name))

	tag, exists := v.tags[req.Name]
	if !exists || !tag.Mounted {
		tag = NewTagInfo(req.Name, v.root)

		if err := v.tempMount(req.Name); err != nil {
			slog.Error("Create: failed to temporarily mount virtiofs volume", slog.String("tag", req.Name), slog.Any("err", err))
			return nil, err
		}
	}

	slog.Info("Get: volume retrieved successfully", slog.String("name", req.Name))
	return &volume.GetResponse{
		Volume: &volume.Volume{
			Name:       req.Name,
			Mountpoint: tag.MountPath,
		},
	}, nil
}

// List implements volume.Driver.
func (v *virtiofsDriver) List() (*volume.ListResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("List: listing volumes")

	result := make([]*volume.Volume, 0, len(v.tags))

	for name, tag := range v.tags {
		result = append(result, &volume.Volume{
			Name:       name,
			Mountpoint: tag.MountPath,
		})
	}

	slog.Info("List: volumes listed successfully", slog.Int("count", len(result)))
	return &volume.ListResponse{
		Volumes: result,
	}, nil
}

// Mount implements volume.Driver.
func (v *virtiofsDriver) Mount(req *volume.MountRequest) (*volume.MountResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Mount: mounting volume", slog.String("name", req.Name))

	tag, exists := v.tags[req.Name]
	if !exists {
		tag = NewTagInfo(req.Name, v.root)
	}

	if !tag.Mounted {
		if err := virtiofs.Mount(req.Name, tag.MountPath); err != nil {
			slog.Error("Mount: failed to mount virtiofs volume", slog.String("tag", req.Name), slog.Any("err", err))
			return nil, err
		}

		tag.Mounted = true
		v.tags[req.Name] = tag
	} else {
		slog.Info("Mount: volume already mounted", slog.String("name", req.Name))
	}

	slog.Info("Mount: volume mounted successfully", slog.String("name", req.Name), slog.String("mountpoint", tag.MountPath))
	return &volume.MountResponse{
		Mountpoint: tag.MountPath,
	}, nil
}

// Path implements volume.Driver.
func (v *virtiofsDriver) Path(req *volume.PathRequest) (*volume.PathResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Path: getting path for volume", slog.String("name", req.Name))

	tag := NewTagInfo(req.Name, v.root)

	slog.Info("Path: volume path retrieved successfully", slog.String("name", req.Name), slog.String("mountpoint", tag.MountPath))
	return &volume.PathResponse{
		Mountpoint: tag.MountPath,
	}, nil
}

// Remove implements volume.Driver.
func (v *virtiofsDriver) Remove(req *volume.RemoveRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Removing: removing volume", slog.String("name", req.Name))

	return nil
}

// Unmount implements volume.Driver.
func (v *virtiofsDriver) Unmount(req *volume.UnmountRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Umount: unmounting volume", slog.String("name", req.Name))

	tag, exists := v.tags[req.Name]
	if !exists {
		slog.Info("Umount: volume does not exist", slog.String("name", req.Name))
		return nil
	}

	if !tag.Mounted {
		slog.Info("Umount: volume is not mounted", slog.String("name", req.Name))
		return nil
	}
	if err := virtiofs.Unmount(tag.MountPath); err != nil {
		slog.Error("Umount: failed to unmount virtiofs volume", slog.String("tag", req.Name), slog.Any("err", err))
		return err
	}

	tag.Mounted = false
	v.tags[req.Name] = tag

	slog.Info("Umount: volume unmounted successfully", slog.String("name", req.Name))
	return nil
}
