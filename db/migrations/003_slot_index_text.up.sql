BEGIN;

ALTER TABLE account_storage_slot
    ALTER COLUMN slot_index TYPE TEXT USING slot_index::TEXT;

ALTER TABLE account_storage_slot_map
    ALTER COLUMN slot_index TYPE TEXT USING slot_index::TEXT;

ALTER TABLE account
    DROP COLUMN IF EXISTS code_procedure_offsets,
    DROP COLUMN IF EXISTS code_procedure_sizes;

COMMIT;
