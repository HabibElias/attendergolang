package response

import (
	"errors"
	"log"

	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type codedError struct {
	err    error
	status int
	code   string
}

// securityErrors map auth/governance errors to stable, non-sensitive codes.
var securityErrors = []codedError{
	{domain_errors.ErrInvalidToken, fiber.StatusBadRequest, "INVALID_TOKEN"},
	{domain_errors.ErrEmailNotVerified, fiber.StatusForbidden, "EMAIL_NOT_VERIFIED"},
	{domain_errors.ErrAccountLocked, fiber.StatusLocked, "ACCOUNT_LOCKED"},
	{domain_errors.ErrAccountDisabled, fiber.StatusForbidden, "ACCOUNT_DISABLED"},
	{domain_errors.ErrCaptchaFailed, fiber.StatusBadRequest, "CAPTCHA_FAILED"},
	{domain_errors.ErrMFARequired, fiber.StatusForbidden, "MFA_REQUIRED"},
	{domain_errors.ErrInvalidMFACode, fiber.StatusUnauthorized, "INVALID_MFA_CODE"},
	{domain_errors.ErrSeparationOfDuties, fiber.StatusForbidden, "SEPARATION_OF_DUTIES"},
}

func HandleDomainError(c *fiber.Ctx, err error) error {
	for _, ce := range securityErrors {
		if errors.Is(err, ce.err) {
			return ErrorWithCode(c, ce.status, ce.code, ce.err.Error())
		}
	}
	switch {
	case errors.Is(err, domain_errors.ErrInvalidInput):
		var vErr *utils.ValidationError
		if errors.As(err, &vErr) {
			return Validation(c, "Check the highlighted fields.", vErr.Errors)
		}
		return Validation(c, err.Error(), nil)
	case errors.Is(err, domain_errors.ErrInvalidCredentials):
		return Unauthorized(c, "Invalid email or password.")
	case errors.Is(err, domain_errors.ErrUnauthorized):
		return Unauthorized(c, "Authentication is required.")
	case errors.Is(err, domain_errors.ErrForbidden):
		return Forbidden(c, "You do not have permission for this resource.")
	case errors.Is(err, domain_errors.ErrUserNotFound),
		errors.Is(err, domain_errors.ErrClassNotFound),
		errors.Is(err, domain_errors.ErrSessionNotFound),
		errors.Is(err, domain_errors.ErrNotFound):
		return NotFound(c, err.Error())
	case errors.Is(err, domain_errors.ErrUserAlreadyExists),
		errors.Is(err, domain_errors.ErrRoleAlreadyLocked),
		errors.Is(err, domain_errors.ErrDuplicateCheckIn),
		errors.Is(err, domain_errors.ErrSessionClosed),
		errors.Is(err, domain_errors.ErrGeofenceExceeded),
		errors.Is(err, domain_errors.ErrConflict):
		return Conflict(c, err.Error())
	default:
		// Details stay in server logs; clients get a generic message.
		log.Printf("unhandled domain error on %s %s: %v", c.Method(), c.Path(), err)
		return Internal(c, "The request could not be completed.")
	}
}
