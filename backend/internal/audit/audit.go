// Package audit stamps database transactions with the acting user and request
// ID so the audit_log triggers (V7 migration) can attribute row changes.
package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
)

// SetContext records the actor and request ID on the current transaction via
// transaction-local settings (is_local => true), which the audit triggers read
// and which vanish at commit or rollback. When actorSub is empty, it falls
// back to the authenticated user in ctx.
func SetContext(ctx context.Context, tx pgx.Tx, actorSub string) error {
	if actorSub == "" {
		actorSub = apimiddleware.GetUserID(ctx)
	}
	_, err := tx.Exec(ctx,
		`SELECT set_config('app.user_sub', $1, true), set_config('app.request_id', $2, true)`,
		actorSub, apimiddleware.GetRequestID(ctx),
	)
	if err != nil {
		return fmt.Errorf("set audit context: %w", err)
	}
	return nil
}
