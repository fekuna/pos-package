package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
)

type JwtCustomClaim struct {
	Payload LoginTokenPayload `json:"payload"`
	jwt.StandardClaims
}

type LoginTokenPayload struct {
	MerchantId string `json:"merchant_id"`
}

func GenerateLoginToken(secretKey string, expireInSec int, data LoginTokenPayload) (*string, error) {
	if secretKey == "" {
		return nil, fmt.Errorf("jwt secret cannot be empty")
	}

	expiresAt := time.Now().Add(time.Duration(expireInSec) * time.Second).Unix()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, &JwtCustomClaim{
		Payload: data,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt,
			IssuedAt:  time.Now().Unix(),
		},
	})

	token, err := t.SignedString([]byte(secretKey))
	if err != nil {
		return nil, err
	}

	return &token, nil
}

func VerifyJwt(tokenString string, secretKey string) (*JwtCustomClaim, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	if secretKey == "" {
		return nil, fmt.Errorf("jwt secret cannot be empty")
	}

	token, err := jwt.ParseWithClaims(tokenString, &JwtCustomClaim{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JwtCustomClaim); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
