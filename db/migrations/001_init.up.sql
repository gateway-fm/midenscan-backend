-- Migration: init
-- Created: 2024-10-21 09:58:50

-- Create custom domains
CREATE DOMAIN bytea_digest AS bytea CHECK(length(value) = 32);
CREATE DOMAIN bytea_account AS bytea CHECK(length(value) = 15);
CREATE DOMAIN bytea_account_prefix AS bytea CHECK(length(value) = 8);
CREATE DOMAIN numeric_20_0 AS numeric(20, 0);
CREATE DOMAIN numeric_30_0 AS numeric(30, 0);

-- Create enums
CREATE TYPE miden_account_type AS ENUM (
    'FungibleFaucet',
    'NonFungibleFaucet',
    'RegularAccountImmutableCode',
    'RegularAccountUpdatableCode'
    );

CREATE TYPE miden_account_storage_mode AS ENUM (
    'Public',
    'Network',
    'Private'
    );

CREATE TYPE miden_account_storage_slot_type AS ENUM (
    'Value',
    'Map'
    );

CREATE TYPE miden_note_type AS ENUM (
    'Private',
    'Encrypted',
    'Public'
    );

-- Create ref table
CREATE TABLE ref (
    id INTEGER PRIMARY KEY,
    block_commitment bytea_digest NOT NULL,
    block_number INTEGER NOT NULL
);

INSERT INTO ref (id, block_commitment, block_number)
VALUES (0, '\x0000000000000000000000000000000000000000000000000000000000000000', -1);

-- Create block table
CREATE TABLE block (
    block_commitment bytea_digest PRIMARY KEY,
    block_number BIGINT NOT NULL UNIQUE,
    version BIGINT NOT NULL,
    timestamp BIGINT NOT NULL,
    chain_commitment bytea_digest NOT NULL,
    account_root bytea_digest NOT NULL,
    nullifier_root bytea_digest NOT NULL,
    note_root bytea_digest NOT NULL,
    tx_commitment bytea_digest NOT NULL,
    proof_commitment bytea_digest NOT NULL,
    sub_commitment bytea_digest NOT NULL,
    number_of_transactions BIGINT NOT NULL
);

CREATE INDEX block_timestamp ON block(timestamp);

-- Create account table
CREATE TABLE account (
    account_bech TEXT PRIMARY KEY,
    account_id bytea_account NOT NULL UNIQUE,
    account_id_prefix bytea_account_prefix NOT NULL UNIQUE,
    account_type miden_account_type,
    storage_mode miden_account_storage_mode NOT NULL,
    code TEXT,
    code_procedure_roots TEXT[],
    code_procedure_offsets TEXT[],
    code_procedure_sizes TEXT[],
    deployed_at_block_number BIGINT NOT NULL,
    deployed_at_timestamp BIGINT NOT NULL,
    deployed_at_updated_account_index INTEGER NOT NULL,
    deployed_at_internal_time numeric_30_0 NOT NULL
);

CREATE INDEX account_deployed_at_internal_time ON account(deployed_at_internal_time);

-- Create account_update table
CREATE TABLE account_update (
    account_update_id TEXT PRIMARY KEY,
    account_bech TEXT NOT NULL,
    final_state_commitment bytea_digest NOT NULL,
    nonce_delta numeric_20_0,
    block_number BIGINT NOT NULL,
    timestamp BIGINT NOT NULL,
    updated_account_index INTEGER NOT NULL,
    internal_time numeric_30_0 NOT NULL
);

CREATE INDEX account_update_internal_time ON account_update(internal_time);

-- Create account_vault_asset table
CREATE TABLE account_vault_asset (
    account_vault_asset_id TEXT PRIMARY KEY,
    account_bech TEXT NOT NULL,
    faucet_id_prefix bytea_account_prefix NOT NULL,
    amount numeric_20_0 NOT NULL
);

CREATE INDEX account_vault_asset_faucet_id_prefix ON account_vault_asset(faucet_id_prefix);

-- Create account_storage_slot table
CREATE TABLE account_storage_slot (
    account_storage_slot_id TEXT PRIMARY KEY,
    account_bech TEXT NOT NULL,
    slot_index SMALLINT NOT NULL,
    value bytea_digest NOT NULL,
    account_storage_slot_type miden_account_storage_slot_type NOT NULL,
    last_updated_at_block_number BIGINT NOT NULL,
    last_updated_at_account_update_id TEXT NOT NULL
);

CREATE INDEX account_storage_slot_slot_index ON account_storage_slot(slot_index);

-- Create account_storage_slot_map table
CREATE TABLE account_storage_slot_map (
    account_storage_slot_map_id TEXT PRIMARY KEY,
    account_bech TEXT NOT NULL,
    slot_index SMALLINT NOT NULL,
    key bytea_digest NOT NULL,
    value bytea_digest NOT NULL,
    last_updated_at_block_number BIGINT NOT NULL,
    last_updated_at_account_update_id TEXT NOT NULL
);

-- Create transaction table
CREATE TABLE transaction (
    transaction_id bytea_digest PRIMARY KEY,
    account_update_id TEXT NOT NULL,
    account_bech TEXT NOT NULL,
    block_number BIGINT NOT NULL,
    timestamp BIGINT NOT NULL,
    transaction_index INTEGER NOT NULL,
    initial_state_commitment bytea_digest NOT NULL,
    final_state_commitment bytea_digest NOT NULL,
    internal_time numeric_30_0 NOT NULL
);

CREATE INDEX transaction_internal_time ON transaction(internal_time);

-- Create transaction_input_note table
CREATE TABLE transaction_input_note (
    transaction_input_note_id TEXT PRIMARY KEY,
    transaction_id bytea_digest NOT NULL,
    nullifier bytea_digest NOT NULL
);

-- Create transaction_output_note table
CREATE TABLE transaction_output_note (
    transaction_output_note_id TEXT PRIMARY KEY,
    transaction_id bytea_digest NOT NULL,
    note_id bytea_digest NOT NULL
);

-- Create note table
CREATE TABLE note (
    note_id bytea_digest PRIMARY KEY,
    recipient bytea_digest,
    sender TEXT NOT NULL,
    note_type miden_note_type NOT NULL,
    note_tag BIGINT NOT NULL,
    note_aux numeric_20_0 NOT NULL,
    nullifier bytea_digest,
    script_code TEXT,
    inputs numeric_20_0[],
    block_number BIGINT NOT NULL,
    timestamp BIGINT NOT NULL,
    batch_index INTEGER NOT NULL,
    note_index_in_batch INTEGER NOT NULL,
    leaf_index INTEGER NOT NULL,
    internal_time numeric_30_0 NOT NULL
);

CREATE INDEX note_internal_time ON note(internal_time);

-- Create note_asset table
CREATE TABLE note_asset (
    note_asset_id TEXT PRIMARY KEY,
    note_id bytea_digest NOT NULL,
    faucet_id_prefix bytea_account_prefix NOT NULL,
    amount numeric_20_0 NOT NULL
);

CREATE INDEX note_asset_faucet_id_prefix ON note_asset(faucet_id_prefix);

-- Create note_tag table
CREATE TABLE note_tag (
    note_tag BIGINT PRIMARY KEY,
    number_of_notes BIGINT NOT NULL
);

CREATE INDEX note_tag_number_of_notes ON note_tag(number_of_notes);

-- Create nullifier table
CREATE TABLE nullifier (
    nullifier bytea_digest PRIMARY KEY,
    nullifier_index INTEGER NOT NULL,
    block_number BIGINT NOT NULL,
    timestamp BIGINT NOT NULL,
    internal_time numeric_30_0 NOT NULL
);

CREATE INDEX nullifier_internal_time ON nullifier(internal_time);

-- Create fungible_faucet_account table
CREATE TABLE fungible_faucet_account (
    account_bech TEXT PRIMARY KEY,
    faucet_id_prefix bytea_account_prefix NOT NULL UNIQUE,
    symbol TEXT,
    decimals SMALLINT,
    max_supply numeric_20_0
);
