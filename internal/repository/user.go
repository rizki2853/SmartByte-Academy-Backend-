package repository

import (
	"context"
	"database/sql"
	"smartbyteAcademy/domain"
	"time"

	"github.com/doug-martin/goqu/v9"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	db *goqu.Database
}

func NewUserRepository(con *sql.DB) domain.UserRepository {
	return &UserRepository{
		db: goqu.New("default", con),
	}
}

// Create implements [domain.UserRepository].
func (u *UserRepository) Create(ctx context.Context, user domain.User) error {
	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	// tambahkan created_at
	user.CreatedAt = sql.NullTime{Time: time.Now(), Valid: true}
	// eksekusi atau insert ke database
	executor := u.db.Insert("user").Rows(user).Executor()
	if _, err := executor.Exec(); err != nil {
		return err
	}
	return nil
}

// GetAll implements [domain.UserRepository].
func (u *UserRepository) GetAll(ctx context.Context) (user []domain.User, err error) {
	_ = u.db.From("user").Where(goqu.C("deleted_at").IsNull()).ScanStructsContext(ctx, &user)
	return
}
