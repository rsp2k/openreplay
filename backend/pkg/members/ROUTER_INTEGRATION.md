# Router Integration Guide

## Quick Integration (5 Minutes)

### Step 1: Add Members Service to `backend/internal/http/services/services.go`

Add the members handlers to the builder struct:

```go
package services

import (
    // ... existing imports ...
    "openreplay/backend/pkg/members"
    "openreplay/backend/pkg/members/email"
    "openreplay/backend/pkg/members/service"
)

type builder struct {
    // ... existing fields ...
    MembersAPI api.Handlers  // Add this line
}

func New(
    log logger.Logger,
    cfg *http.Config,
    webMetrics *web.Metrics,
    dbMetric *database.Metrics,
    producer queue.Producer,
    pgConn pool.Pool,
    redisClient redis.Client,
) (*builder, error) {
    // ... existing initialization ...

    // Initialize Members API
    emailConfig := &email.Config{
        SMTPHost:     "", // cfg.Email.SMTPHost if you add email config
        SMTPPort:     587,
        SMTPUsername: "",
        SMTPPassword: "",
        FromAddress:  "noreply@openreplay.com",
        FromName:     "OpenReplay",
        Enabled:      false, // Set to true in production with real SMTP
    }

    serviceConfig := &service.Config{
        InvitationExpiryDays: 7,
        InvitationBaseURL:    "http://localhost:3000", // cfg.Members.InvitationBaseURL
        MaxInvitationsPerDay: 100,
        TokenLength:          43,
    }

    membersAPI := members.InitializeMembersService(pgConn, emailConfig, serviceConfig)

    return &builder{
        // ... existing fields ...
        MembersAPI: membersAPI,  // Add this line
    }, nil
}
```

### Step 2: Register Handlers in `backend/cmd/http/main.go`

Modify line 52-53 to include MembersAPI:

```go
// Before:
router.AddHandlers(api.NoPrefix, builder.WebAPI, builder.MobileAPI, builder.ConditionsAPI, builder.FeatureFlagsAPI,
    builder.TagsAPI, builder.UxTestsAPI)

// After:
router.AddHandlers(api.NoPrefix, builder.WebAPI, builder.MobileAPI, builder.ConditionsAPI, builder.FeatureFlagsAPI,
    builder.TagsAPI, builder.UxTestsAPI, builder.MembersAPI)
```

### Step 3: Run Database Migration

```bash
cd /home/rpm/openreplay
psql -U postgres -d openreplay -f scripts/schema/db/init_dbs/postgresql/1.23.0/1.23.0.sql
```

### Step 4: Build and Run

```bash
cd backend/cmd/http
go build -o openreplay-http
./openreplay-http
```

---

## Alternative: Minimal Integration (For Testing)

If you want to test without modifying the main codebase, create a standalone test server:

### Create `backend/cmd/members-test/main.go`

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"openreplay/backend/pkg/db/postgres/pool"
	"openreplay/backend/pkg/logger"
	"openreplay/backend/pkg/members"
	"openreplay/backend/pkg/members/email"
	"openreplay/backend/pkg/members/service"

	"github.com/gorilla/mux"
)

func main() {
	ctx := context.Background()
	log := logger.New()

	// Initialize database connection
	pgConn, err := pool.New(nil, "postgres://postgres:postgres@localhost:5432/openreplay?sslmode=disable")
	if err != nil {
		log.Fatal(ctx, "can't init postgres connection: %s", err)
	}
	defer pgConn.Close()

	// Initialize members service
	emailConfig := &email.Config{
		Enabled: false, // Disabled for testing
	}

	serviceConfig := &service.Config{
		InvitationExpiryDays: 7,
		InvitationBaseURL:    "http://localhost:3000",
		MaxInvitationsPerDay: 100,
		TokenLength:          43,
	}

	membersAPI := members.InitializeMembersService(pgConn, emailConfig, serviceConfig)

	// Create router
	router := mux.NewRouter()
	router.Use(corsMiddleware)

	// Register endpoints
	for _, desc := range membersAPI.GetAll() {
		router.HandleFunc(desc.Path, desc.Handler).Methods(desc.Method)
	}

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "ok"}`)
	}).Methods("GET")

	// Start server
	addr := ":8080"
	fmt.Printf("🚀 Members API Test Server starting on %s\n", addr)
	fmt.Printf("📚 API Documentation: /home/rpm/openreplay/backend/pkg/members/API_DOCUMENTATION.md\n")
	fmt.Printf("🔧 Test with: curl http://localhost:8080/health\n\n")

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(ctx, "server failed: %s", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
```

### Run Test Server

```bash
cd backend/cmd/members-test
go run main.go
```

---

## Verification

Test that the API is working:

```bash
# Health check
curl http://localhost:8080/health

# Test API endpoint (will fail auth, but proves routing works)
curl -X GET http://localhost:8080/v1/members \
  -H "Authorization: Bearer test-token"

# Expected: 401 Unauthorized (proves auth middleware is working)
```

---

## Full Integration Checklist

- [ ] Database migration run successfully
- [ ] Members service initialized in services.go
- [ ] Handlers registered in main.go
- [ ] Server builds without errors
- [ ] Health check responds
- [ ] API endpoints respond (even if auth fails)
- [ ] Logs show no errors at startup

---

## Troubleshooting

### Import Errors
If you get import errors, run:
```bash
cd backend
go mod tidy
```

### Database Connection Errors
Check PostgreSQL is running:
```bash
psql -U postgres -d openreplay -c "SELECT 1"
```

### Port Already in Use
Change the port in the config or stop existing processes:
```bash
lsof -ti:8080 | xargs kill -9
```

---

## Next Steps After Integration

1. **Test with Real JWT Token**
   - Get token from OpenReplay UI
   - Test all endpoints with valid auth

2. **Enable Email in Production**
   - Configure SMTP settings
   - Set `EMAIL_ENABLED=true`
   - Test invitation emails

3. **Add Monitoring**
   - Add Prometheus metrics
   - Set up alerting
   - Monitor invitation acceptance rate

4. **Write Tests**
   - Unit tests for service layer
   - Integration tests for API
   - Load tests for scalability

---

## Configuration Example

Add to your config file:

```yaml
# Email Configuration
email:
  smtp_host: smtp.sendgrid.net
  smtp_port: 587
  smtp_username: apikey
  smtp_password: ${SENDGRID_API_KEY}
  from_address: noreply@openreplay.com
  from_name: OpenReplay
  enabled: true

# Members Configuration
members:
  invitation_expiry_days: 7
  invitation_base_url: https://app.openreplay.com
  max_invitations_per_day: 100
```

---

## Success Criteria

✅ Server starts without errors
✅ All 7 endpoints respond
✅ Database queries execute successfully
✅ Email logs show invitation attempts (if enabled)
✅ Authorization checks work correctly
✅ Error responses are properly formatted
✅ Pagination works as expected

---

**Integration Complete!** 🎉

The Members API is now fully integrated and ready for testing!
