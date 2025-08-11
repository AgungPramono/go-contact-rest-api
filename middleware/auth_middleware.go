package middleware

import (
	"go-contact-rest-api/helper/util"
	"go-contact-rest-api/service"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"

	"github.com/gofiber/fiber/v2"
)

func NewAuth(userService *service.UserService, tokenUtil *util.TokenUtil) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		userRequest := request.VerifyUserRequest{Token: ctx.Get("Authorization", "NOT_FOUND")}
		userService.Log.Debugf("Authorization: %v", userRequest.Token)

		//token := ctx.Get("X-API-TOKEN")
		//if token == "" {
		//	return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		//		"message": "Unauthorized: missing token",
		//	})
		//}

		//user, err := userService.Verify(ctx.UserContext(), &userRequest)
		//if err != nil {
		//	userService.Log.Errorf("Failed find user by token: %+v", err)
		//	return fiber.ErrUnauthorized
		//}

		auth, err := tokenUtil.ParseToken(userRequest.Token)
		if err != nil {
			userService.Log.WithError(err).Error("Failed to parse token: %+v", err)
			return fiber.ErrUnauthorized
		}

		//if user.TokenExpiredAt < time.Now().Unix() {
		//	userService.Log.Errorf("Token expired: %+v", err)
		//	return fiber.ErrUnauthorized
		//}

		userService.Log.Debugf("User: %+v", auth.Username)
		ctx.Locals("user", auth)
		return ctx.Next()
	}
}

func GetUser(ctx *fiber.Ctx) *response.Auth {
	return ctx.Locals("user").(*response.Auth)
}
