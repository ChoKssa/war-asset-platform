package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/ChoKssa/war-asset/internal/xerrors"
)

func (r *Repository) Ping(ctx context.Context) error {
	db, err := r.DB.DB()
	if err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "failed to get sql db", err)
	}

	// Avoid hanging pings
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "db ping failed", err)
	}

	var one int
	if err := db.QueryRowContext(pingCtx, "SELECT 1").Scan(&one); err != nil {
		if err == sql.ErrNoRows {
			// impossible for SELECT 1, but keep consistent
			return xerrors.Wrap(xerrors.ServerErr, "db readiness query failed", err)
		}
		return xerrors.Wrap(xerrors.ServerErr, "db readiness query failed", err)
	}

	return nil
}
