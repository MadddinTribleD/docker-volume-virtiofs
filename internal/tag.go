package internal

import (
	"path"
)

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
