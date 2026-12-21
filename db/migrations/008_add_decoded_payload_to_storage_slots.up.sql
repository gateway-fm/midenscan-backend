-- Migration: add decoded_payload to account_storage_slot and account_storage_slot_map
-- Created: 2026-05-08

BEGIN;

-- decoded_payload stores structured JSON decoding of a storage slot's raw Word value.
-- Schema: {"type": "<type>", "value": <typed_value>, "display_value": "<string>"}
-- Known types: raw_word, hex, string, number, auth_scheme, token_metadata
ALTER TABLE account_storage_slot
    ADD COLUMN decoded_payload JSONB;

-- decoded_payload on map entries allows the same rich value interpretation for each leaf.
ALTER TABLE account_storage_slot_map
    ADD COLUMN decoded_payload JSONB;

COMMIT;
