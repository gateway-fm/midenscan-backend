-- Migration: add_note_verified_scripts

ALTER TABLE note
ADD COLUMN script_root TEXT;

CREATE TABLE note_verified_script (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    script_root TEXT NOT NULL,
    rust TEXT,
    masm TEXT,
    timestamp BIGINT NOT NULL,
    is_custom BOOLEAN NOT NULL
);

CREATE UNIQUE INDEX note_verified_script_script_root_unique_idx
ON note_verified_script (script_root);