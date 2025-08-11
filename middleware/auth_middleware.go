package middleware

import (
	"go-contact-rest-api/service"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"
	"time"

	"github.com/gofiber/fiber/v2"
)

func NewAuth(userService *service.UserService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		userRequest := request.VerifyUserRequest{Token: ctx.Get("Authorization", "NOT_FOUND")}
		userService.Log.Debugf("Authorization: %v", userRequest.Token)

		//token := ctx.Get("X-API-TOKEN")
		//if token == "" {
		//	return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		//		"message": "Unauthorized: missing token",
		//	})
		//}

		user, err := userService.Verify(ctx.UserContext(), &userRequest)
		if err != nil {
			userService.Log.Errorf("Failed find user by token: %+v", err)
			return fiber.ErrUnauthorized
		}

		if user.TokenExpiredAt < time.Now().Unix() {
			userService.Log.Errorf("Token expired: %+v", err)
			return fiber.ErrUnauthorized
		}

		userService.Log.Debugf("User: %+v", user.Id)
		ctx.Locals("user", user)
		return ctx.Next()
	}
}

func GetUser(ctx *fiber.Ctx) *response.Auth {
	return ctx.Locals("user").(*response.Auth)
}
