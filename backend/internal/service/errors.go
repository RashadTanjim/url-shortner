package service

import "errors"

var (
	ErrURLExpired  = errors.New("url expired")
	ErrURLInactive = errors.New("url inactive")
)
