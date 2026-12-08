package task04

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type fakeRepository struct {
	users []User
	err   error
}

func (r *fakeRepository) Add(_ context.Context, user User) error {
	r.users = append(r.users, user)
	return r.err
}

type fakeAudit struct {
	records []string
	err     error
}

func (a *fakeAudit) Write(_ context.Context, event string, userID string) error {
	a.records = append(a.records, event+":"+userID)
	return a.err
}

func TestRegistrationService_Register(t *testing.T) {
	errRepo := errors.New("repository failed")
	errAudit := errors.New("audit failed")
	user := User{ID: "u-1", Name: "Ann"}

	tests := []struct {
		name      string
		user      User
		repoErr   error
		auditErr  error
		wantErr   error
		wantUsers []User
		wantAudit []string
	}{
		{name: "success", user: user, wantUsers: []User{user}, wantAudit: []string{"user_registered:u-1"}},
		{name: "empty id", user: User{Name: "Ann"}, wantErr: ErrInvalidUser},
		{name: "empty name", user: User{ID: "u-1"}, wantErr: ErrInvalidUser},
		{name: "repository error", user: user, repoErr: errRepo, wantErr: errRepo, wantUsers: []User{user}},
		{name: "audit error", user: user, auditErr: errAudit, wantErr: errAudit, wantUsers: []User{user}, wantAudit: []string{"user_registered:u-1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			repo := &fakeRepository{err: tt.repoErr}
			audit := &fakeAudit{err: tt.auditErr}
			service := NewRegistrationService(repo, audit)

			// Act
			err := service.Register(context.Background(), tt.user)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register(): want error %v, got %v", tt.wantErr, err)
			}
			if !slices.Equal(repo.users, tt.wantUsers) {
				t.Errorf("repository calls: want %v, got %v", tt.wantUsers, repo.users)
			}
			if !slices.Equal(audit.records, tt.wantAudit) {
				t.Errorf("audit calls: want %v, got %v", tt.wantAudit, audit.records)
			}
		})
	}
}
