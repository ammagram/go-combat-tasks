package task04

import (
	"context"
	"fmt"
)

type ConsoleAudit struct{}

func (ConsoleAudit) Write(ctx context.Context, event string, userID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := fmt.Printf("%s user_id=%s\n", event, userID)
	return err
}
