package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// serviceImpl implements the Members interface
type serviceImpl struct {
	invitationsDB InvitationsStorage
	membersDB     MembersStorage
	emailSender   EmailSender
	config        *Config
}

// NewService creates a new members service
func NewService(
	invitationsDB InvitationsStorage,
	membersDB MembersStorage,
	emailSender EmailSender,
	config *Config,
) Members {
	if config == nil {
		config = DefaultConfig()
	}
	return &serviceImpl{
		invitationsDB: invitationsDB,
		membersDB:     membersDB,
		emailSender:   emailSender,
		config:        config,
	}
}

// InviteMember sends an invitation to join the organization
func (s *serviceImpl) InviteMember(ctx context.Context, req *InviteRequest) (*Invitation, error) {
	// Validate email
	if !isValidEmail(req.Email) {
		return nil, ErrInvalidEmail
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Validate role
	if !isValidRole(req.Role) {
		return nil, ErrInvalidRole
	}

	// Check if user already exists
	exists, err := s.membersDB.CheckUserExists(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if exists {
		return nil, ErrUserExists
	}

	// Check if pending invitation already exists
	pending, err := s.invitationsDB.GetPendingInvitationByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check pending invitations: %w", err)
	}
	if pending != nil {
		return nil, ErrInvitationExists
	}

	// Generate secure token
	token, err := generateSecureToken(s.config.TokenLength)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Hash token for storage
	tokenHash, err := hashToken(token)
	if err != nil {
		return nil, fmt.Errorf("failed to hash token: %w", err)
	}

	// Calculate expiration
	expiresAt := time.Now().Add(time.Duration(s.config.InvitationExpiryDays) * 24 * time.Hour)

	// Create invitation in database
	invitation, err := s.invitationsDB.CreateInvitation(ctx, req, token, tokenHash, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	// Send invitation email
	invitationURL := fmt.Sprintf("%s/accept-invitation?token=%s", s.config.InvitationBaseURL, token)
	err = s.emailSender.SendInvitation(ctx, &EmailInvitationData{
		To:            req.Email,
		Name:          req.Name,
		InvitationURL: invitationURL,
		ExpiresAt:     expiresAt,
		Role:          req.Role,
	})
	if err != nil {
		// Log error but don't fail the invitation creation
		// The invitation can be resent later
		fmt.Printf("Warning: failed to send invitation email: %v\n", err)
	} else {
		// Mark as sent
		_ = s.invitationsDB.UpdateInvitationSent(ctx, invitation.ID)
	}

	// Create 'sent' event (if email was sent successfully)
	if err == nil {
		_ = s.invitationsDB.CreateInvitationEvent(ctx, invitation.ID, "sent", &req.ActorID)
	}

	return invitation, nil
}

// ResendInvitation resends an invitation email
func (s *serviceImpl) ResendInvitation(ctx context.Context, invitationID int, actorID int) (*Invitation, error) {
	// Get invitation
	invitation, err := s.invitationsDB.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return nil, err
	}

	// Validate invitation state
	if !invitation.IsValid() {
		switch invitation.InvitationStatus() {
		case "expired":
			return nil, ErrInvitationExpired
		case "accepted":
			return nil, ErrInvitationAccepted
		case "revoked":
			return nil, ErrInvitationRevoked
		}
	}

	// Send invitation email
	invitationURL := fmt.Sprintf("%s/accept-invitation?token=%s", s.config.InvitationBaseURL, invitation.Token)
	err = s.emailSender.SendInvitation(ctx, &EmailInvitationData{
		To:            invitation.Email,
		Name:          invitation.Name,
		InvitationURL: invitationURL,
		ExpiresAt:     invitation.ExpiresAt,
		Role:          invitation.Role,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to send invitation email: %w", err)
	}

	// Update sent timestamp
	err = s.invitationsDB.UpdateInvitationSent(ctx, invitationID)
	if err != nil {
		return nil, fmt.Errorf("failed to update invitation: %w", err)
	}

	// Create 'resent' event
	_ = s.invitationsDB.CreateInvitationEvent(ctx, invitationID, "resent", &actorID)

	// Get updated invitation
	invitation, err = s.invitationsDB.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return nil, err
	}

	return invitation, nil
}

// AcceptInvitation accepts an invitation and creates user account
func (s *serviceImpl) AcceptInvitation(ctx context.Context, token string, password string) (*Member, error) {
	// Hash token to find invitation
	tokenHash, err := hashToken(token)
	if err != nil {
		return nil, fmt.Errorf("failed to hash token: %w", err)
	}

	// Get invitation by token
	invitation, err := s.invitationsDB.GetInvitationByToken(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	// Validate invitation
	if !invitation.IsValid() {
		switch invitation.InvitationStatus() {
		case "expired":
			return nil, ErrInvitationExpired
		case "accepted":
			return nil, ErrInvitationAccepted
		case "revoked":
			return nil, ErrInvitationRevoked
		}
	}

	// Hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	userID, err := s.membersDB.CreateUser(ctx, invitation.Email, invitation.Name, invitation.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create basic auth
	err = s.membersDB.CreateBasicAuth(ctx, userID, string(passwordHash))
	if err != nil {
		return nil, fmt.Errorf("failed to create basic auth: %w", err)
	}

	// Mark invitation as accepted
	err = s.invitationsDB.AcceptInvitation(ctx, invitation.ID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to accept invitation: %w", err)
	}

	// Get created user
	member, err := s.membersDB.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created user: %w", err)
	}

	return member, nil
}

// RevokeInvitation revokes a pending invitation
func (s *serviceImpl) RevokeInvitation(ctx context.Context, invitationID int, actorID int, reason string) error {
	// Get invitation
	invitation, err := s.invitationsDB.GetInvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}

	// Check if already accepted
	if invitation.AcceptedAt != nil {
		return ErrInvitationAccepted
	}

	// Revoke invitation
	err = s.invitationsDB.RevokeInvitation(ctx, invitationID, actorID, reason)
	if err != nil {
		return err
	}

	return nil
}

// GetInvitation retrieves an invitation by ID
func (s *serviceImpl) GetInvitation(ctx context.Context, invitationID int) (*Invitation, error) {
	return s.invitationsDB.GetInvitationByID(ctx, invitationID)
}

// ListInvitations lists all invitations with filters
func (s *serviceImpl) ListInvitations(ctx context.Context, filters *ListMembersFilters) ([]*Invitation, int, error) {
	// Set defaults
	if filters.Limit == 0 {
		filters.Limit = 50
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	return s.invitationsDB.ListInvitations(ctx, filters)
}

// ListMembers lists all members with filters
func (s *serviceImpl) ListMembers(ctx context.Context, filters *ListMembersFilters) (*ListMembersResult, error) {
	// Set defaults
	if filters.Limit == 0 {
		filters.Limit = 50
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	members, total, err := s.membersDB.ListMembers(ctx, filters)
	if err != nil {
		return nil, err
	}

	return &ListMembersResult{
		Members: members,
		Pagination: PaginationMetadata{
			Total:  total,
			Limit:  filters.Limit,
			Offset: filters.Offset,
		},
	}, nil
}

// GetMember retrieves a member by user ID
func (s *serviceImpl) GetMember(ctx context.Context, userID int) (*Member, error) {
	return s.membersDB.GetUserByID(ctx, userID)
}

// UpdateMember updates a member's information
func (s *serviceImpl) UpdateMember(ctx context.Context, userID int, updates *MemberUpdates, actorID int) (*Member, error) {
	// Validate role if being updated
	if updates.Role != nil && !isValidRole(*updates.Role) {
		return nil, ErrInvalidRole
	}

	// Get current member to check permissions
	member, err := s.membersDB.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check if trying to modify owner (only owner can change owner role)
	if member.Role == "owner" && updates.Role != nil && *updates.Role != "owner" {
		// Would need to check if actor is owner - for now, prevent
		return nil, ErrCannotRemoveOwner
	}

	// Update member
	err = s.membersDB.UpdateMember(ctx, userID, updates)
	if err != nil {
		return nil, err
	}

	// Get updated member
	return s.membersDB.GetUserByID(ctx, userID)
}

// RemoveMember removes a member from the organization
func (s *serviceImpl) RemoveMember(ctx context.Context, userID int, actorID int) error {
	// Cannot remove yourself
	if userID == actorID {
		return ErrCannotRemoveSelf
	}

	// Get member
	member, err := s.membersDB.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// Cannot remove owner
	if member.Role == "owner" {
		return ErrCannotRemoveOwner
	}

	// Remove member (soft delete)
	return s.membersDB.RemoveMember(ctx, userID)
}

// GetInvitationStats returns statistics about invitations
func (s *serviceImpl) GetInvitationStats(ctx context.Context) (*InvitationStats, error) {
	return s.invitationsDB.GetInvitationStats(ctx)
}

// GetInvitationEvents returns the event history for an invitation
func (s *serviceImpl) GetInvitationEvents(ctx context.Context, invitationID int) ([]*InvitationEvent, error) {
	return s.invitationsDB.GetInvitationEvents(ctx, invitationID)
}

// Helper functions

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken(length int) (string, error) {
	// Generate random bytes
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Encode as URL-safe base64
	token := base64.RawURLEncoding.EncodeToString(bytes)

	// Trim to desired length
	if len(token) > length {
		token = token[:length]
	}

	return token, nil
}

// hashToken hashes a token using bcrypt
func hashToken(token string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(token), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash token: %w", err)
	}
	return string(hash), nil
}

// isValidEmail validates an email address
func isValidEmail(email string) bool {
	// Simple regex for email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// isValidRole validates a role string
func isValidRole(role string) bool {
	switch role {
	case "owner", "admin", "member":
		return true
	default:
		return false
	}
}
