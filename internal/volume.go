package internal

type VolumeInfo struct {
	Tag          *TagInfo
	Name         string
	Mounted      bool
	MountedTimes int
}

func NewVolumeInfo(name string, tag *TagInfo) *VolumeInfo {
	return &VolumeInfo{
		Tag:          tag,
		Name:         name,
		Mounted:      false,
		MountedTimes: 0,
	}
}
