package graph

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/gateway-fm/midenscan-backend/internal/models"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func handleNotFound(err error, resource string) error {
	if errors.Is(err, usecase.ErrNotFound) {
		return fmt.Errorf("%s not found", resource)
	}
	return err
}

func encodeCursor(value string) string {
	return base64.StdEncoding.EncodeToString([]byte(value))
}

func decodeCursor(cursor string) (int, error) {
	decoded, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return 0, err
	}
	offset, err := strconv.Atoi(string(decoded))
	if err != nil {
		return 0, err
	}
	return offset, nil
}

func hexEncode(b []byte) string {
	return "0x" + hex.EncodeToString(b)
}

func hexEncodeDigestString(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "0x")
	if s == "" {
		return ""
	}
	return "0x" + strings.ToLower(s)
}

func formatNoteInputs(inputs []*big.Int) *string {
	if len(inputs) == 0 {
		return nil
	}
	strs := make([]string, len(inputs))
	for i, v := range inputs {
		strs[i] = v.String()
	}
	s := "[" + strings.Join(strs, ",") + "]"
	return &s
}

func noteModelToGraphQL(note *models.Note) *Note {
	var recipient *string
	if note.Recipient != nil {
		r := hexEncode(*note.Recipient)
		recipient = &r
	}
	var nullifier *string
	if note.Nullifier != nil {
		n := hexEncode(*note.Nullifier)
		nullifier = &n
	}
	attachments := make([]*NoteAttachment, 0, len(note.Attachments))
	for _, a := range note.Attachments {
		attachments = append(attachments, noteAttachmentModelToGraphQL(a))
	}
	return &Note{
		ID:               hexEncode(note.NoteID),
		NoteID:           hexEncode(note.NoteID),
		Recipient:        recipient,
		Sender:           note.Sender,
		NoteType:         MidenNoteType(note.NoteType),
		NoteTag:          strconv.FormatInt(note.NoteTag, 10),
		Nullifier:        nullifier,
		Inputs:           formatNoteInputs(note.Inputs),
		ScriptCode:       note.ScriptCode,
		BlockNumber:      strconv.FormatInt(note.BlockNumber, 10),
		BatchIndex:       note.BatchIndex,
		NoteIndexInBatch: note.NoteIndexInBatch,
		LeafIndex:        note.LeafIndex,
		NoteStatus:       MidenNoteStatus(note.NoteStatus),
		Attachments:      attachments,
	}
}

func noteAttachmentModelToGraphQL(a *models.NoteAttachment) *NoteAttachment {
	if a == nil {
		return nil
	}
	var content *string
	if a.Content != nil {
		s := hexEncode(a.Content)
		content = &s
	}
	return &NoteAttachment{
		ID:       a.NoteAttachmentID,
		NoteID:   hexEncode(a.NoteID),
		Position: a.Position,
		Scheme:   a.Scheme,
		Content:  content,
	}
}

func noteVerifiedScriptModelToGraphQL(script *models.NoteVerifiedScript) *NoteVerifiedScript {
	if script == nil {
		return nil
	}

	return &NoteVerifiedScript{
		ID:            script.ID,
		Name:          script.Name,
		ScriptRoot:    hexEncodeDigestString(script.ScriptRoot),
		Timestamp:     strconv.FormatInt(script.Timestamp, 10),
		IsCustom:      script.IsCustom,
		Type:          script.Type,
		PackageID:     script.PackageID,
		PackageType:   script.PackageType,
		PackageDigest: optionalDigestString(script.PackageDigest),
		Source:        script.Source,
	}
}

func optionalDigestString(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	encoded := hexEncodeDigestString(*s)
	return &encoded
}

func hexDecode(s string) ([]byte, error) {
	if len(s) >= 2 && s[:2] == "0x" {
		s = s[2:]
	}
	return hex.DecodeString(s)
}

func parsePaginationParams(after, before *string, first, last *int) (limit, offset int, reverse bool, err error) {
	if first != nil && *first > 0 {
		limit = *first
		if limit > maxLimit {
			limit = maxLimit
		}
		if after != nil {
			offset, err = decodeCursor(*after)
			if err != nil {
				return 0, 0, false, fmt.Errorf("invalid after cursor: %w", err)
			}
			offset++
		}
	}

	if last != nil && *last > 0 {
		limit = *last
		if limit > maxLimit {
			limit = maxLimit
		}
		reverse = true
		if before != nil {
			offset, err = decodeCursor(*before)
			if err != nil {
				return 0, 0, false, fmt.Errorf("invalid before cursor: %w", err)
			}
			offset -= *last
			if offset < 0 {
				offset = 0
			}
		}
	}

	if limit == 0 {
		limit = defaultLimit
	}

	return limit, offset, reverse, nil
}

func reverseOrder(orderBy string) string {
	if orderBy == "asc" {
		return "desc"
	}
	return "asc"
}

// reverseSlice reverses a slice in place.
func reverseSlice[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// buildPageInfo creates PageInfo from edge cursors.
func buildPageInfo(startCursor, endCursor *string, offset int, hasMore, reverse bool) *PageInfo {
	return &PageInfo{
		HasNextPage:     hasMore && !reverse,
		HasPreviousPage: offset > 0,
		StartCursor:     startCursor,
		EndCursor:       endCursor,
	}
}
