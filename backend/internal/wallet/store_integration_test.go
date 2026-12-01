//go:build integration

package wallet_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/lifecycle"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/wallet"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/walletunit"
)

const stubKVK = "90001234"

// stubAttestation is a fixed KVK attestation for the store-level tests: the store
// persists whatever the registry validated, so these tests build the attestation
// directly rather than depend on the registry's dataset. The requester is the
// first (claimed) representative.
func stubAttestation() registryprovider.RegistrationAttestation {
	return registryprovider.RegistrationAttestation{
		KVKNumber:                    stubKVK,
		LegalName:                    "Stub Company B.V.",
		EUID:                         "NLNHR." + stubKVK,
		RequesterIsRepresentative:    true,
		RequesterRepresentativeIndex: 0,
		Representatives: []registryprovider.Representative{
			{Kind: registryprovider.KindBestuurder, GivenNames: "Alice", FamilyName: "Owner", Authority: registryprovider.AuthoritySole},
		},
	}
}

// registration wraps the store inputs, with an EBWOID already in the org's holder.
func registration(requesterID uuid.UUID, slug, address, kvkAddress string, att registryprovider.RegistrationAttestation) wallet.Registration {
	return wallet.Registration{
		OrgID:             uuid.New(),
		RequestorUserID:   requesterID,
		Slug:              slug,
		DigitalAddress:    address,
		KVKContactAddress: kvkAddress,
		Attestation:       att,
		EBWOID:            registryprovider.HeldEBWOID{Ref: "ebwoid-" + slug, Issuer: "https://ebwoid.test"},
	}
}

// A confirmed company's ebcore address is its default, the slug address
// beside it, and the org is marked confirmed.
func TestRegisterOrganizationWithEbcoreAddress(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	requester, err := user.NewStore(pool).Create(ctx, user.User{Email: "alice@example.com", GivenNames: "Alice", LastName: "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	reg := registration(requester.ID, "stub-co", "stub-co@qerds.localhost", "kvk@qerds.localhost", stubAttestation())
	reg.EbcoreAddress = "ebcore:iso6523:0106:" + stubKVK
	org, err := store.RegisterOrganization(ctx, reg)
	if err != nil {
		t.Fatalf("RegisterOrganization: %v", err)
	}
	var defaultAddr string
	var confirmed bool
	if err := pool.QueryRow(ctx, `SELECT a.address, o.kvk_confirmed FROM qerds_addresses a JOIN organizations o ON o.id = a.organization_id
		WHERE a.organization_id = $1 AND a.is_default`, org.ID).Scan(&defaultAddr, &confirmed); err != nil {
		t.Fatal(err)
	}
	var addresses int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM qerds_addresses WHERE organization_id = $1`, org.ID).Scan(&addresses); err != nil {
		t.Fatal(err)
	}
	if defaultAddr != reg.EbcoreAddress || !confirmed || addresses != 2 {
		t.Fatalf("default %q, confirmed %v, %d addresses; want the ebcore default, confirmed, the slug address too",
			defaultAddr, confirmed, addresses)
	}
}

// TestRegisterOrganization is the end-to-end regression for the atomic
// registration: one attestation must create the org (with KVK identity + digital
// address + active status), the owner membership, and the representation list
// (with the requester's own representation claimed) — all or nothing.
func TestRegisterOrganization(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	requester, err := user.NewStore(pool).Create(ctx, user.User{
		Email:      "alice@example.com",
		GivenNames: "Alice",
		LastName:   "Owner",
	})
	if err != nil {
		t.Fatalf("create requester: %v", err)
	}

	att := stubAttestation()

	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	const slug = "stub-co"
	const address = slug + "@qerds.localhost"
	const kvkAddress = "kvk-" + stubKVK + "@qerds.localhost"

	reg := registration(requester.ID, slug, address, kvkAddress, att)
	reg.Requester = wallet.Requester{GivenNames: "Alice", FamilyName: "Owner", DateOfBirth: "1980-01-02", Disclosed: true}
	org, err := store.RegisterOrganization(ctx, reg)
	if err != nil {
		t.Fatalf("RegisterOrganization: %v", err)
	}
	if org.Slug != slug || org.Name != att.LegalName || org.KVKNumber != stubKVK {
		t.Fatalf("org = %q/%q/%q, want %q/%q/%q", org.Slug, org.Name, org.KVKNumber, slug, att.LegalName, stubKVK)
	}
	if !org.TestMode {
		t.Error("a registered org starts live, want test mode")
	}
	if org.Status != organization.StatusActive {
		t.Fatalf("status = %q, want active", org.Status)
	}
	if org.DigitalAddress != address {
		t.Fatalf("digital address = %q, want %q", org.DigitalAddress, address)
	}

	// The EBWOID is held from the start, indexed under the org's own id.
	var heldRef, heldSource string
	if err := pool.QueryRow(ctx, `SELECT credential_ref, source FROM held_attestations WHERE organization_id = $1 AND vct = $2`,
		org.ID, registryprovider.EBWOIDVCT).Scan(&heldRef, &heldSource); err != nil {
		t.Fatalf("held EBWOID missing: %v", err)
	}
	if heldRef != "ebwoid-"+slug || heldSource != "bootstrap" {
		t.Fatalf("held EBWOID = %q/%q, want %q/bootstrap", heldRef, heldSource, "ebwoid-"+slug)
	}

	// The requester is an admin member.
	var role string
	if err := pool.QueryRow(ctx, `SELECT role FROM memberships WHERE organization_id = $1 AND user_id = $2`, org.ID, requester.ID).Scan(&role); err != nil {
		t.Fatalf("owner membership missing: %v", err)
	}
	if role != organization.RoleAdmin {
		t.Fatalf("owner role = %q, want admin", role)
	}

	// The registration disclosure counts as the owner's identification.
	var identified bool
	var dateOfBirth *string
	if err := pool.QueryRow(ctx, `SELECT identity_verified_at IS NOT NULL, to_char(date_of_birth, 'YYYY-MM-DD') FROM memberships WHERE organization_id = $1 AND user_id = $2`,
		org.ID, requester.ID).Scan(&identified, &dateOfBirth); err != nil {
		t.Fatalf("owner identity: %v", err)
	}
	if !identified || dateOfBirth == nil || *dateOfBirth != "1980-01-02" {
		t.Fatalf("owner identified = %v, date of birth = %v, want identified on 1980-01-02", identified, dateOfBirth)
	}

	// The org's default digital address matches the wallet address.
	var defaultAddr string
	if err := pool.QueryRow(ctx, `SELECT address FROM qerds_addresses WHERE organization_id = $1 AND is_default`, org.ID).Scan(&defaultAddr); err != nil {
		t.Fatalf("default address missing: %v", err)
	}
	if defaultAddr != address {
		t.Fatalf("default address = %q, want %q", defaultAddr, address)
	}

	// The KVK-derived address is saved as a recipient in the address book, not as
	// one of the org's own (sending) addresses.
	var contactAddr string
	if err := pool.QueryRow(ctx, `SELECT address FROM qerds_contacts WHERE organization_id = $1`, org.ID).Scan(&contactAddr); err != nil {
		t.Fatalf("kvk contact missing: %v", err)
	}
	if contactAddr != kvkAddress {
		t.Fatalf("contact address = %q, want %q", contactAddr, kvkAddress)
	}
	var kvkIsOwnAddress bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM qerds_addresses WHERE organization_id = $1 AND address = $2)`, org.ID, kvkAddress).Scan(&kvkIsOwnAddress); err != nil {
		t.Fatalf("check kvk address: %v", err)
	}
	if kvkIsOwnAddress {
		t.Fatalf("kvk address %q should not be one of the org's own addresses", kvkAddress)
	}

	// Every representative is recorded; the requester's own one is claimed.
	reps, err := store.ListRepresentations(ctx, org.ID)
	if err != nil {
		t.Fatalf("ListRepresentations: %v", err)
	}
	if len(reps) != len(att.Representatives) {
		t.Fatalf("representations = %d, want %d", len(reps), len(att.Representatives))
	}
	claimed := 0
	for _, r := range reps {
		if r.Claimed {
			claimed++
		}
	}
	if claimed != 1 {
		t.Fatalf("claimed representations = %d, want 1 (the requester)", claimed)
	}

	var unitStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM wallet_units WHERE organization_id = $1`, org.ID).Scan(&unitStatus); err != nil {
		t.Fatalf("wallet unit missing: %v", err)
	}
	if unitStatus != walletunit.UnitActive {
		t.Fatalf("wallet unit status = %q, want active", unitStatus)
	}
}

// failOnBootstrap fails the last write of registration, after the wallet unit
// was provisioned.
type failOnBootstrap struct{}

func (failOnBootstrap) Record(_ context.Context, _ database.Querier, action string, _ audit.Target, _ map[string]any) error {
	if action == audit.WalletBootstrapped {
		return errors.New("audit down")
	}
	return nil
}

// TestRegisterOrganizationRollsBackTheWalletUnit: a registration that fails
// after provisioning leaves neither the org nor its wallet unit behind.
func TestRegisterOrganizationRollsBackTheWalletUnit(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	requester, err := user.NewStore(pool).Create(ctx, user.User{Email: "carol@example.com", GivenNames: "Carol", LastName: "Owner"})
	if err != nil {
		t.Fatalf("create requester: %v", err)
	}
	store := wallet.NewStore(pool, failOnBootstrap{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	if _, err := store.RegisterOrganization(ctx, registration(requester.ID, "rollback-co", "rollback-co@qerds.localhost", "kvk@qerds.localhost", stubAttestation())); err == nil {
		t.Fatal("RegisterOrganization succeeded, want the audit failure")
	}
	var orgs, units, held int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM organizations), (SELECT count(*) FROM wallet_units),
		(SELECT count(*) FROM held_attestations)`).Scan(&orgs, &units, &held); err != nil {
		t.Fatal(err)
	}
	if orgs != 0 || units != 0 || held != 0 {
		t.Fatalf("after a failed registration: %d orgs, %d wallet units, %d held, want none", orgs, units, held)
	}
}

// TestRegisterOrganizationRejectsDuplicateKVK covers "one wallet per company": a
// second registration for the same KVK number is refused.
func TestRegisterOrganizationRejectsDuplicateKVK(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	requester, err := user.NewStore(pool).Create(ctx, user.User{Email: "bob@example.com", GivenNames: "Bob", LastName: "Owner"})
	if err != nil {
		t.Fatalf("create requester: %v", err)
	}
	att := stubAttestation()
	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))

	if _, err := store.RegisterOrganization(ctx, registration(requester.ID, "first", "a@qerds.localhost", "kvk-a@qerds.localhost", att)); err != nil {
		t.Fatalf("first RegisterOrganization: %v", err)
	}
	_, err = store.RegisterOrganization(ctx, registration(requester.ID, "second", "b@qerds.localhost", "kvk-b@qerds.localhost", att))
	if err == nil {
		t.Fatal("expected a duplicate-KVK registration to fail")
	}
}

// TestRegisterOrganizationWithoutDisclosure covers the logged-in path: with no
// fresh disclosure the owner is not marked identified.
func TestRegisterOrganizationWithoutDisclosure(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	requester, err := user.NewStore(pool).Create(ctx, user.User{Email: "dave@example.com", GivenNames: "Dave", LastName: "Owner"})
	if err != nil {
		t.Fatalf("create requester: %v", err)
	}
	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	reg := registration(requester.ID, "dave-co", "d@qerds.localhost", "kvk-d@qerds.localhost", stubAttestation())
	reg.Requester = wallet.Requester{GivenNames: "Dave", FamilyName: "Owner"}
	org, err := store.RegisterOrganization(ctx, reg)
	if err != nil {
		t.Fatalf("RegisterOrganization: %v", err)
	}

	var identified bool
	if err := pool.QueryRow(ctx, `SELECT identity_verified_at IS NOT NULL FROM memberships WHERE organization_id = $1 AND user_id = $2`,
		org.ID, requester.ID).Scan(&identified); err != nil {
		t.Fatalf("owner identity: %v", err)
	}
	if identified {
		t.Fatal("owner marked identified without a disclosure")
	}
}

// TestSetStatus transitions an org/wallet (suspend).
func TestSetStatus(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()

	requester, err := user.NewStore(pool).Create(ctx, user.User{Email: "carol@example.com", GivenNames: "Carol", LastName: "Owner"})
	if err != nil {
		t.Fatalf("create requester: %v", err)
	}
	att := stubAttestation()
	store := wallet.NewStore(pool, audit.NopRecorder{}, walletunit.NewStore(pool, audit.NopRecorder{}))
	org, err := store.RegisterOrganization(ctx, registration(requester.ID, "carol-co", "c@qerds.localhost", "kvk-c@qerds.localhost", att))
	if err != nil {
		t.Fatalf("RegisterOrganization: %v", err)
	}

	suspended, err := store.SetStatus(ctx, org.ID, organization.StatusSuspended)
	if err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	if suspended.Status != organization.StatusSuspended {
		t.Fatalf("status = %q, want suspended", suspended.Status)
	}

	if _, err := store.SetStatus(ctx, org.ID, organization.StatusRevoked); err != nil {
		t.Fatalf("revoke a suspended wallet: %v", err)
	}
	// Revoked is final: suspending it must not bring it back.
	if _, err := store.SetStatus(ctx, org.ID, organization.StatusSuspended); !errors.Is(err, lifecycle.ErrTransition) {
		t.Fatalf("suspend a revoked wallet: err = %v, want lifecycle.ErrTransition", err)
	}
}
