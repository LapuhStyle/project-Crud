package auth

import (
	"context"
	"errors"
	"log"
	"project-crud/internal/models"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func checkPassHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		log.Println(err.Error())
		return false
	}
	return true
}

func (s *Service) LogginBackToken(ctx context.Context, user *UserCred) (string, error) {
	userId, exist, err := s.repo.CheckExist(ctx, user.Email)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	if !exist {
		return "", errors.New("user does not exist yet")
	}

	passHash, err := s.repo.BackLogginPassHash(ctx, user.Email)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	compare := checkPassHash(user.Pass, passHash)
	if !compare {
		return "", errors.New("incorrect password, decline")
	}
	user.UserId = userId

	tokenJWT, err := user.NewJWT()
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	return tokenJWT, nil
}

func CheckAuthToken(token string) (int, string, string, time.Time, bool, error) {
	authToken := strings.TrimPrefix(token, "Bearer ")
	userId, email, expireTime, valid, err := ValidateJWT(authToken)
	if err != nil {
		log.Println(err.Error())
		return 0, "", "", time.Time{}, false, err
	}
	if !valid {
		return 0, "", "", time.Time{}, valid, nil
	}

	return userId, email, authToken, expireTime, valid, nil
}
