package internal

import (
	"fmt"
	"path"
	"strings"
)

const (
	NameSeparator = ":"
)

type VolumeInfo struct {
	// The name of the requested volume
	Name string
	// The virtiofs tag
	Tag string
	// Optional subdirectory within the virtiofs share
	Subdir string
}

func parseVolumeName(volumeName string) (VolumeInfo, error) {
	parts := strings.Split(volumeName, NameSeparator)

	switch len(parts) {
	case 1:
		return VolumeInfo{
			Name:   volumeName,
			Tag:    parts[0],
			Subdir: "",
		}, nil
	case 2:
		return VolumeInfo{
			Name:   volumeName,
			Tag:    parts[0],
			Subdir: parts[1],
		}, nil
	default:
		return VolumeInfo{}, fmt.Errorf("invalid volume name: %q", volumeName)
	}
}

func (v VolumeInfo) Mountpoint(root string) string {
	if v.Subdir == "" {
		return path.Join(root, v.Tag)
	} else {
		return path.Join(root, v.Tag, v.Subdir)
	}
}

type TagInfo struct {
	Mounted   bool
	MountPath string
}

func NewTagInfo(tag string, root string) TagInfo {
	return TagInfo{
		Mounted:   false,
		MountPath: path.Join(root, tag),
	}
}
