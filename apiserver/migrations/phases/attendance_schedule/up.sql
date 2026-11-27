BEGIN;

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;

-- Fresh install phase: attendance_schedule
CREATE TABLE public.attendance_adjustment_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    time_entry_id uuid,
    requested_punch_time timestamp with time zone CONSTRAINT attendance_adjustment_requests_requested_punch_in_time_not_null NOT NULL,
    reason text,
    status public.adjustment_status_type DEFAULT 'pending'::public.adjustment_status_type NOT NULL,
    requested_by_user_id uuid,
    approved_by_user_id uuid,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    employment_id uuid NOT NULL,
    attachment_file_ids uuid[],
    adjustment_type text NOT NULL DEFAULT 'attendance_correction',
    details jsonb NOT NULL DEFAULT '{}'::jsonb,
    CONSTRAINT attendance_adjustment_requests_type_check CHECK (adjustment_type IN ('break_worked', 'missing_punch', 'attendance_correction')),
    CONSTRAINT attendance_adjustment_requests_details_check CHECK (jsonb_typeof(details) = 'object')
);

CREATE INDEX attendance_adjustment_requests_type_idx ON public.attendance_adjustment_requests (adjustment_type, status, created_at DESC);

CREATE TABLE public.attendance_closure_days (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    closure_id uuid NOT NULL,
    period_id uuid NOT NULL,
    employer_id uuid NOT NULL,
    employment_id uuid NOT NULL,
    business_date date NOT NULL,
    schedule_revision_id uuid NOT NULL,
    schedule_state character varying(16) NOT NULL,
    schedule_snapshot jsonb NOT NULL,
    attendance_snapshot jsonb NOT NULL,
    calculation_snapshot jsonb NOT NULL,
    time_entry_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    raw_attendance_log_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    time_entry_snapshot jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT attendance_closure_days_values_check CHECK ((((schedule_state)::text = ANY ((ARRAY['published'::character varying, 'explicit_off'::character varying])::text[])) AND (schedule_revision_id IS NOT NULL) AND (jsonb_typeof(schedule_snapshot) = 'object'::text) AND (jsonb_typeof(attendance_snapshot) = 'object'::text) AND (jsonb_typeof(calculation_snapshot) = 'object'::text) AND (jsonb_typeof(time_entry_snapshot) = 'array'::text)))
);

CREATE TABLE public.attendance_closures (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    period_id uuid NOT NULL,
    employer_id uuid NOT NULL,
    closure_number integer NOT NULL,
    status character varying(16) DEFAULT 'closed'::character varying NOT NULL,
    closed_by uuid,
    closed_actor_type character varying(16) DEFAULT 'human'::character varying NOT NULL,
    closed_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    snapshot_hash character(64) NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT attendance_closures_values_check CHECK (((closure_number >= 1) AND ((status)::text = 'closed'::text) AND ((closed_actor_type)::text = ANY ((ARRAY['human'::character varying, 'system'::character varying])::text[])) AND ((snapshot_hash)::text ~ '^[0-9a-f]{64}$'::text)))
);

CREATE TABLE public.attendance_daily_summaries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    date date NOT NULL,
    actual_work_minutes integer DEFAULT 0 NOT NULL,
    system_detected_ot_minutes integer DEFAULT 0 NOT NULL,
    claimed_ot_minutes integer DEFAULT 0 NOT NULL,
    approved_ot_minutes integer DEFAULT 0 NOT NULL,
    ot_status public.ot_status_type DEFAULT 'none'::public.ot_status_type NOT NULL,
    ot_reason text,
    manager_note text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    claim_entered_by_user_id uuid,
    claim_entered_at timestamp with time zone,
    paper_form_photo_url text,
    entered_via text DEFAULT 'self_service'::text,
    is_holiday boolean DEFAULT false NOT NULL,
    holiday_name character varying(255),
    employment_id uuid NOT NULL,
    standard_minutes integer DEFAULT 0 NOT NULL,
    early_ot_minutes integer DEFAULT 0 NOT NULL,
    late_ot_minutes integer DEFAULT 0 NOT NULL,
    break_ot_minutes integer DEFAULT 0 NOT NULL,
    is_weekend boolean DEFAULT false NOT NULL,
    late_minutes integer DEFAULT 0 NOT NULL,
    early_departure_minutes integer DEFAULT 0 NOT NULL,
    work_policy_version_id uuid,
    shift_version_id uuid,
    scheduled_break_minutes integer NOT NULL DEFAULT 0,
    actual_break_minutes integer NOT NULL DEFAULT 0,
    deducted_break_minutes integer NOT NULL DEFAULT 0,
    net_work_minutes integer NOT NULL DEFAULT 0,
    net_paid_minutes integer NOT NULL DEFAULT 0,
    break_provisional boolean NOT NULL DEFAULT false,
    break_exception_code text,
    CONSTRAINT attendance_daily_summaries_minutes_nonnegative CHECK (
        actual_work_minutes >= 0 AND standard_minutes >= 0 AND system_detected_ot_minutes >= 0
        AND early_ot_minutes >= 0 AND late_ot_minutes >= 0 AND break_ot_minutes >= 0
        AND scheduled_break_minutes >= 0 AND actual_break_minutes >= 0
        AND deducted_break_minutes >= 0 AND net_work_minutes >= 0 AND net_paid_minutes >= 0
    ),
    CONSTRAINT attendance_daily_summaries_break_exception_check CHECK (
        (break_provisional AND break_exception_code IS NOT NULL)
        OR (NOT break_provisional)
    )
);

CREATE TABLE public.attendance_import_jobs (
    id uuid NOT NULL,
    user_id uuid NOT NULL,
    status public.import_job_status_type DEFAULT 'pending'::public.import_job_status_type NOT NULL,
    total_rows integer DEFAULT 0 NOT NULL,
    processed_rows integer DEFAULT 0 NOT NULL,
    error_log text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    file_path text,
    target_type character varying(50) DEFAULT 'adjustment'::character varying NOT NULL
);

CREATE TABLE public.attendance_log_errors (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    agent_id text,
    raw_content jsonb,
    error_message text NOT NULL,
    source text NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    fingerprint text
);

CREATE TABLE public.attendance_periods (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employer_id uuid NOT NULL,
    period_year integer NOT NULL,
    period_month integer NOT NULL,
    status character varying(16) DEFAULT 'open'::character varying NOT NULL,
    version bigint DEFAULT 1 NOT NULL,
    current_closure_id uuid,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT attendance_periods_values_check CHECK ((((period_year >= 2000) AND (period_year <= 2100)) AND ((period_month >= 1) AND (period_month <= 12)) AND ((status)::text = ANY ((ARRAY['open'::character varying, 'closed'::character varying, 'reopened'::character varying])::text[])) AND (version >= 1)))
);

CREATE TABLE public.attendance_source_pull_states (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    source_id uuid NOT NULL,
    cursor text,
    status character varying(20) DEFAULT 'idle'::character varying NOT NULL,
    lease_owner character varying(100),
    lease_token uuid,
    lease_expires_at timestamp with time zone,
    last_success_at timestamp with time zone,
    last_failure_at timestamp with time zone,
    last_error text,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT attendance_source_pull_states_status_check CHECK (((status)::text = ANY (ARRAY[('idle'::character varying)::text, ('running'::character varying)::text, ('failed'::character varying)::text])))
);

CREATE TABLE public.attendance_sources (
    id uuid NOT NULL,
    provider_source_id text NOT NULL,
    is_enabled boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE TABLE public.attendance_staging_logs (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
)
PARTITION BY RANGE (created_at);

CREATE TABLE public.attendance_staging_logs_default (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m01 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m02 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m03 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m04 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m05 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m06 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m07 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m08 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m09 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m10 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m11 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.attendance_staging_logs_y2026m12 (
    id uuid DEFAULT gen_random_uuid() CONSTRAINT attendance_staging_logs_id_not_null1 NOT NULL,
    raw_user_id text CONSTRAINT attendance_staging_logs_raw_user_id_not_null1 NOT NULL,
    punch_time timestamp with time zone CONSTRAINT attendance_staging_logs_punch_time_not_null1 NOT NULL,
    raw_data jsonb,
    fingerprint text CONSTRAINT attendance_staging_logs_fingerprint_not_null1 NOT NULL,
    status text DEFAULT 'pending'::text CONSTRAINT attendance_staging_logs_status_not_null1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() CONSTRAINT attendance_staging_logs_created_at_not_null NOT NULL
);

CREATE TABLE public.external_attendance_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    external_event_id character varying(255) NOT NULL,
    occurred_at timestamp with time zone NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    received_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    source_id text NOT NULL
);

CREATE TABLE public.holidays (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(255) NOT NULL,
    date date NOT NULL,
    holiday_type character varying(50) DEFAULT 'national'::character varying NOT NULL,
    is_paid boolean DEFAULT true NOT NULL,
    ot_multiplier numeric(3,1),
    description text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    leave_type_id uuid,
    work_threshold_percent integer,
    is_credit_on_work boolean DEFAULT true NOT NULL,
    deleted_at timestamp with time zone,
    location_id uuid
);

CREATE TABLE public.payroll_periods (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employer_id uuid NOT NULL,
    period_year integer NOT NULL,
    period_month integer NOT NULL,
    status character varying(16) DEFAULT 'open'::character varying NOT NULL,
    version bigint DEFAULT 1 NOT NULL,
    locked_at timestamp with time zone,
    locked_by uuid,
    reopened_at timestamp with time zone,
    reopened_by uuid,
    reopen_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT payroll_periods_month_check CHECK (((period_month >= 1) AND (period_month <= 12))),
    CONSTRAINT payroll_periods_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'locked'::character varying])::text[]))),
    CONSTRAINT payroll_periods_year_check CHECK (((period_year >= 2000) AND (period_year <= 2100)))
);

CREATE TABLE public.raw_attendance_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    punch_time timestamp with time zone NOT NULL,
    source public.log_source_type NOT NULL,
    raw_data jsonb,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    punch integer DEFAULT '-1'::integer NOT NULL,
    status integer DEFAULT '-1'::integer NOT NULL,
    employment_id uuid NOT NULL,
    source_timestamp text,
    source_timezone text,
    timestamp_kind text,
    conversion_status text,
    conversion_error text,
    received_at timestamp with time zone
);

CREATE TABLE public.schedule_day_revisions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid NOT NULL,
    employer_id uuid NOT NULL,
    business_date date NOT NULL,
    timezone character varying(64) NOT NULL,
    revision_number bigint NOT NULL,
    state character varying(24) NOT NULL,
    previous_revision_id uuid,
    publication_batch_id uuid,
    rule_version_id uuid,
    source character varying(24) NOT NULL,
    source_snapshot jsonb DEFAULT '{}'::jsonb NOT NULL,
    resolver_version character varying(32) NOT NULL,
    reason text NOT NULL,
    published_by uuid,
    published_actor_type character varying(16) DEFAULT 'human'::character varying NOT NULL,
    published_actor_name character varying(64),
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT schedule_day_revisions_actor_check CHECK (((published_actor_type)::text = ANY ((ARRAY['human'::character varying, 'system'::character varying])::text[]))),
    CONSTRAINT schedule_day_revisions_batch_check CHECK (((((state)::text = 'legacy_unverified'::text) AND (publication_batch_id IS NULL) AND ((source_snapshot ->> 'provenance'::text) = 'legacy_unverified'::text)) OR (((state)::text <> 'legacy_unverified'::text) AND (publication_batch_id IS NOT NULL)))),
    CONSTRAINT schedule_day_revisions_publication_check CHECK (((((state)::text = ANY (ARRAY[('published'::character varying)::text, ('explicit_off'::character varying)::text, ('superseded'::character varying)::text])) AND (published_at IS NOT NULL)) OR (((state)::text = ANY (ARRAY[('draft'::character varying)::text, ('legacy_unverified'::character varying)::text])) AND (published_at IS NULL)))),
    CONSTRAINT schedule_day_revisions_revision_number_check CHECK ((revision_number >= 1)),
    CONSTRAINT schedule_day_revisions_snapshot_check CHECK ((jsonb_typeof(source_snapshot) = 'object'::text)),
    CONSTRAINT schedule_day_revisions_source_check CHECK (((source)::text = ANY ((ARRAY['roster'::character varying, 'pattern'::character varying, 'assignment_rule'::character varying, 'fixed'::character varying, 'manual'::character varying, 'auto'::character varying, 'legacy_unverified'::character varying])::text[]))),
    CONSTRAINT schedule_day_revisions_state_check CHECK (((state)::text = ANY (ARRAY[('draft'::character varying)::text, ('published'::character varying)::text, ('superseded'::character varying)::text, ('explicit_off'::character varying)::text, ('legacy_unverified'::character varying)::text])))
);

CREATE TABLE public.schedule_legacy_mutation_evidence (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid,
    business_date date,
    operation character varying(32) NOT NULL,
    source character varying(32) DEFAULT 'database_trigger'::character varying NOT NULL,
    details jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT schedule_legacy_mutation_evidence_details_check CHECK ((jsonb_typeof(details) = 'object'::text)),
    CONSTRAINT schedule_legacy_mutation_evidence_operation_check CHECK (((operation)::text = ANY ((ARRAY['insert'::character varying, 'update'::character varying, 'delete'::character varying, 'guard_blocked'::character varying])::text[])))
);

CREATE TABLE public.schedule_office_policies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employer_id uuid NOT NULL,
    approval_instance_id uuid NOT NULL,
    effective_from date NOT NULL,
    effective_to date,
    status character varying(16) DEFAULT 'active'::character varying NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    revoked_at timestamp with time zone,
    CONSTRAINT schedule_office_policies_range_check CHECK (((effective_to IS NULL) OR (effective_to >= effective_from))),
    CONSTRAINT schedule_office_policies_revoked_check CHECK (((((status)::text = 'active'::text) AND (revoked_at IS NULL)) OR (((status)::text = 'revoked'::text) AND (revoked_at IS NOT NULL)))),
    CONSTRAINT schedule_office_policies_status_check CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'revoked'::character varying])::text[])))
);

CREATE TABLE public.schedule_previews (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    requested_by uuid,
    actor_type character varying(16) NOT NULL,
    actor_name character varying(64),
    operation character varying(16) NOT NULL,
    request_hash character(64) NOT NULL,
    result_hash character(64) NOT NULL,
    scope_snapshot jsonb NOT NULL,
    result_snapshot jsonb NOT NULL,
    resolver_version character varying(32) NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT schedule_previews_actor_check CHECK (((((actor_type)::text = 'human'::text) AND (requested_by IS NOT NULL) AND (actor_name IS NULL)) OR (((actor_type)::text = 'system'::text) AND (requested_by IS NULL) AND ((actor_name)::text = 'schedule-publisher'::text) AND ((operation)::text = 'publish'::text)))),
    CONSTRAINT schedule_previews_expiry_check CHECK (((expires_at > created_at) AND (expires_at <= (created_at + '00:15:00'::interval)))),
    CONSTRAINT schedule_previews_hash_check CHECK ((((request_hash)::text ~ '^[0-9a-f]{64}$'::text) AND ((result_hash)::text ~ '^[0-9a-f]{64}$'::text))),
    CONSTRAINT schedule_previews_operation_check CHECK (((operation)::text = ANY ((ARRAY['publish'::character varying, 'replan'::character varying])::text[]))),
    CONSTRAINT schedule_previews_snapshot_check CHECK (((jsonb_typeof(scope_snapshot) = 'object'::text) AND (jsonb_typeof(result_snapshot) = 'object'::text)))
);

CREATE TABLE public.schedule_publication_batches (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    idempotency_key character varying(128) NOT NULL,
    request_hash character(64) NOT NULL,
    mode character varying(16) DEFAULT 'office'::character varying NOT NULL,
    status character varying(16) NOT NULL,
    requested_by uuid,
    operation character varying(16) NOT NULL,
    response_snapshot jsonb NOT NULL,
    actor_type character varying(16) DEFAULT 'human'::character varying NOT NULL,
    actor_name character varying(64),
    approval_instance_id uuid,
    reason text NOT NULL,
    timezone character varying(64) NOT NULL,
    range_start date NOT NULL,
    range_end date NOT NULL,
    published_at timestamp with time zone,
    affected_days integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT schedule_publication_batches_operation_check CHECK (((operation)::text = ANY ((ARRAY['publish'::character varying, 'replan'::character varying])::text[]))),
    CONSTRAINT schedule_publication_batches_request_hash_check CHECK (((request_hash)::text ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT schedule_publication_batches_response_check CHECK ((jsonb_typeof(response_snapshot) = 'object'::text)),
    CONSTRAINT schedule_publication_batches_values_check CHECK ((((mode)::text = ANY ((ARRAY['office'::character varying, 'rotating'::character varying])::text[])) AND ((status)::text = 'published'::text) AND ((actor_type)::text = ANY ((ARRAY['human'::character varying, 'system'::character varying])::text[])) AND (range_start <= range_end) AND ((char_length(TRIM(BOTH FROM reason)) >= 1) AND (char_length(TRIM(BOTH FROM reason)) <= 2000)) AND (affected_days >= 0) AND ((((actor_type)::text = 'human'::text) AND (requested_by IS NOT NULL) AND (actor_name IS NULL)) OR (((actor_type)::text = 'system'::text) AND (requested_by IS NULL) AND ((actor_name)::text = 'schedule-publisher'::text))) AND ((((mode)::text = 'office'::text) AND (approval_instance_id IS NOT NULL)) OR (((mode)::text = 'rotating'::text) AND (approval_instance_id IS NULL)))))
);

CREATE TABLE public.schedule_shadow_mismatches (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employer_id uuid NOT NULL,
    employment_id uuid NOT NULL,
    business_date date NOT NULL,
    mismatch_kind character varying(32) NOT NULL,
    legacy_snapshot jsonb NOT NULL,
    resolver_snapshot jsonb NOT NULL,
    resolver_version character varying(32) NOT NULL,
    status character varying(16) DEFAULT 'open'::character varying NOT NULL,
    first_seen_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    last_seen_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    resolved_at timestamp with time zone,
    resolution_note text,
    CONSTRAINT schedule_shadow_mismatches_dates_check CHECK ((last_seen_at >= first_seen_at)),
    CONSTRAINT schedule_shadow_mismatches_kind_check CHECK (((mismatch_kind)::text = ANY ((ARRAY['intervals'::character varying, 'overnight'::character varying, 'explicit_off'::character varying, 'missing'::character varying, 'effective_version'::character varying, 'timezone'::character varying, 'source'::character varying, 'other'::character varying])::text[]))),
    CONSTRAINT schedule_shadow_mismatches_resolution_check CHECK (((((status)::text = 'open'::text) AND (resolved_at IS NULL)) OR (((status)::text = ANY ((ARRAY['resolved'::character varying, 'waived'::character varying])::text[])) AND (resolved_at IS NOT NULL)))),
    CONSTRAINT schedule_shadow_mismatches_snapshot_check CHECK (((jsonb_typeof(legacy_snapshot) = 'object'::text) AND (jsonb_typeof(resolver_snapshot) = 'object'::text))),
    CONSTRAINT schedule_shadow_mismatches_status_check CHECK (((status)::text = ANY ((ARRAY['open'::character varying, 'resolved'::character varying, 'waived'::character varying])::text[])))
);

CREATE TABLE public.shift_audit_log (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    template_id uuid NOT NULL,
    version_id uuid NOT NULL,
    action character varying(20) DEFAULT 'version_created'::character varying NOT NULL,
    change_type character varying(20) NOT NULL,
    changed_by uuid NOT NULL,
    change_reason text,
    old_values jsonb,
    new_values jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.shift_default_intervals (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    sort_order integer NOT NULL,
    interval_name character varying(100),
    start_time time without time zone NOT NULL,
    end_time time without time zone NOT NULL,
    break_duration_minutes integer DEFAULT 0 NOT NULL,
    break_start time without time zone,
    break_end time without time zone,
    break_punch_mode text NOT NULL DEFAULT 'none',
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    version_id uuid NOT NULL,
    start_day_offset integer DEFAULT 0 NOT NULL,
    end_day_offset integer DEFAULT 0 NOT NULL,
    start_utc_offset_minutes integer,
    end_utc_offset_minutes integer,
    CONSTRAINT shift_default_intervals_day_offsets_check CHECK (((start_day_offset >= 0) AND (end_day_offset >= start_day_offset))),
    CONSTRAINT shift_default_intervals_break_punch_mode_check CHECK (break_punch_mode IN ('none', 'required')),
    CONSTRAINT shift_default_intervals_sort_order_check CHECK ((sort_order >= 0)),
    CONSTRAINT shift_default_intervals_utc_offsets_check CHECK ((((start_utc_offset_minutes IS NULL) OR (((start_utc_offset_minutes >= '-840'::integer) AND (start_utc_offset_minutes <= 840)) AND ((start_utc_offset_minutes % 15) = 0))) AND ((end_utc_offset_minutes IS NULL) OR (((end_utc_offset_minutes >= '-840'::integer) AND (end_utc_offset_minutes <= 840)) AND ((end_utc_offset_minutes % 15) = 0)))))
);

CREATE TABLE public.shift_rosters (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    date date NOT NULL,
    status character varying(20) DEFAULT 'confirmed'::character varying,
    notes text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    employment_id uuid NOT NULL,
    template_id uuid,
    -- NULL means legacy, ambiguous, or not-yet-materialized roster policy.
    shift_version_id uuid,
    additional_shifts jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT shift_rosters_additional_shifts_check CHECK (((jsonb_typeof(additional_shifts) = 'array'::text) AND ((template_id IS NOT NULL) OR (jsonb_array_length(additional_shifts) = 0))))
);

CREATE TABLE public.shift_swap_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    requester_id uuid NOT NULL,
    target_id uuid NOT NULL,
    swap_date date NOT NULL,
    status character varying(20) DEFAULT 'pending_admin'::character varying NOT NULL,
    reason text,
    requested_by_user_id uuid,
    approved_by_user_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    requester_template_id uuid,
    target_template_id uuid,
    requester_revision_id uuid,
    requester_revision_number bigint,
    target_revision_id uuid,
    target_revision_number bigint,
    CONSTRAINT shift_swap_requests_revision_numbers_check CHECK ((((requester_revision_id IS NULL) AND (requester_revision_number IS NULL)) OR ((requester_revision_id IS NOT NULL) AND (requester_revision_number >= 1)))),
    CONSTRAINT shift_swap_requests_target_revision_numbers_check CHECK ((((target_revision_id IS NULL) AND (target_revision_number IS NULL)) OR ((target_revision_id IS NOT NULL) AND (target_revision_number >= 1))))
);

CREATE TABLE public.shift_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL,
    current_version_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.shift_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    template_id uuid NOT NULL,
    version_number integer NOT NULL,
    name character varying(100) NOT NULL,
    report_symbol character varying(10),
    location_id uuid,
    employer_id uuid,
    effective_from date NOT NULL,
    effective_to date,
    change_type character varying(20) DEFAULT 'create'::character varying NOT NULL,
    change_reason text,
    superseded_by uuid,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.time_entries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    punch_in_time timestamp with time zone NOT NULL,
    punch_out_time timestamp with time zone,
    duration_minutes integer,
    entry_type character varying(50) DEFAULT 'work'::character varying NOT NULL,
    note text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    is_break_overtime boolean DEFAULT false NOT NULL,
    generation_metadata jsonb DEFAULT '{}'::jsonb,
    employment_id uuid NOT NULL,
    segment_id uuid,
    template_id uuid,
    -- NULL preserves historical entries without a materialized policy snapshot.
    shift_version_id uuid,
    breaks_snapshot jsonb
);

CREATE TABLE public.work_segments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid NOT NULL,
    date date NOT NULL,
    interval_id uuid,
    sort_order integer DEFAULT 0 NOT NULL,
    scheduled_start time without time zone NOT NULL,
    scheduled_end time without time zone NOT NULL,
    segment_type public.segment_type DEFAULT 'work'::public.segment_type NOT NULL,
    segment_status public.segment_status_type DEFAULT 'scheduled'::public.segment_status_type NOT NULL,
    compensation_rate numeric(3,2) DEFAULT 1.00 NOT NULL,
    gap_compensation_before public.gap_compensation_type DEFAULT 'unpaid'::public.gap_compensation_type NOT NULL,
    gap_compensation_rate_before numeric(3,2) DEFAULT 0.00 NOT NULL,
    break_config_override jsonb,
    ot_config_override jsonb,
    source character varying(30) DEFAULT 'manual'::character varying NOT NULL,
    source_detail jsonb DEFAULT '{}'::jsonb NOT NULL,
    notes text,
    generation_metadata jsonb DEFAULT '{}'::jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    template_id uuid NOT NULL,
    schedule_revision_id uuid,
    selected_shift_version_id uuid,
    scheduled_start_at timestamp with time zone,
    scheduled_end_at timestamp with time zone,
    breaks_snapshot jsonb DEFAULT '[]'::jsonb NOT NULL,
    start_day_offset integer,
    end_day_offset integer,
    shift_group_key character varying(128),
    start_utc_offset_minutes integer,
    end_utc_offset_minutes integer,
    CONSTRAINT work_segments_breaks_snapshot_check CHECK ((jsonb_typeof(breaks_snapshot) = 'array'::text)),
    CONSTRAINT work_segments_compensation_rate_check CHECK (((compensation_rate >= 0.00) AND (compensation_rate <= 1.00))),
    CONSTRAINT work_segments_day_offsets_check CHECK (((start_day_offset IS NULL) OR ((start_day_offset >= 0) AND (end_day_offset >= start_day_offset)))),
    CONSTRAINT work_segments_gap_rate_check CHECK (((gap_compensation_rate_before >= 0.00) AND (gap_compensation_rate_before <= 1.00))),
    CONSTRAINT work_segments_schedule_values_check CHECK (((schedule_revision_id IS NULL) OR ((selected_shift_version_id IS NOT NULL) AND (scheduled_start_at IS NOT NULL) AND (scheduled_end_at IS NOT NULL) AND (scheduled_end_at > scheduled_start_at)))),
    CONSTRAINT work_segments_sort_order_check CHECK ((sort_order >= 0)),
    CONSTRAINT work_segments_source_check CHECK (((source)::text = ANY (ARRAY['roster'::text, 'pattern'::text, 'rule'::text, 'assignment_rule'::text, 'fixed'::text, 'manual'::text, 'auto'::text]))),
    CONSTRAINT work_segments_utc_offsets_check CHECK ((((start_utc_offset_minutes IS NULL) OR (((start_utc_offset_minutes >= '-840'::integer) AND (start_utc_offset_minutes <= 840)) AND ((start_utc_offset_minutes % 15) = 0))) AND ((end_utc_offset_minutes IS NULL) OR (((end_utc_offset_minutes >= '-840'::integer) AND (end_utc_offset_minutes <= 840)) AND ((end_utc_offset_minutes % 15) = 0)))))
);

CREATE TABLE public.working_pattern_details (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    pattern_id uuid NOT NULL,
    schedule_day integer CONSTRAINT working_pattern_details_day_of_week_not_null NOT NULL,
    template_id uuid,
    sort_order integer DEFAULT 0 NOT NULL,
    day_outcome character varying(16) GENERATED ALWAYS AS (
        CASE
            WHEN template_id IS NULL THEN 'explicit_off'::character varying
            ELSE 'work'::character varying
        END
    ) STORED NOT NULL,
    CONSTRAINT working_pattern_details_schedule_day_check CHECK ((schedule_day >= 0)),
    CONSTRAINT working_pattern_details_sort_order_check CHECK ((sort_order >= 0)),
    CONSTRAINT working_pattern_details_explicit_off_sort_check CHECK (((template_id IS NOT NULL) OR (sort_order = 0)))
);

CREATE TABLE public.working_patterns (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    description text,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    pattern_type character varying(10) DEFAULT 'weekly'::character varying NOT NULL,
    cycle_length_days integer,
    deleted_at timestamp with time zone,
    CONSTRAINT chk_rotation_fields CHECK (((((pattern_type)::text = 'weekly'::text) AND (cycle_length_days IS NULL)) OR (((pattern_type)::text = 'rotation'::text) AND (cycle_length_days IS NOT NULL) AND (cycle_length_days > 0))))
);

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_default DEFAULT;

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m01 FOR VALUES FROM ('2026-01-01 07:00:00+07') TO ('2026-02-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m02 FOR VALUES FROM ('2026-02-01 07:00:00+07') TO ('2026-03-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m03 FOR VALUES FROM ('2026-03-01 07:00:00+07') TO ('2026-04-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m04 FOR VALUES FROM ('2026-04-01 07:00:00+07') TO ('2026-05-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m05 FOR VALUES FROM ('2026-05-01 07:00:00+07') TO ('2026-06-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m06 FOR VALUES FROM ('2026-06-01 07:00:00+07') TO ('2026-07-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m07 FOR VALUES FROM ('2026-07-01 07:00:00+07') TO ('2026-08-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m08 FOR VALUES FROM ('2026-08-01 07:00:00+07') TO ('2026-09-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m09 FOR VALUES FROM ('2026-09-01 07:00:00+07') TO ('2026-10-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m10 FOR VALUES FROM ('2026-10-01 07:00:00+07') TO ('2026-11-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m11 FOR VALUES FROM ('2026-11-01 07:00:00+07') TO ('2026-12-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_staging_logs ATTACH PARTITION public.attendance_staging_logs_y2026m12 FOR VALUES FROM ('2026-12-01 07:00:00+07') TO ('2027-01-01 07:00:00+07');

ALTER TABLE ONLY public.attendance_adjustment_requests
    ADD CONSTRAINT attendance_adjustment_requests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_key UNIQUE (closure_id, employment_id, business_date);

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_closures
    ADD CONSTRAINT attendance_closures_period_number_key UNIQUE (period_id, closure_number);

ALTER TABLE ONLY public.attendance_closures
    ADD CONSTRAINT attendance_closures_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_daily_summaries
    ADD CONSTRAINT attendance_daily_summaries_employment_id_date_key UNIQUE (employment_id, date);

ALTER TABLE ONLY public.attendance_daily_summaries
    ADD CONSTRAINT attendance_daily_summaries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_import_jobs
    ADD CONSTRAINT attendance_import_jobs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_log_errors
    ADD CONSTRAINT attendance_log_errors_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_periods
    ADD CONSTRAINT attendance_periods_period_key UNIQUE (employer_id, period_year, period_month);

ALTER TABLE ONLY public.attendance_periods
    ADD CONSTRAINT attendance_periods_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_source_pull_states
    ADD CONSTRAINT attendance_source_pull_states_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_source_pull_states
    ADD CONSTRAINT attendance_source_pull_states_unique UNIQUE (source_id);

ALTER TABLE ONLY public.attendance_sources
    ADD CONSTRAINT attendance_sources_organization_provider_unique UNIQUE (provider_source_id);

ALTER TABLE ONLY public.attendance_sources
    ADD CONSTRAINT attendance_sources_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.attendance_staging_logs
    ADD CONSTRAINT attendance_staging_logs_pkey1 PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_default
    ADD CONSTRAINT attendance_staging_logs_default_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m01
    ADD CONSTRAINT attendance_staging_logs_y2026m01_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m02
    ADD CONSTRAINT attendance_staging_logs_y2026m02_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m03
    ADD CONSTRAINT attendance_staging_logs_y2026m03_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m04
    ADD CONSTRAINT attendance_staging_logs_y2026m04_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m05
    ADD CONSTRAINT attendance_staging_logs_y2026m05_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m06
    ADD CONSTRAINT attendance_staging_logs_y2026m06_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m07
    ADD CONSTRAINT attendance_staging_logs_y2026m07_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m08
    ADD CONSTRAINT attendance_staging_logs_y2026m08_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m09
    ADD CONSTRAINT attendance_staging_logs_y2026m09_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m10
    ADD CONSTRAINT attendance_staging_logs_y2026m10_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m11
    ADD CONSTRAINT attendance_staging_logs_y2026m11_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.attendance_staging_logs_y2026m12
    ADD CONSTRAINT attendance_staging_logs_y2026m12_pkey PRIMARY KEY (id, created_at);

ALTER TABLE ONLY public.external_attendance_events
    ADD CONSTRAINT external_attendance_events_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.external_attendance_events
    ADD CONSTRAINT external_attendance_events_source_identity_unique UNIQUE (source_id, external_event_id);

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_organization_date_key UNIQUE (date);

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_unique_period UNIQUE (employer_id, period_year, period_month);

ALTER TABLE ONLY public.raw_attendance_logs
    ADD CONSTRAINT raw_attendance_logs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.raw_attendance_logs
    ADD CONSTRAINT unique_raw_log UNIQUE (employment_id, punch_time, punch, status);

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_revision_key UNIQUE (employment_id, business_date, revision_number);

ALTER TABLE ONLY public.schedule_legacy_mutation_evidence
    ADD CONSTRAINT schedule_legacy_mutation_evidence_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schedule_office_policies
    ADD CONSTRAINT schedule_office_policies_approval_key UNIQUE (approval_instance_id);

ALTER TABLE ONLY public.schedule_office_policies
    ADD CONSTRAINT schedule_office_policies_effective_no_overlap EXCLUDE USING gist (employer_id WITH =, daterange(effective_from, COALESCE((effective_to + 1), 'infinity'::date), '[)'::text) WITH &&) WHERE (((status)::text = 'active'::text));

ALTER TABLE ONLY public.schedule_office_policies
    ADD CONSTRAINT schedule_office_policies_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schedule_previews
    ADD CONSTRAINT schedule_previews_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schedule_publication_batches
    ADD CONSTRAINT schedule_publication_batches_idempotency_key_key UNIQUE (idempotency_key);

ALTER TABLE ONLY public.schedule_publication_batches
    ADD CONSTRAINT schedule_publication_batches_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.schedule_shadow_mismatches
    ADD CONSTRAINT schedule_shadow_mismatches_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_audit_log
    ADD CONSTRAINT shift_audit_log_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_default_intervals
    ADD CONSTRAINT shift_default_intervals_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_default_intervals
    ADD CONSTRAINT shift_default_intervals_version_id_sort_order_key UNIQUE (version_id, sort_order);

ALTER TABLE ONLY public.shift_rosters
    ADD CONSTRAINT shift_rosters_employment_id_date_key UNIQUE (employment_id, date);

ALTER TABLE ONLY public.shift_rosters
    ADD CONSTRAINT shift_rosters_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_templates
    ADD CONSTRAINT shift_templates_organization_name_key UNIQUE (name);

ALTER TABLE ONLY public.shift_templates
    ADD CONSTRAINT shift_templates_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.shift_versions
    ADD CONSTRAINT shift_versions_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.time_entries
    ADD CONSTRAINT time_entries_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.working_pattern_details
    ADD CONSTRAINT working_pattern_details_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.working_patterns
    ADD CONSTRAINT working_patterns_pkey PRIMARY KEY (id);

CREATE INDEX attendance_closure_days_employment_date_idx ON public.attendance_closure_days USING btree (employment_id, business_date);

CREATE INDEX attendance_closure_days_revision_idx ON public.attendance_closure_days USING btree (schedule_revision_id);

CREATE INDEX attendance_closures_employer_closed_at_idx ON public.attendance_closures USING btree (employer_id, closed_at DESC);

CREATE INDEX attendance_periods_employer_period_idx ON public.attendance_periods USING btree (employer_id, period_year, period_month);

CREATE INDEX attendance_staging_logs_default_fingerprint_idx ON public.attendance_staging_logs_default USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_default_status_idx ON public.attendance_staging_logs_default USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m01_fingerprint_idx ON public.attendance_staging_logs_y2026m01 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m01_status_idx ON public.attendance_staging_logs_y2026m01 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m02_fingerprint_idx ON public.attendance_staging_logs_y2026m02 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m02_status_idx ON public.attendance_staging_logs_y2026m02 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m03_fingerprint_idx ON public.attendance_staging_logs_y2026m03 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m03_status_idx ON public.attendance_staging_logs_y2026m03 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m04_fingerprint_idx ON public.attendance_staging_logs_y2026m04 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m04_status_idx ON public.attendance_staging_logs_y2026m04 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m05_fingerprint_idx ON public.attendance_staging_logs_y2026m05 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m05_status_idx ON public.attendance_staging_logs_y2026m05 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m06_fingerprint_idx ON public.attendance_staging_logs_y2026m06 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m06_status_idx ON public.attendance_staging_logs_y2026m06 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m07_fingerprint_idx ON public.attendance_staging_logs_y2026m07 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m07_status_idx ON public.attendance_staging_logs_y2026m07 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m08_fingerprint_idx ON public.attendance_staging_logs_y2026m08 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m08_status_idx ON public.attendance_staging_logs_y2026m08 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m09_fingerprint_idx ON public.attendance_staging_logs_y2026m09 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m09_status_idx ON public.attendance_staging_logs_y2026m09 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m10_fingerprint_idx ON public.attendance_staging_logs_y2026m10 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m10_status_idx ON public.attendance_staging_logs_y2026m10 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m11_fingerprint_idx ON public.attendance_staging_logs_y2026m11 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m11_status_idx ON public.attendance_staging_logs_y2026m11 USING btree (status);

CREATE INDEX attendance_staging_logs_y2026m12_fingerprint_idx ON public.attendance_staging_logs_y2026m12 USING btree (fingerprint);

CREATE INDEX attendance_staging_logs_y2026m12_status_idx ON public.attendance_staging_logs_y2026m12 USING btree (status);

CREATE INDEX idx_attendance_adj_time_entry_id ON public.attendance_adjustment_requests USING btree (time_entry_id);

CREATE INDEX idx_attendance_adjustment_requests_employment_id ON public.attendance_adjustment_requests USING btree (employment_id);

CREATE INDEX idx_attendance_adjustment_requests_status ON public.attendance_adjustment_requests USING btree (status);

CREATE INDEX idx_attendance_daily_summaries_employment_id ON public.attendance_daily_summaries USING btree (employment_id);

CREATE INDEX idx_attendance_import_jobs_status ON public.attendance_import_jobs USING btree (status);

CREATE INDEX idx_attendance_source_pull_states_lease ON public.attendance_source_pull_states USING btree (status, lease_expires_at);

CREATE INDEX idx_attendance_sources_organization_enabled ON public.attendance_sources USING btree (is_enabled);

CREATE INDEX idx_daily_summaries_organization_date ON public.attendance_daily_summaries USING btree (date);

CREATE INDEX idx_daily_summaries_status ON public.attendance_daily_summaries USING btree (ot_status);

CREATE UNIQUE INDEX idx_errors_fingerprint ON public.attendance_log_errors USING btree (fingerprint) WHERE (fingerprint IS NOT NULL);

CREATE INDEX idx_external_attendance_events_cleanup ON public.external_attendance_events USING btree (received_at);

CREATE INDEX idx_external_attendance_events_source_time ON public.external_attendance_events USING btree (source_id, occurred_at);

CREATE INDEX idx_holidays_lookup ON public.holidays USING btree (date);

CREATE INDEX idx_holidays_organization_location_date ON public.holidays USING btree (location_id, date);

CREATE INDEX idx_raw_attendance_logs_employment_id ON public.raw_attendance_logs USING btree (employment_id);

CREATE INDEX idx_raw_logs_punch_time ON public.raw_attendance_logs USING btree (punch_time);

CREATE INDEX idx_shift_audit_log_template ON public.shift_audit_log USING btree (template_id);

CREATE INDEX idx_shift_audit_log_version ON public.shift_audit_log USING btree (version_id);

CREATE INDEX idx_shift_rosters_employment_id ON public.shift_rosters USING btree (employment_id);

CREATE INDEX idx_shift_rosters_version_lookup ON public.shift_rosters USING btree (employment_id, date, shift_version_id);

CREATE INDEX idx_shift_swap_date ON public.shift_swap_requests USING btree (swap_date);

CREATE INDEX idx_shift_swap_status ON public.shift_swap_requests USING btree (status);

CREATE INDEX idx_shift_swap_ws_requester ON public.shift_swap_requests USING btree (requester_id);

CREATE INDEX idx_shift_swap_ws_target ON public.shift_swap_requests USING btree (target_id);

CREATE INDEX idx_shift_versions_template ON public.shift_versions USING btree (template_id);

CREATE INDEX idx_shift_versions_template_effective ON public.shift_versions USING btree (template_id, effective_from DESC, effective_to);

CREATE INDEX idx_staging_logs_fingerprint ON ONLY public.attendance_staging_logs USING btree (fingerprint);

CREATE INDEX idx_staging_logs_organization_status ON ONLY public.attendance_staging_logs USING btree (status);

CREATE INDEX idx_time_entries_employment_id ON public.time_entries USING btree (employment_id);

CREATE INDEX idx_time_entries_employment_punch_in ON public.time_entries USING btree (employment_id, punch_in_time);

CREATE INDEX idx_time_entries_punch_in_time ON public.time_entries USING btree (punch_in_time);

CREATE UNIQUE INDEX idx_uq_shift_swap_pair_date ON public.shift_swap_requests USING btree (requester_id, target_id, swap_date) WHERE ((status)::text <> ALL (ARRAY[('cancelled'::character varying)::text, ('rejected'::character varying)::text]));

CREATE INDEX idx_work_segments_date_range ON public.work_segments USING btree (employment_id, date, sort_order);

CREATE INDEX idx_work_segments_employment_date ON public.work_segments USING btree (employment_id, date);

CREATE INDEX idx_work_segments_employment_date_status ON public.work_segments USING btree (employment_id, date, segment_status);

CREATE INDEX idx_work_segments_status ON public.work_segments USING btree (segment_status);

CREATE INDEX payroll_periods_status_idx ON public.payroll_periods USING btree (status, period_year, period_month);

CREATE UNIQUE INDEX schedule_day_revisions_current_uq ON public.schedule_day_revisions USING btree (employment_id, business_date) WHERE ((state)::text = ANY (ARRAY[('published'::character varying)::text, ('explicit_off'::character varying)::text]));

CREATE INDEX schedule_day_revisions_employer_date_idx ON public.schedule_day_revisions USING btree (employer_id, business_date);

CREATE INDEX schedule_day_revisions_employment_date_revision_idx ON public.schedule_day_revisions USING btree (employment_id, business_date, revision_number DESC);

CREATE UNIQUE INDEX schedule_day_revisions_legacy_uq ON public.schedule_day_revisions USING btree (employment_id, business_date) WHERE ((state)::text = 'legacy_unverified'::text);

CREATE INDEX schedule_legacy_mutation_evidence_scope_idx ON public.schedule_legacy_mutation_evidence USING btree (employment_id, business_date, created_at DESC);

CREATE INDEX schedule_office_policies_approval_idx ON public.schedule_office_policies USING btree (approval_instance_id, status);

CREATE INDEX schedule_office_policies_employer_effective_idx ON public.schedule_office_policies USING btree (employer_id, effective_from, effective_to, status);

CREATE INDEX schedule_previews_expires_at_idx ON public.schedule_previews USING btree (expires_at);

CREATE INDEX schedule_previews_requested_by_created_at_idx ON public.schedule_previews USING btree (requested_by, created_at DESC);

CREATE INDEX schedule_publication_batches_created_at_idx ON public.schedule_publication_batches USING btree (created_at DESC, id DESC);

CREATE INDEX schedule_publication_batches_range_mode_idx ON public.schedule_publication_batches USING btree (range_start, range_end, mode);

CREATE INDEX schedule_shadow_mismatches_employer_date_idx ON public.schedule_shadow_mismatches USING btree (employer_id, business_date, status);

CREATE INDEX schedule_shadow_mismatches_employment_date_idx ON public.schedule_shadow_mismatches USING btree (employment_id, business_date, last_seen_at DESC);

CREATE UNIQUE INDEX schedule_shadow_mismatches_open_key ON public.schedule_shadow_mismatches USING btree (employer_id, employment_id, business_date, mismatch_kind) WHERE ((status)::text = 'open'::text);

CREATE INDEX shift_swap_requests_official_revisions_idx ON public.shift_swap_requests USING btree (requester_revision_id, target_revision_id) WHERE ((requester_revision_id IS NOT NULL) OR (target_revision_id IS NOT NULL));

CREATE UNIQUE INDEX uq_holidays_organization_date ON public.holidays USING btree (date, name) WHERE (deleted_at IS NULL);

CREATE UNIQUE INDEX uq_working_patterns_name ON public.working_patterns USING btree (lower(name)) WHERE (deleted_at IS NULL);

CREATE UNIQUE INDEX work_segments_legacy_interval_uq ON public.work_segments USING btree (employment_id, date, interval_id) WHERE ((schedule_revision_id IS NULL) AND (interval_id IS NOT NULL));

CREATE UNIQUE INDEX work_segments_official_interval_uq ON public.work_segments USING btree (schedule_revision_id, interval_id) WHERE ((schedule_revision_id IS NOT NULL) AND (interval_id IS NOT NULL));

CREATE INDEX work_segments_schedule_revision_sort_idx ON public.work_segments USING btree (schedule_revision_id, sort_order, id);

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_default_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_default_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_default_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m01_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m01_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m01_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m02_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m02_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m02_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m03_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m03_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m03_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m04_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m04_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m04_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m05_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m05_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m05_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m06_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m06_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m06_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m07_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m07_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m07_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m08_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m08_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m08_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m09_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m09_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m09_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m10_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m10_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m10_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m11_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m11_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m11_status_idx;

ALTER INDEX public.idx_staging_logs_fingerprint ATTACH PARTITION public.attendance_staging_logs_y2026m12_fingerprint_idx;

ALTER INDEX public.attendance_staging_logs_pkey1 ATTACH PARTITION public.attendance_staging_logs_y2026m12_pkey;

ALTER INDEX public.idx_staging_logs_organization_status ATTACH PARTITION public.attendance_staging_logs_y2026m12_status_idx;

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.attendance_adjustment_requests FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_attendance_closure_days_immutable BEFORE DELETE OR UPDATE ON public.attendance_closure_days FOR EACH ROW EXECUTE FUNCTION public.guard_attendance_closure_immutable();

CREATE TRIGGER trg_attendance_closures_immutable BEFORE DELETE OR UPDATE ON public.attendance_closures FOR EACH ROW EXECUTE FUNCTION public.guard_attendance_closure_immutable();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.attendance_daily_summaries FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.attendance_import_jobs FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_attendance_periods_updated_at BEFORE UPDATE ON public.attendance_periods FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.holidays FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_payroll_periods_updated_at BEFORE UPDATE ON public.payroll_periods FOR EACH ROW EXECUTE FUNCTION public.fn_payroll_periods_updated_at();

CREATE TRIGGER trg_schedule_day_revision_guard BEFORE DELETE OR UPDATE ON public.schedule_day_revisions FOR EACH ROW EXECUTE FUNCTION public.guard_schedule_day_revision();

CREATE TRIGGER trg_schedule_publication_batches_updated_at BEFORE UPDATE ON public.schedule_publication_batches FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_roster_cache_invalidation_shift_default_intervals AFTER INSERT OR DELETE OR UPDATE ON public.shift_default_intervals FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('shift_interval');

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.shift_default_intervals FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_guard_legacy_shift_rosters BEFORE INSERT OR DELETE OR UPDATE ON public.shift_rosters FOR EACH ROW EXECUTE FUNCTION public.guard_legacy_schedule_mutation();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.shift_rosters FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.shift_swap_requests FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_guard_legacy_shift_templates BEFORE INSERT OR DELETE OR UPDATE ON public.shift_templates FOR EACH ROW EXECUTE FUNCTION public.guard_legacy_schedule_mutation();

CREATE TRIGGER trg_roster_cache_invalidation_shift_templates AFTER INSERT OR DELETE OR UPDATE ON public.shift_templates FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('direct');

CREATE TRIGGER trg_guard_legacy_shift_versions BEFORE INSERT OR DELETE OR UPDATE ON public.shift_versions FOR EACH ROW EXECUTE FUNCTION public.guard_legacy_schedule_mutation();

CREATE TRIGGER trg_roster_cache_invalidation_shift_versions AFTER INSERT OR DELETE OR UPDATE ON public.shift_versions FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('direct');

CREATE TRIGGER trg_roster_cache_invalidation_work_segments AFTER INSERT OR DELETE OR UPDATE ON public.work_segments FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('direct');

CREATE TRIGGER trg_schedule_work_segment_guard BEFORE INSERT OR DELETE OR UPDATE ON public.work_segments FOR EACH ROW EXECUTE FUNCTION public.guard_schedule_work_segment();

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.work_segments FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TRIGGER trg_guard_legacy_working_pattern_details BEFORE INSERT OR DELETE OR UPDATE ON public.working_pattern_details FOR EACH ROW EXECUTE FUNCTION public.guard_legacy_schedule_mutation();

CREATE TRIGGER trg_roster_cache_invalidation_working_pattern_details AFTER INSERT OR DELETE OR UPDATE ON public.working_pattern_details FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('working_pattern');

CREATE TRIGGER trg_guard_legacy_working_patterns BEFORE INSERT OR DELETE OR UPDATE ON public.working_patterns FOR EACH ROW EXECUTE FUNCTION public.guard_legacy_schedule_mutation();

CREATE TRIGGER trg_roster_cache_invalidation_working_patterns AFTER INSERT OR DELETE OR UPDATE ON public.working_patterns FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('direct');

CREATE TRIGGER trg_updated_at BEFORE UPDATE ON public.working_patterns FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

ALTER TABLE ONLY public.attendance_adjustment_requests
    ADD CONSTRAINT attendance_adjustment_requests_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_adjustment_requests
    ADD CONSTRAINT attendance_adjustment_requests_time_entry_id_fkey FOREIGN KEY (time_entry_id) REFERENCES public.time_entries(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_closure_fkey FOREIGN KEY (closure_id) REFERENCES public.attendance_closures(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_employer_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_period_fkey FOREIGN KEY (period_id) REFERENCES public.attendance_periods(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closure_days
    ADD CONSTRAINT attendance_closure_days_revision_fkey FOREIGN KEY (schedule_revision_id) REFERENCES public.schedule_day_revisions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closures
    ADD CONSTRAINT attendance_closures_closed_by_fkey FOREIGN KEY (closed_by) REFERENCES public.users(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.attendance_closures
    ADD CONSTRAINT attendance_closures_employer_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_closures
    ADD CONSTRAINT attendance_closures_period_fkey FOREIGN KEY (period_id) REFERENCES public.attendance_periods(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_daily_summaries
    ADD CONSTRAINT attendance_daily_summaries_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_daily_summaries
    ADD CONSTRAINT attendance_daily_summaries_shift_version_id_fkey FOREIGN KEY (shift_version_id) REFERENCES public.shift_versions(id);

ALTER TABLE ONLY public.attendance_periods
    ADD CONSTRAINT attendance_periods_current_closure_fkey FOREIGN KEY (current_closure_id) REFERENCES public.attendance_closures(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.attendance_periods
    ADD CONSTRAINT attendance_periods_employer_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_default_working_pattern_id_fkey FOREIGN KEY (default_working_pattern_id) REFERENCES public.working_patterns(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_leave_type_id_fkey FOREIGN KEY (leave_type_id) REFERENCES public.leave_types(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.holidays
    ADD CONSTRAINT holidays_location_id_fkey FOREIGN KEY (location_id) REFERENCES public.work_locations(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.overtime_request_employees
    ADD CONSTRAINT overtime_request_employees_matched_summary_id_fkey FOREIGN KEY (matched_summary_id) REFERENCES public.attendance_daily_summaries(id);

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_employer_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id);

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_locked_by_fkey FOREIGN KEY (locked_by) REFERENCES public.users(id);

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_reopened_by_fkey FOREIGN KEY (reopened_by) REFERENCES public.users(id);

ALTER TABLE ONLY public.raw_attendance_logs
    ADD CONSTRAINT raw_attendance_logs_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_batch_fkey FOREIGN KEY (publication_batch_id) REFERENCES public.schedule_publication_batches(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_employer_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_previous_fkey FOREIGN KEY (previous_revision_id) REFERENCES public.schedule_day_revisions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_published_by_fkey FOREIGN KEY (published_by) REFERENCES public.users(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.schedule_legacy_mutation_evidence
    ADD CONSTRAINT schedule_legacy_mutation_evidence_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_office_policies
    ADD CONSTRAINT schedule_office_policies_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.schedule_office_policies
    ADD CONSTRAINT schedule_office_policies_employer_id_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_previews
    ADD CONSTRAINT schedule_previews_requested_by_fkey FOREIGN KEY (requested_by) REFERENCES public.users(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_publication_batches
    ADD CONSTRAINT schedule_publication_batches_requested_by_fkey FOREIGN KEY (requested_by) REFERENCES public.users(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_shadow_mismatches
    ADD CONSTRAINT schedule_shadow_mismatches_employer_id_fkey FOREIGN KEY (employer_id) REFERENCES public.employers(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.schedule_shadow_mismatches
    ADD CONSTRAINT schedule_shadow_mismatches_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.shift_default_intervals
    ADD CONSTRAINT shift_default_intervals_version_id_fkey FOREIGN KEY (version_id) REFERENCES public.shift_versions(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.shift_rosters
    ADD CONSTRAINT shift_rosters_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.shift_rosters
    ADD CONSTRAINT shift_rosters_template_id_fkey FOREIGN KEY (template_id) REFERENCES public.shift_templates(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.shift_rosters
    ADD CONSTRAINT shift_rosters_shift_version_id_fkey FOREIGN KEY (shift_version_id) REFERENCES public.shift_versions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_requester_id_fkey FOREIGN KEY (requester_id) REFERENCES public.employees(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_requester_revision_fkey FOREIGN KEY (requester_revision_id) REFERENCES public.schedule_day_revisions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_requester_template_id_fkey FOREIGN KEY (requester_template_id) REFERENCES public.shift_templates(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_target_id_fkey FOREIGN KEY (target_id) REFERENCES public.employees(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_target_revision_fkey FOREIGN KEY (target_revision_id) REFERENCES public.schedule_day_revisions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_target_template_id_fkey FOREIGN KEY (target_template_id) REFERENCES public.shift_templates(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.shift_templates
    ADD CONSTRAINT shift_templates_current_version_fkey FOREIGN KEY (current_version_id) REFERENCES public.shift_versions(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.shift_versions
    ADD CONSTRAINT shift_versions_template_id_fkey FOREIGN KEY (template_id) REFERENCES public.shift_templates(id);

ALTER TABLE ONLY public.time_entries
    ADD CONSTRAINT time_entries_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.time_entries
    ADD CONSTRAINT time_entries_segment_id_fkey FOREIGN KEY (segment_id) REFERENCES public.work_segments(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.time_entries
    ADD CONSTRAINT time_entries_template_id_fkey FOREIGN KEY (template_id) REFERENCES public.shift_templates(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.time_entries
    ADD CONSTRAINT time_entries_shift_version_id_fkey FOREIGN KEY (shift_version_id) REFERENCES public.shift_versions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_employment_id_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_interval_id_fkey FOREIGN KEY (interval_id) REFERENCES public.shift_default_intervals(id) ON DELETE SET NULL;

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_schedule_revision_fkey FOREIGN KEY (schedule_revision_id) REFERENCES public.schedule_day_revisions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_selected_shift_version_fkey FOREIGN KEY (selected_shift_version_id) REFERENCES public.shift_versions(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.work_segments
    ADD CONSTRAINT work_segments_template_id_fkey FOREIGN KEY (template_id) REFERENCES public.shift_templates(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.working_pattern_details
    ADD CONSTRAINT working_pattern_details_pattern_id_fkey FOREIGN KEY (pattern_id) REFERENCES public.working_patterns(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.working_pattern_details
    ADD CONSTRAINT working_pattern_details_template_id_fkey FOREIGN KEY (template_id) REFERENCES public.shift_templates(id) ON DELETE SET NULL;

-- PostgreSQL database dump complete

COMMENT ON COLUMN public.shift_audit_log.new_values IS 'Full JSON snapshot of the new version including intervals.';

COMMENT ON COLUMN public.shift_audit_log.old_values IS 'Full JSON snapshot of the superseded version including intervals. NULL on initial creation.';

COMMENT ON COLUMN public.shift_versions.change_type IS 'create=initial version, revise=scheduled change with new effective_from, correct=error fix keeping same effective_from';

COMMENT ON COLUMN public.shift_versions.effective_to IS 'NULL for current version. Set to (new.effective_from - 1 day) when superseded by a revision, or (new.effective_from) when superseded by a correction.';

COMMENT ON COLUMN public.shift_versions.superseded_by IS 'Points to the version that replaces this one. NULL if this is the current version.';

COMMENT ON COLUMN public.shift_rosters.shift_version_id IS 'NULL means legacy, ambiguous, or not-yet-materialized roster policy; never an implicit live version.';

COMMENT ON COLUMN public.time_entries.breaks_snapshot IS 'NULL preserves historical entries without a materialized break snapshot.';

COMMENT ON COLUMN public.time_entries.shift_version_id IS 'NULL preserves historical entries without a materialized policy snapshot.';

COMMENT ON COLUMN public.time_entries.segment_id IS 'Links the actual punch session to its scheduled work segment. NULL for backward compat (entries before Work Segments migration).';

COMMENT ON COLUMN public.work_segments.compensation_rate IS '1.00 = 100% pay for this segment. For standby typically 0.30-0.50';

COMMENT ON COLUMN public.work_segments.gap_compensation_before IS 'How the gap BEFORE this segment is treated: unpaid (no pay), standby (partial pay), break (auto-deduct like a long break)';

COMMENT ON COLUMN public.work_segments.segment_type IS 'work=regular shift, standby=paid waiting, on_call=unpaid availability, training=education, travel=business trip';

COMMENT ON COLUMN public.work_segments.source IS 'roster | pattern | rule | fixed | manual | auto';

COMMENT ON COLUMN public.working_pattern_details.schedule_day IS 'For weekly patterns: day_of_week (0=Sun..6=Sat). For rotation patterns: cycle_day (0..N-1)';


COMMENT ON TABLE public.shift_audit_log IS 'Append-only tamper-proof audit trail for all shift changes. Populated by application code, not triggers.';

COMMENT ON TABLE public.shift_default_intervals IS 'Optional time blocks within a shift template. When empty, the shift start_time/end_time is used as a single virtual interval.';

COMMENT ON TABLE public.shift_templates IS 'Stable logical identity for a shift concept. Never changes across revisions or corrections.';

COMMENT ON TABLE public.shift_versions IS 'Immutable SCD Type-2 rows. One row per change. Never UPDATE, only INSERT.';

COMMENT ON TABLE public.work_segments IS 'Work segments are the atomic unit of scheduled work. One work day can have N segments. Replaces shift_rosters as the scheduling entity.';

CREATE TABLE public.time_entry_breaks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    time_entry_id uuid NOT NULL,
    shift_interval_id uuid,
    break_start_at timestamp with time zone NOT NULL,
    break_end_at timestamp with time zone,
    source text NOT NULL DEFAULT 'punch',
    close_reason text,
    start_idempotency_key text,
    end_idempotency_key text,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT time_entry_breaks_pkey PRIMARY KEY (id),
    CONSTRAINT time_entry_breaks_entry_fkey FOREIGN KEY (time_entry_id) REFERENCES public.time_entries(id) ON DELETE RESTRICT,
    CONSTRAINT time_entry_breaks_interval_fkey FOREIGN KEY (shift_interval_id) REFERENCES public.shift_default_intervals(id) ON DELETE SET NULL,
    CONSTRAINT time_entry_breaks_source_check CHECK (source IN ('punch', 'system_implied', 'manual')),
    CONSTRAINT time_entry_breaks_close_reason_check CHECK (close_reason IS NULL OR close_reason IN ('punch', 'work_out', 'manual_correction')),
    CONSTRAINT time_entry_breaks_order_check CHECK (break_end_at IS NULL OR break_end_at >= break_start_at)
);

CREATE INDEX time_entry_breaks_time_entry_idx ON public.time_entry_breaks (time_entry_id, break_start_at);

CREATE UNIQUE INDEX time_entry_breaks_one_open_idx ON public.time_entry_breaks (time_entry_id) WHERE break_end_at IS NULL;

CREATE TABLE public.attendance_action_idempotency (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid NOT NULL,
    idempotency_key text NOT NULL,
    action text NOT NULL,
    request_hash character(64) NOT NULL,
    response_snapshot jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT attendance_action_idempotency_pkey PRIMARY KEY (id),
    CONSTRAINT attendance_action_idempotency_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_action_idempotency_key_key UNIQUE (employment_id, idempotency_key),
    CONSTRAINT attendance_action_idempotency_action_check CHECK (action IN ('work_in', 'work_out', 'break_start', 'break_end')),
    CONSTRAINT attendance_action_idempotency_hash_check CHECK (request_hash::text ~ '^[0-9a-f]{64}$'),
    CONSTRAINT attendance_action_idempotency_response_check CHECK (jsonb_typeof(response_snapshot) = 'object')
);

CREATE INDEX attendance_action_idempotency_created_idx ON public.attendance_action_idempotency (created_at);

CREATE TABLE public.schedule_day_overrides (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid NOT NULL,
    business_date date NOT NULL,
    work_segment_id uuid NOT NULL,
    override_type text NOT NULL,
    start_at timestamp with time zone NOT NULL,
    end_at timestamp with time zone NOT NULL,
    minutes integer NOT NULL,
    reason text NOT NULL,
    status text NOT NULL DEFAULT 'approved',
    created_by uuid NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT schedule_day_overrides_pkey PRIMARY KEY (id),
    CONSTRAINT schedule_day_overrides_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT,
    CONSTRAINT schedule_day_overrides_segment_fkey FOREIGN KEY (work_segment_id) REFERENCES public.work_segments(id) ON DELETE RESTRICT,
    CONSTRAINT schedule_day_overrides_creator_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT,
    CONSTRAINT schedule_day_overrides_type_check CHECK (override_type = 'break_worked'),
    CONSTRAINT schedule_day_overrides_status_check CHECK (status IN ('pending', 'approved', 'rejected')),
    CONSTRAINT schedule_day_overrides_time_check CHECK (end_at > start_at AND minutes > 0),
    CONSTRAINT schedule_day_overrides_reason_check CHECK (length(btrim(reason)) BETWEEN 1 AND 2000)
);

CREATE INDEX schedule_day_overrides_scope_idx ON public.schedule_day_overrides (employment_id, business_date, work_segment_id);

CREATE TABLE public.attendance_adjustment_evidence (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    adjustment_request_id uuid NOT NULL,
    employment_id uuid NOT NULL,
    business_date date NOT NULL,
    attendance_period_id uuid,
    closure_id uuid,
    before_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
    proposed_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
    reason text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT attendance_adjustment_evidence_pkey PRIMARY KEY (id),
    CONSTRAINT attendance_adjustment_evidence_request_fkey FOREIGN KEY (adjustment_request_id) REFERENCES public.attendance_adjustment_requests(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_adjustment_evidence_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_adjustment_evidence_period_fkey FOREIGN KEY (attendance_period_id) REFERENCES public.attendance_periods(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_adjustment_evidence_closure_fkey FOREIGN KEY (closure_id) REFERENCES public.attendance_closures(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_adjustment_evidence_creator_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_adjustment_evidence_before_check CHECK (jsonb_typeof(before_snapshot) = 'object'),
    CONSTRAINT attendance_adjustment_evidence_proposed_check CHECK (jsonb_typeof(proposed_snapshot) = 'object'),
    CONSTRAINT attendance_adjustment_evidence_reason_check CHECK (length(btrim(reason)) BETWEEN 1 AND 2000)
);

CREATE UNIQUE INDEX attendance_adjustment_evidence_request_idx ON public.attendance_adjustment_evidence (adjustment_request_id);

CREATE INDEX attendance_adjustment_evidence_scope_idx ON public.attendance_adjustment_evidence (employment_id, business_date, created_at DESC);

CREATE TABLE public.attendance_punch_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employment_id uuid NOT NULL,
    time_entry_id uuid NOT NULL,
    event_type text NOT NULL,
    occurred_at timestamp with time zone NOT NULL,
    idempotency_key text NOT NULL,
    source text NOT NULL DEFAULT 'ess',
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT attendance_punch_events_pkey PRIMARY KEY (id),
    CONSTRAINT attendance_punch_events_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_punch_events_time_entry_fkey FOREIGN KEY (time_entry_id) REFERENCES public.time_entries(id) ON DELETE RESTRICT,
    CONSTRAINT attendance_punch_events_type_check CHECK (event_type IN ('work_in', 'break_start', 'break_end', 'work_out')),
    CONSTRAINT attendance_punch_events_source_check CHECK (source IN ('ess', 'manual')),
    CONSTRAINT attendance_punch_events_key_check CHECK (length(btrim(idempotency_key)) BETWEEN 1 AND 128),
    CONSTRAINT attendance_punch_events_entry_key_key UNIQUE (employment_id, idempotency_key)
);

CREATE INDEX attendance_punch_events_entry_time_idx ON public.attendance_punch_events (time_entry_id, occurred_at, id);

CREATE INDEX attendance_punch_events_employment_time_idx ON public.attendance_punch_events (employment_id, occurred_at, id);

CREATE OR REPLACE FUNCTION public.guard_attendance_punch_events_immutable() RETURNS trigger
LANGUAGE plpgsql SET search_path TO 'public'
AS $$
BEGIN
    RAISE EXCEPTION 'attendance punch events are immutable';
END;
$$;

CREATE TRIGGER trg_attendance_punch_events_immutable
BEFORE UPDATE OR DELETE ON public.attendance_punch_events
FOR EACH ROW EXECUTE FUNCTION public.guard_attendance_punch_events_immutable();

-- ADR-020: Unified Versioned Schedule Assignment Rules
CREATE TABLE public.schedule_assignment_rules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(255) NOT NULL,
    scope_tier character varying(16) NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    archived_at timestamp with time zone,
    CONSTRAINT schedule_assignment_rules_pkey PRIMARY KEY (id),
    CONSTRAINT schedule_assignment_rules_scope_tier_check CHECK (((scope_tier)::text = ANY (ARRAY['personal'::text, 'group'::text]))),
    CONSTRAINT schedule_assignment_rules_name_check CHECK ((length(btrim((name)::text)) > 0))
);

CREATE INDEX schedule_assignment_rules_tier_active_idx
    ON public.schedule_assignment_rules USING btree (scope_tier, is_active)
    WHERE (archived_at IS NULL);

CREATE TRIGGER trg_schedule_assignment_rules_updated_at
BEFORE UPDATE ON public.schedule_assignment_rules
FOR EACH ROW EXECUTE FUNCTION public.fn_set_updated_at();

CREATE TABLE public.schedule_assignment_rule_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    rule_id uuid NOT NULL,
    version_number integer NOT NULL,
    effective_from date NOT NULL,
    effective_to date,
    priority integer DEFAULT 0 NOT NULL,
    selector_type character varying(16) NOT NULL,
    employment_id uuid,
    selector_payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    action_type character varying(16) NOT NULL,
    pattern_id uuid,
    anchor_date date,
    action_payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(16) DEFAULT 'active'::character varying NOT NULL,
    created_by uuid,
    reason text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT schedule_assignment_rule_versions_pkey PRIMARY KEY (id),
    CONSTRAINT schedule_assignment_rule_versions_rule_version_uq UNIQUE (rule_id, version_number),
    CONSTRAINT schedule_assignment_rule_versions_version_check CHECK ((version_number >= 1)),
    CONSTRAINT schedule_assignment_rule_versions_dates_check CHECK (((effective_to IS NULL) OR (effective_to >= effective_from))),
    CONSTRAINT schedule_assignment_rule_versions_selector_check CHECK ((
        (((selector_type)::text = 'employment'::text) AND (employment_id IS NOT NULL))
        OR (((selector_type)::text = 'group_filter'::text) AND (employment_id IS NULL))
    )),
    CONSTRAINT schedule_assignment_rule_versions_selector_payload_check CHECK ((jsonb_typeof(selector_payload) = 'object'::text)),
    CONSTRAINT schedule_assignment_rule_versions_action_payload_check CHECK ((jsonb_typeof(action_payload) = 'object'::text)),
    CONSTRAINT schedule_assignment_rule_versions_action_check CHECK ((
        (((action_type)::text = 'fixed_shift'::text) AND (pattern_id IS NULL) AND (jsonb_typeof((action_payload -> 'template_ids'::text)) = 'array'::text) AND (jsonb_array_length((action_payload -> 'template_ids'::text)) >= 1))
        OR (((action_type)::text = 'pattern'::text) AND (pattern_id IS NOT NULL))
        OR (((action_type)::text = 'explicit_off'::text) AND (pattern_id IS NULL))
    )),
    CONSTRAINT schedule_assignment_rule_versions_status_check CHECK (((status)::text = ANY (ARRAY['active'::text, 'superseded'::text]))),
    CONSTRAINT schedule_assignment_rule_versions_rule_fkey FOREIGN KEY (rule_id) REFERENCES public.schedule_assignment_rules(id) ON DELETE CASCADE,
    CONSTRAINT schedule_assignment_rule_versions_employment_fkey FOREIGN KEY (employment_id) REFERENCES public.employment_segments(id) ON DELETE RESTRICT,
    CONSTRAINT schedule_assignment_rule_versions_pattern_fkey FOREIGN KEY (pattern_id) REFERENCES public.working_patterns(id) ON DELETE RESTRICT,
    CONSTRAINT schedule_assignment_rule_versions_creator_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL,
    CONSTRAINT schedule_assignment_rule_versions_active_no_overlap EXCLUDE USING gist (
        rule_id WITH =,
        daterange(effective_from, COALESCE((effective_to + 1), 'infinity'::date), '[)'::text) WITH &&
    ) WHERE (((status)::text = 'active'::text))
);

CREATE INDEX schedule_assignment_rule_versions_active_dates_idx
    ON public.schedule_assignment_rule_versions USING btree (status, effective_from, effective_to);

CREATE INDEX schedule_assignment_rule_versions_employment_idx
    ON public.schedule_assignment_rule_versions USING btree (employment_id, status, effective_from)
    WHERE (employment_id IS NOT NULL);

CREATE INDEX schedule_assignment_rule_versions_pattern_idx
    ON public.schedule_assignment_rule_versions USING btree (pattern_id)
    WHERE (pattern_id IS NOT NULL);

CREATE INDEX schedule_assignment_rule_versions_priority_idx
    ON public.schedule_assignment_rule_versions USING btree (priority DESC, rule_id);

CREATE UNIQUE INDEX working_pattern_details_pattern_day_sort_uq
    ON public.working_pattern_details USING btree (pattern_id, schedule_day, sort_order);

CREATE UNIQUE INDEX working_pattern_details_explicit_off_day_uq
    ON public.working_pattern_details USING btree (pattern_id, schedule_day)
    WHERE (template_id IS NULL);

ALTER TABLE ONLY public.schedule_day_revisions
    ADD CONSTRAINT schedule_day_revisions_rule_version_fkey
    FOREIGN KEY (rule_version_id) REFERENCES public.schedule_assignment_rule_versions(id) ON DELETE RESTRICT;

CREATE INDEX schedule_day_revisions_rule_version_idx
    ON public.schedule_day_revisions USING btree (rule_version_id)
    WHERE (rule_version_id IS NOT NULL);

CREATE OR REPLACE FUNCTION public.guard_schedule_assignment_rule_version() RETURNS trigger
LANGUAGE plpgsql SET search_path TO 'public'
AS $$
DECLARE
    parent_tier character varying(16);
BEGIN
    IF TG_OP = 'INSERT' THEN
        SELECT scope_tier INTO parent_tier
        FROM public.schedule_assignment_rules
        WHERE id = NEW.rule_id;

        IF parent_tier IS NULL THEN
            RAISE EXCEPTION 'schedule assignment rule not found';
        END IF;
        IF (parent_tier = 'personal' AND NEW.selector_type <> 'employment')
           OR (parent_tier = 'group' AND NEW.selector_type <> 'group_filter') THEN
            RAISE EXCEPTION 'schedule assignment rule version selector_type % does not match rule scope_tier %', NEW.selector_type, parent_tier;
        END IF;
        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'schedule assignment rule version is immutable';
    END IF;

    IF OLD.status = 'active'
       AND NEW.status = 'superseded'
       AND NEW.id = OLD.id
       AND NEW.rule_id = OLD.rule_id
       AND NEW.version_number = OLD.version_number
       AND NEW.effective_from = OLD.effective_from
       AND NEW.effective_to IS NOT DISTINCT FROM OLD.effective_to
       AND NEW.priority = OLD.priority
       AND NEW.selector_type = OLD.selector_type
       AND NEW.employment_id IS NOT DISTINCT FROM OLD.employment_id
       AND NEW.selector_payload = OLD.selector_payload
       AND NEW.action_type = OLD.action_type
       AND NEW.pattern_id IS NOT DISTINCT FROM OLD.pattern_id
       AND NEW.anchor_date IS NOT DISTINCT FROM OLD.anchor_date
       AND NEW.action_payload = OLD.action_payload
       AND NEW.created_by IS NOT DISTINCT FROM OLD.created_by
       AND NEW.reason IS NOT DISTINCT FROM OLD.reason
       AND NEW.created_at = OLD.created_at THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION 'schedule assignment rule version is immutable';
END;
$$;

CREATE TRIGGER trg_schedule_assignment_rule_version_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.schedule_assignment_rule_versions
FOR EACH ROW EXECUTE FUNCTION public.guard_schedule_assignment_rule_version();

CREATE TRIGGER trg_roster_cache_invalidation_schedule_rule_versions
AFTER INSERT OR UPDATE ON public.schedule_assignment_rule_versions
FOR EACH ROW EXECUTE FUNCTION public.enqueue_roster_cache_invalidation('direct');

INSERT INTO public.schema_migrations(version) VALUES ('fresh_attendance_schedule_v1');

COMMIT;
