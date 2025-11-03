package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"openreplay/backend/pkg/members/service"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// InvitationsDB provides database operations for invitations
type InvitationsDB struct {
	pool *pgxpool.Pool
}

// NewInvitationsDB creates a new invitations database client
func NewInvitationsDB(pool *pgxpool.Pool) *InvitationsDB {
	return &InvitationsDB{pool: pool}
}

// CreateInvitation creates a new invitation record
func (db *InvitationsDB) CreateInvitation(ctx context.Context, req *service.InviteRequest, token, tokenHash string, expiresAt time.Time) (*service.Invitation, error) {
	query := `
		INSERT INTO public.invitations (email, role, name, token, token_hash, created_by, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING invitation_id, email, role, name, created_by, created_at, expires_at
`

	inv := &service.Invitation{
		Token: token,
	}

	err := db.pool.QueryRow(ctx, query,
		req.Email,
		req.Role,
		req.Name,
		token,
		tokenHash,
		req.ActorID,
		expiresAt,
	).Scan(
		&inv.ID,
		&inv.Email,
		&inv.Role,
		&inv.Name,
		&inv.CreatedBy,
		&inv.CreatedAt,
		&inv.ExpiresAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	inv.Status = "pending"
	return inv, nil
}

// GetInvitationByID retrieves an invitation by ID
func (db *InvitationsDB) GetInvitationByID(ctx context.Context, invitationID int) (*service.Invitation, error) {
	query := `
		SELECT invitation_id, email, role, name, token, created_by, created_at, expires_at,
		       sent_at, accepted_at, accepted_by, revoked_at, revoked_by, revoke_reason
		FROM public.invitations
		WHERE invitation_id = $1
`

	inv := &service.Invitation{}
	err := db.pool.QueryRow(ctx, query, invitationID).Scan(
		&inv.ID,
		&inv.Email,
		&inv.Role,
		&inv.Name,
		&inv.Token,
		&inv.CreatedBy,
		&inv.CreatedAt,
		&inv.ExpiresAt,
		&inv.SentAt,
		&inv.AcceptedAt,
		&inv.AcceptedBy,
		&inv.RevokedAt,
		&inv.RevokedBy,
		&inv.RevokeReason,
	)

	if err == sql.ErrNoRows {
		return nil, service.ErrInvitationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invitation: %w", err)
	}

	inv.Status = inv.InvitationStatus()
	return inv, nil
}

// GetInvitationByToken retrieves an invitation by token hash
func (db *InvitationsDB) GetInvitationByToken(ctx context.Context, tokenHash string) (*service.Invitation, error) {
	query := `
		SELECT invitation_id, email, role, name, token, created_by, created_at, expires_at,
		       sent_at, accepted_at, accepted_by, revoked_at, revoked_by, revoke_reason
		FROM public.invitations
		WHERE token_hash = $1
`

	inv := &service.Invitation{}
	err := db.pool.QueryRow(ctx, query, tokenHash).Scan(
		&inv.ID,
		&inv.Email,
		&inv.Role,
		&inv.Name,
		&inv.Token,
		&inv.CreatedBy,
		&inv.CreatedAt,
		&inv.ExpiresAt,
		&inv.SentAt,
		&inv.AcceptedAt,
		&inv.AcceptedBy,
		&inv.RevokedAt,
		&inv.RevokedBy,
		&inv.RevokeReason,
	)

	if err == sql.ErrNoRows {
		return nil, service.ErrInvitationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get invitation by token: %w", err)
	}

	inv.Status = inv.InvitationStatus()
	return inv, nil
}

// GetPendingInvitationByEmail checks if a pending invitation exists for an email
func (db *InvitationsDB) GetPendingInvitationByEmail(ctx context.Context, email string) (*service.Invitation, error) {
	query := `
		SELECT invitation_id, email, role, name, created_by, created_at, expires_at
		FROM public.invitations
		WHERE email = $1
		  AND accepted_at IS NULL
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
		ORDER BY created_at DESC
		LIMIT 1
`

	inv := &service.Invitation{}
	err := db.pool.QueryRow(ctx, query, email).Scan(
		&inv.ID,
		&inv.Email,
		&inv.Role,
		&inv.Name,
		&inv.CreatedBy,
		&inv.CreatedAt,
		&inv.ExpiresAt,
	)

	// pgx returns pgx.ErrNoRows, not sql.ErrNoRows
	if err != nil {
		// Check for "no rows" condition (works with both sql and pgx drivers)
		if err.Error() == "no rows in result set" || err == sql.ErrNoRows {
			return nil, nil // No pending invitation (not an error)
		}
		return nil, fmt.Errorf("failed to check pending invitation: %w", err)
	}

	inv.Status = "pending"
	return inv, nil
}

// ListInvitations lists invitations with filters
func (db *InvitationsDB) ListInvitations(ctx context.Context, filters *service.ListMembersFilters) ([]*service.Invitation, int, error) {
	// Build query with filters
	queryBase := `
		FROM public.invitations
		WHERE 1=1
`
	args := []interface{}{}
	argCount := 1

	// Status filter
	if filters.Status != "" && filters.Status != "all" {
		switch filters.Status {
		case "pending":
			queryBase += " AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > NOW()"
		case "accepted":
			queryBase += " AND accepted_at IS NOT NULL"
		case "revoked":
			queryBase += " AND revoked_at IS NOT NULL"
		case "expired":
			queryBase += " AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at <= NOW()"
		}
	}

	// Role filter
	if filters.Role != "" && filters.Role != "all" {
		queryBase += fmt.Sprintf(" AND role = $%d", argCount)
		args = append(args, filters.Role)
		argCount++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) " + queryBase
	var total int
	err := db.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count invitations: %w", err)
	}

	// Get invitations
	selectQuery := `
		SELECT invitation_id, email, role, name, created_by, created_at, expires_at,
		       sent_at, accepted_at, accepted_by, revoked_at, revoked_by, revoke_reason
	` + queryBase + `
		ORDER BY created_at DESC
	` + fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := db.pool.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list invitations: %w", err)
	}
	defer rows.Close()

	invitations := []*service.Invitation{}
	for rows.Next() {
		inv := &service.Invitation{}
		err := rows.Scan(
			&inv.ID,
			&inv.Email,
			&inv.Role,
			&inv.Name,
			&inv.CreatedBy,
			&inv.CreatedAt,
			&inv.ExpiresAt,
			&inv.SentAt,
			&inv.AcceptedAt,
			&inv.AcceptedBy,
			&inv.RevokedAt,
			&inv.RevokedBy,
			&inv.RevokeReason,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan invitation: %w", err)
		}
		inv.Status = inv.InvitationStatus()
		invitations = append(invitations, inv)
	}

	return invitations, total, nil
}

// UpdateInvitationSent marks an invitation as sent
func (db *InvitationsDB) UpdateInvitationSent(ctx context.Context, invitationID int) error {
	query := `
		UPDATE public.invitations
		SET sent_at = NOW()
		WHERE invitation_id = $1
`

	result, err := db.pool.Exec(ctx, query, invitationID)
	if err != nil {
		return fmt.Errorf("failed to update invitation sent status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return service.ErrInvitationNotFound
	}

	return nil
}

// AcceptInvitation marks an invitation as accepted
func (db *InvitationsDB) AcceptInvitation(ctx context.Context, invitationID int, userID int) error {
	query := `
		UPDATE public.invitations
		SET accepted_at = NOW(), accepted_by = $2
		WHERE invitation_id = $1
		  AND accepted_at IS NULL
		  AND revoked_at IS NULL
`

	result, err := db.pool.Exec(ctx, query, invitationID, userID)
	if err != nil {
		return fmt.Errorf("failed to accept invitation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return service.ErrInvitationNotFound
	}

	return nil
}

// RevokeInvitation marks an invitation as revoked
func (db *InvitationsDB) RevokeInvitation(ctx context.Context, invitationID int, actorID int, reason string) error {
	query := `
		UPDATE public.invitations
		SET revoked_at = NOW(), revoked_by = $2, revoke_reason = $3
		WHERE invitation_id = $1
		  AND accepted_at IS NULL
		  AND revoked_at IS NULL
`

	result, err := db.pool.Exec(ctx, query, invitationID, actorID, reason)
	if err != nil {
		return fmt.Errorf("failed to revoke invitation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return service.ErrInvitationNotFound
	}

	return nil
}

// GetInvitationStats returns statistics about invitations
func (db *InvitationsDB) GetInvitationStats(ctx context.Context) (*service.InvitationStats, error) {
	query := `
		SELECT
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE accepted_at IS NULL AND revoked_at IS NULL AND expires_at > NOW()) as pending,
			COUNT(*) FILTER (WHERE accepted_at IS NOT NULL AND DATE(accepted_at) = CURRENT_DATE) as accepted_today,
			COUNT(*) FILTER (WHERE revoked_at IS NOT NULL) as revoked,
			COUNT(*) FILTER (WHERE accepted_at IS NULL AND revoked_at IS NULL AND expires_at <= NOW()) as expired
		FROM public.invitations
`

	stats := &service.InvitationStats{}
	err := db.pool.QueryRow(ctx, query).Scan(
		&stats.TotalInvitations,
		&stats.PendingInvitations,
		&stats.AcceptedToday,
		&stats.RevokedTotal,
		&stats.ExpiredTotal,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get invitation stats: %w", err)
	}

	return stats, nil
}

// GetInvitationEvents returns the event history for an invitation
func (db *InvitationsDB) GetInvitationEvents(ctx context.Context, invitationID int) ([]*service.InvitationEvent, error) {
	query := `
		SELECT event_id, invitation_id, event_type, actor_id, created_at, metadata
		FROM public.invitation_events
		WHERE invitation_id = $1
		ORDER BY created_at DESC
`

	rows, err := db.pool.Query(ctx, query, invitationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invitation events: %w", err)
	}
	defer rows.Close()

	events := []*service.InvitationEvent{}
	for rows.Next() {
		event := &service.InvitationEvent{}
		var metadata sql.NullString

		err := rows.Scan(
			&event.EventID,
			&event.InvitationID,
			&event.EventType,
			&event.ActorID,
			&event.CreatedAt,
			&metadata,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invitation event: %w", err)
		}

		events = append(events, event)
	}

	return events, nil
}

// CreateInvitationEvent manually creates an invitation event (for resend, etc.)
func (db *InvitationsDB) CreateInvitationEvent(ctx context.Context, invitationID int, eventType string, actorID *int) error {
	query := `
		INSERT INTO public.invitation_events (invitation_id, event_type, actor_id, created_at)
		VALUES ($1, $2, $3, NOW())
`

	_, err := db.pool.Exec(ctx, query, invitationID, eventType, actorID)
	if err != nil {
		return fmt.Errorf("failed to create invitation event: %w", err)
	}

	return nil
}
