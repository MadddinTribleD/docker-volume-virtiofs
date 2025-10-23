package utils

import "errors"

var (
	ErrFailedToMount = errors.New("failed to mount virtiofs volume (check if the tag exists on the host system)")
)
