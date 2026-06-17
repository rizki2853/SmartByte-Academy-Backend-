package domain

import (
	"context"
	"database/sql"
	"smartbyteAcademy/dto"
)

type User struct {
	ID        string       `db:"id"`
	Name      string       `db:"name"`
	Email     string       `db:"email"`
	Password  string       `db:"password"`
	CreatedAt sql.NullTime `db:"created_at"`
	UpdatedAt sql.NullTime `db:"updated_at"`
	DeletedAt sql.NullTime `db:"deleted_at"`
}

type UserRepository interface {
	Create(ctx context.Context, user User) error
	GetAll(ctx context.Context) ([]User, error)
	Update(ctx context.Context, user User) error
	Delete(ctx context.Context, id string) error
	GetById(ctx context.Context, id string) (User, error)
}

type UserService interface {
	Create(ctx context.Context, user dto.CreateUser) error
	GetAll(ctx context.Context) (user []dto.User, err error)
	Update(ctx context.Context, user dto.UpdateUser) error
	Delete(ctx context.Context, id string) error
	GetById(ctx context.Context, id string) (user dto.User, err error)
}
