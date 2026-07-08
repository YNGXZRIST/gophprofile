package repository

import (
	"context"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/db/trmanager"
	"gophprofile/internal/shared/errors/labelerrors"
)

const labelRepository = "Repository"

type base struct{ db *conn.DB }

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
