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

	tags    map[string]TagInfo
	volumes map[string][]VolumeInfo

	mutex *sync.Mutex
}

func NewDriver(root string) (*virtiofsDriver, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &virtiofsDriver{
		root:    root,
		tags:    map[string]TagInfo{},
		volumes: map[string][]VolumeInfo{},
		mutex:   &sync.Mutex{},
	}, nil
}

func (v *virtiofsDriver) findVolumeByName(name string) (*VolumeInfo, bool) {
	for _, volumes := range v.volumes {
		for _, vol := range volumes {
			if vol.Name == name {
				return &vol, true
			}
		}
	}
	return nil, false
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

// Create implements volume.Driver.
func (v *virtiofsDriver) Create(req *volume.CreateRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Create: creating volume", slog.String("name", req.Name))

	vol, err := parseVolumeName(req.Name)
	if err != nil {
		slog.Error("Create: failed to parse volume name", slog.String("name", req.Name), slog.Any("err", err))
		return err
	}

	tag, exists := v.tags[vol.Tag]
	if !exists {
		tag = NewTagInfo(vol.Tag, v.root)
	}

	if !tag.Mounted {
		if err := virtiofs.Mount(vol.Tag, tag.MountPath); err != nil {
			slog.Error("Create: failed to mount virtiofs volume", slog.String("tag", vol.Tag), slog.Any("err", err))
			return err
		}

		defer func() {
			slog.Info("Create: unmounting virtiofs volume after creation", slog.String("tag", vol.Tag))
			if err := virtiofs.Unmount(vol.Tag); err != nil {
				slog.Error("Create: failed to unmount virtiofs volume after creation", slog.String("tag", vol.Tag), slog.Any("err", err))
			}

			tag.Mounted = false
			v.tags[vol.Tag] = tag
		}()

		tag.Mounted = true
		v.tags[vol.Tag] = tag
	}

	if err := os.MkdirAll(vol.Mountpoint(v.root), virtiofs.DefaultFolderPermission); err != nil {
		slog.Error("Create: failed to create mountpoint directory", slog.String("mountpoint", vol.Mountpoint(v.root)), slog.Any("err", err))
		return fmt.Errorf("failed to create mountpoint directory: %w", err)
	}

	slog.Info("Create: volume created successfully", slog.String("name", req.Name))
	return nil
}

// Get implements volume.Driver.
func (v *virtiofsDriver) Get(req *volume.GetRequest) (*volume.GetResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Get: getting volume", slog.String("name", req.Name))

	vol, err := parseVolumeName(req.Name)
	if err != nil {
		slog.Error("Get: failed to parse volume name", slog.String("name", req.Name), slog.Any("err", err))
		return nil, err
	}

	tag, exists := v.tags[vol.Tag]
	if !exists {
		slog.Error("Get: tag for volume not found", slog.String("tag", vol.Tag))
		return nil, fmt.Errorf("tag for volume not found: %s", vol.Tag)
	}

	if !tag.Mounted {
		err = virtiofs.Mount(vol.Tag, tag.MountPath)
		if err != nil {
			slog.Error("Get: failed to mount virtiofs volume", slog.String("tag", vol.Tag), slog.Any("err", err))
			return nil, err
		}

		tag.Mounted = true
		v.tags[vol.Tag] = tag
	}

	if _, err := os.Stat(vol.Mountpoint(v.root)); os.IsNotExist(err) {
		slog.Error("Get: mountpoint does not exist", slog.String("mountpoint", vol.Mountpoint(v.root)))
		return nil, fmt.Errorf("mountpoint does not exist: %s", vol.Mountpoint(v.root))
	}

	slog.Info("Get: volume retrieved successfully", slog.String("name", req.Name))
	return &volume.GetResponse{
		Volume: &volume.Volume{
			Name:       req.Name,
			Mountpoint: vol.Mountpoint(v.root),
		},
	}, nil
}

// List implements volume.Driver.
func (v *virtiofsDriver) List() (*volume.ListResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("List: listing volumes")

	result := make([]*volume.Volume, 0)

	for _, volumes := range v.volumes {
		for _, vol := range volumes {
			result = append(result, &volume.Volume{
				Name:       vol.Name,
				Mountpoint: vol.Mountpoint(v.root),
			})
		}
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

	vol, err := parseVolumeName(req.Name)
	if err != nil {
		slog.Error("Mount: failed to parse volume name", slog.String("name", req.Name), slog.Any("err", err))
		return nil, err
	}

	tag, exists := v.tags[vol.Tag]
	if !exists {
		tag = NewTagInfo(vol.Tag, v.root)

		if err := virtiofs.Mount(vol.Tag, tag.MountPath); err != nil {
			slog.Error("Mount: failed to mount virtiofs volume", slog.String("tag", vol.Tag), slog.Any("err", err))
			return nil, err
		}

		tag.Mounted = true
		v.tags[vol.Tag] = tag
	}

	mountpoint := vol.Mountpoint(v.root)

	if err := os.MkdirAll(mountpoint, virtiofs.DefaultFolderPermission); err != nil {
		slog.Error("Mount: failed to create mountpoint directory", slog.String("mountpoint", mountpoint), slog.Any("err", err))
		return nil, fmt.Errorf("failed to create mountpoint directory: %w", err)
	}

	v.volumes[vol.Tag] = append(v.volumes[vol.Tag], vol)

	slog.Info("Mount: volume mounted successfully", slog.String("name", req.Name), slog.String("mountpoint", mountpoint))
	return &volume.MountResponse{
		Mountpoint: mountpoint,
	}, nil
}

// Path implements volume.Driver.
func (v *virtiofsDriver) Path(req *volume.PathRequest) (*volume.PathResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Path: getting path for volume", slog.String("name", req.Name))

	vol, err := parseVolumeName(req.Name)
	if err != nil {
		slog.Error("Path: failed to parse volume name", slog.String("name", req.Name), slog.Any("err", err))
		return nil, err
	}

	_, exists := v.findVolumeByName(vol.Name)
	if !exists {
		slog.Error("Path: volume not found", slog.String("name", req.Name))
		return nil, fmt.Errorf("volume not found: %s", req.Name)
	}

	mountpoint := vol.Mountpoint(v.root)

	slog.Info("Path: volume path retrieved successfully", slog.String("name", req.Name), slog.String("mountpoint", mountpoint))
	return &volume.PathResponse{
		Mountpoint: mountpoint,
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

	_, err := parseVolumeName(req.Name)
	if err != nil {
		slog.Error("Umount: failed to parse volume name", slog.String("name", req.Name), slog.Any("err", err))
		return err
	}

	vol, exists := v.findVolumeByName(req.Name)
	if !exists {
		slog.Error("Umount: volume not found", slog.String("name", req.Name))
		return fmt.Errorf("volume not found: %s", req.Name)
	}

	volumes := v.volumes[vol.Tag]
	for i, v := range volumes {
		if v.Name == req.Name {
			// Remove volume from slice
			volumes = append(volumes[:i], volumes[i+1:]...)
			break
		}
	}

	// Tag is no longer used, unmount it
	if len(volumes) == 0 {
		delete(v.volumes, vol.Tag)

		mount, exists := v.tags[vol.Tag]
		if !exists {
			slog.Error("Umount: tag info not found", slog.String("tag", vol.Tag))
			return fmt.Errorf("tag info not found: %s", vol.Tag)
		}

		if !mount.Mounted {
			slog.Info("Umount: volume is not mounted", slog.String("name", req.Name))
			return nil
		}

		if err := virtiofs.Unmount(vol.Tag); err != nil {
			slog.Error("Umount: error unmounting tag", slog.String("tag", vol.Tag), slog.String("error", err.Error()))
			return err
		}

		mount.Mounted = false
		v.tags[vol.Tag] = mount
	}

	slog.Info("Umount: volume unmounted successfully", slog.String("name", req.Name))
	return nil
}
