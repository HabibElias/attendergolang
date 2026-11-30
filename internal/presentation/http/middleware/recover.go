package middleware

import (
	"fmt"
	"log"

	"github.com/HabibElias/attendergolang/internal/presentation/response"
	"github.com/gofiber/fiber/v2"
)

func Recover() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				var err error
				if panicErr, ok := r.(error); ok {
					err = panicErr
				} else {
					err = fmt.Errorf("panic: %v", r)
				}
				log.Printf("panic recovered: %v", err)
				_ = response.Internal(c, "Internal server error")
			}
		}()
		return c.Next()
	}
}
