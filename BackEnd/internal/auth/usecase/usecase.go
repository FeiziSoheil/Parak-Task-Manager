package usecase

import (
	"strings"

	"golang.org/x/crypto/bcrypt"

	"geo-task-manager/internal/auth/dto"
	"geo-task-manager/internal/domain"
	"geo-task-manager/pkg/token"
)

type Usecase struct {
	users domain.UserRepository
	token *token.Service
}

func New(users domain.UserRepository, tokenSvc *token.Service) *Usecase {
	return &Usecase{users: users, token: tokenSvc}
}

func (uc *Usecase) Login(req dto.LoginRequest) (string, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := uc.users.GetByEmail(email)
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", domain.ErrInvalidCredentials
	}
	return uc.token.Generate(user.ID, user.Email, user.Role)
}
