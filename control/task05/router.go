package task05

import (
	"context"
	"fmt"
	"maps"
)

type Router struct {
	handlers map[string]Handler
}

func NewRouter(handlers map[string]Handler) *Router {
	return &Router{handlers: maps.Clone(handlers)}
}

func (r *Router) Dispatch(ctx context.Context, event Event) error {
	handler := r.handlers[event.Kind]
	if handler == nil {
		return fmt.Errorf("kind %q: %w", event.Kind, ErrUnsupportedEvent)
	}
	if err := handler.Handle(ctx, event); err != nil {
		return fmt.Errorf("handle event %q: %w", event.ID, err)
	}
	return nil
}
