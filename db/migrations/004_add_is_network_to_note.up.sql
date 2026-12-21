-- Migration: add_is_network_to_note
-- Created: 2026-01-30 05:32:00

ALTER TABLE note ADD COLUMN is_network BOOLEAN NOT NULL DEFAULT FALSE;
