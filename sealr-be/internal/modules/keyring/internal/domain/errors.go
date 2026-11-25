package domain

import "errors"

var (
	// ErrInvalidMasterKey is returned for malformed master key text.
	ErrInvalidMasterKey = errors.New("invalid master key")
	// ErrWrongMasterKey is returned when a well-formed key does not unwrap the root key.
	ErrWrongMasterKey = errors.New("master key does not match the one this deployment was initialised with")
	// ErrNotInitialized is returned when no keyring has been created yet.
	ErrNotInitialized = errors.New("keyring is not initialised")
	// ErrAlreadyInitialized is returned when creating a keyring that exists.
	ErrAlreadyInitialized = errors.New("keyring is already initialised")
	// ErrUnsupportedKeyring is returned for a stored keyring this build cannot read.
	ErrUnsupportedKeyring = errors.New("unsupported keyring format")
)
