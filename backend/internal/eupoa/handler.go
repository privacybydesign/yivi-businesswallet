package eupoa

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/auth"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

type Handler struct {
	service     *Service
	requireUser func(http.Handler) http.Handler
	authorize   func(http.Handler) http.Handler
}

func NewHandler(service *Service, requireUser, authorize func(http.Handler) http.Handler) *Handler {
	return &Handler{service: service, requireUser: requireUser, authorize: authorize}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mandateAuthority := func(next http.Handler) http.Handler {
		return h.requireUser(h.authorize(organization.RequireMandateAuthority(next)))
	}
	mux.Handle("POST /orgs/{slug}/mandates/{id}/eu-poa", mandateAuthority(respond.HandlerFunc(h.issue)))
	mux.Handle("GET /orgs/{slug}/mandates/{id}/eu-poa/prefill", mandateAuthority(respond.HandlerFunc(h.prefill)))
}

type personRequest struct {
	DateOfBirth    string `json:"dateOfBirth"`
	PlaceOfBirth   string `json:"placeOfBirth"`
	DocumentKind   string `json:"documentKind"`
	DocumentNumber string `json:"documentNumber"`
	FullAddress    string `json:"fullAddress"`
}

type issueRequest struct {
	Principal personRequest `json:"principal"`
	Attorney  personRequest `json:"attorney"`
	Company   struct {
		LegalForm        string `json:"legalForm"`
		RegisterName     string `json:"registerName"`
		RegisterLocation string `json:"registerLocation"`
		RegisteredOffice string `json:"registeredOffice"`
		Jurisdiction     string `json:"jurisdiction"`
	} `json:"company"`
	Powers         []string `json:"powers"`
	Substitution   string   `json:"substitution"`
	ValidUntil     string   `json:"validUntil"`
	SigningPlace   string   `json:"signingPlace"`
	ApplicableLaw  string   `json:"applicableLaw"`
	DeliveryMethod string   `json:"deliveryMethod"`
}

func (p personRequest) input() PersonInput { return PersonInput(p) }

func (h *Handler) issue(w http.ResponseWriter, r *http.Request) error {
	mandateID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return badRequest("invalid_id", "invalid mandate id")
	}
	var req issueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return badRequest("invalid_body", "invalid request body")
	}
	validUntil, err := time.Parse(time.DateOnly, strings.TrimSpace(req.ValidUntil))
	if err != nil {
		return badRequest("invalid_input", "validUntil must be a date (YYYY-MM-DD)")
	}
	delivery := strings.TrimSpace(req.DeliveryMethod)
	if delivery != "" && delivery != attestation.DeliveryMethodEmail && delivery != attestation.DeliveryMethodQR {
		return badRequest("invalid_input", "invalid deliveryMethod")
	}

	org := organization.OrgFromContext(r.Context())
	caller := auth.UserFromContext(r.Context())
	out, err := h.service.Issue(r.Context(), org, caller.ID, mandateID, IssueRequest{
		Principal: req.Principal.input(),
		Attorney:  req.Attorney.input(),
		Company: CompanyInput{
			LegalForm: req.Company.LegalForm, RegisterName: req.Company.RegisterName, RegisterLocation: req.Company.RegisterLocation,
			RegisteredOffice: req.Company.RegisteredOffice, Jurisdiction: req.Company.Jurisdiction,
		},
		Powers:         req.Powers,
		Substitution:   req.Substitution,
		ValidUntil:     validUntil,
		SigningPlace:   req.SigningPlace,
		ApplicableLaw:  req.ApplicableLaw,
		DeliveryMethod: delivery,
	})
	if err != nil {
		return mapError(err, "issuing EU-PoA")
	}
	respond.JSON(w, r, http.StatusCreated, out)
	return nil
}

func (h *Handler) prefill(w http.ResponseWriter, r *http.Request) error {
	mandateID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return badRequest("invalid_id", "invalid mandate id")
	}
	org := organization.OrgFromContext(r.Context())
	caller := auth.UserFromContext(r.Context())
	p, err := h.service.Prefill(r.Context(), org, caller.ID, mandateID)
	if err != nil {
		return mapError(err, "reading EU-PoA prefill")
	}
	respond.JSON(w, r, http.StatusOK, p)
	return nil
}

func mapError(err error, doing string) error {
	var missing *MissingFieldError
	switch {
	case errors.Is(err, ErrMandateNotFound):
		return &respond.APIError{Status: http.StatusNotFound, Code: "mandate_not_found", Message: "mandate not found"}
	case errors.Is(err, ErrNoAuthority):
		return &respond.APIError{Status: http.StatusForbidden, Code: "mandate_authority_required", Message: err.Error()}
	case errors.Is(err, ErrNotGrantor):
		return &respond.APIError{Status: http.StatusForbidden, Code: "not_grantor", Message: err.Error()}
	case errors.As(err, &missing):
		return badRequest("missing_field", missing.Error())
	case errors.Is(err, ErrUnknownPower), errors.Is(err, ErrValidity), errors.Is(err, ErrInvalidInput):
		return badRequest("invalid_input", err.Error())
	case errors.Is(err, rulebook.ErrInvalidClaims):
		return badRequest("invalid_claims", err.Error())
	}
	if code, ok := blockerCodes[err]; ok {
		return &respond.APIError{Status: http.StatusConflict, Code: code, Message: err.Error()}
	}
	return fmt.Errorf("%s: %w", doing, err)
}

func badRequest(code, msg string) error {
	return &respond.APIError{Status: http.StatusBadRequest, Code: code, Message: msg}
}
