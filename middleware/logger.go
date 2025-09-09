package middleware

import (
	"github.com/gofiber/fiber/v2"
	"log"
	"time"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		stop := time.Now()

		log.Printf("%s %s - %v", c.Method(), c.OriginalURL(), stop.Sub(start))
		return err
	}
}
