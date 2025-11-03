package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"openreplay/backend/pkg/members/service"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// MembersDB provides database operations for members (users)
type MembersDB struct {
	pool *pgxpool.Pool
}

// NewMembersDB creates a new members database client
func NewMembersDB(pool *pgxpool.Pool) *MembersDB {
	return &MembersDB{pool: pool}
}

// CheckUserExists checks if a user with the given email exists
func (db *MembersDB) CheckUserExists(ctx context.Context, email string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM public.users
			WHERE email = $1 AND deleted_at IS NULL
		)
	`

	var exists bool
	err := db.pool.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user exists: %w", err)
	}

	return exists, nil
}

// GetUserByID retrieves a user by ID
func (db *MembersDB) GetUserByID(ctx context.Context, userID int) (*service.Member, error) {
	query := `
		SELECT user_id, email, name, role, created_at, api_key
		FROM public.users
		WHERE user_id = $1 AND deleted_at IS NULL
	`

	member := &service.Member{}
	var apiKey sql.NullString

	err := db.pool.QueryRow(ctx, query, userID).Scan(
		&member.UserID,
		&member.Email,
		&member.Name,
		&member.Role,
		&member.JoinedAt,
		&apiKey,
	)

	if err == sql.ErrNoRows {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	member.Status = "active"
	if apiKey.Valid {
		member.APIKey = service.MaskAPIKey(apiKey.String)
	}

	return member, nil
}

// GetUserByEmail retrieves a user by email
func (db *MembersDB) GetUserByEmail(ctx context.Context, email string) (*service.Member, error) {
	query := `
		SELECT user_id, email, name, role, created_at, api_key
		FROM public.users
		WHERE email = $1 AND deleted_at IS NULL
	`

	member := &service.Member{}
	var apiKey sql.NullString

	err := db.pool.QueryRow(ctx, query, email).Scan(
		&member.UserID,
		&member.Email,
		&member.Name,
		&member.Role,
		&member.JoinedAt,
		&apiKey,
	)

	if err == sql.ErrNoRows {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	member.Status = "active"
	if apiKey.Valid {
		member.APIKey = service.MaskAPIKey(apiKey.String)
	}

	return member, nil
}

// ListMembers lists all members with filters
func (db *MembersDB) ListMembers(ctx context.Context, filters *service.ListMembersFilters) ([]*service.Member, int, error) {
	// Build query with filters
	queryBase := `
		FROM public.users
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	// Status filter
	if filters.Status != "" && filters.Status != "all" {
		switch filters.Status {
		case "active":
			queryBase += " AND deleted_at IS NULL"
		case "inactive":
			queryBase += " AND deleted_at IS NOT NULL"
		}
	} else {
		// Default: only active users
		queryBase += " AND deleted_at IS NULL"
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
		return nil, 0, fmt.Errorf("failed to count members: %w", err)
	}

	// Get members
	selectQuery := `
		SELECT user_id, email, name, role, created_at, api_key
	` + queryBase + `
		ORDER BY created_at DESC
		LIMIT $` + fmt.Sprintf("%d", argCount) + ` OFFSET $` + fmt.Sprintf("%d", argCount+1)
	`

	args = append(args, filters.Limit, filters.Offset)

	rows, err := db.pool.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list members: %w", err)
	}
	defer rows.Close()

	members := []*service.Member{}
	for rows.Next() {
		member := &service.Member{}
		var apiKey sql.NullString

		err := rows.Scan(
			&member.UserID,
			&member.Email,
			&member.Name,
			&member.Role,
			&member.JoinedAt,
			&apiKey,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan member: %w", err)
		}

		member.Status = "active"
		if apiKey.Valid {
			member.APIKey = service.MaskAPIKey(apiKey.String)
		}

		members = append(members, member)
	}

	return members, total, nil
}

// UpdateMember updates a member's information
func (db *MembersDB) UpdateMember(ctx context.Context, userID int, updates *service.MemberUpdates) error {
	// Build dynamic update query
	query := "UPDATE public.users SET "
	args := []interface{}{}
	argCount := 1
	updateFields := []string{}

	if updates.Name != nil {
		updateFields = append(updateFields, fmt.Sprintf("name = $%d", argCount))
		args = append(args, *updates.Name)
		argCount++
	}

	if updates.Role != nil {
		updateFields = append(updateFields, fmt.Sprintf("role = $%d", argCount))
		args = append(args, *updates.Role)
		argCount++
	}

	if len(updateFields) == 0 {
		return nil // Nothing to update
	}

	query += fmt.Sprintf("%s WHERE user_id = $%d AND deleted_at IS NULL",
		joinStrings(updateFields, ", "), argCount)
	args = append(args, userID)

	result, err := db.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update member: %w", err)
	}

	if result.RowsAffected() == 0 {
		return service.ErrUserNotFound
	}

	return nil
}

// RemoveMember soft deletes a member
func (db *MembersDB) RemoveMember(ctx context.Context, userID int) error {
	query := `
		UPDATE public.users
		SET deleted_at = NOW()
		WHERE user_id = $1 AND deleted_at IS NULL
	`

	result, err := db.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	if result.RowsAffected() == 0 {
		return service.ErrUserNotFound
	}

	return nil
}

// CreateUser creates a new user from an accepted invitation
func (db *MembersDB) CreateUser(ctx context.Context, email, name, role string) (int, error) {
	query := `
		INSERT INTO public.users (email, name, role, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING user_id
	`

	var userID int
	err := db.pool.QueryRow(ctx, query, email, name, role).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	return userID, nil
}

// CreateBasicAuth creates basic authentication record for a user
func (db *MembersDB) CreateBasicAuth(ctx context.Context, userID int, passwordHash string) error {
	query := `
		INSERT INTO public.basic_authentication (user_id, password, changed_at)
		VALUES ($1, $2, NOW())
	`

	_, err := db.pool.Exec(ctx, query, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("failed to create basic auth: %w", err)
	}

	return nil
}

// GetMemberStats returns statistics about members
func (db *MembersDB) GetMemberStats(ctx context.Context) (*MemberStats, error) {
	query := `
		SELECT
			COUNT(*) FILTER (WHERE deleted_at IS NULL) as total_active,
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND role = 'owner') as owners,
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND role = 'admin') as admins,
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND role = 'member') as members,
			COUNT(*) FILTER (WHERE deleted_at IS NULL AND DATE(created_at) = CURRENT_DATE) as joined_today
		FROM public.users
	`

	stats := &MemberStats{}
	err := db.pool.QueryRow(ctx, query).Scan(
		&stats.TotalActive,
		&stats.Owners,
		&stats.Admins,
		&stats.Members,
		&stats.JoinedToday,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get member stats: %w", err)
	}

	return stats, nil
}

// MemberStats represents statistics about members
type MemberStats struct {
	TotalActive  int       `json:"totalActive"`
	Owners       int       `json:"owners"`
	Admins       int       `json:"admins"`
	Members      int       `json:"members"`
	JoinedToday  int       `json:"joinedToday"`
	LastUpdated  time.Time `json:"lastUpdated"`
}

// Helper function to join strings
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}
