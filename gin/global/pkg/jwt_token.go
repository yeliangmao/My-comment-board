package pkg

import (
	"Gin/global/conf"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func BuildToken(id int64, user_name string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": user_name,
		"id":   id,
		"exp":  time.Now().Add(time.Hour * time.Duration(6)).Unix(),
		"iat":  time.Now().Unix(),
	})
	tokenString, err := token.SignedString(conf.AppKey)
	return tokenString, err
}
func ParseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法是否正确
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return conf.AppKey, nil
	})

	if err != nil {
		// 新库的错误处理可能略有不同，但基本逻辑不变
		return nil, fmt.Errorf("token parsing failed: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, fmt.Errorf("invalid token or claims")
	}
}
