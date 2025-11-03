package service

import (
	"context"
)

// Members defines the interface for member management operations
type Members interface {
	// Invitation Management

	// InviteMember sends an invitation to join the organization
	// Returns the created invitation or an error
	// Errors: ErrUserExists, ErrInvitationExists, ErrInvalidEmail, ErrInvalidRole
	InviteMember(ctx context.Context, req *InviteRequest) (*Invitation, error)

	// ResendInvitation resends an invitation email to a pending invitation
	// Returns updated invitation or error
	// Errors: ErrInvitationNotFound, ErrInvitationExpired, ErrInvitationAccepted
	ResendInvitation(ctx context.Context, invitationID int, actorID int) (*Invitation, error)

	// AcceptInvitation accepts an invitation using the token
	// Creates the user account and returns the user
	// Errors: ErrInvitationNotFound, ErrInvitationExpired, ErrInvitationRevoked
	AcceptInvitation(ctx context.Context, token string, password string) (*Member, error)

	// RevokeInvitation revokes a pending invitation
	// Errors: ErrInvitationNotFound, ErrInvitationAccepted
	RevokeInvitation(ctx context.Context, invitationID int, actorID int, reason string) error

	// GetInvitation retrieves an invitation by ID
	// Errors: ErrInvitationNotFound
	GetInvitation(ctx context.Context, invitationID int) (*Invitation, error)

	// ListInvitations lists all invitations with optional filters
	ListInvitations(ctx context.Context, filters *ListMembersFilters) ([]*Invitation, int, error)

	// Member Management

	// ListMembers lists all members (users) with optional filters
	// Returns members, total count, and error
	ListMembers(ctx context.Context, filters *ListMembersFilters) (*ListMembersResult, error)

	// GetMember retrieves a member by user ID
	// Errors: ErrUserNotFound
	GetMember(ctx context.Context, userID int) (*Member, error)

	// UpdateMember updates a member's information
	// Only name and role can be updated
	// Errors: ErrUserNotFound, ErrInvalidRole, ErrInsufficientPerms
	UpdateMember(ctx context.Context, userID int, updates *MemberUpdates, actorID int) (*Member, error)

	// RemoveMember removes a member from the organization (soft delete)
	// Errors: ErrUserNotFound, ErrCannotRemoveSelf, ErrCannotRemoveOwner
	RemoveMember(ctx context.Context, userID int, actorID int) error

	// Stats and Utilities

	// GetInvitationStats returns statistics about invitations
	GetInvitationStats(ctx context.Context) (*InvitationStats, error)

	// GetInvitationEvents returns the event history for an invitation
	GetInvitationEvents(ctx context.Context, invitationID int) ([]*InvitationEvent, error)
}

// InvitationStats represents statistics about invitations
type InvitationStats struct {
	TotalInvitations   int `json:"totalInvitations"`
	PendingInvitations int `json:"pendingInvitations"`
	AcceptedToday      int `json:"acceptedToday"`
	RevokedTotal       int `json:"revokedTotal"`
	ExpiredTotal       int `json:"expiredTotal"`
}
