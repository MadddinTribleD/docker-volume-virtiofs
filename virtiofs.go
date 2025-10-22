package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

var (
	ErrTagNotFound = errors.New("virtiofs tag not found")
)

func checkTagExists(tag string) (bool, error) {
	dir, err := os.CreateTemp("", "docker-virtiofs-*")
	if err != nil {
		return false, err
	}

	defer os.RemoveAll(dir.Name())

	if err := mountTag(tag, dir.Name()); err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return false, nil
		}
		return false, err
	}

	if err = unmount(dir.Name()); err != nil {
		return false, err
	}

	return true, nil
}

func mountTag(tag, mountpoint string) error {
	cmd := exec.Command("mount", "-t", "virtiofs", tag, mountpoint)

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// exit code 32 means mount failure => so probably tag not found
			if exitErr.ExitCode() == 32 {
				return ErrTagNotFound
			}
			return fmt.Errorf("failed to mount virtiofs volume: %w", err)
		}
	}

	return nil
}

func unmount(tag string) error {
	cmd := exec.Command("umount", tag)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to unmount virtiofs volume: %w", err)
	}

	return nil
}
