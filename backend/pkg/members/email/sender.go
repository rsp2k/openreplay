package email

import (
	"context"
	"fmt"
	"openreplay/backend/pkg/members/service"
)

// Config represents email service configuration
type Config struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	FromAddress  string
	FromName     string
	Enabled      bool // Set to false to disable email sending (dev mode)
}

// sender implements the EmailSender interface
type sender struct {
	config *Config
}

// NewSender creates a new email sender
func NewSender(config *Config) service.EmailSender {
	return &sender{config: config}
}

// SendInvitation sends an invitation email
func (s *sender) SendInvitation(ctx context.Context, data *service.EmailInvitationData) error {
	if !s.config.Enabled {
		// Email disabled (dev mode) - log instead
		fmt.Printf("📧 [EMAIL DISABLED] Would send invitation to %s\n", data.To)
		fmt.Printf("   Invitation URL: %s\n", data.InvitationURL)
		fmt.Printf("   Expires: %s\n", data.ExpiresAt.Format("2006-01-02 15:04:05"))
		return nil
	}

	// TODO: Implement actual SMTP email sending
	// For now, this is a placeholder that logs the email

	subject := "You've been invited to join OpenReplay"
	body := s.buildInvitationEmail(data)

	fmt.Printf("📧 Sending invitation email:\n")
	fmt.Printf("   To: %s\n", data.To)
	fmt.Printf("   Subject: %s\n", subject)
	fmt.Printf("   Invitation URL: %s\n", data.InvitationURL)
	fmt.Printf("   Body:\n%s\n", body)

	// In production, this would:
	// 1. Connect to SMTP server
	// 2. Send email with proper HTML formatting
	// 3. Handle errors and retries
	// 4. Track delivery status

	return nil
}

// buildInvitationEmail builds the email body
func (s *sender) buildInvitationEmail(data *service.EmailInvitationData) string {
	greeting := "Hello"
	if data.Name != "" {
		greeting = fmt.Sprintf("Hello %s", data.Name)
	}

	expiresFormatted := data.ExpiresAt.Format("Monday, January 2, 2006 at 3:04 PM")

	return fmt.Sprintf(`
%s,

You've been invited to join an OpenReplay organization as a %s.

Click the link below to accept your invitation and create your account:
%s

This invitation expires on %s.

If you didn't expect this invitation, you can safely ignore this email.

Best regards,
The OpenReplay Team
`, greeting, data.Role, data.InvitationURL, expiresFormatted)
}

// buildInvitationHTML builds the HTML email body
func (s *sender) buildInvitationHTML(data *service.EmailInvitationData) string {
	greeting := "Hello"
	if data.Name != "" {
		greeting = fmt.Sprintf("Hello %s", data.Name)
	}

	expiresFormatted := data.ExpiresAt.Format("Monday, January 2, 2006 at 3:04 PM")

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            text-align: center;
            padding: 20px 0;
            border-bottom: 2px solid #f0f0f0;
        }
        .logo {
            font-size: 24px;
            font-weight: bold;
            color: #2563eb;
        }
        .content {
            padding: 30px 0;
        }
        .button {
            display: inline-block;
            background-color: #2563eb;
            color: white !important;
            padding: 12px 24px;
            text-decoration: none;
            border-radius: 6px;
            margin: 20px 0;
        }
        .button:hover {
            background-color: #1d4ed8;
        }
        .footer {
            padding: 20px 0;
            border-top: 2px solid #f0f0f0;
            text-align: center;
            color: #666;
            font-size: 14px;
        }
        .expiry {
            background-color: #fef3c7;
            padding: 10px;
            border-radius: 4px;
            margin: 15px 0;
        }
    </style>
</head>
<body>
    <div class="header">
        <div class="logo">OpenReplay</div>
    </div>
    <div class="content">
        <h2>You've been invited!</h2>
        <p>%s,</p>
        <p>You've been invited to join an OpenReplay organization as a <strong>%s</strong>.</p>
        <p>Click the button below to accept your invitation and create your account:</p>
        <center>
            <a href="%s" class="button">Accept Invitation</a>
        </center>
        <div class="expiry">
            ⏰ This invitation expires on <strong>%s</strong>
        </div>
        <p>If you didn't expect this invitation, you can safely ignore this email.</p>
    </div>
    <div class="footer">
        <p>Best regards,<br>The OpenReplay Team</p>
    </div>
</body>
</html>
`, greeting, data.Role, data.InvitationURL, expiresFormatted)
}
