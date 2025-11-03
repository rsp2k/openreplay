package service

import (
	"context"
	"time"
)

// InvitationsStorage defines the interface for invitation database operations
type InvitationsStorage interface {
	// CreateInvitation creates a new invitation record
	CreateInvitation(ctx context.Context, req *InviteRequest, token, tokenHash string, expiresAt time.Time) (*Invitation, error)

	// GetInvitationByID retrieves an invitation by ID
	GetInvitationByID(ctx context.Context, invitationID int) (*Invitation, error)

	// GetInvitationByToken retrieves an invitation by token hash
	GetInvitationByToken(ctx context.Context, tokenHash string) (*Invitation, error)

	// GetPendingInvitationByEmail checks if a pending invitation exists for an email
	GetPendingInvitationByEmail(ctx context.Context, email string) (*Invitation, error)

	// ListInvitations lists invitations with filters
	ListInvitations(ctx context.Context, filters *ListMembersFilters) ([]*Invitation, int, error)

	// UpdateInvitationSent marks an invitation as sent
	UpdateInvitationSent(ctx context.Context, invitationID int) error

	// AcceptInvitation marks an invitation as accepted
	AcceptInvitation(ctx context.Context, invitationID int, userID int) error

	// RevokeInvitation marks an invitation as revoked
	RevokeInvitation(ctx context.Context, invitationID int, actorID int, reason string) error

	// GetInvitationStats returns statistics about invitations
	GetInvitationStats(ctx context.Context) (*InvitationStats, error)

	// GetInvitationEvents returns the event history for an invitation
	GetInvitationEvents(ctx context.Context, invitationID int) ([]*InvitationEvent, error)

	// CreateInvitationEvent manually creates an invitation event
	CreateInvitationEvent(ctx context.Context, invitationID int, eventType string, actorID *int) error
}

// MembersStorage defines the interface for member database operations
type MembersStorage interface {
	// CheckUserExists checks if a user with the given email exists
	CheckUserExists(ctx context.Context, email string) (bool, error)

	// GetUserByID retrieves a user by ID
	GetUserByID(ctx context.Context, userID int) (*Member, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*Member, error)

	// ListMembers lists all members with filters
	ListMembers(ctx context.Context, filters *ListMembersFilters) ([]*Member, int, error)

	// UpdateMember updates a member's information
	UpdateMember(ctx context.Context, userID int, updates *MemberUpdates) error

	// RemoveMember soft deletes a member
	RemoveMember(ctx context.Context, userID int) error

	// CreateUser creates a new user from an accepted invitation
	CreateUser(ctx context.Context, email, name, role string) (int, error)

	// CreateBasicAuth creates basic authentication record for a user
	CreateBasicAuth(ctx context.Context, userID int, passwordHash string) error
}

// EmailSender defines the interface for sending invitation emails
type EmailSender interface {
	// SendInvitation sends an invitation email
	SendInvitation(ctx context.Context, data *EmailInvitationData) error
}

// EmailInvitationData contains data for invitation email
type EmailInvitationData struct {
	To            string
	Name          string
	InvitationURL string
	ExpiresAt     time.Time
	Role          string
}
