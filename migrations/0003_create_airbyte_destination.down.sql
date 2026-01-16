-- Drop partial unique index
DROP INDEX IF EXISTS uq_type_dest_active;

-- Drop soft delete index
DROP INDEX IF EXISTS idx_mtdoc_airbyte_deleted_at;

-- Drop table
DROP TABLE IF EXISTS mt_doc_airbyte_destinations;
