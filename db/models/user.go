package models

import (
	"context"
	"database/sql"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Name  string
	Email string
	Pass  string
}

type UserStore struct {
	DB *sql.DB
}

func (us *UserStore) Insert(ctx context.Context, u *User) error {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(u.Pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = us.DB.ExecContext(ctx, query_InsertUser, u.Name, u.Email, hashedPass)
	if err != nil {
		return err
	}

	return nil
}
