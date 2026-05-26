package machine

import (
	"errors"
)

var (
	ErrScriptFailed            = errors.New("script exited with error code")
	ErrResourcesNotInitialized = errors.New("resources not initialized")
	ErrBalancesNotInitialized  = errors.New("balances not initialized")
	ErrResourceNotFound        = errors.New("resource not found")
)

type ErrInvalidScript struct {
	msg string
}

func (e *ErrInvalidScript) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrInvalidScript) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInvalidScript(f string, args ...any) *ErrInvalidScript {
	_ = "STUB: not implemented"
	return nil
}

type ErrInsufficientFund struct {
	msg string
}

func (e *ErrInsufficientFund) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrInsufficientFund) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInsufficientFund(f string, args ...any) *ErrInsufficientFund {
	_ = "STUB: not implemented"
	return nil
}

func IsInsufficientFundError(err error) bool { _ = "STUB: not implemented"; return false }

type ErrNegativeAmount struct {
	msg string
}

func (e *ErrNegativeAmount) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrNegativeAmount) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrNegativeAmount(f string, args ...any) *ErrNegativeAmount {
	_ = "STUB: not implemented"
	return nil
}

type ErrMissingMetadata struct {
	msg string
}

func (e *ErrMissingMetadata) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrMissingMetadata) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrMissingMetadata(f string, args ...any) *ErrMissingMetadata {
	_ = "STUB: not implemented"
	return nil
}

type ErrInvalidVars struct {
	msg string
}

func (e *ErrInvalidVars) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrInvalidVars) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrInvalidVars(f string, args ...any) *ErrInvalidVars {
	_ = "STUB: not implemented"
	return nil
}

type ErrMetadataOverride struct {
	key string
}

func (e *ErrMetadataOverride) Key() string { _ = "STUB: not implemented"; return "" }

func (e *ErrMetadataOverride) Error() string { _ = "STUB: not implemented"; return "" }

func (e *ErrMetadataOverride) Is(err error) bool { _ = "STUB: not implemented"; return false }

func NewErrMetadataOverride(key string) *ErrMetadataOverride { _ = "STUB: not implemented"; return nil }

func IsMetadataOverride(err error) bool { _ = "STUB: not implemented"; return false }
