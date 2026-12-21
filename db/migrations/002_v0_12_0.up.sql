-- Migration: v0.12.0
-- Created: 2025-11-10 04:15:37

-- Alter transaction_output_note to allow variable length bytea
ALTER TABLE transaction_output_note
    ALTER COLUMN note_id TYPE bytea USING note_id::bytea;

-- Alter transaction_input_note to allow variable length bytea
ALTER TABLE transaction_input_note
    ALTER COLUMN nullifier TYPE bytea USING nullifier::bytea;