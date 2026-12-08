package task04

import "context"

type UserRepository interface {
	Add(ctx context.Context, user User) error
}

type Audit interface {
	Write(ctx context.Context, event string, userID string) error
}
