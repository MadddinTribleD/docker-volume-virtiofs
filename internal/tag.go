package internal

import (
	"path"
)

type TagInfo struct {
	Name         string
	MountPath    string
	Mounted      bool
	MountedTimes int
}

func NewTagInfo(tag string, root string) *TagInfo {
	return &TagInfo{
		Name:         tag,
		MountPath:    path.Join(root, tag),
		Mounted:      false,
		MountedTimes: 0,
	}
}
