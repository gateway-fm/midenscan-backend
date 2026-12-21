-- Migration: v0.15.0
-- Created: 2026-06-05 14:00:00
--
-- Aligns persisted shape with Miden protocol v0.15:
--   * AccountStorageMode is removed from the protocol; storage_mode column dropped.
--   * AccountType is collapsed to (Private, Public). The pre-v0.15 four-way
--     classification (FungibleFaucet/NonFungibleFaucet/RegularAccount{Immutable,Updatable}Code)
--     has no on-chain representation; faucet-ness must be derived from components.
--   * NoteType is collapsed to (Private, Public); Encrypted is removed.
--   * Notes can have up to 4 attachments. The previous single-attachment projections
--     (note_aux, is_network) are dropped and replaced by a normalized note_attachment table.
--
-- Existing rows reference the dropped/replaced types, so the affected tables are truncated.
-- v0.15 protocol semantics require re-indexing from genesis anyway.

-- Truncate tables that depend on the types/columns being reshaped.
TRUNCATE TABLE note CASCADE;
TRUNCATE TABLE account CASCADE;
TRUNCATE TABLE account_update CASCADE;
TRUNCATE TABLE account_vault_asset CASCADE;
TRUNCATE TABLE account_storage_slot CASCADE;
TRUNCATE TABLE account_storage_slot_map CASCADE;
TRUNCATE TABLE transaction CASCADE;
TRUNCATE TABLE transaction_input_note CASCADE;
TRUNCATE TABLE transaction_output_note CASCADE;
TRUNCATE TABLE note_asset CASCADE;
TRUNCATE TABLE note_tag CASCADE;
TRUNCATE TABLE nullifier CASCADE;
TRUNCATE TABLE fungible_faucet_account CASCADE;
TRUNCATE TABLE block CASCADE;

-- Reset the ingestion pointer back to the sentinel value.
UPDATE ref SET block_commitment = '\x0000000000000000000000000000000000000000000000000000000000000000',
              block_number = -1
WHERE id = 0;

-- Drop the storage_mode column and its enum type.
ALTER TABLE account DROP COLUMN storage_mode;
DROP TYPE miden_account_storage_mode;

-- Reshape miden_account_type to the v0.15 binary form.
ALTER TABLE account ALTER COLUMN account_type DROP DEFAULT;
ALTER TABLE account ALTER COLUMN account_type TYPE TEXT;
DROP TYPE miden_account_type;
CREATE TYPE miden_account_type AS ENUM (
    'Private',
    'Public'
);
ALTER TABLE account ALTER COLUMN account_type TYPE miden_account_type
    USING account_type::miden_account_type;

-- Reshape miden_note_type to the v0.15 binary form.
ALTER TABLE note ALTER COLUMN note_type DROP DEFAULT;
ALTER TABLE note ALTER COLUMN note_type TYPE TEXT;
DROP TYPE miden_note_type;
CREATE TYPE miden_note_type AS ENUM (
    'Private',
    'Public'
);
ALTER TABLE note ALTER COLUMN note_type TYPE miden_note_type
    USING note_type::miden_note_type;

-- Drop the per-note projections that v0.15 NoteMetadata no longer exposes.
ALTER TABLE note DROP COLUMN note_aux;
ALTER TABLE note DROP COLUMN is_network;

-- Normalized attachment storage. Up to 4 attachments per note (NoteAttachments::MAX_COUNT).
-- scheme is the u16 NoteAttachmentScheme value (1..=65534); content is the serialized
-- NoteAttachment bytes (scheme + content). content is NULL when only the attachment
-- header is known (e.g. attachments from a peer that did not transmit the full payload).
CREATE TABLE note_attachment (
    note_attachment_id TEXT PRIMARY KEY,
    note_id bytea_digest NOT NULL,
    position SMALLINT NOT NULL CHECK (position >= 0 AND position < 4),
    scheme INTEGER NOT NULL CHECK (scheme >= 1 AND scheme <= 65534),
    content BYTEA,
    UNIQUE (note_id, position)
);

CREATE INDEX note_attachment_note_id ON note_attachment(note_id);
CREATE INDEX note_attachment_scheme ON note_attachment(scheme);
