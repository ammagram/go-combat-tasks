package task04

import (
	"context"
	"fmt"
)

const eventUserRegistered = "user_registered"

type RegistrationService struct {
	repository UserRepository
	audit      Audit
}

func NewRegistrationService(repository UserRepository, audit Audit) *RegistrationService {
	return &RegistrationService{repository: repository, audit: audit}
}

func (s *RegistrationService) Register(ctx context.Context, user User) error {
	if user.ID == "" || user.Name == "" {
		return ErrInvalidUser
	}

	if err := s.repository.Add(ctx, user); err != nil {
		return fmt.Errorf("save user: %w", err)
	}

	if err := s.audit.Write(ctx, eventUserRegistered, user.ID); err != nil {
		return fmt.Errorf("write audit: %w", err)
	}

	return nil
}
