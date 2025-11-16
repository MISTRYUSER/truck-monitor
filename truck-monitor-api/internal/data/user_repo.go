package data 

import (
	"context"

	"github.com/MISTRYUSER/truck-monitor-api/internal/data/ent"
	"github.com/MISTRYUSER/truck-monitor-api/internal/data/ent/user"
)

type CreateUserParams struct{
	Username string
	PasswordHash string
	Email *string
	Phone *string
}

type UserRepo struct{
	data *Data
}
func NewUserRepo(data *Data) *UserRepo{
	return &UserRepo{
		data : data,
	}
}
	func (ur *UserRepo) CreateUser(ctx context.Context, params CreateUserParams) (*ent.User, error){
	builder := ur.data.db.User.
							Create().
							SetUsername(params.Username).
							SetPasswordHash(params.PasswordHash)


	if params.Email != nil{
		builder = builder.SetEmail(*params.Email)
	}
	if params.Phone != nil{
		builder = builder.SetPhone(*params.Phone)
	}

	user, err := builder.Save(ctx)
	if err != nil{
		return nil, err
	}
	return user, nil
}

//checkUsernameExists 检查用户名是否存在
func(ur *UserRepo) CheckUsernameExists(ctx context.Context,username string) (bool, error){
	exists, err := ur.data.db.User.
							Query().
							Where(user.Username(username)).
							Exist(ctx)
	if err != nil{
		return false, err
	}
	return exists, nil
}

//login 登录逻辑
