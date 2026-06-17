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

// Delete implements [domain.UserRepository].
func (u *UserRepository) Delete(ctx context.Context, id string) error {
	executor := u.db.Update("user").Set(goqu.Record{"deleted_at": time.Now()}).Where(goqu.C("id").Eq(id)).Executor()
	_, err := executor.Exec()
	return err
}

// Update implements [domain.UserRepository].
func (u *UserRepository) Update(ctx context.Context, user domain.User) error {
	updateDate := goqu.Record{
		"name":       user.Name,
		"email":      user.Email,
		"updated_at": time.Now(),
	}
	executor := u.db.Update("user").Set(updateDate).Where(goqu.C("id").Eq(user.ID)).Executor()
	_, err := executor.Exec()
	return err
}

// GetById implements [domain.UserRepository].
func (u *UserRepository) GetById(ctx context.Context, id string) (user domain.User, err error) {
	dataset := u.db.From("user").Where(goqu.C("id").Eq(id)).Where(goqu.C("deleted_at").IsNull())
	_, err = dataset.ScanStructContext(ctx, &user)
	return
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
