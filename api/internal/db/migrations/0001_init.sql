-- KanzleiPilot schema. Money is stored as integer cents (bigint).
CREATE EXTENSION IF NOT EXISTS vector;

-- ───────────── Kanzlei ─────────────
CREATE TABLE firms (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name             text NOT NULL,
    legal_form       text NOT NULL DEFAULT 'Partnerschaftsgesellschaft',
    street           text NOT NULL DEFAULT '',
    zip              text NOT NULL DEFAULT '',
    city             text NOT NULL DEFAULT '',
    email            text NOT NULL DEFAULT '',
    phone            text NOT NULL DEFAULT '',
    chamber          text NOT NULL DEFAULT '',
    vat_id           text NOT NULL DEFAULT '',
    datev_consultant_no int NOT NULL DEFAULT 1001,
    default_chart    text NOT NULL DEFAULT 'SKR03' CHECK (default_chart IN ('SKR03','SKR04')),
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE firm_settings (
    firm_id                 uuid PRIMARY KEY REFERENCES firms(id) ON DELETE CASCADE,
    llm_daily_budget_cents  int  NOT NULL DEFAULT 200,
    auto_processing_enabled boolean NOT NULL DEFAULT true,
    daily_upload_limit      int  NOT NULL DEFAULT 200,
    hourly_rate_cents       int  NOT NULL DEFAULT 9500,
    retention_years         int  NOT NULL DEFAULT 8,
    updated_at              timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE roles (
    key         text PRIMARY KEY,
    label_de    text NOT NULL,
    label_en    text NOT NULL,
    is_internal boolean NOT NULL
);
INSERT INTO roles (key, label_de, label_en, is_internal) VALUES
    ('berater',        'Berufsträger',   'Tax advisor',  true),
    ('sachbearbeiter', 'Sachbearbeitung','Clerk',        true),
    ('sekretariat',    'Sekretariat',    'Front office', true),
    ('mandant',        'Mandant',        'Client',       false);

CREATE TABLE users (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id        uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    role           text NOT NULL REFERENCES roles(key),
    email          text NOT NULL,
    password_hash  text NOT NULL,
    first_name     text NOT NULL,
    last_name      text NOT NULL,
    title          text NOT NULL DEFAULT '',
    phone          text NOT NULL DEFAULT '',
    locale         text NOT NULL DEFAULT 'de' CHECK (locale IN ('de','en')),
    is_demo        boolean NOT NULL DEFAULT false,
    is_active      boolean NOT NULL DEFAULT true,
    last_login_at  timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_uq ON users (lower(email));
CREATE INDEX users_firm_role_idx ON users (firm_id, role);

CREATE TABLE refresh_tokens (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    family_id   uuid NOT NULL,
    token_hash  bytea NOT NULL UNIQUE,
    expires_at  timestamptz NOT NULL,
    used_at     timestamptz,
    revoked_at  timestamptz,
    user_agent  text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);

CREATE TABLE login_attempts (
    id          bigserial PRIMARY KEY,
    email       text NOT NULL,
    ip          text NOT NULL,
    success     boolean NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX login_attempts_email_idx ON login_attempts (lower(email), created_at DESC);

-- ───────────── Mandanten ─────────────
CREATE TABLE clients (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_no       int  NOT NULL,
    name            text NOT NULL,
    legal_form      text NOT NULL,
    industry        text NOT NULL,
    street          text NOT NULL DEFAULT '',
    zip             text NOT NULL DEFAULT '',
    city            text NOT NULL DEFAULT '',
    email           text NOT NULL DEFAULT '',
    phone           text NOT NULL DEFAULT '',
    tax_number      text NOT NULL DEFAULT '',
    vat_id          text NOT NULL DEFAULT '',
    iban            text NOT NULL DEFAULT '',
    chart           text NOT NULL DEFAULT 'SKR03' CHECK (chart IN ('SKR03','SKR04')),
    fiscal_year_start int NOT NULL DEFAULT 1,
    vat_period      text NOT NULL DEFAULT 'monthly' CHECK (vat_period IN ('monthly','quarterly','yearly')),
    permanent_extension boolean NOT NULL DEFAULT false,
    status          text NOT NULL DEFAULT 'active' CHECK (status IN ('active','onboarding','paused','terminated')),
    responsible_id  uuid REFERENCES users(id) ON DELETE SET NULL,
    notes           text NOT NULL DEFAULT '',
    anonymized_at   timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (firm_id, client_no)
);
CREATE INDEX clients_firm_name_idx ON clients (firm_id, name);

CREATE TABLE client_assignments (
    client_id   uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role        text NOT NULL DEFAULT 'bearbeitung' CHECK (role IN ('bearbeitung','vertretung','leitung')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (client_id, user_id)
);
CREATE INDEX client_assignments_user_idx ON client_assignments (user_id);

CREATE TABLE client_users (
    client_id   uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_primary  boolean NOT NULL DEFAULT true,
    PRIMARY KEY (client_id, user_id)
);
CREATE UNIQUE INDEX client_users_user_uq ON client_users (user_id);

CREATE TABLE client_contacts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id   uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    name        text NOT NULL,
    function    text NOT NULL DEFAULT '',
    email       text NOT NULL DEFAULT '',
    phone       text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tax_years (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    year            int NOT NULL,
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open','in_progress','filed','assessed','closed')),
    declared        jsonb NOT NULL DEFAULT '{}'::jsonb,
    filed_at        date,
    notes           text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (client_id, year)
);

CREATE TABLE engagements (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('fibu','lohn','jahresabschluss','est','ust','beratung')),
    starts_on       date NOT NULL,
    ends_on         date,
    monthly_fee_cents int NOT NULL DEFAULT 0,
    notes           text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- ───────────── Belege ─────────────
CREATE TABLE upload_batches (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    uploaded_by     uuid NOT NULL REFERENCES users(id),
    channel         text NOT NULL DEFAULT 'portal' CHECK (channel IN ('portal','camera','office','email')),
    file_count      int NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE documents (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    batch_id        uuid REFERENCES upload_batches(id) ON DELETE SET NULL,
    tax_year        int,
    title           text NOT NULL,
    doc_type        text NOT NULL DEFAULT 'unknown' CHECK (doc_type IN ('incoming_invoice','outgoing_invoice','receipt','bank_statement','contract','tax_assessment','payroll','other','unknown')),
    status          text NOT NULL DEFAULT 'uploaded' CHECK (status IN ('uploaded','processing','needs_review','filed','booked','exported','rejected','failed','duplicate')),
    source          text NOT NULL DEFAULT 'upload' CHECK (source IN ('upload','e_invoice','camera','office')),
    mime_type       text NOT NULL,
    size_bytes      bigint NOT NULL,
    sha256          text NOT NULL,
    storage_key     text NOT NULL,
    uploaded_by     uuid REFERENCES users(id) ON DELETE SET NULL,
    retention_until date NOT NULL,
    locked_at       timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX documents_client_idx ON documents (client_id, created_at DESC);
CREATE INDEX documents_firm_status_idx ON documents (firm_id, status, created_at DESC);
CREATE INDEX documents_sha_idx ON documents (client_id, sha256);

CREATE TABLE document_versions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    version         int NOT NULL,
    storage_key     text NOT NULL,
    sha256          text NOT NULL,
    reason          text NOT NULL DEFAULT '',
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (document_id, version)
);

CREATE TABLE document_pages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    page_no         int NOT NULL,
    text_content    text NOT NULL DEFAULT '',
    ocr_confidence  real,
    UNIQUE (document_id, page_no)
);

CREATE TABLE extraction_jobs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    kind            text NOT NULL DEFAULT 'extract' CHECK (kind IN ('extract','assessment','index')),
    status          text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','done','failed','skipped')),
    attempts        int NOT NULL DEFAULT 0,
    worker          text NOT NULL DEFAULT '',
    error           text NOT NULL DEFAULT '',
    locked_until    timestamptz,
    queued_at       timestamptz NOT NULL DEFAULT now(),
    started_at      timestamptz,
    finished_at     timestamptz
);
CREATE INDEX extraction_jobs_queue_idx ON extraction_jobs (status, queued_at) WHERE status IN ('queued','running');

CREATE TABLE extracted_fields (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    field           text NOT NULL,
    value           text NOT NULL,
    confidence      real NOT NULL DEFAULT 1,
    source          text NOT NULL DEFAULT 'ocr' CHECK (source IN ('xml','pdf_text','ocr','llm','manual')),
    corrected_by    uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (document_id, field)
);

CREATE TABLE duplicate_links (
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    duplicate_of    uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    reason          text NOT NULL CHECK (reason IN ('same_file','same_invoice_no','same_amount_date')),
    resolved        boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (document_id, duplicate_of)
);

-- ───────────── Buchungen ─────────────
CREATE TABLE chart_of_accounts (
    key             text PRIMARY KEY CHECK (key IN ('SKR03','SKR04')),
    name            text NOT NULL
);

CREATE TABLE accounts (
    chart           text NOT NULL REFERENCES chart_of_accounts(key),
    number          text NOT NULL,
    name            text NOT NULL,
    category        text NOT NULL,
    keywords        text[] NOT NULL DEFAULT '{}',
    default_tax_key text NOT NULL DEFAULT '',
    PRIMARY KEY (chart, number)
);

CREATE TABLE tax_keys (
    key             text PRIMARY KEY,
    label           text NOT NULL,
    rate_permille   int NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('vorsteuer','umsatzsteuer','frei','reverse_charge'))
);

CREATE TABLE client_booking_rules (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    match_field     text NOT NULL DEFAULT 'supplier' CHECK (match_field IN ('supplier','supplier_vat_id','keyword')),
    match_value     text NOT NULL,
    account_number  text NOT NULL,
    tax_key         text NOT NULL REFERENCES tax_keys(key),
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_from    uuid,
    hit_count       int NOT NULL DEFAULT 0,
    is_active       boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX client_booking_rules_uq ON client_booking_rules (client_id, match_field, lower(match_value)) WHERE is_active;

CREATE TABLE booking_suggestions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    account_number  text NOT NULL,
    contra_account  text NOT NULL,
    tax_key         text NOT NULL REFERENCES tax_keys(key),
    amount_cents    bigint NOT NULL,
    booking_date    date NOT NULL,
    booking_text    text NOT NULL,
    confidence      real NOT NULL,
    source          text NOT NULL CHECK (source IN ('rule','model','heuristic')),
    rule_id         uuid REFERENCES client_booking_rules(id) ON DELETE SET NULL,
    reasoning       text NOT NULL DEFAULT '',
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open','confirmed','corrected','rejected','superseded')),
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX booking_suggestions_open_uq ON booking_suggestions (document_id) WHERE status = 'open';
CREATE INDEX booking_suggestions_client_status_idx ON booking_suggestions (client_id, status, created_at);

CREATE TABLE booking_entries (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    document_id     uuid REFERENCES documents(id) ON DELETE SET NULL,
    suggestion_id   uuid REFERENCES booking_suggestions(id) ON DELETE SET NULL,
    account_number  text NOT NULL,
    contra_account  text NOT NULL,
    tax_key         text NOT NULL REFERENCES tax_keys(key),
    amount_cents    bigint NOT NULL CHECK (amount_cents <> 0),
    debit_credit    char(1) NOT NULL DEFAULT 'S' CHECK (debit_credit IN ('S','H')),
    booking_date    date NOT NULL,
    document_no     text NOT NULL DEFAULT '',
    booking_text    text NOT NULL,
    approved_by     uuid NOT NULL REFERENCES users(id),
    approved_at     timestamptz NOT NULL DEFAULT now(),
    export_id       uuid,
    reversal_of     uuid REFERENCES booking_entries(id),
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX booking_entries_client_date_idx ON booking_entries (client_id, booking_date);
CREATE INDEX booking_entries_unexported_idx ON booking_entries (client_id) WHERE export_id IS NULL;

CREATE TABLE review_decisions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    suggestion_id   uuid NOT NULL REFERENCES booking_suggestions(id) ON DELETE CASCADE,
    decision        text NOT NULL CHECK (decision IN ('confirmed','corrected','rejected')),
    decided_by      uuid NOT NULL REFERENCES users(id),
    old_account     text NOT NULL,
    new_account     text NOT NULL,
    old_tax_key     text NOT NULL,
    new_tax_key     text NOT NULL,
    comment         text NOT NULL DEFAULT '',
    rule_created    boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE datev_exports (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    period_from     date NOT NULL,
    period_to       date NOT NULL,
    entry_count     int NOT NULL,
    total_cents     bigint NOT NULL,
    sha256          text NOT NULL,
    storage_key     text NOT NULL,
    supersedes      uuid REFERENCES datev_exports(id),
    created_by      uuid NOT NULL REFERENCES users(id),
    created_at      timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE booking_entries ADD CONSTRAINT booking_entries_export_fk FOREIGN KEY (export_id) REFERENCES datev_exports(id);

CREATE TABLE datev_export_lines (
    export_id       uuid NOT NULL REFERENCES datev_exports(id) ON DELETE CASCADE,
    line_no         int NOT NULL,
    entry_id        uuid NOT NULL REFERENCES booking_entries(id),
    csv_line        text NOT NULL,
    PRIMARY KEY (export_id, line_no)
);

-- An executed export never changes (GoBD); corrections are a new export.
CREATE FUNCTION forbid_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'immutable record: %', TG_TABLE_NAME USING ERRCODE = 'P0001';
END $$;
CREATE TRIGGER datev_exports_immutable BEFORE UPDATE ON datev_exports FOR EACH ROW EXECUTE FUNCTION forbid_update();
CREATE TRIGGER datev_export_lines_immutable BEFORE UPDATE ON datev_export_lines FOR EACH ROW EXECUTE FUNCTION forbid_update();

-- ───────────── Wissen / Assistent ─────────────
CREATE TABLE knowledge_sources (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid REFERENCES clients(id) ON DELETE CASCADE, -- NULL = Kanzlei-Wissen
    document_id     uuid REFERENCES documents(id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('document','booking_summary','firm_note')),
    title           text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX knowledge_sources_client_idx ON knowledge_sources (firm_id, client_id);

CREATE TABLE knowledge_chunks (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       uuid NOT NULL REFERENCES knowledge_sources(id) ON DELETE CASCADE,
    firm_id         uuid NOT NULL,
    client_id       uuid,  -- denormalised for filtering inside the vector query
    chunk_no        int NOT NULL,
    content         text NOT NULL,
    embedding       vector(384) NOT NULL,
    embedder        text NOT NULL DEFAULT 'hashing-v1'
);
CREATE INDEX knowledge_chunks_scope_idx ON knowledge_chunks (firm_id, client_id);
CREATE INDEX knowledge_chunks_embedding_idx ON knowledge_chunks USING hnsw (embedding vector_cosine_ops);

CREATE TABLE chat_sessions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id       uuid REFERENCES clients(id) ON DELETE CASCADE,
    title           text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE chat_messages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      uuid NOT NULL REFERENCES chat_sessions(id) ON DELETE CASCADE,
    role            text NOT NULL CHECK (role IN ('user','assistant')),
    content         text NOT NULL,
    ai_generated    boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE message_citations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id      uuid NOT NULL REFERENCES chat_messages(id) ON DELETE CASCADE,
    chunk_id        uuid NOT NULL REFERENCES knowledge_chunks(id) ON DELETE CASCADE,
    rank            int NOT NULL,
    score           real NOT NULL
);

-- ───────────── Fristen & Aufgaben ─────────────
CREATE TABLE deadline_templates (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    key             text NOT NULL,
    name            text NOT NULL,
    rule            text NOT NULL CHECK (rule IN ('ustva_monthly','ustva_quarterly','annual_return','annual_accounts','objection')),
    description     text NOT NULL DEFAULT '',
    lead_days       int NOT NULL DEFAULT 7,
    UNIQUE (firm_id, key)
);

CREATE TABLE deadlines (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    template_id     uuid REFERENCES deadline_templates(id) ON DELETE SET NULL,
    title           text NOT NULL,
    period_label    text NOT NULL DEFAULT '',
    due_on          date NOT NULL,
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open','done','missed','extended')),
    assignee_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    done_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deadlines_firm_due_idx ON deadlines (firm_id, status, due_on);

CREATE TABLE tasks (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid REFERENCES clients(id) ON DELETE CASCADE,
    title           text NOT NULL,
    description     text NOT NULL DEFAULT '',
    audience        text NOT NULL DEFAULT 'internal' CHECK (audience IN ('internal','client')),
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open','in_progress','done','cancelled')),
    priority        text NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high')),
    due_on          date,
    assignee_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    request_id      uuid,
    completed_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tasks_firm_status_idx ON tasks (firm_id, status, due_on);
CREATE INDEX tasks_client_idx ON tasks (client_id, status);

CREATE TABLE document_requests (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    title           text NOT NULL,
    message         text NOT NULL DEFAULT '',
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('draft','open','fulfilled','cancelled')),
    due_on          date,
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    fulfilled_at    timestamptz
);
ALTER TABLE tasks ADD CONSTRAINT tasks_request_fk FOREIGN KEY (request_id) REFERENCES document_requests(id) ON DELETE SET NULL;

CREATE TABLE document_request_items (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id      uuid NOT NULL REFERENCES document_requests(id) ON DELETE CASCADE,
    label           text NOT NULL,
    doc_type        text NOT NULL DEFAULT 'other',
    period_label    text NOT NULL DEFAULT '',
    document_id     uuid REFERENCES documents(id) ON DELETE SET NULL,
    fulfilled_at    timestamptz
);

-- ───────────── Bescheide & Schreiben ─────────────
CREATE TABLE assessments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    document_id     uuid REFERENCES documents(id) ON DELETE SET NULL,
    tax_year        int NOT NULL,
    tax_type        text NOT NULL CHECK (tax_type IN ('est','kst','gewst','ust')),
    issued_on       date NOT NULL,
    notified_on     date NOT NULL,
    objection_due   date NOT NULL,
    assessed        jsonb NOT NULL DEFAULT '{}'::jsonb,
    status          text NOT NULL DEFAULT 'to_check' CHECK (status IN ('to_check','ok','objection_drafted','objection_sent','closed')),
    checked_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE assessment_diffs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id   uuid NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    field           text NOT NULL,
    label           text NOT NULL,
    declared_cents  bigint NOT NULL,
    assessed_cents  bigint NOT NULL,
    diff_cents      bigint NOT NULL,
    severity        text NOT NULL CHECK (severity IN ('info','warning','critical'))
);

CREATE TABLE letter_templates (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    key             text NOT NULL,
    name            text NOT NULL,
    subject         text NOT NULL,
    body            text NOT NULL,
    UNIQUE (firm_id, key)
);

CREATE TABLE letter_drafts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    template_id     uuid REFERENCES letter_templates(id) ON DELETE SET NULL,
    assessment_id   uuid REFERENCES assessments(id) ON DELETE SET NULL,
    request_id      uuid REFERENCES document_requests(id) ON DELETE SET NULL,
    kind            text NOT NULL CHECK (kind IN ('document_request','objection','client_letter','reminder')),
    subject         text NOT NULL,
    body            text NOT NULL,
    ai_generated    boolean NOT NULL DEFAULT false,
    status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','approved','sent','discarded')),
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    approved_by     uuid REFERENCES users(id) ON DELETE SET NULL,
    approved_at     timestamptz,
    sent_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE secure_messages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    sender_id       uuid REFERENCES users(id) ON DELETE SET NULL,
    direction       text NOT NULL CHECK (direction IN ('to_client','from_client')),
    subject         text NOT NULL,
    body            text NOT NULL,
    letter_id       uuid REFERENCES letter_drafts(id) ON DELETE SET NULL,
    document_id     uuid REFERENCES documents(id) ON DELETE SET NULL,
    read_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX secure_messages_client_idx ON secure_messages (client_id, created_at DESC);

CREATE TABLE client_approvals (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    title           text NOT NULL,
    description     text NOT NULL DEFAULT '',
    document_id     uuid REFERENCES documents(id) ON DELETE SET NULL,
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','declined')),
    requested_by    uuid REFERENCES users(id) ON DELETE SET NULL,
    decided_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    decided_at      timestamptz,
    comment         text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- ───────────── Zeit, Honorar, Audit ─────────────
CREATE TABLE time_entries (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    user_id         uuid NOT NULL REFERENCES users(id),
    work_date       date NOT NULL,
    minutes         int NOT NULL CHECK (minutes > 0 AND minutes <= 960),
    activity        text NOT NULL,
    billable        boolean NOT NULL DEFAULT true,
    invoice_id      uuid,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX time_entries_client_idx ON time_entries (client_id, work_date);

CREATE TABLE fee_invoices (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    invoice_no      text NOT NULL,
    issued_on       date NOT NULL,
    due_on          date NOT NULL,
    net_cents       bigint NOT NULL,
    vat_cents       bigint NOT NULL,
    gross_cents     bigint NOT NULL,
    status          text NOT NULL DEFAULT 'issued' CHECK (status IN ('draft','issued','paid','cancelled')),
    cancels         uuid REFERENCES fee_invoices(id),
    created_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (firm_id, invoice_no)
);
ALTER TABLE time_entries ADD CONSTRAINT time_entries_invoice_fk FOREIGN KEY (invoice_id) REFERENCES fee_invoices(id);

CREATE TABLE fee_invoice_lines (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id      uuid NOT NULL REFERENCES fee_invoices(id) ON DELETE CASCADE,
    position        int NOT NULL,
    description     text NOT NULL,
    quantity_milli  int NOT NULL,
    unit            text NOT NULL,
    unit_cents      bigint NOT NULL,
    total_cents     bigint NOT NULL
);

CREATE TABLE ai_audit_log (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid REFERENCES clients(id) ON DELETE CASCADE,
    kind            text NOT NULL CHECK (kind IN ('extraction','booking_suggestion','chat_answer','assessment_check','letter_draft','classification')),
    subject_type    text NOT NULL,
    subject_id      uuid NOT NULL,
    provider        text NOT NULL,
    model           text NOT NULL,
    summary         text NOT NULL,
    confidence      real,
    outcome         text NOT NULL DEFAULT 'pending' CHECK (outcome IN ('pending','accepted','corrected','rejected','informational')),
    decided_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    decided_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ai_audit_log_firm_idx ON ai_audit_log (firm_id, created_at DESC);
CREATE INDEX ai_audit_log_subject_idx ON ai_audit_log (subject_type, subject_id);

CREATE TABLE llm_usage (
    id              bigserial PRIMARY KEY,
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    provider        text NOT NULL,
    model           text NOT NULL,
    operation       text NOT NULL,
    input_tokens    int NOT NULL DEFAULT 0,
    output_tokens   int NOT NULL DEFAULT 0,
    cost_microcents bigint NOT NULL DEFAULT 0,
    latency_ms      int NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX llm_usage_firm_day_idx ON llm_usage (firm_id, created_at);

CREATE TABLE audit_events (
    id              bigserial PRIMARY KEY,
    firm_id         uuid,
    actor_id        uuid,
    action          text NOT NULL,
    entity_type     text NOT NULL,
    entity_id       text NOT NULL DEFAULT '',
    client_id       uuid,
    details         jsonb NOT NULL DEFAULT '{}'::jsonb,
    ip              text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_events_firm_idx ON audit_events (firm_id, created_at DESC);
CREATE TRIGGER audit_events_immutable BEFORE UPDATE ON audit_events FOR EACH ROW EXECUTE FUNCTION forbid_update();

CREATE TABLE notifications (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind            text NOT NULL,
    title           text NOT NULL,
    body            text NOT NULL DEFAULT '',
    link            text NOT NULL DEFAULT '',
    read_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, read_at, created_at DESC);

CREATE TABLE dsgvo_requests (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id         uuid NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id       uuid REFERENCES clients(id) ON DELETE SET NULL,
    user_id         uuid REFERENCES users(id) ON DELETE SET NULL,
    kind            text NOT NULL CHECK (kind IN ('export','erasure')),
    status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open','completed','rejected')),
    note            text NOT NULL DEFAULT '',
    handled_by      uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    completed_at    timestamptz
);

CREATE TABLE idempotency_keys (
    key             text NOT NULL,
    user_id         uuid NOT NULL,
    response_status int NOT NULL,
    response_body   bytea NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, key)
);
