
CREATE TABLE IF NOT EXISTS mt_doc_airbyte_access_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    access_token TEXT NOT NULL,
    expiry_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

-- Index for soft deletes (GORM-compatible)
CREATE INDEX IF NOT EXISTS idx_mt_doc_airbyte_access_tokens_deleted_at
ON mt_doc_airbyte_access_tokens (deleted_at);