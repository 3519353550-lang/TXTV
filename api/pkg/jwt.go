package pkg

import (
	"errors"
	"github.com/golang-jwt/jwt/v4"
	"strconv"
	"time"
)

const (
	APP_KEY = "www.topgoer.com"
)

func GenerateAccessToken(userId string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"userId": userId,
		"iat":    now.Unix(),
		"exp":    now.Add(24 * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(APP_KEY))
}

func ParseJwt(tokenString string) (string, error) {

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(APP_KEY), errors.New("解析失败或无效")
	})
	if err != nil {
		return "", errors.New("token 无效或解析失败")
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		uid := claims["userId"].(float64)
		return strconv.Itoa(int(uid)), nil
	} else {
		return "", errors.New("解析失败或无效")

	}

}
