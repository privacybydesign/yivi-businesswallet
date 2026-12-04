//go:build integration

package wallet_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wallet"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/walletunit"
)

type claimWorld struct {
	pool  *pgxpool.Pool
	store *wallet.Store
	orgID uuid.UUID
	// bob is the second director's row; the registrant claimed Alice's.
	bob uuid.UUID
}

// setupClaim registers a company with two directors: Alice (the registrant,
// claimed) and Bob Director, born 1980-02-03, still unclaimed.
func setupClaim(t *testing.T) claimWorld {
	t.Helper()
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	alice, err := user.NewStore(pool).Create(ctx, user.User{Email: "alice@example.com", GivenNames: "Alice", LastName: "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	att := stubAttestation()
	att.Representatives = append(att.Representatives, registryprovider.Representative{
		Kind: registryprovider.KindBestuurder, GivenNames: "Bob", FamilyName: "Director",
		DateOfBirth: "1980-02-03", Authority: registryprovider.AuthoritySole,
	})
	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	org, err := store.RegisterOrganization(ctx, registration(alice.ID, "stub-co", "ebcore:iso6523:0106:"+stubKVK, "kvk@qerds.localhost", att))
	if err != nil {
		t.Fatalf("RegisterOrganization: %v", err)
	}
	w := claimWorld{pool: pool, store: store, orgID: org.ID}
	if err := pool.QueryRow(ctx, `SELECT id FROM wallet_representations WHERE organization_id = $1 AND family_name = 'Director'`,
		org.ID).Scan(&w.bob); err != nil {
		t.Fatal(err)
	}
	return w
}

// member adds a member with the given identity; verified false leaves identity_verified_at empty.
func (w claimWorld) member(t *testing.T, email, given, last, dob string, verified bool) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	u, err := user.NewStore(w.pool).Create(ctx, user.User{Email: user.Email(email), GivenNames: given, LastName: last})
	if err != nil {
		t.Fatal(err)
	}
	var verifiedAt *time.Time
	if verified {
		now := time.Now()
		verifiedAt = &now
	}
	var birth *string
	if dob != "" {
		birth = &dob
	}
	if _, err := w.pool.Exec(ctx, `INSERT INTO memberships (user_id, organization_id, role, identity_verified_at, date_of_birth)
		VALUES ($1, $2, 'member', $3, $4)`, u.ID, w.orgID, verifiedAt, birth); err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// A member whose verified identity matches a director becomes that director: a
// legal representative who may grant mandates.
func TestClaimRepresentationMakesTheMemberALegalRepresentative(t *testing.T) {
	w := setupClaim(t)
	ctx := context.Background()
	bob := w.member(t, "bob@example.com", "Bob", "Director", "1980-02-03", true)

	if err := w.store.ClaimRepresentation(ctx, w.orgID, w.bob, bob); err != nil {
		t.Fatalf("ClaimRepresentation: %v", err)
	}
	authority, err := organization.NewStore(w.pool, audit.NopRecorder{}).ResolveAuthority(ctx, w.orgID, bob)
	if err != nil {
		t.Fatal(err)
	}
	if !authority.LegalRepresentative || !authority.MayGrantMandate() {
		t.Fatalf("authority %+v; want a legal representative", authority)
	}
}

func TestClaimRepresentationRefusals(t *testing.T) {
	tests := []struct {
		name     string
		given    string
		last     string
		dob      string
		verified bool
		want     error
	}{
		{"another name", "Carol", "Other", "1980-02-03", true, wallet.ErrRepresentationMismatch},
		{"another birth date", "Bob", "Director", "1990-01-01", true, wallet.ErrRepresentationMismatch},
		{"no birth date while the register has one", "Bob", "Director", "", true, wallet.ErrRepresentationMismatch},
		{"identity not verified", "Bob", "Director", "1980-02-03", false, wallet.ErrIdentityNotVerified},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := setupClaim(t)
			claimant := w.member(t, "claimant@example.com", tc.given, tc.last, tc.dob, tc.verified)
			err := w.store.ClaimRepresentation(context.Background(), w.orgID, w.bob, claimant)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v; want %v", err, tc.want)
			}
		})
	}
}

func TestClaimRepresentationOnlyOnce(t *testing.T) {
	w := setupClaim(t)
	ctx := context.Background()
	bob := w.member(t, "bob@example.com", "Bob", "Director", "1980-02-03", true)
	if err := w.store.ClaimRepresentation(ctx, w.orgID, w.bob, bob); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	twin := w.member(t, "bob2@example.com", "Bob", "Director", "1980-02-03", true)
	if err := w.store.ClaimRepresentation(ctx, w.orgID, w.bob, twin); !errors.Is(err, wallet.ErrRepresentationClaimed) {
		t.Fatalf("second claim err = %v; want ErrRepresentationClaimed", err)
	}
}

// Someone who already holds a representation here cannot take a second one.
func TestClaimRepresentationOnePerPerson(t *testing.T) {
	w := setupClaim(t)
	ctx := context.Background()
	var alice uuid.UUID
	if err := w.pool.QueryRow(ctx, `SELECT claimed_by_user_id FROM wallet_representations
		WHERE organization_id = $1 AND claimed_by_user_id IS NOT NULL`, w.orgID).Scan(&alice); err != nil {
		t.Fatal(err)
	}
	if err := w.store.ClaimRepresentation(ctx, w.orgID, w.bob, alice); !errors.Is(err, wallet.ErrRepresentationClaimed) {
		t.Fatalf("err = %v; want ErrRepresentationClaimed", err)
	}
}

func TestClaimRepresentationUnknownRow(t *testing.T) {
	w := setupClaim(t)
	bob := w.member(t, "bob@example.com", "Bob", "Director", "1980-02-03", true)
	err := w.store.ClaimRepresentation(context.Background(), w.orgID, uuid.New(), bob)
	if !errors.Is(err, wallet.ErrRepresentationNotFound) {
		t.Fatalf("err = %v; want ErrRepresentationNotFound", err)
	}
}
