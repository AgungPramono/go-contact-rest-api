package util

import (
	"go-contact-rest-api/web/response"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type TokenUtil struct {
	SecretKey string
}

func NewTokenUtil(secretKey string) *TokenUtil {
	return &TokenUtil{
		SecretKey: secretKey,
	}
}

func (t TokenUtil) CreateToken(auth *response.Auth) (string, int64, error) {
	expirationTime := time.Now().Add(time.Hour * 24 * 30)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":       auth.Id,
		"username": auth.Username,
		"expired":  expirationTime.UnixMilli(),
	})

	jwtToken, err := token.SignedString([]byte(t.SecretKey))
	if err != nil {
		return "", 0, err
	}
	return jwtToken, expirationTime.UnixMilli(), nil
}

func (t TokenUtil) ParseToken(jwtToken string) (*response.Auth, error) {
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(t.SecretKey), nil
	})
	if err != nil {
		return nil, fiber.ErrUnauthorized
	}
	claims := token.Claims.(jwt.MapClaims)

	expired := claims["expired"].(float64)
	if int64(expired) < time.Now().UnixMilli() {
		return nil, fiber.ErrUnauthorized
	}

	//id := claims["id"].(string)
	username := claims["username"].(string)
	expired = claims["expired"].(float64)

	auth := &response.Auth{
		//Id:             id,
		Username:       username,
		TokenExpiredAt: int64(expired),
	}

	return auth, nil
}
