package response

import (
	"errors"
	"log"

	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func HandleDomainError(c *fiber.Ctx, err error) error {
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
		log.Printf("unhandled domain error: %v", err)
		return Internal(c, "The request could not be completed.")
	}
}
