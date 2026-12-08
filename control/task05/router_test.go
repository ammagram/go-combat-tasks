package task05

import (
	"context"
	"errors"
	"slices"
	"testing"
)

var errDelivery = errors.New("delivery failed")

func TestRouter_Dispatch(t *testing.T) {
	tests := []struct {
		name       string
		kind       string
		handlerErr error
		wantErr    error
		wantCalled []string
	}{
		{name: "email", kind: "email", wantCalled: []string{"email"}},
		{name: "webhook", kind: "webhook", wantCalled: []string{"webhook"}},
		{name: "new kind sms", kind: "sms", wantCalled: []string{"sms"}},
		{name: "unknown kind", kind: "something-unknown", wantErr: ErrUnsupportedEvent},
		{name: "nil handler", kind: "nil", wantErr: ErrUnsupportedEvent},
		{name: "handler error", kind: "email", handlerErr: errDelivery, wantErr: errDelivery, wantCalled: []string{"email"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			var called []string
			handler := func(name string) Handler {
				return HandlerFunc(func(context.Context, Event) error {
					called = append(called, name)
					return tt.handlerErr
				})
			}
			router := NewRouter(map[string]Handler{
				"email":   handler("email"),
				"webhook": handler("webhook"),
				"sms":     handler("sms"),
				"nil":     nil,
			})

			// Act
			err := router.Dispatch(context.Background(), Event{ID: "event-1", Kind: tt.kind})

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Dispatch(): want error %v, got %v", tt.wantErr, err)
			}
			if !slices.Equal(called, tt.wantCalled) {
				t.Errorf("called handlers: want %v, got %v", tt.wantCalled, called)
			}
		})
	}
}
