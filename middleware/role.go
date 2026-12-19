package middleware

import (
	"github.com/idealana/go-project-management/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func RoleMiddleware(requireRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user := c.Locals("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		role := claims["role"].(string)

		if role != requireRole {
			return utils.Forbidden(ctx, "Forbidden - Insufficient role", "Forbidden")
		}
		return c.Next()
	}
}

func RoleMiddlewareWithException(requireRole string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		publicId := c.Params("id")
		user := c.Locals("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		role := claims["role"].(string)
		pubIDToken := claims["pub_id"].(string)

		if (role != requireRole) && (publicId != pubIDToken) {
			return utils.Forbidden(ctx, "You cannot access this resource", "Forbidden")
		}
		return c.Next()
	}
}
