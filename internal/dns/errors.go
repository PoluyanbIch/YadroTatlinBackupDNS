package dns

import "errors"

var (
	ErrInvalidIP = errors.New("Invalid IP")
	ErrOpenFile  = errors.New("Failed open file")
)
