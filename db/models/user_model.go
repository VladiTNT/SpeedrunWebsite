package models

import "context"

type UserModel interface {
	Insert(ctx context.Context, u *User) error
}

var (
	query_InsertUser = "INSERT INTO users (name, email, hashed_pass) VALUES (?, ?, ?);"
)
