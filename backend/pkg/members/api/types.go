package api

import (
	"time"
)

// InviteMemberRequest represents a request to invite a new member
type InviteMemberRequest struct {
	Email    string   `json:"email"`
	Name     string   `json:"name"`
	Role     string   `json:"role"`
	Projects []int    `json:"projects,omitempty"`
}

// InviteMemberResponse represents the response after inviting a member
type InviteMemberResponse struct {
	Data *InvitationData `json:"data"`
}

// InvitationData represents an invitation in API responses
type InvitationData struct {
	InvitationID int       `json:"invitationId"`
	Email        string    `json:"email"`
	Name         string    `json:"name,omitempty"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	InvitedAt    time.Time `json:"invitedAt"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// ListMembersResponse represents the response when listing members
type ListMembersResponse struct {
	Data       []*MemberData      `json:"data"`
	Pagination PaginationMetadata `json:"pagination"`
}

// MemberData represents a member in API responses
type MemberData struct {
	UserID     int        `json:"userId"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	JoinedAt   time.Time  `json:"joinedAt"`
	LastActive *time.Time `json:"lastActive,omitempty"`
	APIKey     string     `json:"apiKey,omitempty"`
}

// PaginationMetadata represents pagination information
type PaginationMetadata struct {
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// GetMemberResponse represents the response when getting a single member
type GetMemberResponse struct {
	Data *MemberData `json:"data"`
}

// UpdateMemberRequest represents a request to update a member
type UpdateMemberRequest struct {
	Name *string `json:"name,omitempty"`
	Role *string `json:"role,omitempty"`
}

// UpdateMemberResponse represents the response after updating a member
type UpdateMemberResponse struct {
	Data *MemberData `json:"data"`
}

// RemoveMemberResponse represents the response after removing a member
type RemoveMemberResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ResendInvitationResponse represents the response after resending an invitation
type ResendInvitationResponse struct {
	Success   bool      `json:"success"`
	Message   string    `json:"message"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// ListInvitationsResponse represents the response when listing invitations
type ListInvitationsResponse struct {
	Data       []*InvitationData  `json:"data"`
	Pagination PaginationMetadata `json:"pagination"`
}

// GetInvitationResponse represents the response when getting a single invitation
type GetInvitationResponse struct {
	Data *InvitationData `json:"data"`
}

// StatsResponse represents statistics about members and invitations
type StatsResponse struct {
	Data *StatsData `json:"data"`
}

// StatsData represents statistics data
type StatsData struct {
	Members     *MemberStats     `json:"members"`
	Invitations *InvitationStats `json:"invitations"`
}

// MemberStats represents member statistics
type MemberStats struct {
	TotalActive int `json:"totalActive"`
	Owners      int `json:"owners"`
	Admins      int `json:"admins"`
	Members     int `json:"members"`
	JoinedToday int `json:"joinedToday"`
}

// InvitationStats represents invitation statistics
type InvitationStats struct {
	TotalInvitations   int `json:"totalInvitations"`
	PendingInvitations int `json:"pendingInvitations"`
	AcceptedToday      int `json:"acceptedToday"`
	RevokedTotal       int `json:"revokedTotal"`
	ExpiredTotal       int `json:"expiredTotal"`
}
