-- Migration: transaction_note_indexes
--
-- The transaction page looks up the input and output notes of a transaction, and the public notes
-- behind its nullifiers.

CREATE INDEX IF NOT EXISTS transaction_input_note_transaction_id ON transaction_input_note(transaction_id);
CREATE INDEX IF NOT EXISTS transaction_output_note_transaction_id ON transaction_output_note(transaction_id);
CREATE INDEX IF NOT EXISTS note_nullifier ON note(nullifier);
