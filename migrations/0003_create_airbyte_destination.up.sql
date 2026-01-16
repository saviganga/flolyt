CREATE TABLE mt_doc_airbyte_destinations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    destination_type VARCHAR(50) NOT NULL,
    destination_id   VARCHAR(150) NOT NULL,
    name             VARCHAR(50) NOT NULL,

    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

-- unique only for NON-deleted records
CREATE UNIQUE INDEX uq_type_dest_active
ON mt_doc_airbyte_destinations (destination_type, destination_id)
WHERE deleted_at IS NULL;

-- index for soft delete performance
CREATE INDEX idx_mtdoc_airbyte_deleted_at 
ON mt_doc_airbyte_destinations (deleted_at);
