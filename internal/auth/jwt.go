package auth

import (
	"errors"
	"log"
	"os"
	"project-crud/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (u *UserCred) NewJWT() (string, error) {
	j := os.Getenv("SECRET_KEY")
	if j == "" {
		return "", errors.New("Нет секретного ключа")
	}
	secret := []byte(j)

	claims := jwt.MapClaims{
		"userId": u.UserId,
		"email":  u.Email,
		"exp":    jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
		"iat":    jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenJWT, err := token.SignedString(secret)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	return tokenJWT, nil
}

func ValidateJWT(tokenS string) (int, string, time.Time, bool, error) {
	j := os.Getenv("SECRET_KEY")
	if j == "" {
		return 0, "", time.Time{}, false, errors.New("no secret key")
	}
	secret := []byte(j)

	token, err := jwt.Parse(tokenS, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("not allowed sign method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return 0, "", time.Time{}, false, errors.New("token expired")
		}
		log.Println(err.Error())
		return 0, "", time.Time{}, false, models.ErrInternal
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, "", time.Time{}, false, errors.New("not valid token")
	}

	userId, ok := claims["userId"].(float64)
	if !ok {
		return 0, "", time.Time{}, false, errors.New("userId not including in token")
	}
	expFloat, ok := claims["exp"].(float64)
	if !ok {
		return 0, "", time.Time{}, false, errors.New("expire info not including in token")
	}
	email, ok := claims["email"].(string)
	if !ok {
		return 0, "", time.Time{}, false, errors.New("userId not including in token")
	}

	expire := time.Unix(int64(expFloat), 0)
	return int(userId), email, expire, true, nil
}
