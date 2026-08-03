// Package repository implements the PostgreSQL-backed persistence layer:
// avatar metadata and the transactional outbox. Every query runs through the
// querier resolved from the context, so a repository call automatically joins
// an ambient transaction when one is open and runs standalone otherwise.
// Failures are wrapped in labelled errors, except for the domain sentinels
// such as domain.ErrNotFound, which are returned as is so callers can match
// them with errors.Is.
package repository

import (
	"context"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/db/trmanager"
	"gophprofile/internal/shared/errors/labelerrors"
)

const labelRepository = "Repository"

type base struct{ db *conn.DB }

// Repositories aggregates the concrete repositories built over a single
// database connection so that they can be wired into the service layer as one
// dependency.
type Repositories struct {
	Avatar *AvatarRepository
}

func (b *base) q(ctx context.Context) trmanager.Querier {
	return trmanager.Resolve(ctx, b.db)
}

type scanner interface{ Scan(dest ...any) error }

// queryRows runs query and decodes every result row with scan. It centralizes
// the rows.Next/Scan/Err boilerplate shared by the list-style queries, wrapping
// each failure under label with the phase (.Query/.Scan/.Rows) appended.
func queryRows[T any](ctx context.Context, q trmanager.Querier, label, query string, scan func(scanner) (T, error), args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, labelerrors.NewLabelError(label+".Query", err)
	}
	defer rows.Close()

	var out []T
	for rows.Next() {
		v, errScan := scan(rows)
		if errScan != nil {
			return nil, labelerrors.NewLabelError(label+".Scan", errScan)
		}
		out = append(out, v)
	}
	if err = rows.Err(); err != nil {
		return nil, labelerrors.NewLabelError(label+".Rows", err)
	}
	return out, nil
}
