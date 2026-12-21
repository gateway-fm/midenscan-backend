-- Migration: add_account_code_commitment
--
-- The account code commitment (0x-prefixed 32-byte hex) identifies the exact on-chain
-- code of a public account and is the key the source-code verification registry
-- uses for verified account records.

ALTER TABLE account
    ADD COLUMN IF NOT EXISTS code_commitment TEXT;
