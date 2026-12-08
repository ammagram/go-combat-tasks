package task04

import "context"

type MemoryUserRepository struct {
	users map[string]User
}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{users: make(map[string]User)}
}

func (r *MemoryUserRepository) Add(ctx context.Context, user User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.users[user.ID] = user
	return nil
}
