package internal

import (
	"errors"
	"path"
	"testing"

	"github.com/docker/go-plugins-helpers/volume"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const root = "/tmp/test-docker-volume-virtiofs"

var (
	ErrTagNotFound = errors.New("tag not found")
)

type testMounter struct {
	knownTags map[string]struct{}
}

func (m *testMounter) Mount(tag, mountpoint string) error {
	if _, ok := m.knownTags[tag]; !ok {
		return ErrTagNotFound
	}

	return nil
}

func (m *testMounter) Unmount(tag string) error {
	if _, ok := m.knownTags[tag]; !ok {
		return ErrTagNotFound
	}

	return nil
}

func TestCreate(t *testing.T) {
	mounter := &testMounter{
		knownTags: map[string]struct{}{
			"valid-tag": {},
		},
	}

	t.Run("create volume if tag exists", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)

		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})

		assert.NoError(t, err)
		assert.Contains(t, driver.volumes, "my-volume")
		assert.Contains(t, driver.tags, "valid-tag")
		assert.False(t, driver.tags["valid-tag"].Mounted)
	})

	t.Run("fail to create volume if mount does not know the tag", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)

		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "invalid-tag",
			},
		})

		assert.ErrorIs(t, err, ErrTagNotFound)
		assert.NotContains(t, driver.volumes, "my-volume")
		assert.NotContains(t, driver.tags, "invalid-tag")
	})

	t.Run("should reuse existing tag", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)

		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-one",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-two",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		assert.Contains(t, driver.volumes, "volume-one")
		assert.Contains(t, driver.volumes, "volume-two")
		assert.Contains(t, driver.tags, "valid-tag")
	})

	t.Run("should reuse existing volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)

		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		assert.Contains(t, driver.volumes, "my-volume")
		assert.Contains(t, driver.tags, "valid-tag")
	})
}

func TestGet(t *testing.T) {
	driver, err := NewDriver(root)
	require.NoError(t, err)

	driver.mounter = &testMounter{
		knownTags: map[string]struct{}{
			"valid-tag": {},
		},
	}

	err = driver.Create(&volume.CreateRequest{
		Name: "my-volume",
		Options: map[string]string{
			"tag": "valid-tag",
		},
	})
	require.NoError(t, err)

	t.Run("should get existing volume", func(t *testing.T) {
		resp, err := driver.Get(&volume.GetRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		assert.Equal(t, "my-volume", resp.Volume.Name)
	})

	t.Run("should fail to get non-existing volume", func(t *testing.T) {
		_, err := driver.Get(&volume.GetRequest{
			Name: "non-existing-volume",
		})
		assert.Error(t, err)
	})
}

func TestList(t *testing.T) {
	driver, err := NewDriver(root)
	require.NoError(t, err)

	driver.mounter = &testMounter{
		knownTags: map[string]struct{}{
			"tag-one": {},
			"tag-two": {},
		},
	}

	err = driver.Create(&volume.CreateRequest{
		Name: "volume-one",
		Options: map[string]string{
			"tag": "tag-one",
		},
	})
	require.NoError(t, err)

	err = driver.Create(&volume.CreateRequest{
		Name: "volume-two",
		Options: map[string]string{
			"tag": "tag-two",
		},
	})
	require.NoError(t, err)

	t.Run("should list all volumes", func(t *testing.T) {
		resp, err := driver.List()
		assert.NoError(t, err)

		assert.Len(t, resp.Volumes, 2)

		volumeNames := []string{resp.Volumes[0].Name, resp.Volumes[1].Name}
		assert.Contains(t, volumeNames, "volume-one")
		assert.Contains(t, volumeNames, "volume-two")
	})
}

func TestMount(t *testing.T) {
	mounter := &testMounter{
		knownTags: map[string]struct{}{
			"valid-tag": {},
		},
	}

	t.Run("should mount existing volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		mountResp, err := driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		assert.Equal(t, path.Join(root, "valid-tag"), mountResp.Mountpoint)

		assert.Equal(t, 1, driver.volumes["my-volume"].MountedTimes)
		assert.Equal(t, 1, driver.volumes["my-volume"].Tag.MountedTimes)
	})

	t.Run("should remount existing mounted volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		mountResp, err := driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		assert.Equal(t, path.Join(root, "valid-tag"), mountResp.Mountpoint)

		assert.Equal(t, 2, driver.volumes["my-volume"].MountedTimes)
		assert.Equal(t, 2, driver.volumes["my-volume"].Tag.MountedTimes)
	})

	t.Run("should remount existing tag with new volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-one",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-two",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "volume-one",
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "volume-two",
		})
		require.NoError(t, err)

		assert.Equal(t, 1, driver.volumes["volume-two"].MountedTimes)
		assert.Equal(t, 2, driver.volumes["volume-two"].Tag.MountedTimes)
	})

	t.Run("should fail to mount non-existing volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		_, err = driver.Mount(&volume.MountRequest{
			Name: "non-existing-volume",
		})
		assert.Error(t, err)
	})
}

func TestUnmount(t *testing.T) {
	mounter := &testMounter{
		knownTags: map[string]struct{}{
			"valid-tag": {},
		},
	}

	t.Run("should unmount existing mounted volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		err = driver.Unmount(&volume.UnmountRequest{
			Name: "my-volume",
		})

		assert.NoError(t, err)
		assert.Equal(t, 0, driver.volumes["my-volume"].MountedTimes)
		assert.False(t, driver.volumes["my-volume"].Mounted)
		assert.Equal(t, 0, driver.tags["valid-tag"].MountedTimes)
		assert.False(t, driver.volumes["my-volume"].Tag.Mounted)
	})

	t.Run("should keep volume mounted if still mounted", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "my-volume",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		err = driver.Unmount(&volume.UnmountRequest{
			Name: "my-volume",
		})
		require.NoError(t, err)

		assert.Equal(t, 1, driver.volumes["my-volume"].MountedTimes)
		assert.True(t, driver.volumes["my-volume"].Mounted)
		assert.Equal(t, 1, driver.tags["valid-tag"].MountedTimes)
		assert.True(t, driver.volumes["my-volume"].Tag.Mounted)
	})

	t.Run("should keep tag mounted if still used by another volume", func(t *testing.T) {
		driver, err := NewDriver(root)
		require.NoError(t, err)
		driver.mounter = mounter

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-one",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		err = driver.Create(&volume.CreateRequest{
			Name: "volume-two",
			Options: map[string]string{
				"tag": "valid-tag",
			},
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "volume-one",
		})
		require.NoError(t, err)

		_, err = driver.Mount(&volume.MountRequest{
			Name: "volume-two",
		})
		require.NoError(t, err)

		err = driver.Unmount(&volume.UnmountRequest{
			Name: "volume-one",
		})
		require.NoError(t, err)

		assert.Equal(t, 1, driver.tags["valid-tag"].MountedTimes)
		assert.True(t, driver.tags["valid-tag"].Mounted)
		assert.False(t, driver.volumes["volume-one"].Mounted)
		assert.Equal(t, 0, driver.volumes["volume-one"].MountedTimes)
		assert.Equal(t, 1, driver.volumes["volume-two"].MountedTimes)
		assert.True(t, driver.volumes["volume-two"].Mounted)
	})
}
