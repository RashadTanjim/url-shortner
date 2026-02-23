package service

import "errors"

var (
	ErrURLExpired          = errors.New("url expired")
	ErrURLInactive         = errors.New("url inactive")
	ErrURLPasswordRequired = errors.New("url password required")
	ErrURLPasswordInvalid  = errors.New("url password invalid")
	ErrURLConsumed         = errors.New("url one-time link already consumed")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidAPIKey       = errors.New("invalid api key")
	ErrAPIKeyExpired       = errors.New("api key expired")
	ErrAPIKeyInactive      = errors.New("api key inactive")
	ErrUnsafeURL           = errors.New("destination url blocked by safety policy")
	ErrInvalidSession      = errors.New("invalid session")
	ErrGoogleAuthDisabled  = errors.New("google auth disabled")
	ErrInvalidGoogleToken  = errors.New("invalid google token")
)
