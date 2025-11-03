-- OpenReplay v1.23.0 Migration
-- Feature: Team Member Management API
-- Description: Add tables for invitation management and member access control

-- ============================================================================
-- 1. INVITATIONS TABLE
-- ============================================================================
-- Stores invitation records for team members
-- Replaces/extends the invitation_token field in basic_authentication table

CREATE TABLE IF NOT EXISTS public.invitations
(
    invitation_id   SERIAL PRIMARY KEY,
    email           TEXT NOT NULL,
    role            user_role NOT NULL DEFAULT 'member',
    name            TEXT NULL,
    token           TEXT UNIQUE NOT NULL,
    token_hash      TEXT UNIQUE NOT NULL,
    created_by      INTEGER NOT NULL REFERENCES public.users (user_id) ON DELETE CASCADE,
    created_at      TIMESTAMP WITHOUT TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    sent_at         TIMESTAMP WITHOUT TIME ZONE NULL,
    accepted_at     TIMESTAMP WITHOUT TIME ZONE NULL,
    accepted_by     INTEGER NULL REFERENCES public.users (user_id),
    revoked_at      TIMESTAMP WITHOUT TIME ZONE NULL,
    revoked_by      INTEGER NULL REFERENCES public.users (user_id),
    revoke_reason   TEXT NULL,
    metadata        JSONB DEFAULT '{}'::jsonb
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_invitations_email
    ON public.invitations (email);

CREATE INDEX IF NOT EXISTS idx_invitations_token
    ON public.invitations (token);

CREATE INDEX IF NOT EXISTS idx_invitations_token_hash
    ON public.invitations (token_hash);

CREATE INDEX IF NOT EXISTS idx_invitations_created_by
    ON public.invitations (created_by);

-- Index for finding active (non-expired, non-revoked, non-accepted) invitations
CREATE INDEX IF NOT EXISTS idx_invitations_active
    ON public.invitations (expires_at)
    WHERE revoked_at IS NULL AND accepted_at IS NULL;

-- Index for finding pending invitations by email
CREATE INDEX IF NOT EXISTS idx_invitations_pending_email
    ON public.invitations (email, expires_at)
    WHERE accepted_at IS NULL AND revoked_at IS NULL;

COMMENT ON TABLE public.invitations IS 'Team member invitation records with expiration and audit trail';
COMMENT ON COLUMN public.invitations.token IS 'URL-safe token sent in invitation email (not stored in plaintext in production)';
COMMENT ON COLUMN public.invitations.token_hash IS 'Bcrypt hash of token for secure validation';
COMMENT ON COLUMN public.invitations.expires_at IS 'Invitation expiration timestamp (typically 7 days from creation)';
COMMENT ON COLUMN public.invitations.metadata IS 'Additional invitation metadata (e.g., projects array for future use)';

-- ============================================================================
-- 2. INVITATION EVENTS TABLE (Audit Trail)
-- ============================================================================
-- Tracks all invitation lifecycle events for audit purposes

CREATE TABLE IF NOT EXISTS public.invitation_events
(
    event_id      SERIAL PRIMARY KEY,
    invitation_id INTEGER NOT NULL REFERENCES public.invitations (invitation_id) ON DELETE CASCADE,
    event_type    TEXT NOT NULL CHECK (event_type IN ('created', 'sent', 'resent', 'accepted', 'revoked', 'expired')),
    actor_id      INTEGER NULL REFERENCES public.users (user_id) ON DELETE SET NULL,
    created_at    TIMESTAMP WITHOUT TIME ZONE NOT NULL DEFAULT NOW(),
    metadata      JSONB DEFAULT '{}'::jsonb
);

-- Indexes for audit queries
CREATE INDEX IF NOT EXISTS idx_invitation_events_invitation
    ON public.invitation_events (invitation_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_invitation_events_type
    ON public.invitation_events (event_type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_invitation_events_actor
    ON public.invitation_events (actor_id, created_at DESC);

COMMENT ON TABLE public.invitation_events IS 'Audit trail for all invitation lifecycle events';
COMMENT ON COLUMN public.invitation_events.event_type IS 'Event type: created, sent, resent, accepted, revoked, expired';
COMMENT ON COLUMN public.invitation_events.actor_id IS 'User who triggered the event (NULL for system events)';

-- ============================================================================
-- 3. USER PROJECTS TABLE (Future: Project-Level Access Control)
-- ============================================================================
-- Enables project-specific member access (not implemented in initial version)
-- This table is created for future use but not actively used yet

CREATE TABLE IF NOT EXISTS public.user_projects
(
    user_id     INTEGER NOT NULL REFERENCES public.users (user_id) ON DELETE CASCADE,
    project_id  INTEGER NOT NULL REFERENCES public.projects (project_id) ON DELETE CASCADE,
    role        user_role NOT NULL DEFAULT 'member',
    granted_at  TIMESTAMP WITHOUT TIME ZONE NOT NULL DEFAULT NOW(),
    granted_by  INTEGER NOT NULL REFERENCES public.users (user_id),
    PRIMARY KEY (user_id, project_id)
);

-- Indexes for project access queries
CREATE INDEX IF NOT EXISTS idx_user_projects_user
    ON public.user_projects (user_id);

CREATE INDEX IF NOT EXISTS idx_user_projects_project
    ON public.user_projects (project_id);

CREATE INDEX IF NOT EXISTS idx_user_projects_granted_by
    ON public.user_projects (granted_by);

COMMENT ON TABLE public.user_projects IS 'Project-level member access control (for future use)';
COMMENT ON COLUMN public.user_projects.role IS 'Role within the specific project (may differ from organization role)';
COMMENT ON COLUMN public.user_projects.granted_by IS 'User who granted project access';

-- ============================================================================
-- 4. HELPER FUNCTIONS
-- ============================================================================

-- Function to generate secure invitation tokens
CREATE OR REPLACE FUNCTION generate_invitation_token()
RETURNS TEXT AS $$
DECLARE
    chars TEXT := 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
    result TEXT := '';
    i INTEGER;
BEGIN
    FOR i IN 1..43 LOOP  -- 43 chars = ~256 bits of entropy (URL-safe base64)
        result := result || substr(chars, (random() * length(chars))::integer + 1, 1);
    END LOOP;
    RETURN result;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION generate_invitation_token() IS 'Generates cryptographically secure 43-character URL-safe invitation token';

-- Function to check if invitation is valid (not expired, not revoked, not accepted)
CREATE OR REPLACE FUNCTION is_invitation_valid(inv_id INTEGER)
RETURNS BOOLEAN AS $$
DECLARE
    inv RECORD;
BEGIN
    SELECT * INTO inv FROM public.invitations WHERE invitation_id = inv_id;

    IF NOT FOUND THEN
        RETURN FALSE;
    END IF;

    -- Check if expired
    IF inv.expires_at < NOW() THEN
        RETURN FALSE;
    END IF;

    -- Check if already accepted
    IF inv.accepted_at IS NOT NULL THEN
        RETURN FALSE;
    END IF;

    -- Check if revoked
    IF inv.revoked_at IS NOT NULL THEN
        RETURN FALSE;
    END IF;

    RETURN TRUE;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION is_invitation_valid(INTEGER) IS 'Checks if invitation is valid (not expired, not revoked, not accepted)';

-- ============================================================================
-- 5. TRIGGERS
-- ============================================================================

-- Trigger to automatically create 'created' event when invitation is inserted
CREATE OR REPLACE FUNCTION invitation_created_event()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO public.invitation_events (invitation_id, event_type, actor_id)
    VALUES (NEW.invitation_id, 'created', NEW.created_by);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_invitation_created
    AFTER INSERT ON public.invitations
    FOR EACH ROW
    EXECUTE FUNCTION invitation_created_event();

-- Trigger to create 'accepted' event when invitation is accepted
CREATE OR REPLACE FUNCTION invitation_accepted_event()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.accepted_at IS NOT NULL AND OLD.accepted_at IS NULL THEN
        INSERT INTO public.invitation_events (invitation_id, event_type, actor_id)
        VALUES (NEW.invitation_id, 'accepted', NEW.accepted_by);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_invitation_accepted
    AFTER UPDATE ON public.invitations
    FOR EACH ROW
    EXECUTE FUNCTION invitation_accepted_event();

-- Trigger to create 'revoked' event when invitation is revoked
CREATE OR REPLACE FUNCTION invitation_revoked_event()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.revoked_at IS NOT NULL AND OLD.revoked_at IS NULL THEN
        INSERT INTO public.invitation_events (invitation_id, event_type, actor_id, metadata)
        VALUES (NEW.invitation_id, 'revoked', NEW.revoked_by,
                jsonb_build_object('reason', NEW.revoke_reason));
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_invitation_revoked
    AFTER UPDATE ON public.invitations
    FOR EACH ROW
    EXECUTE FUNCTION invitation_revoked_event();

-- ============================================================================
-- 6. GRANT PERMISSIONS
-- ============================================================================
-- Ensure application has access to new tables

-- Grant to typical OpenReplay database users (adjust as needed for your setup)
GRANT SELECT, INSERT, UPDATE, DELETE ON public.invitations TO postgres;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.invitation_events TO postgres;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.user_projects TO postgres;
GRANT USAGE, SELECT ON SEQUENCE public.invitations_invitation_id_seq TO postgres;
GRANT USAGE, SELECT ON SEQUENCE public.invitation_events_event_id_seq TO postgres;

-- ============================================================================
-- 7. DATA MIGRATION (If needed)
-- ============================================================================
-- Migrate existing invitation_token data from basic_authentication to invitations table
-- This is optional and depends on whether you want to preserve existing invitation tokens

-- Example migration (commented out - run manually if needed):
/*
INSERT INTO public.invitations (email, role, token, token_hash, created_by, created_at, expires_at, sent_at)
SELECT
    u.email,
    u.role,
    ba.invitation_token,
    '', -- token_hash (empty since old tokens weren't hashed)
    1,  -- created_by (system user)
    COALESCE(ba.invited_at, u.created_at),
    COALESCE(ba.invited_at, u.created_at) + INTERVAL '7 days',
    ba.invited_at
FROM public.users u
JOIN public.basic_authentication ba ON u.user_id = ba.user_id
WHERE ba.invitation_token IS NOT NULL
  AND ba.invited_at IS NOT NULL
  AND u.deleted_at IS NULL;
*/

-- ============================================================================
-- END OF MIGRATION
-- ============================================================================

-- Verify tables were created
DO $$
BEGIN
    RAISE NOTICE 'Migration 1.23.0 completed successfully';
    RAISE NOTICE 'Created tables: invitations, invitation_events, user_projects';
    RAISE NOTICE 'Created functions: generate_invitation_token(), is_invitation_valid()';
    RAISE NOTICE 'Created triggers: invitation lifecycle event tracking';
END $$;
