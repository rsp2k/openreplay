package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"openreplay/backend/pkg/members/service"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Handlers defines the API handlers interface following OpenReplay conventions
type Handlers interface {
	GetAll() []*Description
}

// Description describes an API endpoint
type Description struct {
	Path    string
	Handler http.HandlerFunc
	Method  string
}

// handlersImpl implements the Handlers interface
type handlersImpl struct {
	service       service.Members
	jsonSizeLimit int64
}

// NewHandlers creates a new handlers instance
func NewHandlers(service service.Members, jsonSizeLimit int64) Handlers {
	if jsonSizeLimit == 0 {
		jsonSizeLimit = 10 * 1024 * 1024 // 10MB default
	}

	return &handlersImpl{
		service:       service,
		jsonSizeLimit: jsonSizeLimit,
	}
}

// GetAll returns all API endpoint descriptions
func (h *handlersImpl) GetAll() []*Description {
	return []*Description{
		// Member invitations
		{"/v1/members", h.inviteMember, "POST"},
		{"/v1/members/{userId}/resend-invitation", h.resendInvitation, "POST"},

		// Member management
		{"/v1/members", h.listMembers, "GET"},
		{"/v1/members/stats", h.getStats, "GET"}, // Must come before {userId} route
		{"/v1/members/{userId}", h.getMember, "GET"},
		{"/v1/members/{userId}", h.updateMember, "PATCH"},
		{"/v1/members/{userId}", h.removeMember, "DELETE"},
	}
}

// inviteMember handles POST /v1/members - Invite a new member
func (h *handlersImpl) inviteMember(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user from context
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Check permissions (owner or admin only)
	if user.Role != "owner" && user.Role != "admin" {
		h.respondWithError(w, http.StatusForbidden, "insufficient permissions", startTime)
		return
	}

	// Parse request
	var req InviteMemberRequest
	if err := h.parseJSON(r, &req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid request: %v", err), startTime)
		return
	}

	// Validate required fields
	if req.Email == "" {
		h.respondWithError(w, http.StatusBadRequest, "email is required", startTime)
		return
	}
	if req.Role == "" {
		req.Role = "member" // Default role
	}

	// Convert to service request
	svcReq := &service.InviteRequest{
		Email:    req.Email,
		Name:     req.Name,
		Role:     req.Role,
		Projects: req.Projects,
		ActorID:  user.UserID,
	}

	// Call service
	invitation, err := h.service.InviteMember(r.Context(), svcReq)
	if err != nil {
		statusCode := h.errorToStatusCode(err)
		h.respondWithError(w, statusCode, err.Error(), startTime)
		return
	}

	// Build response
	response := &InviteMemberResponse{
		Data: &InvitationData{
			InvitationID: invitation.ID,
			Email:        invitation.Email,
			Name:         invitation.Name,
			Role:         invitation.Role,
			Status:       invitation.Status,
			InvitedAt:    invitation.CreatedAt,
			ExpiresAt:    invitation.ExpiresAt,
		},
	}

	h.respondWithJSON(w, http.StatusCreated, response, startTime)
}

// listMembers handles GET /v1/members - List all members
func (h *handlersImpl) listMembers(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Parse query parameters
	query := r.URL.Query()
	filters := &service.ListMembersFilters{
		Status: query.Get("status"),
		Role:   query.Get("role"),
		Limit:  parseIntParam(query.Get("limit"), 50),
		Offset: parseIntParam(query.Get("offset"), 0),
	}

	// Validate limits
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	// Call service
	result, err := h.service.ListMembers(r.Context(), filters)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error(), startTime)
		return
	}

	// Build response
	members := make([]*MemberData, len(result.Members))
	for i, m := range result.Members {
		members[i] = &MemberData{
			UserID:     m.UserID,
			Email:      m.Email,
			Name:       m.Name,
			Role:       m.Role,
			Status:     m.Status,
			JoinedAt:   m.JoinedAt,
			LastActive: m.LastActive,
			APIKey:     m.APIKey,
		}
	}

	response := &ListMembersResponse{
		Data: members,
		Pagination: PaginationMetadata{
			Total:  result.Pagination.Total,
			Limit:  result.Pagination.Limit,
			Offset: result.Pagination.Offset,
		},
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// getMember handles GET /v1/members/{userId} - Get a single member
func (h *handlersImpl) getMember(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Parse user ID from path
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["userId"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID", startTime)
		return
	}

	// Call service
	member, err := h.service.GetMember(r.Context(), userID)
	if err != nil {
		statusCode := h.errorToStatusCode(err)
		h.respondWithError(w, statusCode, err.Error(), startTime)
		return
	}

	// Build response
	response := &GetMemberResponse{
		Data: &MemberData{
			UserID:     member.UserID,
			Email:      member.Email,
			Name:       member.Name,
			Role:       member.Role,
			Status:     member.Status,
			JoinedAt:   member.JoinedAt,
			LastActive: member.LastActive,
			APIKey:     member.APIKey,
		},
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// updateMember handles PATCH /v1/members/{userId} - Update a member
func (h *handlersImpl) updateMember(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Check permissions (owner or admin only)
	if user.Role != "owner" && user.Role != "admin" {
		h.respondWithError(w, http.StatusForbidden, "insufficient permissions", startTime)
		return
	}

	// Parse user ID from path
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["userId"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID", startTime)
		return
	}

	// Parse request
	var req UpdateMemberRequest
	if err := h.parseJSON(r, &req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid request: %v", err), startTime)
		return
	}

	// Convert to service updates
	updates := &service.MemberUpdates{
		Name: req.Name,
		Role: req.Role,
	}

	// Call service
	member, err := h.service.UpdateMember(r.Context(), userID, updates, user.UserID)
	if err != nil {
		statusCode := h.errorToStatusCode(err)
		h.respondWithError(w, statusCode, err.Error(), startTime)
		return
	}

	// Build response
	response := &UpdateMemberResponse{
		Data: &MemberData{
			UserID:   member.UserID,
			Email:    member.Email,
			Name:     member.Name,
			Role:     member.Role,
			Status:   member.Status,
			JoinedAt: member.JoinedAt,
		},
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// removeMember handles DELETE /v1/members/{userId} - Remove a member
func (h *handlersImpl) removeMember(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Check permissions (owner or admin only)
	if user.Role != "owner" && user.Role != "admin" {
		h.respondWithError(w, http.StatusForbidden, "insufficient permissions", startTime)
		return
	}

	// Parse user ID from path
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["userId"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID", startTime)
		return
	}

	// Call service
	err = h.service.RemoveMember(r.Context(), userID, user.UserID)
	if err != nil {
		statusCode := h.errorToStatusCode(err)
		h.respondWithError(w, statusCode, err.Error(), startTime)
		return
	}

	// Build response
	response := &RemoveMemberResponse{
		Success: true,
		Message: "Team member removed successfully",
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// resendInvitation handles POST /v1/members/{userId}/resend-invitation - Resend invitation
func (h *handlersImpl) resendInvitation(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Check permissions (owner or admin only)
	if user.Role != "owner" && user.Role != "admin" {
		h.respondWithError(w, http.StatusForbidden, "insufficient permissions", startTime)
		return
	}

	// Parse invitation ID from path (in this case, it's userId which is actually invitationId)
	vars := mux.Vars(r)
	invitationID, err := strconv.Atoi(vars["userId"])
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid invitation ID", startTime)
		return
	}

	// Call service
	invitation, err := h.service.ResendInvitation(r.Context(), invitationID, user.UserID)
	if err != nil {
		statusCode := h.errorToStatusCode(err)
		h.respondWithError(w, statusCode, err.Error(), startTime)
		return
	}

	// Build response
	response := &ResendInvitationResponse{
		Success:   true,
		Message:   fmt.Sprintf("Invitation resent to %s", invitation.Email),
		ExpiresAt: invitation.ExpiresAt,
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// getStats handles GET /v1/members/stats - Get statistics
func (h *handlersImpl) getStats(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Get authenticated user
	user := getUserFromContext(r.Context())
	if user == nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized", startTime)
		return
	}

	// Check permissions (owner or admin only)
	if user.Role != "owner" && user.Role != "admin" {
		h.respondWithError(w, http.StatusForbidden, "insufficient permissions", startTime)
		return
	}

	// Get invitation stats
	invStats, err := h.service.GetInvitationStats(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error(), startTime)
		return
	}

	// Build response (member stats would come from a similar service method)
	response := &StatsResponse{
		Data: &StatsData{
			Invitations: &InvitationStats{
				TotalInvitations:   invStats.TotalInvitations,
				PendingInvitations: invStats.PendingInvitations,
				AcceptedToday:      invStats.AcceptedToday,
				RevokedTotal:       invStats.RevokedTotal,
				ExpiredTotal:       invStats.ExpiredTotal,
			},
		},
	}

	h.respondWithJSON(w, http.StatusOK, response, startTime)
}

// Helper functions

// parseJSON parses JSON request body
func (h *handlersImpl) parseJSON(r *http.Request, v interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()

	// Limit request size
	r.Body = http.MaxBytesReader(nil, r.Body, h.jsonSizeLimit)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	return nil
}

// respondWithJSON sends a JSON response
func (h *handlersImpl) respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}, startTime time.Time) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("Failed to encode JSON response: %v\n", err)
	}

	// Log request duration
	duration := time.Since(startTime)
	fmt.Printf("Request completed in %v with status %d\n", duration, statusCode)
}

// respondWithError sends an error response
func (h *handlersImpl) respondWithError(w http.ResponseWriter, statusCode int, message string, startTime time.Time) {
	errorResponse := &ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	h.respondWithJSON(w, statusCode, errorResponse, startTime)
}

// errorToStatusCode maps service errors to HTTP status codes
func (h *handlersImpl) errorToStatusCode(err error) int {
	switch err {
	case service.ErrUserExists, service.ErrInvitationExists:
		return http.StatusConflict
	case service.ErrUserNotFound, service.ErrInvitationNotFound:
		return http.StatusNotFound
	case service.ErrInvalidEmail, service.ErrInvalidRole:
		return http.StatusBadRequest
	case service.ErrInsufficientPerms, service.ErrCannotRemoveSelf, service.ErrCannotRemoveOwner:
		return http.StatusForbidden
	case service.ErrInvitationExpired, service.ErrInvitationRevoked, service.ErrInvitationAccepted:
		return http.StatusGone
	default:
		return http.StatusInternalServerError
	}
}

// parseIntParam parses an integer query parameter with a default value
func parseIntParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return parsed
}

// User represents an authenticated user (simplified for this context)
type User struct {
	UserID int
	Email  string
	Name   string
	Role   string
}

// getUserFromContext retrieves the authenticated user from request context
// This would be set by the auth middleware
func getUserFromContext(ctx context.Context) *User {
	// In production, this would retrieve the user from context set by auth middleware
	// For now, return a placeholder
	userData := ctx.Value("userData")
	if userData == nil {
		return nil
	}

	// Type assertion to convert to User
	if user, ok := userData.(*User); ok {
		return user
	}

	return nil
}
