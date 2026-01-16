CREATE TABLE mt_doc_airbyte_organisation_connections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    organisation_id VARCHAR(150) NOT NULL,
    connection_id   VARCHAR(150) NOT NULL,
    destination_id  VARCHAR(150) NOT NULL,
    source_id       VARCHAR(150) NOT NULL,
    name            VARCHAR(50) NOT NULL,

    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

-- Unique index on connection_id
CREATE UNIQUE INDEX uq_connection_id
ON mt_doc_airbyte_organisation_connections (connection_id);

-- Composite unique index on (organisation_id, source_id, destination_id)
CREATE UNIQUE INDEX uq_org_source_dest
ON mt_doc_airbyte_organisation_connections (organisation_id, source_id, destination_id);

-- Optional index for soft delete queries
CREATE INDEX idx_mt_doc_airbyte_deleted_at
ON mt_doc_airbyte_organisation_connections (deleted_at);
