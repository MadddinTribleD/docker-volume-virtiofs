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
	mounter virtiofs.Mounter
	root    string

	tags    map[string]*TagInfo
	volumes map[string]*VolumeInfo

	mutex *sync.Mutex
}

func NewDriver(root string) (*virtiofsDriver, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &virtiofsDriver{
		root:    root,
		tags:    map[string]*TagInfo{},
		mounter: virtiofs.NewMounter(),
		volumes: map[string]*VolumeInfo{},
		mutex:   &sync.Mutex{},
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

func (v *virtiofsDriver) tempMount(tag *TagInfo) (ok bool, err error) {
	slog.Info("Tempmount: mounting tag temporarily", slog.String("tag.Name", tag.Name))

	if err = v.mounter.Mount(tag.Name, tag.MountPath); err != nil {
		slog.Error("Tempmount: failed to mount virtiofs volume", slog.String("tag.Name", tag.Name), slog.Any("err", err))
		ok = false
		return
	}

	defer func() {
		slog.Info("Tempmount: unmounting tag after temporary mount", slog.String("tag.Name", tag.Name))
		if err := v.mounter.Unmount(tag.Name); err != nil {
			slog.Error("Tempmount: failed to unmount virtiofs volume after temporary mount", slog.String("tag.Name", tag.Name), slog.Any("err", err))
			ok = false
			return
		}

		tag.Mounted = false
		ok = true
	}()

	tag.Mounted = true
	ok = true

	return
}

func (v *virtiofsDriver) volumeFromRequest(req *volume.CreateRequest) (*VolumeInfo, error) {
	vol, exists := v.volumes[req.Name]
	if exists {
		return vol, nil
	}

	tagName := req.Name

	if req.Options != nil && req.Options["tag"] != "" {
		tagName = req.Options["tag"]
	}

	tag, tagExists := v.tags[tagName]
	if !tagExists {
		tag = NewTagInfo(tagName, v.root)

		ok, err := v.tempMount(tag)
		if err != nil || !ok {
			return nil, err
		}

		// Only store the tag if mounting was successful => we know virtiofs knows this tag
		v.tags[tagName] = tag
	}

	volInfo := NewVolumeInfo(req.Name, tag)
	v.volumes[req.Name] = volInfo

	return volInfo, nil
}

// Create implements volume.Driver.
func (v *virtiofsDriver) Create(req *volume.CreateRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Create: creating volume", slog.String("name", req.Name))

	vol, err := v.volumeFromRequest(req)
	if err != nil {
		return err
	}

	slog.Info("Create: volume created successfully", slog.String("name", vol.Name), slog.String("tag.name", vol.Tag.Name))

	return nil
}

// Get implements volume.Driver.
func (v *virtiofsDriver) Get(req *volume.GetRequest) (*volume.GetResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("Get: getting volume", slog.String("name", req.Name))

	vol, exists := v.volumes[req.Name]
	if !exists {
		slog.Error("Get: volume does not exist", slog.String("name", req.Name))
		return nil, fmt.Errorf("volume %s does not exist", req.Name)
	}

	return &volume.GetResponse{
		Volume: &volume.Volume{
			Name:       vol.Name,
			Mountpoint: vol.Tag.MountPath,
		},
	}, nil
}

// List implements volume.Driver.
func (v *virtiofsDriver) List() (*volume.ListResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	slog.Info("List: listing volumes")

	result := make([]*volume.Volume, 0, len(v.volumes))

	for name, vol := range v.volumes {

		result = append(result, &volume.Volume{
			Name:       name,
			Mountpoint: vol.Tag.MountPath,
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

	vol, exists := v.volumes[req.Name]
	if !exists {
		slog.Error("Mount: volume does not exist", slog.String("name", req.Name))
		return nil, fmt.Errorf("volume %s does not exist", req.Name)
	}

	if vol.Mounted {
		slog.Info("Mount: volume already mounted", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
		vol.MountedTimes++
		vol.Tag.MountedTimes++
		return &volume.MountResponse{
			Mountpoint: vol.Tag.MountPath,
		}, nil
	}

	if vol.Tag.Mounted {
		slog.Info("Mount: tag already mounted", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
		vol.Tag.MountedTimes++
		vol.Mounted = true
		vol.MountedTimes = 1

		return &volume.MountResponse{
			Mountpoint: vol.Tag.MountPath,
		}, nil
	}

	if err := v.mounter.Mount(vol.Tag.Name, vol.Tag.MountPath); err != nil {
		slog.Error("Mount: failed to mount virtiofs volume", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name), slog.Any("err", err))
		return nil, err
	}

	vol.Tag.Mounted = true
	vol.Tag.MountedTimes++
	vol.Mounted = true
	vol.MountedTimes++

	slog.Info("Mount: volume mounted successfully", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
	return &volume.MountResponse{
		Mountpoint: vol.Tag.MountPath,
	}, nil
}

// Path implements volume.Driver.
func (v *virtiofsDriver) Path(req *volume.PathRequest) (*volume.PathResponse, error) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	vol, exists := v.volumes[req.Name]
	if !exists {
		slog.Error("Path: volume does not exist", slog.String("name", req.Name))
		return nil, fmt.Errorf("volume %s does not exist", req.Name)
	}

	return &volume.PathResponse{
		Mountpoint: vol.Tag.MountPath,
	}, nil
}

// Remove implements volume.Driver.
func (v *virtiofsDriver) Remove(req *volume.RemoveRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	delete(v.volumes, req.Name)

	slog.Info("Removing: removing volume", slog.String("name", req.Name))

	return nil
}

// Unmount implements volume.Driver.
func (v *virtiofsDriver) Unmount(req *volume.UnmountRequest) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	vol, exists := v.volumes[req.Name]
	if !exists {
		slog.Info("Umount: volume does not exist", slog.String("name", req.Name))
		return nil
	}

	vol.MountedTimes--
	vol.Tag.MountedTimes--

	if vol.MountedTimes == 0 {
		slog.Info("Umount: volume not mounted anymore", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
		vol.Mounted = false
	}

	if vol.Tag.MountedTimes == 0 {
		slog.Info("Umount: tag not used anymore, unmounting", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
		if err := v.mounter.Unmount(vol.Tag.Name); err != nil {
			slog.Error("Umount: failed to unmount virtiofs volume", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name), slog.Any("err", err))
			return err
		}
		vol.Tag.Mounted = false
	}

	slog.Info("Umount: volume unmounted successfully", slog.String("name", req.Name), slog.String("tag.name", vol.Tag.Name))
	return nil
}
