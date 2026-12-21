-- Migration: add_account_verified_components

CREATE TABLE account_verified_component (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    procedure_digests TEXT[] NOT NULL,
    rust TEXT,
    masm TEXT,
    timestamp BIGINT NOT NULL,
    is_custom BOOLEAN NOT NULL
);

CREATE UNIQUE INDEX account_verified_component_procedure_digests_unique_idx
ON account_verified_component (procedure_digests);
