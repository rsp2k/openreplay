#!/bin/bash

# Team Member Management API - Test Script
# This script tests all API endpoints for the Members API

set -e

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8080/api}"
TOKEN="${JWT_TOKEN:-test-token-replace-with-real-jwt}"
COLORS=true

# Colors
if [ "$COLORS" = true ]; then
    RED='\033[0;31m'
    GREEN='\033[0;32m'
    YELLOW='\033[1;33m'
    BLUE='\033[0;34m'
    MAGENTA='\033[0;35m'
    CYAN='\033[0;36m'
    NC='\033[0m' # No Color
else
    RED=''
    GREEN=''
    YELLOW=''
    BLUE=''
    MAGENTA=''
    CYAN=''
    NC=''
fi

# Helper functions
print_header() {
    echo ""
    echo -e "${CYAN}========================================${NC}"
    echo -e "${CYAN}$1${NC}"
    echo -e "${CYAN}========================================${NC}"
    echo ""
}

print_test() {
    echo -e "${YELLOW}▶ Test: $1${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ $1${NC}"
}

make_request() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4

    print_test "$description"

    echo -e "${MAGENTA}Request:${NC} $method $BASE_URL$endpoint"

    if [ -n "$data" ]; then
        echo -e "${MAGENTA}Data:${NC} $data"
    fi

    local response
    local http_code

    if [ -n "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Authorization: Bearer $TOKEN" \
            -H "Content-Type: application/json" \
            -d "$data")
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Authorization: Bearer $TOKEN")
    fi

    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    echo -e "${MAGENTA}Response Code:${NC} $http_code"
    echo -e "${MAGENTA}Response Body:${NC}"
    echo "$body" | jq '.' 2>/dev/null || echo "$body"

    echo ""

    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        print_success "Test passed (HTTP $http_code)"
    elif [ "$http_code" -eq 401 ]; then
        print_error "Authentication failed - Please set JWT_TOKEN environment variable"
        echo -e "${YELLOW}Example: export JWT_TOKEN='your-jwt-token-here'${NC}"
    elif [ "$http_code" -eq 403 ]; then
        print_error "Forbidden - Insufficient permissions"
    else
        print_error "Test failed (HTTP $http_code)"
    fi

    echo ""
    echo "---"
}

# Main test suite
print_header "Team Member Management API - Test Suite"

print_info "Base URL: $BASE_URL"
print_info "Using Token: ${TOKEN:0:20}..."
echo ""

# Test 1: Health Check (if available)
print_header "Test 1: Health Check"
if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    print_success "API server is reachable"
else
    print_info "Health endpoint not available (this is OK)"
fi

# Test 2: Invite Member
print_header "Test 2: Invite Member (POST /v1/members)"
make_request "POST" "/v1/members" \
    '{"email":"test@example.com","name":"Test User","role":"member"}' \
    "Invite a new team member"

# Test 3: List Members
print_header "Test 3: List Members (GET /v1/members)"
make_request "GET" "/v1/members?limit=10&status=active" \
    "" \
    "List all active members"

# Test 4: List with Filters
print_header "Test 4: List Members with Role Filter"
make_request "GET" "/v1/members?role=admin&limit=5" \
    "" \
    "List admin users only"

# Test 5: Get Specific Member
print_header "Test 5: Get Member Details (GET /v1/members/{userId})"
make_request "GET" "/v1/members/1" \
    "" \
    "Get details for user ID 1"

# Test 6: Update Member
print_header "Test 6: Update Member (PATCH /v1/members/{userId})"
make_request "PATCH" "/v1/members/2" \
    '{"name":"Updated Name"}' \
    "Update member name"

# Test 7: Get Statistics
print_header "Test 7: Get Statistics (GET /v1/members/stats)"
make_request "GET" "/v1/members/stats" \
    "" \
    "Get member and invitation statistics"

# Test 8: Resend Invitation
print_header "Test 8: Resend Invitation (POST /v1/members/{invitationId}/resend-invitation)"
make_request "POST" "/v1/members/1/resend-invitation" \
    "" \
    "Resend invitation for invitation ID 1"

# Test 9: Remove Member (commented out for safety)
print_header "Test 9: Remove Member (DELETE /v1/members/{userId})"
print_info "Skipped - Uncomment to test member removal"
echo -e "${YELLOW}To test: make_request \"DELETE\" \"/v1/members/999\" \"\" \"Remove member\"${NC}"
echo ""

# Test 10: Error Handling - Invalid Email
print_header "Test 10: Error Handling - Invalid Email"
make_request "POST" "/v1/members" \
    '{"email":"invalid-email","name":"Test","role":"member"}' \
    "Test validation error for invalid email"

# Test 11: Error Handling - Invalid Role
print_header "Test 11: Error Handling - Invalid Role"
make_request "POST" "/v1/members" \
    '{"email":"test2@example.com","name":"Test","role":"superuser"}' \
    "Test validation error for invalid role"

# Test 12: Error Handling - Missing Required Field
print_header "Test 12: Error Handling - Missing Email"
make_request "POST" "/v1/members" \
    '{"name":"Test User","role":"member"}' \
    "Test validation error for missing email"

# Test 13: Pagination
print_header "Test 13: Pagination Test"
make_request "GET" "/v1/members?limit=2&offset=0" \
    "" \
    "Get first page (limit=2, offset=0)"

# Test 14: Invalid User ID
print_header "Test 14: Error Handling - Non-existent User"
make_request "GET" "/v1/members/999999" \
    "" \
    "Test 404 error for non-existent user"

# Summary
print_header "Test Suite Complete"
print_info "Review the results above"
print_info "Expected behaviors:"
echo "  • 200/201 - Successful requests with valid auth"
echo "  • 401 - If JWT token is invalid/missing"
echo "  • 403 - If user lacks permissions"
echo "  • 404 - For non-existent resources"
echo "  • 400 - For validation errors"
echo ""
print_info "Next Steps:"
echo "  1. Set JWT_TOKEN environment variable with valid token"
echo "  2. Run: export JWT_TOKEN='your-jwt-token'"
echo "  3. Run this script again: ./test-members-api.sh"
echo ""
print_success "Test script execution finished!"
