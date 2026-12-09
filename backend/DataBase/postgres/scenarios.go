package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetScenario(ctx context.Context, id string, version int) (*domain.Scenario, error) {
	var scenario domain.Scenario
	err := s.pool.QueryRow(ctx, `
		SELECT id, version, title, opening, description, definition
		FROM scenarios WHERE id = $1 AND version = $2`, id, version).
		Scan(&scenario.ID, &scenario.Version, &scenario.Title, &scenario.Opening, &scenario.Description, &scenario.Definition)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load scenario: %w", err)
	}
	return &scenario, nil
}
