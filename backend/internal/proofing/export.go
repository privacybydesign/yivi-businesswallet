package proofing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// exportPageSize is how many requests the export reads at a time.
const exportPageSize = 200

// ExportRequests hands fn each of the org's requests, oldest first, test ones
// included: the view the wallet shows an admin, with its diplomas, and for an
// external person's settled request whose data is still held, its result. Each
// result read is audited identity_proofing.result_read, as reading it in the
// wallet is. A member's request has no result: the wallet shows a colleague's
// identity nowhere. A result the engine cannot return now is reported
// unavailable rather than failing the whole export.
func (s *Service) ExportRequests(ctx context.Context, orgID uuid.UUID, fn func(id uuid.UUID, request, result []byte, unavailable bool) error) error {
	var after *RequestCursor
	for {
		page, err := s.requests.ListAllPage(ctx, orgID, after, exportPageSize)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(page))
		for _, req := range page {
			ids = append(ids, req.ID)
		}
		diplomas, err := s.RequestDiplomas(ctx, ids)
		if err != nil {
			return err
		}
		for _, req := range page {
			if err := s.exportRequest(ctx, req, diplomas[req.ID], fn); err != nil {
				return err
			}
		}
		if len(page) < exportPageSize {
			return nil
		}
		last := page[len(page)-1]
		after = &RequestCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
}

// exportedRequest is the admin view plus what the org supplied, held sealed
// until the session uses it.
type exportedRequest struct {
	requestResponse
	ExpectedBirthDate string         `json:"expectedBirthDate,omitempty"`
	ReferencePhoto    *exportedPhoto `json:"referencePhoto,omitempty"`
	RegisteredAddress *Address       `json:"registeredAddress,omitempty"`
}

type exportedPhoto struct {
	MimeType string `json:"mimeType"`
	Base64   string `json:"base64"`
}

func (s *Service) exportRequest(ctx context.Context, req Request, diplomas []Diploma, fn func(id uuid.UUID, request, result []byte, unavailable bool) error) error {
	now := s.now()
	exported := exportedRequest{requestResponse: newRequestResponse(req, now).withDiplomas(diplomas), ExpectedBirthDate: req.expectedBirthDate}
	photo, err := s.requests.ReferencePhoto(ctx, req)
	if err != nil {
		return fmt.Errorf("proofing: export reference photo %s: %w", req.ID, err)
	}
	if photo != nil {
		exported.ReferencePhoto = &exportedPhoto{MimeType: photo.MimeType, Base64: photo.Base64}
	}
	if exported.RegisteredAddress, err = s.requests.RegisteredAddress(ctx, req.ID); err != nil {
		return fmt.Errorf("proofing: export registered address %s: %w", req.ID, err)
	}
	request, err := json.Marshal(exported)
	if err != nil {
		return fmt.Errorf("proofing: export request %s: %w", req.ID, err)
	}
	if !req.External() {
		return fn(req.ID, request, nil, false)
	}
	held, identity, err := s.requestResult(ctx, req)
	switch {
	case errors.Is(err, ErrRequestNotFound), errors.Is(err, ErrResultNotReady):
		return fn(req.ID, request, nil, false)
	case err != nil:
		slog.WarnContext(ctx, "proofing: export result unavailable",
			slog.String("request_id", req.ID.String()), slog.String("error", err.Error()))
		return fn(req.ID, request, nil, true)
	}
	result, err := json.Marshal(newAPIResultResponse(held, identity, now))
	if err != nil {
		return fmt.Errorf("proofing: export result %s: %w", req.ID, err)
	}
	return fn(req.ID, request, result, false)
}

// ListAllPage returns up to limit of the org's requests, members' and external,
// real and test, oldest first, after the cursor when one is given.
func (s *RequestStore) ListAllPage(ctx context.Context, orgID uuid.UUID, after *RequestCursor, limit int) ([]Request, error) {
	var afterAt *time.Time
	var afterID *uuid.UUID
	if after != nil {
		afterAt, afterID = &after.CreatedAt, &after.ID
	}
	rows, err := s.db.Query(ctx, `SELECT `+requestColumns+requestFrom+`
		WHERE r.organization_id = $1
			AND ($2::timestamptz IS NULL OR (r.created_at, r.id) > ($2, $3::uuid))
		ORDER BY r.created_at, r.id LIMIT $4`, orgID, afterAt, afterID, limit)
	if err != nil {
		return nil, fmt.Errorf("proofing: page all requests org %s: %w", orgID, err)
	}
	out, err := s.scanRequests(rows)
	if err != nil {
		return nil, fmt.Errorf("proofing: page all requests org %s: %w", orgID, err)
	}
	return out, nil
}
