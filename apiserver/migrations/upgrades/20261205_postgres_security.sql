BEGIN;
SELECT pg_advisory_xact_lock(20261205, 1);
DO $$
BEGIN
IF EXISTS (SELECT 1 FROM public.schema_migrations WHERE version = '20261205_postgres_security') THEN
    RETURN;
END IF;

ALTER TABLE public.users ADD COLUMN auth_version bigint NOT NULL DEFAULT 0;

CREATE TABLE public.auth_reset_tokens (
    verifier bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_reset_tokens_expires_at_idx ON public.auth_reset_tokens (expires_at);

CREATE TABLE public.auth_login_lockouts (
    identity_hash bytea PRIMARY KEY,
    attempts bigint NOT NULL,
    attempts_expires_at timestamptz NOT NULL,
    locked_until timestamptz
);
CREATE INDEX auth_login_lockouts_expiry_idx ON public.auth_login_lockouts (attempts_expires_at);

CREATE TABLE public.auth_rate_buckets (
    bucket_hash bytea PRIMARY KEY,
    request_count bigint NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_rate_buckets_expires_at_idx ON public.auth_rate_buckets (expires_at);

INSERT INTO public.schema_migrations(version) VALUES ('20261205_postgres_security');
END $$;
COMMIT;
