package usecase

import (
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/pagination"
	"geo-task-manager/internal/user/dto"
)

type Usecase struct {
	repo domain.UserRepository
}

func New(repo domain.UserRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (uc *Usecase) Create(actor domain.Actor, req dto.CreateUserRequest) (*domain.User, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	role := domain.Role(strings.ToUpper(req.Role))
	if !role.IsValid() {
		return nil, domain.ErrInvalidRole
	}
	loc := domain.NewGeoLocation(req.Longitude, req.Latitude)
	if !loc.IsValid() {
		return nil, domain.ErrInvalidLocation
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		FullName:     req.FullName,
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		PasswordHash: string(hash),
		Role:         role,
		Province:     strings.TrimSpace(req.Province),
		City:         strings.TrimSpace(req.City),
		Location:     loc,
	}
	if err := uc.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *Usecase) Update(actor domain.Actor, id string, req dto.UpdateUserRequest) (*domain.User, error) {
	if actor.UserID != id {
		if err := actor.RequireAdmin(); err != nil {
			return nil, err
		}
	}
	user, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.FullName != nil {
		user.FullName = *req.FullName
	}
	if req.Province != nil {
		user.Province = strings.TrimSpace(*req.Province)
	}
	if req.City != nil {
		user.City = strings.TrimSpace(*req.City)
	}
	if req.Longitude != nil && req.Latitude != nil {
		loc := domain.NewGeoLocation(*req.Longitude, *req.Latitude)
		if !loc.IsValid() {
			return nil, domain.ErrInvalidLocation
		}
		user.Location = loc
	}
	if req.Password != nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = string(hash)
	}
	user.UpdatedAt = time.Now()
	if err := uc.repo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *Usecase) Delete(actor domain.Actor, id string) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	return uc.repo.Delete(id)
}

func (uc *Usecase) GetByID(actor domain.Actor, id string) (*domain.User, error) {
	if actor.UserID != id {
		if err := actor.RequireAdmin(); err != nil {
			return nil, err
		}
	}
	return uc.repo.GetByID(id)
}

func (uc *Usecase) List(actor domain.Actor, q dto.ListUsersQuery) ([]domain.User, pagination.Meta, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, pagination.Meta{}, err
	}
	var role *domain.Role
	if q.Role != "" {
		r := domain.Role(strings.ToUpper(q.Role))
		if !r.IsValid() {
			return nil, pagination.Meta{}, domain.ErrInvalidRole
		}
		role = &r
	}
	params := pagination.Params{Page: q.Page, Limit: q.Limit}
	params.Normalize()
	users, total, err := uc.repo.List(domain.UserListFilter{
		Role:     role,
		Province: strings.TrimSpace(q.Province),
		City:     strings.TrimSpace(q.City),
		Page:     params.Page,
		Limit:    params.Limit,
	})
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return users, pagination.NewMeta(params.Page, params.Limit, total), nil
}
