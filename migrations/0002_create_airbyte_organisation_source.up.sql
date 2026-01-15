CREATE TABLE mt_doc_airbyte_organisation_sources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id VARCHAR(150) NOT NULL,
    source_id VARCHAR(150) NOT NULL,
    name VARCHAR(50) NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);
