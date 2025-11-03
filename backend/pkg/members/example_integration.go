package members

import (
	"fmt"
	"openreplay/backend/pkg/members/api"
	"openreplay/backend/pkg/members/db/postgres"
	"openreplay/backend/pkg/members/email"
	"openreplay/backend/pkg/members/service"

	"github.com/jackc/pgx/v4/pgxpool"
)

// ExampleIntegration demonstrates how to initialize and integrate the members service
// This would be called from backend/cmd/http/main.go

func ExampleIntegration() {
	// This is example code showing how to integrate the members service
	// into the main OpenReplay HTTP service

	// 1. Initialize database connections (already exists in main.go)
	// dbPool := initializeDatabasePool()

	// 2. Initialize email configuration
	emailConfig := &email.Config{
		SMTPHost:     "smtp.example.com",
		SMTPPort:     587,
		SMTPUsername: "noreply@openreplay.com",
		SMTPPassword: "secret",
		FromAddress:  "noreplay@openreplay.com",
		FromName:     "OpenReplay",
		Enabled:      false, // Set to true in production
	}

	// 3. Initialize service configuration
	serviceConfig := &service.Config{
		InvitationExpiryDays: 7,
		InvitationBaseURL:    "https://app.openreplay.com",
		MaxInvitationsPerDay: 100,
		TokenLength:          43,
	}

	// This would be the actual integration code:
	// initializeMembersService(dbPool, emailConfig, serviceConfig)

	// Suppress unused variable warnings for this example
	_ = emailConfig
	_ = serviceConfig
}

// InitializeMembersService initializes the members service and returns API handlers
// This function would be called from backend/cmd/http/main.go
func InitializeMembersService(
	dbPool *pgxpool.Pool,
	emailConfig *email.Config,
	serviceConfig *service.Config,
) api.Handlers {
	// Initialize database layers
	invitationsDB := postgres.NewInvitationsDB(dbPool)
	membersDB := postgres.NewMembersDB(dbPool)

	// Initialize email sender
	emailSender := email.NewSender(emailConfig)

	// Initialize service
	membersService := service.NewService(
		invitationsDB,
		membersDB,
		emailSender,
		serviceConfig,
	)

	// Initialize API handlers
	jsonSizeLimit := int64(10 * 1024 * 1024) // 10MB
	handlers := api.NewHandlers(membersService, jsonSizeLimit)

	return handlers
}

// Example of integrating into backend/cmd/http/main.go:
/*

func main() {
    // ... existing initialization ...

    // Initialize database pool
    dbPool := initDBPool(cfg)

    // Initialize members service
    emailConfig := &email.Config{
        SMTPHost:     cfg.Email.SMTPHost,
        SMTPPort:     cfg.Email.SMTPPort,
        SMTPUsername: cfg.Email.SMTPUsername,
        SMTPPassword: cfg.Email.SMTPPassword,
        FromAddress:  cfg.Email.FromAddress,
        FromName:     cfg.Email.FromName,
        Enabled:      cfg.Email.Enabled,
    }

    serviceConfig := &service.Config{
        InvitationExpiryDays: cfg.Members.InvitationExpiryDays,
        InvitationBaseURL:    cfg.Members.InvitationBaseURL,
        MaxInvitationsPerDay: cfg.Members.MaxInvitationsPerDay,
        TokenLength:          43,
    }

    membersHandlers := members.InitializeMembersService(dbPool, emailConfig, serviceConfig)

    // Register with router
    router.AddHandlers(api.NoPrefix, membersHandlers)

    // ... rest of initialization ...
}

*/

// Example configuration structure to add to your config:
/*

type Config struct {
    // ... existing config fields ...

    Email struct {
        SMTPHost     string `env:"EMAIL_SMTP_HOST" envDefault:"smtp.example.com"`
        SMTPPort     int    `env:"EMAIL_SMTP_PORT" envDefault:"587"`
        SMTPUsername string `env:"EMAIL_SMTP_USERNAME"`
        SMTPPassword string `env:"EMAIL_SMTP_PASSWORD"`
        FromAddress  string `env:"EMAIL_FROM_ADDRESS" envDefault:"noreply@openreplay.com"`
        FromName     string `env:"EMAIL_FROM_NAME" envDefault:"OpenReplay"`
        Enabled      bool   `env:"EMAIL_ENABLED" envDefault:"false"`
    }

    Members struct {
        InvitationExpiryDays int    `env:"INVITATION_EXPIRY_DAYS" envDefault:"7"`
        InvitationBaseURL    string `env:"INVITATION_BASE_URL" envDefault:"http://localhost:3000"`
        MaxInvitationsPerDay int    `env:"MAX_INVITATIONS_PER_DAY" envDefault:"100"`
    }
}

*/

// Example .env configuration:
/*

# Email Configuration
EMAIL_SMTP_HOST=smtp.example.com
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USERNAME=noreplay@openreplay.com
EMAIL_SMTP_PASSWORD=your-smtp-password
EMAIL_FROM_ADDRESS=noreplay@openreplay.com
EMAIL_FROM_NAME=OpenReplay
EMAIL_ENABLED=false  # Set to true in production

# Invitation Configuration
INVITATION_EXPIRY_DAYS=7
INVITATION_BASE_URL=https://app.openreplay.com
MAX_INVITATIONS_PER_DAY=100

*/

func printIntegrationInstructions() {
	fmt.Println(`
========================================
Members API Integration Instructions
========================================

1. Add configuration to your config struct (see example above)

2. Add environment variables to .env file

3. In backend/cmd/http/main.go, initialize the members service:

   membersHandlers := members.InitializeMembersService(dbPool, emailConfig, serviceConfig)
   router.AddHandlers(api.NoPrefix, membersHandlers)

4. Run database migration:

   psql -U postgres -d openreplay -f scripts/schema/db/init_dbs/postgresql/1.23.0/1.23.0.sql

5. Test the API:

   curl -X POST http://localhost:8080/api/v1/members \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"email": "user@example.com", "name": "John Doe", "role": "member"}'

6. Check logs for invitation email output (if EMAIL_ENABLED=false)

========================================
`)
}
