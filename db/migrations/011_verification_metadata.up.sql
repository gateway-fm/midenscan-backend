-- Migration: verification_metadata
--
-- Verified account components and note scripts now carry the metadata of the
-- package they were verified against instead of embedding source code.

ALTER TABLE account_verified_component
    DROP COLUMN IF EXISTS rust,
    DROP COLUMN IF EXISTS masm,
    ADD COLUMN IF NOT EXISTS package_id TEXT,
    ADD COLUMN IF NOT EXISTS package_type TEXT,
    ADD COLUMN IF NOT EXISTS package_digest TEXT,
    ADD COLUMN IF NOT EXISTS source TEXT;

ALTER TABLE note_verified_script
    DROP COLUMN IF EXISTS rust,
    DROP COLUMN IF EXISTS masm,
    ADD COLUMN IF NOT EXISTS package_id TEXT,
    ADD COLUMN IF NOT EXISTS package_type TEXT,
    ADD COLUMN IF NOT EXISTS package_digest TEXT,
    ADD COLUMN IF NOT EXISTS source TEXT;

-- Custom rows were a cache of the legacy verification service; drop them so they are
-- re-read from the registry together with their package metadata. Standard rows are
-- re-seeded by the indexer at start.
DELETE FROM account_verified_component WHERE is_custom;
DELETE FROM note_verified_script WHERE is_custom;
