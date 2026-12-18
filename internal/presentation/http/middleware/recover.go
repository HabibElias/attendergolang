package middleware

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"

	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

// PanicRecorder reports recovered panics (system event + alert).
type PanicRecorder func(ctx context.Context, path string, err error)

// Recover returns a generic 500; the stack trace stays in server logs only.
func Recover(record PanicRecorder) fiber.Handler {
	return func(c *fiber.Ctx) (ret error) {
		defer func() {
			if r := recover(); r != nil {
				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("panic: %v", r)
				}
				log.Printf("panic recovered on %s %s: %v\n%s", c.Method(), c.Path(), err, debug.Stack())
				if record != nil {
					record(c.Context(), c.Path(), err)
				}
				ret = response.Internal(c, "Internal server error")
			}
		}()
		return c.Next()
	}
}
