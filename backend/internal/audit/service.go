package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Entry struct {
	AuditID      string          `json:"audit_id"`
	Actor        string          `json:"actor"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resource_type"`
	ResourceID   string          `json:"resource_id"`
	Result       string          `json:"result"`
	Detail       json.RawMessage `json:"detail"`
	CreatedAt    time.Time       `json:"created_at"`
}

type Filter struct {
	ResourceType string
	ResourceID   string
	Actor        string
	Action       string
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) List(ctx context.Context, filter Filter) ([]Entry, error) {
	query := `
		SELECT audit_id, actor, action, resource_type, resource_id, result, detail, created_at
		FROM audit_log`
	var (
		conditions []string
		args       []interface{}
	)

	addCond := func(value, column string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("%s = $%d", column, len(args)))
	}

	addCond(filter.ResourceType, "resource_type")
	addCond(filter.ResourceID, "resource_id")
	addCond(filter.Actor, "actor")
	addCond(filter.Action, "action")

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query audit logs: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit logs: %w", err)
	}

	return entries, nil
}

func (s *Service) Get(ctx context.Context, auditID string) (Entry, bool, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT audit_id, actor, action, resource_type, resource_id, result, detail, created_at
		FROM audit_log
		WHERE audit_id = $1`, auditID)

	entry, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entry{}, false, nil
		}
		return Entry{}, false, err
	}

	return entry, true, nil
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanEntry(scanner rowScanner) (Entry, error) {
	var entry Entry
	if err := scanner.Scan(
		&entry.AuditID,
		&entry.Actor,
		&entry.Action,
		&entry.ResourceType,
		&entry.ResourceID,
		&entry.Result,
		&entry.Detail,
		&entry.CreatedAt,
	); err != nil {
		return Entry{}, fmt.Errorf("scan audit entry: %w", err)
	}

	return entry, nil
}
