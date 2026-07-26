package auth

import (
	"context"
	"errors"
	"log"
	"project-crud/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func (s *Service) Register(ctx context.Context, user *UserCred) (string, error) {
	_, exist, err := s.repo.CheckExist(ctx, user.Email)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}
	if exist {
		return "", errors.New("user already exist")
	}

	hash, err := user.HashPassword()
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	user.Pass = hash
	userId, err := s.repo.RegisterUser(ctx, user)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}
	user.UserId = userId

	tokenJWT, err := user.NewJWT()
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}

	return tokenJWT, nil
}

func (r *UserCred) HashPassword() (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(r.Pass), 8)
	if err != nil {
		log.Println(err.Error())
		return "", models.ErrInternal
	}
	return string(bytes), nil
}
