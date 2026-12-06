BEGIN;
SELECT pg_advisory_xact_lock(hashtextextended('20261205_postgres_jobs', 0));

CREATE TABLE IF NOT EXISTS public.worker_heartbeats (
    id uuid PRIMARY KEY,
    host text NOT NULL,
    status text NOT NULL,
    current_task_type text,
    last_seen_at timestamptz NOT NULL
);

DO $$
BEGIN
    IF (SELECT count(*) FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'worker_heartbeats'
          AND (column_name, data_type, is_nullable) IN (
              ('id','uuid','NO'), ('host','text','NO'), ('status','text','NO'),
              ('current_task_type','text','YES'), ('last_seen_at','timestamp with time zone','NO')
          )) <> 5
       OR NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'public.worker_heartbeats'::regclass
                      AND contype = 'p' AND pg_get_constraintdef(oid) = 'PRIMARY KEY (id)') THEN
        RAISE EXCEPTION 'incompatible worker_heartbeats schema';
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS worker_heartbeats_last_seen_at_idx
    ON public.worker_heartbeats (last_seen_at);

INSERT INTO public.schema_migrations(version)
VALUES ('20261205_postgres_jobs')
ON CONFLICT (version) DO NOTHING;

COMMIT;
