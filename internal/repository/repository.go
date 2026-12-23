package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
)

const (
	asc  = "ASC"
	desc = "DESC"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

const queryGetAccount = `
	SELECT
		account_bech,
		account_id,
		account_id_prefix,
		account_type,
		code,
		code_size,
		code_procedure_roots,
		code_commitment,
		deployed_at_block_number,
		deployed_at_timestamp,
		deployed_at_updated_account_index,
		deployed_at_internal_time
	FROM account
	WHERE account_bech = $1
		OR encode(account_id, 'hex') = $1
		OR encode(account_id_prefix, 'hex') = $1
`

func (r *Repository) GetAccount(ctx context.Context, accountIdentifier string) (*dao.AccountDAO, error) {
	normalized := strings.ToLower(strings.TrimPrefix(accountIdentifier, "0x"))
	var d dao.AccountDAO
	err := r.pool.QueryRow(ctx, queryGetAccount, normalized).Scan(
		&d.AccountBech,
		&d.AccountID,
		&d.AccountIDPrefix,
		&d.AccountType,
		&d.Code,
		&d.CodeSize,
		&d.CodeProcedureRoots,
		&d.CodeCommitment,
		&d.DeployedAtBlockNumber,
		&d.DeployedAtTimestamp,
		&d.DeployedAtUpdatedAccountIndex,
		&d.DeployedAtInternalTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	return &d, nil
}

const queryGetAccountVerifiedComponents = `
	SELECT
		id,
		name,
		procedure_digests,
		timestamp,
		is_custom,
		package_id,
		package_type,
		package_digest,
		source
	FROM account_verified_component
	WHERE procedure_digests <@ $1
`

func (r *Repository) GetAccountVerifiedComponents(ctx context.Context, procedureRoots []string) ([]*dao.AccountVerifiedComponentDAO, error) {
	rows, err := r.pool.Query(ctx, queryGetAccountVerifiedComponents, canonicalizeProcedureDigests(procedureRoots))
	if err != nil {
		return nil, fmt.Errorf("failed to get account verified components: %w", err)
	}
	defer rows.Close()

	var components []*dao.AccountVerifiedComponentDAO
	for rows.Next() {
		var d dao.AccountVerifiedComponentDAO
		err = rows.Scan(
			&d.ID,
			&d.Name,
			&d.ProcedureDigests,
			&d.Timestamp,
			&d.IsCustom,
			&d.PackageID,
			&d.PackageType,
			&d.PackageDigest,
			&d.Source,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan verified component: %w", err)
		}
		components = append(components, &d)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return components, nil
}

const queryUpsertAccountVerifiedComponent = `
	INSERT INTO account_verified_component (
		id,
		name,
		procedure_digests,
		timestamp,
		is_custom,
		package_id,
		package_type,
		package_digest,
		source
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (procedure_digests) DO UPDATE SET
		name = EXCLUDED.name,
		timestamp = EXCLUDED.timestamp,
		is_custom = EXCLUDED.is_custom,
		package_id = EXCLUDED.package_id,
		package_type = EXCLUDED.package_type,
		package_digest = EXCLUDED.package_digest,
		source = EXCLUDED.source
`

func (r *Repository) UpsertAccountVerifiedComponents(ctx context.Context, components []*dao.AccountVerifiedComponentDAO) error {
	if len(components) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, component := range components {
		procedureDigests := canonicalizeProcedureDigests(component.ProcedureDigests)
		batch.Queue(
			queryUpsertAccountVerifiedComponent,
			component.ID,
			component.Name,
			procedureDigests,
			component.Timestamp,
			component.IsCustom,
			component.PackageID,
			component.PackageType,
			component.PackageDigest,
			component.Source,
		)
	}

	results := r.pool.SendBatch(ctx, batch)

	for range components {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("failed to upsert account verified component: %w", errors.Join(err, results.Close()))
		}
	}

	return results.Close()
}

func canonicalizeProcedureDigests(digests []string) []string {
	if len(digests) == 0 {
		return nil
	}

	seenDigests := make(map[string]struct{}, len(digests))
	canonical := make([]string, 0, len(digests))
	for _, digest := range digests {
		if digest == "" {
			continue
		}
		if _, ok := seenDigests[digest]; ok {
			continue
		}
		seenDigests[digest] = struct{}{}
		canonical = append(canonical, digest)
	}

	sort.Strings(canonical)
	return canonical
}

func canonicalizeScriptRoot(scriptRoot string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(scriptRoot), "0x"))
}

const queryListAccounts = `
	SELECT
		account_bech,
		account_id,
		account_id_prefix,
		account_type,
		code,
		code_size,
		code_procedure_roots,
		code_commitment,
		deployed_at_block_number,
		deployed_at_timestamp,
		deployed_at_updated_account_index,
		deployed_at_internal_time
	FROM account
	ORDER BY deployed_at_timestamp %s
	LIMIT $1 OFFSET $2
`

func (r *Repository) ListAccounts(ctx context.Context, filters AccountFilters, limit, offset int) ([]*dao.AccountDAO, error) {
	query := fmt.Sprintf(queryListAccounts, getOrderBy(filters.OrderBy))
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*dao.AccountDAO
	for rows.Next() {
		var d dao.AccountDAO
		err = rows.Scan(
			&d.AccountBech,
			&d.AccountID,
			&d.AccountIDPrefix,
			&d.AccountType,
			&d.Code,
			&d.CodeSize,
			&d.CodeProcedureRoots,
			&d.CodeCommitment,
			&d.DeployedAtBlockNumber,
			&d.DeployedAtTimestamp,
			&d.DeployedAtUpdatedAccountIndex,
			&d.DeployedAtInternalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return accounts, nil
}

const queryGetAccountUpdate = `
	SELECT 
		account_update_id,
		account_bech,
		final_state_commitment,
		nonce_delta,
		block_number,
		timestamp,
		updated_account_index,
		internal_time
	FROM account_update
	WHERE account_update_id = $1
`

func (r *Repository) GetAccountUpdate(ctx context.Context, accountUpdateID string) (*dao.AccountUpdateDAO, error) {
	var d dao.AccountUpdateDAO
	err := r.pool.QueryRow(ctx, queryGetAccountUpdate, accountUpdateID).Scan(
		&d.AccountUpdateID,
		&d.AccountBech,
		&d.FinalStateCommitment,
		&d.NonceDelta,
		&d.BlockNumber,
		&d.Timestamp,
		&d.UpdatedAccountIndex,
		&d.InternalTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get account update: %w", err)
	}
	return &d, nil
}

const queryListAccountUpdatesBase = `
	SELECT 
		account_update_id,
		account_bech,
		final_state_commitment,
		nonce_delta,
		block_number,
		timestamp,
		updated_account_index,
		internal_time
	FROM account_update
`

func (r *Repository) ListAccountUpdates(ctx context.Context, filters AccountUpdateFilters, limit, offset int) ([]*dao.AccountUpdateDAO, error) {
	query := queryListAccountUpdatesBase
	var args []interface{}
	argIdx := 1
	var whereClauses []string

	if filters.AccountBech != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("account_bech = $%d", argIdx))
		args = append(args, *filters.AccountBech)
		argIdx++
	}
	if filters.BlockNumber != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("block_number = $%d", argIdx))
		args = append(args, *filters.BlockNumber)
		argIdx++
	}
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY timestamp %s LIMIT $%d OFFSET $%d", getOrderBy(filters.OrderBy), argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list account updates: %w", err)
	}
	defer rows.Close()

	var updates []*dao.AccountUpdateDAO
	for rows.Next() {
		var d dao.AccountUpdateDAO
		err = rows.Scan(
			&d.AccountUpdateID,
			&d.AccountBech,
			&d.FinalStateCommitment,
			&d.NonceDelta,
			&d.BlockNumber,
			&d.Timestamp,
			&d.UpdatedAccountIndex,
			&d.InternalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account update: %w", err)
		}
		updates = append(updates, &d)
	}
	if err := rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return updates, nil
}

const queryGetBlock = `
	SELECT 
		block_commitment,
		block_number,
		version,
		timestamp,
		chain_commitment,
		account_root,
		nullifier_root,
		note_root,
		tx_commitment,
		proof_commitment,
		sub_commitment,
		number_of_transactions
	FROM block
	WHERE block_number = CASE WHEN $1::text ~ '^[0-9]{1,18}$' THEN $1::text::bigint END
		OR block_commitment = CASE WHEN $1::text ~ '^[0-9a-f]{64}$' THEN decode($1::text, 'hex') END
`

func (r *Repository) GetBlock(ctx context.Context, blockIdentifier string) (*dao.BlockDAO, error) {
	normalized := strings.ToLower(strings.TrimPrefix(blockIdentifier, "0x"))
	var d dao.BlockDAO
	err := r.pool.QueryRow(ctx, queryGetBlock, normalized).Scan(
		&d.BlockCommitment,
		&d.BlockNumber,
		&d.Version,
		&d.Timestamp,
		&d.ChainCommitment,
		&d.AccountRoot,
		&d.NullifierRoot,
		&d.NoteRoot,
		&d.TxCommitment,
		&d.ProofCommitment,
		&d.SubCommitment,
		&d.NumberOfTransactions,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get block: %w", err)
	}
	return &d, nil
}

const queryListBlocks = `
	SELECT 
		block_commitment,
		block_number,
		version,
		timestamp,
		chain_commitment,
		account_root,
		nullifier_root,
		note_root,
		tx_commitment,
		proof_commitment,
		sub_commitment,
		number_of_transactions
	FROM block
	ORDER BY timestamp %s
	LIMIT $1 OFFSET $2
`

func (r *Repository) ListBlocks(ctx context.Context, filters BlockFilters, limit, offset int) ([]*dao.BlockDAO, error) {
	query := fmt.Sprintf(queryListBlocks, getOrderBy(filters.OrderBy))
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list blocks: %w", err)
	}
	defer rows.Close()

	var blocks []*dao.BlockDAO
	for rows.Next() {
		var d dao.BlockDAO
		err = rows.Scan(
			&d.BlockCommitment,
			&d.BlockNumber,
			&d.Version,
			&d.Timestamp,
			&d.ChainCommitment,
			&d.AccountRoot,
			&d.NullifierRoot,
			&d.NoteRoot,
			&d.TxCommitment,
			&d.ProofCommitment,
			&d.SubCommitment,
			&d.NumberOfTransactions,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, fmt.Errorf("failed to scan block: %w", err)
		}
		blocks = append(blocks, &d)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return blocks, nil
}

const queryGetNote = `
	SELECT
		note_id,
		recipient,
		sender,
		note_type,
		note_tag,
		nullifier,
		script_root,
		script_code,
		inputs,
		block_number,
		timestamp,
		batch_index,
		note_index_in_batch,
		leaf_index,
		internal_time
	FROM note
	WHERE note_id = $1
`

func (r *Repository) GetNote(ctx context.Context, noteID []byte) (*dao.NoteDAO, error) {
	var d dao.NoteDAO
	err := r.pool.QueryRow(ctx, queryGetNote, noteID).Scan(
		&d.NoteID,
		&d.Recipient,
		&d.Sender,
		&d.NoteType,
		&d.NoteTag,
		&d.Nullifier,
		&d.ScriptRoot,
		&d.ScriptCode,
		&d.Inputs,
		&d.BlockNumber,
		&d.Timestamp,
		&d.BatchIndex,
		&d.NoteIndexInBatch,
		&d.LeafIndex,
		&d.InternalTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get note: %w", err)
	}
	return &d, nil
}

const queryListNoteAttachments = `
	SELECT
		note_attachment_id,
		note_id,
		position,
		scheme,
		content
	FROM note_attachment
	WHERE note_id = $1
	ORDER BY position ASC
`

func (r *Repository) ListNoteAttachments(ctx context.Context, noteID []byte) ([]*dao.NoteAttachmentDAO, error) {
	rows, err := r.pool.Query(ctx, queryListNoteAttachments, noteID)
	if err != nil {
		return nil, fmt.Errorf("failed to list note attachments: %w", err)
	}
	defer rows.Close()

	var attachments []*dao.NoteAttachmentDAO
	for rows.Next() {
		var d dao.NoteAttachmentDAO
		if err := rows.Scan(&d.NoteAttachmentID, &d.NoteID, &d.Position, &d.Scheme, &d.Content); err != nil {
			return nil, fmt.Errorf("failed to scan note attachment: %w", err)
		}
		attachments = append(attachments, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return attachments, nil
}

const queryGetNoteVerifiedScript = `
	SELECT
		id,
		name,
		script_root,
		timestamp,
		is_custom,
		package_id,
		package_type,
		package_digest,
		source
	FROM note_verified_script
	WHERE script_root = $1
`

func (r *Repository) GetNoteVerifiedScript(ctx context.Context, scriptRoot string) (*dao.NoteVerifiedScriptDAO, error) {
	var d dao.NoteVerifiedScriptDAO
	err := r.pool.QueryRow(ctx, queryGetNoteVerifiedScript, canonicalizeScriptRoot(scriptRoot)).Scan(
		&d.ID,
		&d.Name,
		&d.ScriptRoot,
		&d.Timestamp,
		&d.IsCustom,
		&d.PackageID,
		&d.PackageType,
		&d.PackageDigest,
		&d.Source,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get note verified script: %w", err)
	}
	return &d, nil
}

const queryUpsertNoteVerifiedScript = `
	INSERT INTO note_verified_script (
		id,
		name,
		script_root,
		timestamp,
		is_custom,
		package_id,
		package_type,
		package_digest,
		source
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (script_root) DO UPDATE SET
		name = EXCLUDED.name,
		timestamp = EXCLUDED.timestamp,
		is_custom = EXCLUDED.is_custom,
		package_id = EXCLUDED.package_id,
		package_type = EXCLUDED.package_type,
		package_digest = EXCLUDED.package_digest,
		source = EXCLUDED.source
`

func (r *Repository) UpsertNoteVerifiedScript(ctx context.Context, script *dao.NoteVerifiedScriptDAO) error {
	if script == nil {
		return nil
	}

	if _, err := r.pool.Exec(
		ctx,
		queryUpsertNoteVerifiedScript,
		script.ID,
		script.Name,
		canonicalizeScriptRoot(script.ScriptRoot),
		script.Timestamp,
		script.IsCustom,
		script.PackageID,
		script.PackageType,
		script.PackageDigest,
		script.Source,
	); err != nil {
		return fmt.Errorf("failed to upsert note verified script: %w", err)
	}

	return nil
}

const queryListNotesBase = `
	SELECT
		note_id,
		recipient,
		sender,
		note_type,
		note_tag,
		nullifier,
		script_code,
		inputs,
		block_number,
		timestamp,
		batch_index,
		note_index_in_batch,
		leaf_index,
		internal_time
	FROM note
`

func (r *Repository) ListNotes(ctx context.Context, filters NoteFilters, limit, offset int) ([]*dao.NoteDAO, error) {
	query := queryListNotesBase
	var args []interface{}
	argIdx := 1
	var whereClauses []string

	if filters.BlockNumber != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("block_number = $%d", argIdx))
		args = append(args, *filters.BlockNumber)
		argIdx++
	}
	if filters.Sender != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("sender = $%d", argIdx))
		args = append(args, *filters.Sender)
		argIdx++
	}
	if filters.NoteTag != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("note_tag = $%d", argIdx))
		args = append(args, *filters.NoteTag)
		argIdx++
	}
	if filters.Nullifier != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("nullifier = $%d", argIdx))
		args = append(args, filters.Nullifier)
		argIdx++
	}
	if filters.NoteIDs != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("note_id = ANY($%d::bytea[])", argIdx))
		args = append(args, filters.NoteIDs)
		argIdx++
	}
	if filters.Nullifiers != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("nullifier = ANY($%d::bytea[])", argIdx))
		args = append(args, filters.Nullifiers)
		argIdx++
	}
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY timestamp %s LIMIT $%d OFFSET $%d", getOrderBy(filters.OrderBy), argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}
	defer rows.Close()

	var notes []*dao.NoteDAO
	for rows.Next() {
		var d dao.NoteDAO
		err = rows.Scan(
			&d.NoteID,
			&d.Recipient,
			&d.Sender,
			&d.NoteType,
			&d.NoteTag,
			&d.Nullifier,
			&d.ScriptCode,
			&d.Inputs,
			&d.BlockNumber,
			&d.Timestamp,
			&d.BatchIndex,
			&d.NoteIndexInBatch,
			&d.LeafIndex,
			&d.InternalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan note: %w", err)
		}
		notes = append(notes, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return notes, nil
}

const queryGetTransaction = `
	SELECT 
		transaction_id,
		account_update_id,
		account_bech,
		block_number,
		timestamp,
		transaction_index,
		initial_state_commitment,
		final_state_commitment,
		internal_time
	FROM transaction
	WHERE transaction_id = $1
`

func (r *Repository) GetTransaction(ctx context.Context, transactionID []byte) (*dao.TransactionDAO, error) {
	var d dao.TransactionDAO
	err := r.pool.QueryRow(ctx, queryGetTransaction, transactionID).Scan(
		&d.TransactionID,
		&d.AccountUpdateID,
		&d.AccountBech,
		&d.BlockNumber,
		&d.Timestamp,
		&d.TransactionIndex,
		&d.InitialStateCommitment,
		&d.FinalStateCommitment,
		&d.InternalTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	return &d, nil
}

// The nullifier of an erased note is never included in a block.
const queryListTransactionInputNotes = `
	SELECT
		nullifier,
		NOT EXISTS (SELECT 1 FROM nullifier n WHERE n.nullifier = i.nullifier) AS erased
	FROM transaction_input_note i
	WHERE transaction_id = $1
	ORDER BY nullifier
`

func (r *Repository) ListTransactionInputNotes(ctx context.Context, transactionID []byte) ([]*dao.TransactionInputNoteDAO, error) {
	rows, err := r.pool.Query(ctx, queryListTransactionInputNotes, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list transaction input notes: %w", err)
	}
	inputNotes, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByPos[dao.TransactionInputNoteDAO])
	if err != nil {
		return nil, fmt.Errorf("failed to scan transaction input notes: %w", err)
	}
	return inputNotes, nil
}

const queryListTransactionOutputNoteIDs = `
	SELECT note_id
	FROM transaction_output_note
	WHERE transaction_id = $1
	ORDER BY note_id
`

func (r *Repository) ListTransactionOutputNoteIDs(ctx context.Context, transactionID []byte) ([][]byte, error) {
	rows, err := r.pool.Query(ctx, queryListTransactionOutputNoteIDs, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list transaction output notes: %w", err)
	}
	noteIDs, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return nil, fmt.Errorf("failed to scan transaction output notes: %w", err)
	}
	return noteIDs, nil
}

const queryListTransactionsBase = `
	SELECT 
		transaction_id,
		account_update_id,
		account_bech,
		block_number,
		timestamp,
		transaction_index,
		initial_state_commitment,
		final_state_commitment,
		internal_time
	FROM transaction
`

func (r *Repository) ListTransactions(ctx context.Context, filters TransactionFilters, limit, offset int) ([]*dao.TransactionDAO, error) {
	query := queryListTransactionsBase
	var args []interface{}
	argIdx := 1
	var whereClauses []string

	if filters.AccountBech != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("account_bech = $%d", argIdx))
		args = append(args, *filters.AccountBech)
		argIdx++
	}
	if filters.BlockNumber != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("block_number = $%d", argIdx))
		args = append(args, *filters.BlockNumber)
		argIdx++
	}
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY timestamp %s LIMIT $%d OFFSET $%d", getOrderBy(filters.OrderBy), argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*dao.TransactionDAO
	for rows.Next() {
		var d dao.TransactionDAO
		err = rows.Scan(
			&d.TransactionID,
			&d.AccountUpdateID,
			&d.AccountBech,
			&d.BlockNumber,
			&d.Timestamp,
			&d.TransactionIndex,
			&d.InitialStateCommitment,
			&d.FinalStateCommitment,
			&d.InternalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, &d)
	}
	if err := rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return transactions, nil
}

const queryGetNullifier = `
	SELECT 
		nullifier,
		nullifier_index,
		block_number,
		timestamp,
		internal_time
	FROM nullifier
	WHERE nullifier = $1
`

func (r *Repository) GetNullifier(ctx context.Context, nullifier []byte) (*dao.NullifierDAO, error) {
	var d dao.NullifierDAO
	err := r.pool.QueryRow(ctx, queryGetNullifier, nullifier).Scan(
		&d.Nullifier,
		&d.NullifierIndex,
		&d.BlockNumber,
		&d.Timestamp,
		&d.InternalTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get nullifier: %w", err)
	}
	return &d, nil
}

const queryListNullifiersBase = `
	SELECT 
		nullifier,
		nullifier_index,
		block_number,
		timestamp,
		internal_time
	FROM nullifier
`

func (r *Repository) ListNullifiers(ctx context.Context, filters NullifierFilters, limit, offset int) ([]*dao.NullifierDAO, error) {
	query := queryListNullifiersBase
	var args []interface{}
	argIdx := 1

	if filters.BlockNumber != nil {
		query += fmt.Sprintf(" WHERE block_number = $%d", argIdx)
		args = append(args, *filters.BlockNumber)
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY timestamp %s LIMIT $%d OFFSET $%d", getOrderBy(filters.OrderBy), argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list nullifiers: %w", err)
	}
	defer rows.Close()

	var nullifiers []*dao.NullifierDAO
	for rows.Next() {
		var d dao.NullifierDAO
		err = rows.Scan(
			&d.Nullifier,
			&d.NullifierIndex,
			&d.BlockNumber,
			&d.Timestamp,
			&d.InternalTime,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan nullifier: %w", err)
		}
		nullifiers = append(nullifiers, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return nullifiers, nil
}

const queryGetNoteTag = `
	SELECT 
		note_tag,
		number_of_notes
	FROM note_tag
	WHERE note_tag = $1
`

func (r *Repository) GetNoteTag(ctx context.Context, noteTag int64) (*dao.NoteTagDAO, error) {
	var d dao.NoteTagDAO
	err := r.pool.QueryRow(ctx, queryGetNoteTag, noteTag).Scan(
		&d.NoteTag,
		&d.NumberOfNotes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get note tag: %w", err)
	}
	return &d, nil
}

const queryListNoteTags = `
	SELECT 
		note_tag,
		number_of_notes
	FROM note_tag
	ORDER BY number_of_notes %s
	LIMIT $1 OFFSET $2
`

func (r *Repository) ListNoteTags(ctx context.Context, filters NoteTagFilters, limit, offset int) ([]*dao.NoteTagDAO, error) {
	query := fmt.Sprintf(queryListNoteTags, getOrderBy(filters.OrderBy))
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list note tags: %w", err)
	}
	defer rows.Close()

	var noteTags []*dao.NoteTagDAO
	for rows.Next() {
		var d dao.NoteTagDAO
		err = rows.Scan(
			&d.NoteTag,
			&d.NumberOfNotes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan note tag: %w", err)
		}
		noteTags = append(noteTags, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return noteTags, nil
}

const queryGetFungibleFaucetAccount = `
	SELECT 
		account_bech,
		faucet_id_prefix,
		symbol,
		decimals,
		max_supply
	FROM fungible_faucet_account
	WHERE faucet_id_prefix = $1
`

func (r *Repository) GetFungibleFaucetAccount(ctx context.Context, faucetIDPrefix []byte) (*dao.FungibleFaucetAccountDAO, error) {
	var d dao.FungibleFaucetAccountDAO
	err := r.pool.QueryRow(ctx, queryGetFungibleFaucetAccount, faucetIDPrefix).Scan(
		&d.AccountBech,
		&d.FaucetIDPrefix,
		&d.Symbol,
		&d.Decimals,
		&d.MaxSupply,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get fungible faucet account: %w", err)
	}
	return &d, nil
}

const queryListAccountStorageSlots = `
	SELECT 
		account_storage_slot_id,
		account_bech,
		slot_index,
		value,
		account_storage_slot_type,
		(
			SELECT COUNT(*)
			FROM account_storage_slot_map asm
			WHERE asm.account_bech = account_storage_slot.account_bech
			  AND asm.slot_index = account_storage_slot.slot_index
		) AS map_items_count,
		last_updated_at_block_number,
		last_updated_at_account_update_id,
		decoded_payload
	FROM account_storage_slot
	WHERE account_bech = $1
	ORDER BY slot_index DESC
	LIMIT $2 OFFSET $3
`

func (r *Repository) ListAccountStorageSlots(ctx context.Context, accountBech string, limit, offset int) ([]*dao.AccountStorageSlotDAO, error) {
	rows, err := r.pool.Query(ctx, queryListAccountStorageSlots, accountBech, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list account storage slots: %w", err)
	}
	defer rows.Close()

	var slots []*dao.AccountStorageSlotDAO
	for rows.Next() {
		var d dao.AccountStorageSlotDAO
		err = rows.Scan(
			&d.AccountStorageSlotID,
			&d.AccountBech,
			&d.SlotIndex,
			&d.Value,
			&d.AccountStorageSlotType,
			&d.MapItemsCount,
			&d.LastUpdatedAtBlockNumber,
			&d.LastUpdatedAtAccountUpdateID,
			&d.DecodedPayload,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account storage slot: %w", err)
		}
		slots = append(slots, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return slots, nil
}

const queryListAccountStorageSlotMaps = `
	SELECT 
		account_storage_slot_map_id,
		account_bech,
		slot_index,
		key,
		value,
		last_updated_at_block_number,
		last_updated_at_account_update_id,
		decoded_payload
	FROM account_storage_slot_map
	WHERE account_bech = $1 AND slot_index = $2
	ORDER BY key DESC
	LIMIT $3 OFFSET $4
`

func (r *Repository) ListAccountStorageSlotMaps(ctx context.Context, accountBech, slotIndex string, limit, offset int) ([]*dao.AccountStorageSlotMapDAO, error) {
	rows, err := r.pool.Query(ctx, queryListAccountStorageSlotMaps, accountBech, slotIndex, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list account storage slot maps: %w", err)
	}
	defer rows.Close()

	var slotMaps []*dao.AccountStorageSlotMapDAO
	for rows.Next() {
		var d dao.AccountStorageSlotMapDAO
		err = rows.Scan(
			&d.AccountStorageSlotMapID,
			&d.AccountBech,
			&d.SlotIndex,
			&d.Key,
			&d.Value,
			&d.LastUpdatedAtBlockNumber,
			&d.LastUpdatedAtAccountUpdateID,
			&d.DecodedPayload,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account storage slot map: %w", err)
		}
		slotMaps = append(slotMaps, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return slotMaps, nil
}

const queryListAccountVaultAssets = `
	SELECT 
		account_vault_asset_id,
		account_bech,
		faucet_id_prefix,
		amount
	FROM account_vault_asset
	WHERE account_bech = $1
	ORDER BY faucet_id_prefix DESC
	LIMIT $2 OFFSET $3
`

func (r *Repository) ListAccountVaultAssets(ctx context.Context, accountBech string, limit, offset int) ([]*dao.AccountVaultAssetDAO, error) {
	rows, err := r.pool.Query(ctx, queryListAccountVaultAssets, accountBech, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list account vault assets: %w", err)
	}
	defer rows.Close()

	var assets []*dao.AccountVaultAssetDAO
	for rows.Next() {
		var d dao.AccountVaultAssetDAO
		err = rows.Scan(
			&d.AccountVaultAssetID,
			&d.AccountBech,
			&d.FaucetIDPrefix,
			&d.Amount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account vault asset: %w", err)
		}
		assets = append(assets, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return assets, nil
}

const queryListNoteAssets = `
	SELECT 
		note_asset_id,
		note_id,
		faucet_id_prefix,
		amount
	FROM note_asset
	WHERE note_id = $1
	ORDER BY faucet_id_prefix DESC
	LIMIT $2 OFFSET $3
`

func (r *Repository) ListNoteAssets(ctx context.Context, noteID []byte, limit, offset int) ([]*dao.NoteAssetDAO, error) {
	rows, err := r.pool.Query(ctx, queryListNoteAssets, noteID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list note assets: %w", err)
	}
	defer rows.Close()

	var assets []*dao.NoteAssetDAO
	for rows.Next() {
		var d dao.NoteAssetDAO
		err = rows.Scan(
			&d.NoteAssetID,
			&d.NoteID,
			&d.FaucetIDPrefix,
			&d.Amount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan note asset: %w", err)
		}
		assets = append(assets, &d)
	}
	if err = rows.Err(); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return assets, nil
}

const queryGetTotalCounts = `
	SELECT
		(SELECT COUNT(*) FROM block) as blocks,
		(SELECT COUNT(*) FROM transaction) as transactions,
		(SELECT COUNT(*) FROM account) as accounts,
		(SELECT COUNT(*) FROM account_update) as account_updates,
		(SELECT COUNT(*) FROM note) as notes,
		(SELECT COUNT(*) FROM nullifier) as nullifiers
`

func (r *Repository) GetTotalCounts(ctx context.Context) (*dao.OverviewStatsDAO, error) {
	var d dao.OverviewStatsDAO
	err := r.pool.QueryRow(ctx, queryGetTotalCounts).Scan(
		&d.TotalBlocks,
		&d.TotalTransactions,
		&d.TotalAccounts,
		&d.TotalAccountUpdates,
		&d.TotalNotes,
		&d.TotalNullifiers,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get total counts: %w", err)
	}
	return &d, nil
}

const queryGetBlockByTimestamp = `
	SELECT 
		block_commitment,
		block_number,
		version,
		timestamp,
		chain_commitment,
		account_root,
		nullifier_root,
		note_root,
		tx_commitment,
		proof_commitment,
		sub_commitment,
		number_of_transactions
	FROM block
	WHERE timestamp <= $1
	ORDER BY timestamp DESC
	LIMIT 1
`

func (r *Repository) GetBlockByTimestamp(ctx context.Context, timestamp int64) (*dao.BlockDAO, error) {
	var d dao.BlockDAO
	err := r.pool.QueryRow(ctx, queryGetBlockByTimestamp, timestamp).Scan(
		&d.BlockCommitment,
		&d.BlockNumber,
		&d.Version,
		&d.Timestamp,
		&d.ChainCommitment,
		&d.AccountRoot,
		&d.NullifierRoot,
		&d.NoteRoot,
		&d.TxCommitment,
		&d.ProofCommitment,
		&d.SubCommitment,
		&d.NumberOfTransactions,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get block by timestamp: %w", err)
	}
	return &d, nil
}

const queryGetTransactionCountAfterBlock = `
	SELECT COUNT(*) FROM transaction WHERE block_number > $1
`

func (r *Repository) GetTransactionCountAfterBlock(ctx context.Context, blockNumber int64) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, queryGetTransactionCountAfterBlock, blockNumber).Scan(&count)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, fmt.Errorf("failed to get transaction count: %w", err)
	}
	return count, nil
}

func getOrderBy(filterOrderBy string) string {
	if strings.EqualFold(filterOrderBy, asc) {
		return asc
	}
	return desc
}
