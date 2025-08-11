package util

import (
	"context"
	"go-contact-rest-api/web/response"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

type TokenUtil struct {
	SecretKey string
	Redis     *redis.Client
}

func NewTokenUtil(secretKey string, redis *redis.Client) *TokenUtil {
	return &TokenUtil{
		SecretKey: secretKey,
		Redis:     redis,
	}
}

func (t TokenUtil) CreateToken(ctx context.Context, auth *response.Auth) (string, int64, error) {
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

	_, err = t.Redis.SetEx(ctx, jwtToken, auth.Username, time.Hour*24*30).Result()
	if err != nil {
		return "", 0, err
	}

	return jwtToken, expirationTime.UnixMilli(), nil
}

func (t TokenUtil) ParseToken(ctx context.Context, jwtToken string) (*response.Auth, error) {
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(t.SecretKey), nil
	})
	if err != nil {
		return nil, fiber.ErrUnauthorized
	}
	claims := token.Claims.(jwt.MapClaims)

	expired := claims["expired"].(float64)
	if int64(expired) < time.Now().UnixMilli() {
		return nil, err
	}

	result, err := t.Redis.Exists(ctx, jwtToken).Result()
	if err != nil {
		return nil, err
	}

	if result == 0 {
		return nil, fiber.ErrUnauthorized
	}

	username := claims["username"].(string)
	expired = claims["expired"].(float64)

	auth := &response.Auth{
		//Id:             id,
		Username:       username,
		TokenExpiredAt: int64(expired),
	}

	return auth, nil
}
