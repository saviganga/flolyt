-- Drop unique indexes
DROP INDEX IF EXISTS uq_connection_id;
DROP INDEX IF EXISTS uq_org_source_dest;

-- Drop soft-delete index
DROP INDEX IF EXISTS idx_mt_doc_airbyte_deleted_at;

-- Drop the table
DROP TABLE IF EXISTS mt_doc_airbyte_organisation_connections;
