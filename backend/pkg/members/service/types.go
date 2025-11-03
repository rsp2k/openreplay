package service

import (
	"errors"
	"time"
)

// Common errors
var (
	ErrUserExists         = errors.New("user with this email already exists")
	ErrInvitationExists   = errors.New("pending invitation already exists for this email")
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrInvitationExpired  = errors.New("invitation has expired")
	ErrInvitationRevoked  = errors.New("invitation has been revoked")
	ErrInvitationAccepted = errors.New("invitation has already been accepted")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidRole        = errors.New("invalid role")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrInsufficientPerms  = errors.New("insufficient permissions")
	ErrCannotRemoveSelf   = errors.New("cannot remove yourself")
	ErrCannotRemoveOwner  = errors.New("cannot remove organization owner")
)

// InviteRequest represents a request to invite a new member
type InviteRequest struct {
	Email    string   `json:"email" validate:"required,email"`
	Name     string   `json:"name"`
	Role     string   `json:"role" validate:"required,oneof=owner admin member"`
	Projects []int    `json:"projects"` // Future: project-specific access
	ActorID  int      `json:"-"`        // Set from auth context
}

// Invitation represents an invitation record
type Invitation struct {
	ID           int       `json:"invitationId"`
	Email        string    `json:"email"`
	Name         string    `json:"name,omitempty"`
	Role         string    `json:"role"`
	Status       string    `json:"status"` // pending, accepted, revoked, expired
	Token        string    `json:"token,omitempty"`
	CreatedBy    int       `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
	SentAt       *time.Time `json:"sentAt,omitempty"`
	AcceptedAt   *time.Time `json:"acceptedAt,omitempty"`
	AcceptedBy   *int      `json:"acceptedBy,omitempty"`
	RevokedAt    *time.Time `json:"revokedAt,omitempty"`
	RevokedBy    *int      `json:"revokedBy,omitempty"`
	RevokeReason string    `json:"revokeReason,omitempty"`
}

// Member represents a team member (existing user)
type Member struct {
	UserID     int        `json:"userId"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Status     string     `json:"status"` // active, inactive
	JoinedAt   time.Time  `json:"joinedAt"`
	LastActive *time.Time `json:"lastActive,omitempty"`
	APIKey     string     `json:"apiKey,omitempty"` // Masked
	Projects   []int      `json:"projects,omitempty"` // Future: project access
}

// ListMembersFilters represents filters for listing members
type ListMembersFilters struct {
	Status string // pending, active, inactive, all
	Role   string // owner, admin, member, all
	Limit  int    // default: 50, max: 100
	Offset int    // default: 0
}

// ListMembersResult represents paginated member list result
type ListMembersResult struct {
	Members    []*Member          `json:"data"`
	Pagination PaginationMetadata `json:"pagination"`
}

// PaginationMetadata represents pagination information
type PaginationMetadata struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// MemberUpdates represents fields that can be updated for a member
type MemberUpdates struct {
	Name     *string `json:"name"`
	Role     *string `json:"role" validate:"omitempty,oneof=owner admin member"`
	Projects *[]int  `json:"projects"` // Future: project access updates
}

// InvitationEvent represents an invitation lifecycle event
type InvitationEvent struct {
	EventID      int                    `json:"eventId"`
	InvitationID int                    `json:"invitationId"`
	EventType    string                 `json:"eventType"` // created, sent, resent, accepted, revoked, expired
	ActorID      *int                   `json:"actorId,omitempty"`
	CreatedAt    time.Time              `json:"createdAt"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// Config represents configuration for the members service
type Config struct {
	InvitationExpiryDays int    // Default: 7 days
	InvitationBaseURL    string // Base URL for invitation links (e.g., https://app.openreplay.com)
	MaxInvitationsPerDay int    // Rate limit: default 100
	TokenLength          int    // Default: 43 characters (256 bits)
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		InvitationExpiryDays: 7,
		InvitationBaseURL:    "http://localhost:3000",
		MaxInvitationsPerDay: 100,
		TokenLength:          43,
	}
}

// InvitationStatus returns the current status of an invitation
func (i *Invitation) InvitationStatus() string {
	if i.RevokedAt != nil {
		return "revoked"
	}
	if i.AcceptedAt != nil {
		return "accepted"
	}
	if time.Now().After(i.ExpiresAt) {
		return "expired"
	}
	return "pending"
}

// IsValid checks if the invitation is currently valid
func (i *Invitation) IsValid() bool {
	return i.InvitationStatus() == "pending"
}

// MaskAPIKey masks an API key for safe display
func MaskAPIKey(apiKey string) string {
	if len(apiKey) <= 8 {
		return "***"
	}
	return "key_***" + apiKey[len(apiKey)-3:]
}
