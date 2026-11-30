package domain_errors

import "errors"

var (
	ErrNotFound           = errors.New("record not found")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrInternal           = errors.New("internal server error")
	ErrInvalidInput       = errors.New("invalid input")
	ErrConflict           = errors.New("conflict")
	ErrRoleAlreadyLocked  = errors.New("institutional role is permanently bound and cannot be changed")
	ErrClassNotFound      = errors.New("classroom not found")
	ErrSessionNotFound    = errors.New("attendance session not found")
	ErrSessionClosed      = errors.New("attendance code expired or session is closed")
	ErrDuplicateCheckIn   = errors.New("duplicate check-in rejected for this session")
	ErrGeofenceExceeded   = errors.New("student distance exceeds classroom geofence radius")
)
