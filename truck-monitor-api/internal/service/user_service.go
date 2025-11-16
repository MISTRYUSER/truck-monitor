package service

import (
	"context"
	"errors"

	"github.com/MISTRYUSER/truck-monitor-api/internal/data"
	"github.com/MISTRYUSER/truck-monitor-api/internal/data/ent"
	"golang.org/x/crypto/bcrypt"
)

type RegisterParams struct {
	Username        string
	Password        string
	ConfirmPassword string
	Email           *string // 使用指针处理 Optional
	Phone           *string // 使用指针处理 Optional
}

type UserService struct {
	repo *data.UserRepo
}

func NewUserService(repo *data.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) Register(ctx context.Context, params RegisterParams) (*ent.User, error) {
	//1.校验业务
	if params.Password != params.ConfirmPassword {
		return nil, errors.New("Passwords do not match")
	}

	//2.用户名是否存在
	exists, err := s.repo.CheckUsernameExists(ctx, params.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username already exists")
	}
	//3.加密密码
	passWordHash, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	dbParams := data.CreateUserParams{
		Username:     params.Username,
		PasswordHash: string(passWordHash),
		Email:        params.Email,
		Phone:        params.Phone,
	}
	//创建用户
	return s.repo.CreateUser(ctx, dbParams)
}
