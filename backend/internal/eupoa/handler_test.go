package eupoa

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

func TestMapError(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{ErrMandateNotFound, http.StatusNotFound, "mandate_not_found"},
		{ErrNoAuthority, http.StatusForbidden, "mandate_authority_required"},
		{ErrNotGrantor, http.StatusForbidden, "not_grantor"},
		{ErrMandateNotActive, http.StatusConflict, "mandate_not_active"},
		{ErrAttorneyNotMember, http.StatusConflict, "attorney_not_member"},
		{ErrAttorneyNotVerified, http.StatusConflict, "attorney_not_verified"},
		{ErrTemplateMissing, http.StatusConflict, "eu_poa_template_missing"},
		{&MissingFieldError{Claim: "signing_place"}, http.StatusBadRequest, "missing_field"},
		{ErrValidity, http.StatusBadRequest, "invalid_input"},
		{ErrUnknownPower, http.StatusBadRequest, "invalid_input"},
		{fmt.Errorf("wrapped: %w", rulebook.ErrInvalidClaims), http.StatusBadRequest, "invalid_claims"},
	}
	for _, tc := range cases {
		var api *respond.APIError
		if !errors.As(mapError(tc.err, "x"), &api) || api.Status != tc.status || api.Code != tc.code {
			t.Errorf("mapError(%v) = %+v, want %d %s", tc.err, api, tc.status, tc.code)
		}
	}
	if api, ok := errors.AsType[*respond.APIError](mapError(errors.New("db down"), "x")); ok {
		t.Errorf("an unknown error became API error %+v, want a 500", api)
	}
}
