package auth

import (
	"context"
)

// Должны написать интерфейс, в котором перечислены все методы, нужные для auth от db
// Нельзя, чтобы auth знал о pool

// в бд нужно создать структуру, которая содержит pool и реализует методы, описанные в auth.
// То есть auth задает планку db, диктует возможности
// Также в db сделать инициализацию структуры

// Возможно создать структуру в auth, чтобы все соединить через аргументы функций

// auth + db Контракт с БД
type UserLaunch interface {
	CheckExist(ctx context.Context, email string) (int, bool, error)
	BackLogginPassHash(ctx context.Context, email string) (string, error)
	RegisterUser(ctx context.Context, user *UserCred) (int, error)
}

type UserCred struct {
	Email  string
	Pass   string
	UserId int
}

type Service struct {
	repo UserLaunch
}

func NewService(repo UserLaunch) *Service {
	return &Service{repo: repo}
}
