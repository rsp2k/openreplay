# Team Member Management API Documentation

**Version:** 1.0.0
**Base URL:** `http://localhost:8080/api` (development) or `https://your-domain.com/api` (production)
**Authentication:** Bearer JWT Token

---

## Table of Contents

1. [Authentication](#authentication)
2. [Endpoints Overview](#endpoints-overview)
3. [Invite Member](#1-invite-member)
4. [List Members](#2-list-members)
5. [Get Member](#3-get-member)
6. [Update Member](#4-update-member)
7. [Remove Member](#5-remove-member)
8. [Resend Invitation](#6-resend-invitation)
9. [Get Statistics](#7-get-statistics-bonus)
10. [Error Responses](#error-responses)
11. [Rate Limiting](#rate-limiting)

---

## Authentication

All API endpoints require authentication using a **Bearer JWT token**.

### Headers Required
```http
Authorization: Bearer <your_jwt_token>
Content-Type: application/json
```

### Permissions
- **Owner** and **Admin** roles can access all member management endpoints
- **Member** role has read-only access (list and get)

---

## Endpoints Overview

| Method | Endpoint | Description | Auth Required | Min Role |
|--------|----------|-------------|---------------|----------|
| POST   | `/v1/members` | Invite new member | Yes | Admin/Owner |
| GET    | `/v1/members` | List all members | Yes | Member |
| GET    | `/v1/members/{userId}` | Get member details | Yes | Member |
| PATCH  | `/v1/members/{userId}` | Update member | Yes | Admin/Owner |
| DELETE | `/v1/members/{userId}` | Remove member | Yes | Admin/Owner |
| POST   | `/v1/members/{invitationId}/resend-invitation` | Resend invitation | Yes | Admin/Owner |
| GET    | `/v1/members/stats` | Get statistics | Yes | Admin/Owner |

---

## 1. Invite Member

Sends an invitation email to a new team member.

### Request

**Endpoint:** `POST /v1/members`

**Headers:**
```http
Authorization: Bearer <token>
Content-Type: application/json
```

**Body:**
```json
{
  "email": "user@example.com",
  "name": "John Doe",
  "role": "member"
}
```

**Parameters:**
- `email` (string, required) - Email address of the invitee
- `name` (string, optional) - Full name of the invitee
- `role` (string, required) - Role: `owner`, `admin`, or `member` (default: `member`)
- `projects` (array, optional) - List of project IDs for project-specific access (future feature)

### Response

**Status:** `201 Created`

```json
{
  "data": {
    "invitationId": 42,
    "email": "user@example.com",
    "name": "John Doe",
    "role": "member",
    "status": "pending",
    "invitedAt": "2025-11-03T10:30:00Z",
    "expiresAt": "2025-11-10T10:30:00Z"
  }
}
```

### Error Responses

- **400 Bad Request** - Invalid email or role
- **401 Unauthorized** - Missing or invalid token
- **403 Forbidden** - Insufficient permissions (not admin/owner)
- **409 Conflict** - User already exists or pending invitation exists

### Example

```bash
curl -X POST http://localhost:8080/api/v1/members \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "name": "John Doe",
    "role": "member"
  }'
```

---

## 2. List Members

Retrieves a paginated list of team members.

### Request

**Endpoint:** `GET /v1/members`

**Headers:**
```http
Authorization: Bearer <token>
```

**Query Parameters:**
- `status` (string, optional) - Filter by status: `active`, `inactive`, `all` (default: `active`)
- `role` (string, optional) - Filter by role: `owner`, `admin`, `member`, `all`
- `limit` (integer, optional) - Results per page: 1-100 (default: 50)
- `offset` (integer, optional) - Pagination offset (default: 0)

### Response

**Status:** `200 OK`

```json
{
  "data": [
    {
      "userId": 1,
      "email": "admin@example.com",
      "name": "Admin User",
      "role": "owner",
      "status": "active",
      "joinedAt": "2025-01-01T00:00:00Z",
      "lastActive": "2025-11-03T09:15:00Z",
      "apiKey": "key_***xyz"
    },
    {
      "userId": 2,
      "email": "john.doe@example.com",
      "name": "John Doe",
      "role": "member",
      "status": "active",
      "joinedAt": "2025-11-01T14:20:00Z",
      "lastActive": null,
      "apiKey": "key_***abc"
    }
  ],
  "pagination": {
    "total": 15,
    "limit": 50,
    "offset": 0
  }
}
```

### Example

```bash
# List all active members
curl -X GET "http://localhost:8080/api/v1/members?status=active&limit=10" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# List admin users only
curl -X GET "http://localhost:8080/api/v1/members?role=admin" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."

# Paginated results (page 2, 20 per page)
curl -X GET "http://localhost:8080/api/v1/members?limit=20&offset=20" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 3. Get Member

Retrieves details for a specific team member.

### Request

**Endpoint:** `GET /v1/members/{userId}`

**Headers:**
```http
Authorization: Bearer <token>
```

**Path Parameters:**
- `userId` (integer, required) - User ID

### Response

**Status:** `200 OK`

```json
{
  "data": {
    "userId": 2,
    "email": "john.doe@example.com",
    "name": "John Doe",
    "role": "member",
    "status": "active",
    "joinedAt": "2025-11-01T14:20:00Z",
    "lastActive": "2025-11-03T09:15:00Z",
    "apiKey": "key_***abc"
  }
}
```

### Error Responses

- **400 Bad Request** - Invalid user ID
- **401 Unauthorized** - Missing or invalid token
- **404 Not Found** - User not found

### Example

```bash
curl -X GET http://localhost:8080/api/v1/members/2 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 4. Update Member

Updates a team member's information (name, role).

### Request

**Endpoint:** `PATCH /v1/members/{userId}`

**Headers:**
```http
Authorization: Bearer <token>
Content-Type: application/json
```

**Path Parameters:**
- `userId` (integer, required) - User ID

**Body:**
```json
{
  "name": "John Smith",
  "role": "admin"
}
```

**Parameters:**
- `name` (string, optional) - Updated full name
- `role` (string, optional) - Updated role: `owner`, `admin`, or `member`

### Response

**Status:** `200 OK`

```json
{
  "data": {
    "userId": 2,
    "email": "john.doe@example.com",
    "name": "John Smith",
    "role": "admin",
    "status": "active",
    "joinedAt": "2025-11-01T14:20:00Z"
  }
}
```

### Error Responses

- **400 Bad Request** - Invalid user ID or role
- **401 Unauthorized** - Missing or invalid token
- **403 Forbidden** - Insufficient permissions or attempting to modify owner
- **404 Not Found** - User not found

### Example

```bash
# Update name only
curl -X PATCH http://localhost:8080/api/v1/members/2 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{"name": "John Smith"}'

# Update role to admin
curl -X PATCH http://localhost:8080/api/v1/members/2 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}'

# Update both name and role
curl -X PATCH http://localhost:8080/api/v1/members/2 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{"name": "John Smith", "role": "admin"}'
```

---

## 5. Remove Member

Removes a team member (soft delete).

### Request

**Endpoint:** `DELETE /v1/members/{userId}`

**Headers:**
```http
Authorization: Bearer <token>
```

**Path Parameters:**
- `userId` (integer, required) - User ID

### Response

**Status:** `200 OK`

```json
{
  "success": true,
  "message": "Team member removed successfully"
}
```

### Error Responses

- **400 Bad Request** - Invalid user ID
- **401 Unauthorized** - Missing or invalid token
- **403 Forbidden** - Cannot remove yourself, cannot remove owner, insufficient permissions
- **404 Not Found** - User not found

### Example

```bash
curl -X DELETE http://localhost:8080/api/v1/members/2 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 6. Resend Invitation

Resends an invitation email to a pending invitation.

### Request

**Endpoint:** `POST /v1/members/{invitationId}/resend-invitation`

**Headers:**
```http
Authorization: Bearer <token>
```

**Path Parameters:**
- `invitationId` (integer, required) - Invitation ID

### Response

**Status:** `200 OK`

```json
{
  "success": true,
  "message": "Invitation resent to user@example.com",
  "expiresAt": "2025-11-10T10:30:00Z"
}
```

### Error Responses

- **400 Bad Request** - Invalid invitation ID
- **401 Unauthorized** - Missing or invalid token
- **403 Forbidden** - Insufficient permissions
- **404 Not Found** - Invitation not found
- **410 Gone** - Invitation expired, accepted, or revoked

### Example

```bash
curl -X POST http://localhost:8080/api/v1/members/42/resend-invitation \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## 7. Get Statistics (Bonus)

Retrieves statistics about team members and invitations.

### Request

**Endpoint:** `GET /v1/members/stats`

**Headers:**
```http
Authorization: Bearer <token>
```

### Response

**Status:** `200 OK`

```json
{
  "data": {
    "invitations": {
      "totalInvitations": 50,
      "pendingInvitations": 5,
      "acceptedToday": 2,
      "revokedTotal": 3,
      "expiredTotal": 10
    }
  }
}
```

### Example

```bash
curl -X GET http://localhost:8080/api/v1/members/stats \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

## Error Responses

All error responses follow this format:

```json
{
  "error": "Bad Request",
  "message": "Detailed error message",
  "code": "OPTIONAL_ERROR_CODE"
}
```

### Common HTTP Status Codes

| Code | Status | Description |
|------|--------|-------------|
| 200 | OK | Request succeeded |
| 201 | Created | Resource created successfully |
| 400 | Bad Request | Invalid request parameters |
| 401 | Unauthorized | Missing or invalid authentication |
| 403 | Forbidden | Insufficient permissions |
| 404 | Not Found | Resource not found |
| 409 | Conflict | Resource already exists |
| 410 | Gone | Resource no longer available (expired/revoked) |
| 500 | Internal Server Error | Server error |

---

## Rate Limiting

**Default Rate Limits:**
- 100 invitations per organization per day
- 1000 API requests per hour per user

**Rate Limit Headers:**
```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 995
X-RateLimit-Reset: 1699027200
```

---

## Best Practices

### 1. Token Management
- Store JWT tokens securely (e.g., in HttpOnly cookies)
- Refresh tokens before expiration
- Use short-lived tokens (15-60 minutes)

### 2. Error Handling
- Always check HTTP status codes
- Parse error messages for user-friendly display
- Implement retry logic for 500 errors

### 3. Pagination
- Use reasonable `limit` values (10-50)
- Cache results when possible
- Show total count in UI

### 4. Invitations
- Check for existing invitations before creating duplicates
- Implement invitation expiration reminders
- Allow users to resend invitations

---

## JavaScript/TypeScript Example

```typescript
// API client example
class MembersAPI {
  constructor(private baseURL: string, private token: string) {}

  async inviteMember(email: string, name: string, role: string) {
    const response = await fetch(`${this.baseURL}/v1/members`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${this.token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ email, name, role }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }

  async listMembers(filters = {}) {
    const params = new URLSearchParams(filters);
    const response = await fetch(`${this.baseURL}/v1/members?${params}`, {
      headers: {
        'Authorization': `Bearer ${this.token}`,
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }

  async getMember(userId: number) {
    const response = await fetch(`${this.baseURL}/v1/members/${userId}`, {
      headers: {
        'Authorization': `Bearer ${this.token}`,
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }

  async updateMember(userId: number, updates: { name?: string; role?: string }) {
    const response = await fetch(`${this.baseURL}/v1/members/${userId}`, {
      method: 'PATCH',
      headers: {
        'Authorization': `Bearer ${this.token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(updates),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }

  async removeMember(userId: number) {
    const response = await fetch(`${this.baseURL}/v1/members/${userId}`, {
      method: 'DELETE',
      headers: {
        'Authorization': `Bearer ${this.token}`,
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }

  async resendInvitation(invitationId: number) {
    const response = await fetch(
      `${this.baseURL}/v1/members/${invitationId}/resend-invitation`,
      {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.token}`,
        },
      }
    );

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }

    return response.json();
  }
}

// Usage
const api = new MembersAPI('http://localhost:8080/api', 'your-jwt-token');

try {
  const result = await api.inviteMember('user@example.com', 'John Doe', 'member');
  console.log('Invitation sent:', result);
} catch (error) {
  console.error('Failed to invite member:', error.message);
}
```

---

## Python Example

```python
import requests
from typing import Optional, Dict, List

class MembersAPI:
    def __init__(self, base_url: str, token: str):
        self.base_url = base_url
        self.token = token
        self.headers = {
            'Authorization': f'Bearer {token}',
            'Content-Type': 'application/json'
        }

    def invite_member(self, email: str, name: str, role: str = 'member') -> Dict:
        """Invite a new member"""
        response = requests.post(
            f'{self.base_url}/v1/members',
            headers=self.headers,
            json={'email': email, 'name': name, 'role': role}
        )
        response.raise_for_status()
        return response.json()

    def list_members(self, status: str = 'active', role: Optional[str] = None,
                    limit: int = 50, offset: int = 0) -> Dict:
        """List all members"""
        params = {'status': status, 'limit': limit, 'offset': offset}
        if role:
            params['role'] = role

        response = requests.get(
            f'{self.base_url}/v1/members',
            headers={'Authorization': f'Bearer {self.token}'},
            params=params
        )
        response.raise_for_status()
        return response.json()

    def get_member(self, user_id: int) -> Dict:
        """Get member details"""
        response = requests.get(
            f'{self.base_url}/v1/members/{user_id}',
            headers={'Authorization': f'Bearer {self.token}'}
        )
        response.raise_for_status()
        return response.json()

    def update_member(self, user_id: int, name: Optional[str] = None,
                     role: Optional[str] = None) -> Dict:
        """Update member"""
        updates = {}
        if name:
            updates['name'] = name
        if role:
            updates['role'] = role

        response = requests.patch(
            f'{self.base_url}/v1/members/{user_id}',
            headers=self.headers,
            json=updates
        )
        response.raise_for_status()
        return response.json()

    def remove_member(self, user_id: int) -> Dict:
        """Remove member"""
        response = requests.delete(
            f'{self.base_url}/v1/members/{user_id}',
            headers={'Authorization': f'Bearer {self.token}'}
        )
        response.raise_for_status()
        return response.json()

# Usage
api = MembersAPI('http://localhost:8080/api', 'your-jwt-token')

try:
    result = api.invite_member('user@example.com', 'John Doe', 'member')
    print(f"Invitation sent: {result}")
except requests.HTTPError as e:
    print(f"Failed to invite member: {e}")
```

---

## Testing with curl

### Complete Workflow Example

```bash
# 1. Set your JWT token
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
BASE_URL="http://localhost:8080/api"

# 2. Invite a new member
curl -X POST "$BASE_URL/v1/members" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email": "newuser@example.com", "name": "New User", "role": "member"}'

# 3. List all members
curl -X GET "$BASE_URL/v1/members" \
  -H "Authorization: Bearer $TOKEN"

# 4. Get specific member (user ID 2)
curl -X GET "$BASE_URL/v1/members/2" \
  -H "Authorization: Bearer $TOKEN"

# 5. Update member role to admin
curl -X PATCH "$BASE_URL/v1/members/2" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}'

# 6. Get statistics
curl -X GET "$BASE_URL/v1/members/stats" \
  -H "Authorization: Bearer $TOKEN"

# 7. Resend invitation (invitation ID 42)
curl -X POST "$BASE_URL/v1/members/42/resend-invitation" \
  -H "Authorization: Bearer $TOKEN"

# 8. Remove member
curl -X DELETE "$BASE_URL/v1/members/2" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Support

For issues, questions, or feature requests:
- **GitHub Issues:** https://github.com/openreplay/openreplay/issues
- **Community Slack:** https://slack.openreplay.com/
- **Documentation:** https://docs.openreplay.com/

---

**Last Updated:** 2025-11-03
**API Version:** 1.0.0
