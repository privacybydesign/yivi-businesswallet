package seed

import (
	"context"
	_ "embed" // Gemeente Nijmegen's logo
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/qerds"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/registryprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/user"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/verification"
)

// fakerSeed is fixed so generated demo data is identical on every run, which
// keeps the seeder reproducible and idempotent.
const fakerSeed = 1

const (
	demoOrgSlug = "yivi"
	inviteCount = 22
)

// The Yivi org's two test members, each with something left to do: one is
// asked to identify, the other, an external, to hand in a VOG.
const (
	identityTestEmail = "sanne.visser@example.test"
	vogTestEmail      = "daan.smit@example.test"
)

// The orgs that run identity proofing for external people (proofing.go).
const (
	radboudSlug = "radboud-universiteit"
	asrSlug     = "asr"
	unibetSlug  = "unibet"
	cmSlug      = "cm"
	odixusSlug  = "odixus"
)

// demoOrganization is a seeded business wallet: an org with KVK identity, a QERDS
// digital address and, unless repKind is empty, one representative. Its KVK identity and primary
// representative mirror registryprovider.DemoRegistrations (the register flow's
// fake API), so a seeded user resolves to a real representative entry and the
// seeded data never drifts from the register — enforced by TestDemoOrgsMatchRegister.
type demoOrganization struct {
	name      string // legal name
	slug      string
	kvkNumber string
	euid      string
	repGiven  string
	repFamily string
	repKind   string
	repAuth   string
	repDOB    string // "2006-01-02"
}

type demoUser struct {
	email         string
	preferredName string
	givenNames    string
	lastName      string
}

type demoDepartment struct {
	slug string
	name string
}

type demoMembership struct {
	email      string
	slug       string
	role       string
	jobTitle   string
	department string
}

// yiviOrg is the canonical Yivi organisation (Yivi B.V.): the anchor org for
// the dev demo seed and the only org provisioned by the staging org seed
// (EnsureYiviOrganization), so both paths create an identical Yivi wallet.
var yiviOrg = demoOrganization{
	name: "Yivi B.V.", slug: demoOrgSlug, kvkNumber: "90000010", euid: "NLNHR.90000010", repGiven: "Johannes Hendrik", repFamily: "Janssen",
	repKind: "bestuurder", repAuth: "sole", repDOB: "1979-05-14",
}

// yiviTeam are the real Yivi team members provisioned as admins of the Yivi
// organisation by the staging/production org seed (EnsureYiviOrganization), so a
// fresh environment isn't peopleless. They are also the platform admins
// (PLATFORM_ADMIN_EMAILS), provisioned as bare accounts by `/seed --admins`;
// ensureTeamMember upgrades that generic placeholder name to the real one.
var yiviTeam = []demoUser{
	{email: "w.ensink@yivi.app", givenNames: "Wouter", lastName: "Ensink"},
	{email: "m.kamphuis@yivi.app", givenNames: "Martijn", lastName: "Kamphuis"},
	{email: "r.hensen@yivi.app", givenNames: "Ruben", lastName: "Hensen"},
	{email: "d.mulder@yivi.app", givenNames: "Dibran", lastName: "Mulder"},
	{email: "j.lin@yivi.app", givenNames: "Jameson", lastName: "Lin"},
}

// partnerOrganization pairs a staging pilot organisation with the team
// provisioned as its admins. Unlike the dev demo orgs these are real partner
// organisations seeded only into staging (via `seed -partners`), never the dev
// demo run nor the production `-org` seed. They carry no representative (repKind
// is empty) because we hold no register identity for them, and they are
// deliberately absent from the KVK register dataset: they are provisioned
// directly, not opened through the register flow.
type partnerOrganization struct {
	org  demoOrganization
	team []demoUser
}

// partnerOldAddresses are pre-ebcore QERDS addresses ver.iD still sends to, by
// org slug; kept beside the org's ebcore id, which stays the default.
var partnerOldAddresses = map[string]string{
	"ver-id":   "ver-id@qerds.staging.yivi.app",
	"nijmegen": "nijmegen@qerds.staging.yivi.app",
}

// partnerOrganizations are the staging pilot partners. Every listed team member
// is provisioned as an admin of their organisation (ensureTeamMember) so they can
// manage it immediately. Keep slugs unique and EUIDs valid —
// TestPartnerOrgFixturesAreWellFormed guards that.
var partnerOrganizations = []partnerOrganization{
	{
		org: demoOrganization{name: "Anoigo Services B.V.", slug: "anoigo", kvkNumber: "84991011", euid: "NLNHR.84991011"},
		team: []demoUser{
			{email: "jeroen.debeer@anoigo.nl", givenNames: "Jeroen", lastName: "de Beer"},
			{email: "cristy.meddens@anoigo.nl", givenNames: "Cristy", lastName: "Meddens"},
		},
	},
	{
		org: demoOrganization{name: "Gemeente Nijmegen", slug: "nijmegen", kvkNumber: "09220932", euid: "NLNHR.09220932"},
		team: []demoUser{
			{email: "w.van.den.eeckhout@nijmegen.nl", givenNames: "Wendy", lastName: "van den Eeckhout"},
			{email: "m.dessing@nijmegen.nl", givenNames: "Marnix", lastName: "Dessing"},
		},
	},
	{
		org: demoOrganization{name: "Ver.iD", slug: "ver-id", kvkNumber: "86662236", euid: "NLNHR.86662236"},
		team: []demoUser{
			{email: "robert@ver.id", givenNames: "Robert", lastName: "van Altena"},
			{email: "sten@ver.id", givenNames: "Sten", lastName: "Reijers"},
			{email: "roger@ver.id", givenNames: "Roger", lastName: "Olivieira"},
			{email: "tj@ver.id", givenNames: "Thomas Jan", lastName: "Geelen"},
			{email: "kuldeep@ver.id", givenNames: "Kuldeep", lastName: "Kansal"},
		},
	},
	{
		org: demoOrganization{name: "PinkRoccade Local Government", slug: "pinkroccade", kvkNumber: "27322975", euid: "NLNHR.27322975"},
		team: []demoUser{
			{email: "engelbert.wijnhoven@pinkroccade.nl", givenNames: "Engelbert", lastName: "Wijnhoven"},
			{email: "annemarie.stel@pinkroccade.nl", givenNames: "Annemarie", lastName: "Stel"},
		},
	},
	{
		org: demoOrganization{name: "Stichting Nuts", slug: "nuts", kvkNumber: "73134562", euid: "NLNHR.73134562"},
		team: []demoUser{
			{email: "sergej.van.middendorp@nuts.nl", givenNames: "Sergej", lastName: "van Middendorp"},
			{email: "roland@headease.nl", givenNames: "Roland", lastName: "Groen"},
		},
	},
	{
		org: demoOrganization{name: "Secumail B.V.", slug: "secumail", kvkNumber: "69887594", euid: "NLNHR.69887594"},
		team: []demoUser{
			{email: "yvonne@secumailer.com", givenNames: "Yvonne", lastName: "Hoogendoorn"},
		},
	},
}

// kvkRegisterOrg is the KVK register itself as a business-wallet participant: the
// organisation the register's match/no-match decisions are audited against
// (registryprovider.SeededRegistry). It is provisioned like any other org but has
// no representative of its own — it is the authentic source, not a consultable
// company.
var kvkRegisterOrg = demoOrganization{
	name: registryprovider.RegisterLegalName, slug: registryprovider.RegisterSlug,
	kvkNumber: registryprovider.RegisterKVKNumber, euid: registryprovider.RegisterEUID,
}

// Anchor data: recognizable accounts/orgs that must stay stable so developers
// can log in predictably. Volume and variety are generated with the faker.
var demoOrganizations = []demoOrganization{
	yiviOrg,
	{name: "Firsty.app B.V.", slug: "firsty", kvkNumber: "90000020", euid: "NLNHR.90000020", repGiven: "Thijs Adriaan", repFamily: "de Vries", repKind: "bestuurder", repAuth: "jointly", repDOB: "1985-11-22"},
	{name: "Radboud Universiteit (Demo)", slug: radboudSlug, kvkNumber: "90000030", euid: "NLNHR.90000030", repGiven: "Anke", repFamily: "Bakker", repKind: "gevolmachtigde", repAuth: "beperkt", repDOB: "1990-02-17"},
	{name: "Gemeente Nijmegen", slug: "nijmegen", kvkNumber: "09220932", euid: "NLNHR.09220932", repGiven: "Dibran", repFamily: "Mulder", repKind: "bestuurder", repAuth: "sole", repDOB: "1991-05-14"},
	// Identity proofing use cases (demoProofingOrgs): real names marked "(Demo)",
	// with no representative and placeholder KVK numbers outside the register.
	{name: "a.s.r. verzekeringen (Demo)", slug: asrSlug, kvkNumber: "90000110", euid: "NLNHR.90000110"},
	{name: "Unibet (Demo)", slug: unibetSlug, kvkNumber: "90000120", euid: "NLNHR.90000120"},
	{name: "CM.com (Demo)", slug: cmSlug, kvkNumber: "90000130", euid: "NLNHR.90000130"},
	{name: "odixus (Demo)", slug: odixusSlug, kvkNumber: "90000140", euid: "NLNHR.90000140"},
	// The beschermingsbewind demo (bewind.go): a fictional office, whose
	// bestuurder is the root of its mandate chain, and the court that appoints it.
	bewindOfficeOrg,
	{name: "Rechtbank Gelderland (Demo)", slug: bewindCourtSlug, kvkNumber: "90000160", euid: "NLNHR.90000160"},
}

// bewindOfficeOrg is the bewindvoeringskantoor of the beschermingsbewind demo.
var bewindOfficeOrg = demoOrganization{
	name: "Waalstad Bewindvoering B.V. (Demo)", slug: bewindOfficeSlug, kvkNumber: "90000150", euid: "NLNHR.90000150", repGiven: "Dibran", repFamily: "Mulder", repKind: "bestuurder", repAuth: "sole", repDOB: "1991-05-14",
}

var demoUsers = []demoUser{
	{email: "admin@yivi.app", givenNames: "Johannes Hendrik", preferredName: "Jan", lastName: "Janssen"},
	{email: "user@yivi.app", givenNames: "Thijs Adriaan", lastName: "de Vries"},
	{email: identityTestEmail, givenNames: "Sanne", lastName: "Visser"},
	{email: vogTestEmail, givenNames: "Daan", lastName: "Smit"},
}

var demoDepartments = []demoDepartment{
	{slug: "yivi", name: "Engineering"},
	{slug: "yivi", name: "Operations"},
	{slug: "firsty", name: "Sales"},
}

var demoMemberships = []demoMembership{
	{email: "user@yivi.app", slug: "yivi", role: "admin", jobTitle: "Chief Technology Officer", department: "Engineering"},
	{email: "admin@yivi.app", slug: "yivi", role: "admin", jobTitle: "Chief Executive Officer", department: "Operations"},
	{email: "user@yivi.app", slug: "firsty", role: "member", jobTitle: "Account Manager", department: "Sales"},
	{email: identityTestEmail, slug: "yivi", role: "member", jobTitle: "Support Engineer", department: "Operations"},
	{email: vogTestEmail, slug: "yivi", role: "member", jobTitle: "Freelance Developer", department: "Engineering"},
}

// communityOrganization is a dev-demo organisation whose point is its internal
// structure rather than its people: an association or church that holds a
// business wallet and models its sections (congregations, teams) as departments.
// Like the KVK register org it carries no representative (repKind is empty) and
// is absent from the register dataset — it is provisioned directly, so its KVK
// number is a demo placeholder (same 900000xx range as the other demo orgs) and
// must not collide with a register entry, or TestRegisterOnlyCompanyIsOpenable's
// openable count would silently shrink. No members are seeded for it.
type communityOrganization struct {
	org         demoOrganization
	departments []string
}

// sdvbTeamGroup is one age or senior bracket of SDV Barneveld with the number of
// teams it fields; expandTeams turns it into "<section> <code>-1" … "-<count>"
// department names.
type sdvbTeamGroup struct {
	section string // "Jeugd" or "Senioren"
	code    string // team code prefix as the KNVB writes it: JO19, MO17, Mannen, …
	count   int
}

const (
	sdvbSectionYouth   = "Jeugd"
	sdvbSectionSeniors = "Senioren"
)

// sdvbTeamGroups is the 2026-2027 team layout of SDV Barneveld (sdvb.nl): the
// boys' (JO) and girls' (MO) youth brackets and the men's and women's senior
// squads. Only the club structure is copied — no player, trainer or staff names.
var sdvbTeamGroups = []sdvbTeamGroup{
	{section: sdvbSectionYouth, code: "JO19", count: 3},
	{section: sdvbSectionYouth, code: "JO17", count: 2},
	{section: sdvbSectionYouth, code: "JO16", count: 3},
	{section: sdvbSectionYouth, code: "JO15", count: 4},
	{section: sdvbSectionYouth, code: "JO14", count: 4},
	{section: sdvbSectionYouth, code: "JO13", count: 5},
	{section: sdvbSectionYouth, code: "JO12", count: 6},
	{section: sdvbSectionYouth, code: "JO11", count: 6},
	{section: sdvbSectionYouth, code: "JO10", count: 8},
	{section: sdvbSectionYouth, code: "JO9", count: 6},
	{section: sdvbSectionYouth, code: "JO8", count: 4},
	{section: sdvbSectionYouth, code: "MO17", count: 2},
	{section: sdvbSectionYouth, code: "MO15", count: 2},
	{section: sdvbSectionYouth, code: "MO13", count: 2},
	{section: sdvbSectionYouth, code: "MO11", count: 3},
	{section: sdvbSectionYouth, code: "MO8", count: 1},
	{section: sdvbSectionSeniors, code: "Mannen", count: 13},
	{section: sdvbSectionSeniors, code: "Vrouwen", count: 1},
	{section: sdvbSectionSeniors, code: "MO20", count: 1},
}

// sdvbExtraTeams are the squads that don't follow the "<code>-<n>" numbering: the
// mini's (the youngest bracket, played as T-teams) and the recreational 35+/30+
// senior teams.
var sdvbExtraTeams = []string{
	sdvbSectionYouth + " Mini's",
	sdvbSectionSeniors + " Mannen 35+",
	sdvbSectionSeniors + " Vrouwen 30+",
}

// expandTeams lists every team of every group as a department name, e.g.
// "Jeugd JO19-1", followed by the irregular extras. The order is the order the
// club presents its teams in (oldest youth bracket first, then seniors).
func expandTeams(groups []sdvbTeamGroup, extras []string) []string {
	var names []string
	for _, g := range groups {
		for i := 1; i <= g.count; i++ {
			names = append(names, fmt.Sprintf("%s %s-%d", g.section, g.code, i))
		}
	}
	return append(names, extras...)
}

// communityOrganizations are the dev-demo associations. Hervormde Gemeente
// Barneveld is one church split into four wijkgemeenten (district congregations,
// hervormdbarneveld.nl/wijkgemeenten), each covering its own neighbourhoods and
// run by its own kerkenraad; the wijkgemeente is the unit a member belongs to, so
// each is a department. SDV Barneveld is the local football club with every youth
// and senior team as a department (see sdvbTeamGroups).
var communityOrganizations = []communityOrganization{
	{
		org: demoOrganization{
			name: "Hervormde Gemeente Barneveld", slug: "hervormd-barneveld",
			kvkNumber: "90000050", euid: "NLNHR.90000050",
		},
		departments: []string{
			"Wijkgemeente 1",
			"Wijkgemeente 2",
			"Wijkgemeente 3",
			"Wijkgemeente 4",
		},
	},
	{
		org: demoOrganization{
			name: "SDV Barneveld", slug: "sdvb",
			kvkNumber: "90000060", euid: "NLNHR.90000060",
		},
		departments: expandTeams(sdvbTeamGroups, sdvbExtraTeams),
	},
}

// ensureCommunityOrganizations seeds each community org plus its departments,
// nobody in them.
func ensureCommunityOrganizations(ctx context.Context, pool *pgxpool.Pool, orgs *organization.Store) error {
	for _, c := range communityOrganizations {
		org, err := ensureOrg(ctx, pool, c.org)
		if err != nil {
			return err
		}
		for _, name := range c.departments {
			if _, err := ensureDepartment(ctx, orgs, org.ID, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func Run(ctx context.Context, dsn string, adminEmails []string) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("seed: connect: %w", err)
	}
	defer pool.Close()

	faker := gofakeit.New(fakerSeed)
	users := user.NewStore(pool)
	orgs := organization.NewStore(pool, audit.NewDBRecorder())

	// Provision the configured PLATFORM_ADMIN_EMAILS accounts as part of the dev
	// seed too: PLATFORM_ADMIN_EMAILS only elevates an already-existing user, so
	// without this a fresh `docker compose up` leaves the operator's own admin
	// email with no user row and unable to log in (the demo `admin@yivi.app` is
	// a separate, hardcoded account). Idempotent find-or-create per email.
	if err := ensurePlatformAdmins(ctx, users, adminEmails); err != nil {
		return err
	}

	// The KVK register participant must exist so its consult decisions have an
	// audit log to be recorded against (registryprovider.SeededRegistry).
	kvkOrg, err := ensureOrg(ctx, pool, kvkRegisterOrg)
	if err != nil {
		return err
	}
	// The register issues the KVK registration attestation, so it owns the
	// nl.kvk.registration schema + template and its own Veramo issuer instance.
	if err := seedKVKRegisterAttestation(ctx, pool, kvkOrg.ID); err != nil {
		return err
	}
	if err := seedIssuerSettings(ctx, pool, kvkOrg.ID, "kvk", registryprovider.RegisterLegalName); err != nil {
		return err
	}

	orgsBySlug := map[string]organization.Organization{}
	for _, o := range demoOrganizations {
		org, err := ensureOrg(ctx, pool, o)
		if err != nil {
			return err
		}
		orgsBySlug[o.slug] = org
	}

	usersByEmail := map[string]user.User{}
	for _, u := range demoUsers {
		seeded, err := ensureUser(ctx, users, u.email, u.givenNames, u.lastName, u.preferredName)
		if err != nil {
			return err
		}
		usersByEmail[u.email] = seeded
	}

	deptsByOrgName := map[string]organization.Department{}
	for _, d := range demoDepartments {
		dept, err := ensureDepartment(ctx, orgs, orgsBySlug[d.slug].ID, d.name)
		if err != nil {
			return err
		}
		deptsByOrgName[d.slug+"/"+d.name] = dept
	}

	for _, m := range demoMemberships {
		var deptID *uuid.UUID
		if d, ok := deptsByOrgName[m.slug+"/"+m.department]; ok {
			deptID = &d.ID
		}
		if err := ensureMembership(ctx, orgs, orgsBySlug[m.slug].ID, usersByEmail[m.email].ID, m.role, m.jobTitle, deptID); err != nil {
			return err
		}
	}

	if err := ensureCommunityOrganizations(ctx, pool, orgs); err != nil {
		return err
	}

	demoOrg := orgsBySlug[demoOrgSlug]
	if err := seedAttestations(ctx, pool, demoOrg.ID); err != nil {
		return err
	}
	if err := seedRulebookSchemas(ctx, pool, demoOrg.ID); err != nil {
		return err
	}
	if err := seedEmailSettings(ctx, pool, demoOrg.ID, yiviOrg.name, "noreply@yivi.app"); err != nil {
		return err
	}
	if err := seedIssuerSettings(ctx, pool, demoOrg.ID, "yivi", "Yivi B.V."); err != nil {
		return err
	}
	if err := seedHeldAttestations(ctx, pool, demoOrg.ID); err != nil {
		return err
	}
	// The identity proofing use cases the proofing orgs run for external people.
	if err := seedProofing(ctx, pool, orgsBySlug); err != nil {
		return err
	}

	// Gemeente Nijmegen is the first tenant whose attestation catalogue is a
	// public-sector permit rather than an HR/supplier credential (issue #245): the
	// APV standplaatsvergunning it issues to a market-stall holder's business
	// wallet.
	nijmegenOrg := orgsBySlug["nijmegen"]
	if err := seedNijmegenAttestation(ctx, pool, nijmegenOrg.ID); err != nil {
		return err
	}
	if err := seedNijmegenVerification(ctx, pool, nijmegenOrg.ID); err != nil {
		return err
	}
	if err := seedIssuerSettings(ctx, pool, nijmegenOrg.ID, "nijmegen", "Gemeente Nijmegen"); err != nil {
		return err
	}
	if err := ensureDemoTheme(ctx, themesettings.NewStore(pool, audit.NewDBRecorder()), nijmegenOrg.ID, nijmegenSlug, nijmegenTheme); err != nil {
		return err
	}
	if err := seedBewindDemo(ctx, pool, users, orgs, orgsBySlug); err != nil {
		return err
	}
	// The demo's presenter acts for Gemeente Nijmegen too: locally, its register
	// entry already names them, so they claim it and administer the tenant. Not
	// in EnsureBewindDemo: on staging Nijmegen is a partner's own tenant.
	if err := ensureBewindPresenter(ctx, users, orgs, pool, orgsBySlug[nijmegenSlug].ID); err != nil {
		return err
	}
	// The office e-mails its employee credential; locally that lands in Mailpit.
	if err := seedEmailSettings(ctx, pool, orgsBySlug[bewindOfficeSlug].ID, bewindOfficeOrg.name, "noreply@waalstad-bewind.example"); err != nil {
		return err
	}

	demoDeptIDs := []uuid.UUID{
		deptsByOrgName[demoOrgSlug+"/Engineering"].ID,
		deptsByOrgName[demoOrgSlug+"/Operations"].ID,
	}

	admins := []uuid.UUID{usersByEmail["user@yivi.app"].ID, usersByEmail["admin@yivi.app"].ID}

	// The activity is the audited history; guard on it so re-runs (which can't
	// recreate already-revoked invitations) don't pile up duplicate events.
	seeded, err := hasInvitedEvents(ctx, pool, demoOrg.ID)
	if err != nil {
		return err
	}
	if seeded {
		slog.Info("activity already seeded")
		return nil
	}
	if err := seedActivity(ctx, faker, orgs, demoOrg.ID, admins, testMembers{identity: usersByEmail[identityTestEmail].ID, vog: usersByEmail[vogTestEmail].ID}, demoDeptIDs); err != nil {
		return err
	}
	return spreadAuditTimestamps(ctx, pool, demoOrg.ID)
}

// ensureOrg creates the demo organization/business wallet (identity + QERDS
// address + one representative). Its QERDS address is the ebcore id of its KVK
// number, as WE BUILD knows a company by it alone (CS-15 §6.1). Idempotent: ON
// CONFLICT (slug) returns the existing row, and the address/representation
// inserts are guarded.
func ensureOrg(ctx context.Context, pool *pgxpool.Pool, o demoOrganization) (organization.Organization, error) {
	registered, err := euid.Parse(o.euid)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("seed: euid %q: %w", o.slug, err)
	}
	address, err := qerds.EbcoreAddress(registered)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("seed: ebcore address %q: %w", o.slug, err)
	}
	var org organization.Organization
	err = pool.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug
		RETURNING id, name, slug, kvk_number, euid, digital_address, status, bootstrapped_at`,
		o.name, o.slug, o.kvkNumber, o.euid, address).Scan(
		&org.ID, &org.Name, &org.Slug, &org.KVKNumber, &org.EUID, &org.DigitalAddress, &org.Status, &org.BootstrappedAt)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("seed: ensure org %q: %w", o.slug, err)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return moveToEbcoreAddress(ctx, tx, org.ID, address)
	}); err != nil {
		return organization.Organization{}, fmt.Errorf("seed: qerds address %q: %w", o.slug, err)
	}
	org.DigitalAddress = address
	// Orgs without a register identity (repKind == "") get no representative:
	// the KVK register org is the authentic source, not a consultable company,
	// and the community organisations are provisioned directly.
	if o.repKind != "" {
		if _, err := pool.Exec(ctx, `
			INSERT INTO wallet_representations (organization_id, kind, given_names, family_name, date_of_birth, authority)
			SELECT $1, $2, $3, $4, $5, $6
			WHERE NOT EXISTS (SELECT 1 FROM wallet_representations WHERE organization_id = $1)`,
			org.ID, o.repKind, o.repGiven, o.repFamily, optionalDate(o.repDOB), o.repAuth); err != nil {
			return organization.Organization{}, fmt.Errorf("seed: representation %q: %w", o.slug, err)
		}
	}
	return org, nil
}

// moveToEbcoreAddress gives an org its ebcore address. An org that still has a
// slug address (seeded before the ebcore migration, or put back by an older
// build) has that row renamed in place, and one contact per address book that
// named it follows, so nothing is deleted and no second default is added.
func moveToEbcoreAddress(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, address string) error {
	statements := []string{
		`UPDATE qerds_contacts c SET address = $2, updated_at = now()
		FROM (SELECT DISTINCT ON (organization_id) id FROM qerds_contacts
		      WHERE lower(address) IN (
		          SELECT lower(a.address) FROM qerds_addresses a WHERE a.organization_id = $1 AND a.address <> $2
		          UNION SELECT lower(o.digital_address) FROM organizations o WHERE o.id = $1 AND o.digital_address <> $2)
		      ORDER BY organization_id, created_at, id) first
		WHERE c.id = first.id
		  AND NOT EXISTS (SELECT 1 FROM qerds_contacts d WHERE d.organization_id = c.organization_id AND d.address = $2)`,
		`UPDATE qerds_addresses SET address = $2
		WHERE organization_id = $1 AND is_default AND address <> $2
		  AND NOT EXISTS (SELECT 1 FROM qerds_addresses WHERE lower(address) = lower($2))`,
		`INSERT INTO qerds_addresses (organization_id, address, is_default) VALUES ($1, $2, true)
		ON CONFLICT DO NOTHING`,
		`UPDATE organizations SET digital_address = $2 WHERE id = $1 AND digital_address <> $2`,
	}
	for _, q := range statements {
		if _, err := tx.Exec(ctx, q, orgID, address); err != nil {
			return err
		}
	}
	return nil
}

// Placeholder identity for bootstrap platform-admin accounts. Platform admins
// authenticate with an email-only disclosure, which carries no name, so there
// is nothing to populate these from; they simply mark the row as a provisioned
// bootstrap account. Nothing overwrites the name of an existing user, so these
// persist even if the admin later completes an identity-disclosing flow.
const (
	platformAdminGivenNames = "Platform"
	platformAdminLastName   = "Admin"
)

// EnsurePlatformAdmins provisions a bare users row for each configured
// platform-admin email so they can log in. PLATFORM_ADMIN_EMAILS only elevates
// authorization for an already-existing user; it never creates the account, so
// a brand-new admin who was never invited or registered cannot log in. This
// closes that bootstrap gap. It is idempotent (find-or-create per email) and
// creates no demo data, so — unlike Run — it is safe to run on every deploy.
func EnsurePlatformAdmins(ctx context.Context, dsn string, emails []string) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("seed: connect: %w", err)
	}
	defer pool.Close()

	return ensurePlatformAdmins(ctx, user.NewStore(pool), emails)
}

// ensurePlatformAdmins is the shared body behind both EnsurePlatformAdmins (its
// own pool, run standalone with -admins) and Run (the dev seed, reusing its
// pool). It creates a bare users row per email so the account can log in.
func ensurePlatformAdmins(ctx context.Context, users *user.Store, emails []string) error {
	for _, email := range emails {
		u, err := ensureUser(ctx, users, email, platformAdminGivenNames, platformAdminLastName, "")
		if err != nil {
			return err
		}
		slog.Info("ensured platform-admin account",
			slog.String("email", string(u.Email)),
			slog.String("id", u.ID.String()),
		)
	}
	return nil
}

// EnsureYiviOrganization provisions the Yivi organisation (identity + default
// QERDS address + representative) and nothing else — no demo members,
// invitations or audit activity. ensureOrg is ON CONFLICT-guarded, so this is
// idempotent and — unlike Run — safe to run on every staging/production deploy
// without polluting a shared environment with demo data. It exists so staging
// starts with a realistic organisation instead of an empty database or one that
// has to be created by hand through the UI each time.
func EnsureYiviOrganization(ctx context.Context, dsn string) (organization.Organization, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("seed: connect: %w", err)
	}
	defer pool.Close()

	org, err := ensureOrg(ctx, pool, yiviOrg)
	if err != nil {
		return organization.Organization{}, err
	}

	// Provision the real Yivi team as admins of the org so a fresh environment
	// starts with people, not just an empty org.
	users := user.NewStore(pool)
	orgs := organization.NewStore(pool, audit.NewDBRecorder())
	for _, m := range yiviTeam {
		if err := ensureTeamMember(ctx, users, orgs, org.ID, m); err != nil {
			return organization.Organization{}, err
		}
	}

	// Yivi's own attestation catalogue (corporate e-mail, employee, approved
	// supplier) plus its Veramo issuer instance, so the org can issue out of the
	// box. Both are local DB writes only (no call to the hosted issuer) and
	// existence-guarded, so they are safe and idempotent on a shared environment.
	if err := seedAttestations(ctx, pool, org.ID); err != nil {
		return organization.Organization{}, err
	}
	if err := seedIssuerSettings(ctx, pool, org.ID, demoOrgSlug, yiviOrg.name); err != nil {
		return organization.Organization{}, err
	}

	slog.Info("ensured Yivi organisation",
		slog.String("slug", org.Slug),
		slog.String("id", org.ID.String()),
	)
	return org, nil
}

// EnsurePartnerOrganizations provisions the staging pilot partner organisations
// (identity + default QERDS address) and their teams as admins — no
// representative, no demo members, no activity. The one exception is Gemeente
// Nijmegen, which also gets its APV standplaatsvergunning schema + template and
// issuer settings (issue #245): those are local DB rows only, no call to the
// hosted issuer at seed time (same reasoning as EnsureKVKRegisterOrganization),
// so provisioning them here does not risk the staging deploy, and staging is
// where issue #245's end-to-end demo actually runs. Like EnsureYiviOrganization
// every write is ON CONFLICT / existence guarded, so it is idempotent and safe
// to run on every staging deploy. It is deliberately NOT part of the `-org` seed
// (which also runs in production): these are pilot orgs that belong in staging
// only, wired into the staging deploy via `seed -partners`.
func EnsurePartnerOrganizations(ctx context.Context, dsn string) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("seed: connect: %w", err)
	}
	defer pool.Close()

	users := user.NewStore(pool)
	orgs := organization.NewStore(pool, audit.NewDBRecorder())

	for _, p := range partnerOrganizations {
		org, err := ensureOrg(ctx, pool, p.org)
		if err != nil {
			return err
		}
		// ensureTeamMember makes each listed member an admin of the org.
		for _, m := range p.team {
			if err := ensureTeamMember(ctx, users, orgs, org.ID, m); err != nil {
				return err
			}
		}
		if old, ok := partnerOldAddresses[p.org.slug]; ok {
			if _, err := pool.Exec(ctx, `
				INSERT INTO qerds_addresses (organization_id, address, is_default) VALUES ($1, $2, false)
				ON CONFLICT (address) DO NOTHING`, org.ID, old); err != nil {
				return fmt.Errorf("seed: old qerds address %q: %w", p.org.slug, err)
			}
		}
		if p.org.slug == "nijmegen" {
			if err := seedNijmegenAttestation(ctx, pool, org.ID); err != nil {
				return err
			}
			if err := seedNijmegenVerification(ctx, pool, org.ID); err != nil {
				return err
			}
			if err := seedIssuerSettings(ctx, pool, org.ID, "nijmegen", "Gemeente Nijmegen"); err != nil {
				return err
			}
		}
		slog.Info("ensured partner organisation",
			slog.String("slug", org.Slug),
			slog.String("id", org.ID.String()),
			slog.Int("admins", len(p.team)),
		)
	}
	return nil
}

// EnsureKVKRegisterOrganization provisions the KVK register participant (the
// authentic source register consult decisions are audited against) plus the
// nl.kvk.registration schema/template and issuer settings it owns — and nothing
// else. Like EnsureYiviOrganization it creates no demo data and is idempotent
// (ensureOrg is ON CONFLICT-guarded; the attestation/issuer seeds are
// existence-guarded), so it is safe to run on every staging/production deploy.
// The schema + issuer settings are local DB rows only — no call to the hosted
// issuer at seed time — so a missing GitOps "kvk" instance does not fail the
// seed; only runtime issuance would need it.
func EnsureKVKRegisterOrganization(ctx context.Context, dsn string) (organization.Organization, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("seed: connect: %w", err)
	}
	defer pool.Close()

	org, err := ensureOrg(ctx, pool, kvkRegisterOrg)
	if err != nil {
		return organization.Organization{}, err
	}
	if err := seedKVKRegisterAttestation(ctx, pool, org.ID); err != nil {
		return organization.Organization{}, err
	}
	if err := seedIssuerSettings(ctx, pool, org.ID, registryprovider.RegisterSlug, registryprovider.RegisterLegalName); err != nil {
		return organization.Organization{}, err
	}

	slog.Info("ensured KVK register organisation",
		slog.String("slug", org.Slug),
		slog.String("id", org.ID.String()),
	)
	return org, nil
}

// ensureTeamMember find-or-creates a Yivi team member and makes them an admin of
// the Yivi org. If the account already exists with the generic platform-admin
// placeholder name (created by `/seed --admins`, which only has the e-mail), its
// name is upgraded to the real one; a name the user has since set themselves is
// left untouched. Idempotent via ensureUser / ensureMembership.
func ensureTeamMember(ctx context.Context, users *user.Store, orgs *organization.Store, orgID uuid.UUID, m demoUser) error {
	u, err := ensureUser(ctx, users, m.email, m.givenNames, m.lastName, m.preferredName)
	if err != nil {
		return err
	}
	placeholder := u.GivenNames == platformAdminGivenNames && u.LastName == platformAdminLastName
	empty := u.GivenNames == "" && u.LastName == ""
	if (placeholder || empty) && (u.GivenNames != m.givenNames || u.LastName != m.lastName) {
		if err := users.UpdateName(ctx, u.ID, m.givenNames, m.lastName); err != nil {
			return fmt.Errorf("seed: upgrade team member name %q: %w", m.email, err)
		}
	}
	return ensureMembership(ctx, orgs, orgID, u.ID, organization.RoleAdmin, "", nil)
}

func ensureUser(ctx context.Context, users *user.Store, email, givenNames, lastName, preferredName string) (user.User, error) {
	parsed, err := user.ParseEmail(email)
	if err != nil {
		return user.User{}, fmt.Errorf("seed: parse email %q: %w", email, err)
	}
	if existing, err := users.FindByEmail(ctx, parsed); err == nil {
		return existing, nil
	} else if !errors.Is(err, user.ErrNotFound) {
		return user.User{}, fmt.Errorf("seed: lookup user %q: %w", email, err)
	}
	created, err := users.Create(ctx, user.User{
		Email:         parsed,
		GivenNames:    givenNames,
		LastName:      lastName,
		PreferredName: optional(preferredName),
	})
	if err != nil {
		return user.User{}, fmt.Errorf("seed: create user %q: %w", email, err)
	}
	return created, nil
}

func ensureDepartment(ctx context.Context, orgs *organization.Store, orgID uuid.UUID, name string) (organization.Department, error) {
	list, err := orgs.ListDepartments(ctx, orgID)
	if err != nil {
		return organization.Department{}, fmt.Errorf("seed: list departments: %w", err)
	}
	for _, d := range list {
		if d.Name == name {
			return d, nil
		}
	}
	dept, err := orgs.CreateDepartment(ctx, orgID, name)
	if err != nil {
		return organization.Department{}, fmt.Errorf("seed: create department %q: %w", name, err)
	}
	return dept, nil
}

func ensureMembership(ctx context.Context, orgs *organization.Store, orgID, userID uuid.UUID, role, jobTitle string, deptID *uuid.UUID) error {
	_, err := orgs.AddMembership(ctx, orgID, userID, role, optional(jobTitle), deptID)
	if err != nil && !errors.Is(err, organization.ErrAlreadyMember) {
		return fmt.Errorf("seed: add membership: %w", err)
	}
	return nil
}

// testMembers are the members seedActivity asks an identification and a VOG
// of.
type testMembers struct {
	identity, vog uuid.UUID
}

// seedActivity performs real, audited operations — invitations, revocations and
// the test members' identification and VOG requests, each attributed to a
// random admin, so the audit log reflects genuine history (every entry
// corresponds to real data) with varied actors.
func seedActivity(ctx context.Context, faker *gofakeit.Faker, orgs *organization.Store, orgID uuid.UUID, admins []uuid.UUID, members testMembers, deptIDs []uuid.UUID) error {
	actorCtx := func(actor uuid.UUID) context.Context {
		return audit.ContextWithActor(ctx, audit.Actor{UserID: actor})
	}
	pickAdmin := func() uuid.UUID { return admins[faker.Number(0, len(admins)-1)] }
	pickDept := func() *uuid.UUID {
		if slot := faker.Number(0, len(deptIDs)); slot < len(deptIDs) {
			return &deptIDs[slot]
		}
		return nil
	}

	invitationIDs := make([]uuid.UUID, 0, inviteCount)
	for i := range inviteCount {
		first, last := faker.FirstName(), faker.LastName()
		inviter := pickAdmin()
		inv, err := orgs.CreateInvitation(actorCtx(inviter), organization.Invitation{
			OrganizationID: orgID,
			Email:          fmt.Sprintf("invite.%s.%s%d@example.test", slugify(first), slugify(last), i),
			InvitedBy:      &inviter,
			Role:           organization.RoleMember,
			JobTitle:       optional(faker.JobTitle()),
			DepartmentID:   pickDept(),
			GivenNames:     first,
			LastName:       last,
		})
		if err != nil {
			return fmt.Errorf("seed: invite: %w", err)
		}
		invitationIDs = append(invitationIDs, inv.ID)
	}

	// Revoke them all: 'gone' history, correctly absent from the list.
	for _, id := range invitationIDs {
		if err := orgs.RevokeInvitation(actorCtx(pickAdmin()), orgID, id); err != nil {
			return fmt.Errorf("seed: revoke: %w", err)
		}
	}

	// A recognizable, always-pending invitation.
	anchorInviter := pickAdmin()
	if _, err := orgs.CreateInvitation(actorCtx(anchorInviter), organization.Invitation{
		OrganizationID: orgID,
		Email:          "invited@yivi.app",
		InvitedBy:      &anchorInviter,
		Role:           organization.RoleMember,
		JobTitle:       optional("Software Engineer"),
		DepartmentID:   &deptIDs[0],
		GivenNames:     "Robin",
		LastName:       "Bakker",
	}); err != nil && !errors.Is(err, organization.ErrAlreadyInvited) {
		return fmt.Errorf("seed: anchor invite: %w", err)
	}

	identityRequester := pickAdmin()
	if _, err := orgs.RequestIdentification(actorCtx(identityRequester), orgID, []uuid.UUID{members.identity}, identityRequester, ""); err != nil {
		return fmt.Errorf("seed: request identification: %w", err)
	}

	// The VOG test member is an external, and the policy asks a VOG of
	// externals only, so the admins' own rows stay "not required".
	if _, err := orgs.UpdateMemberType(actorCtx(pickAdmin()), orgID, members.vog, organization.MemberTypeExternal, nil); err != nil {
		return fmt.Errorf("seed: vog member type: %w", err)
	}

	policy, err := orgs.GetScreeningSettings(ctx, orgID)
	if err != nil {
		return fmt.Errorf("seed: screening settings: %w", err)
	}

	if _, err := orgs.SaveScreeningSettings(actorCtx(pickAdmin()), orgID, organization.ScreeningSettingsInput{
		RequiredFor:                 organization.ScreeningRequiredForExternals,
		RequiredCodes:               policy.RequiredCodes,
		RecheckAnchor:               policy.RecheckAnchor,
		ReminderDaysBefore:          policy.ReminderDaysBefore,
		OverdueReminderIntervalDays: policy.OverdueReminderIntervalDays,
		OverdueReminderMaxCount:     policy.OverdueReminderMaxCount,
		OverdueConsequence:          policy.OverdueConsequence,
	}); err != nil {
		return fmt.Errorf("seed: screening policy: %w", err)
	}

	vogRequester := pickAdmin()
	if _, err := orgs.RequestVog(actorCtx(vogRequester), orgID, []uuid.UUID{members.vog}, vogRequester, ""); err != nil {
		return fmt.Errorf("seed: request vog: %w", err)
	}

	slog.Info("seeded activity", slog.Int("invited", inviteCount+1), slog.Int("revoked", inviteCount))
	return nil
}

// seedAttestations gives the demo org a couple of credential schemas + issuance
// templates matching the Attestations mockup. Idempotent: skips when the org
// already has schemas. The "Corporate e-mail" schema maps to the Veramo
// EmailCredentialSdJwt so it can issue end-to-end against the real hosted issuer.
func seedAttestations(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	store := attestation.NewStore(pool, audit.NewDBRecorder())

	existing, err := store.ListSchemas(ctx, orgID)
	if err != nil {
		return fmt.Errorf("seed: list attestation schemas: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}

	demoSchemas := []struct {
		schema       attestation.Schema
		templateName string
	}{
		{
			schema: attestation.Schema{
				VCT:                "nl.yivi.email",
				DisplayName:        "Corporate e-mail",
				CredentialConfigID: "YiviEmailSdJwt",
				SubjectType:        attestation.SubjectNaturalPerson,
				Display: []attestation.LocalizedName{
					{Lang: "en", Name: "Corporate e-mail"},
					{Lang: "nl", Name: "Zakelijk e-mailadres"},
				},
				Attributes: []attestation.AttributeDef{
					{Key: "email", Label: "E-mail", Type: "string", Required: true, Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "E-mail"}, {Lang: "nl", Label: "E-mailadres"},
					}},
					{Key: "domain", Label: "Domain", Type: "string", Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "Domain"}, {Lang: "nl", Label: "Domein"},
					}},
				},
			},
			templateName: "Corporate e-mail",
		},
		{
			schema: attestation.Schema{
				VCT:                "nl.yivi.employee",
				DisplayName:        "Employee of Yivi B.V.",
				CredentialConfigID: "YiviEmployeeSdJwt",
				SubjectType:        attestation.SubjectNaturalPerson,
				Display: []attestation.LocalizedName{
					{Lang: "en", Name: "Employee of Yivi B.V."},
					{Lang: "nl", Name: "Medewerker van Yivi B.V."},
				},
				Attributes: []attestation.AttributeDef{
					{Key: "fullName", Label: "Full name", Type: "string", Required: true, Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "Full name"}, {Lang: "nl", Label: "Volledige naam"},
					}},
					{Key: "department", Label: "Department", Type: "string", Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "Department"}, {Lang: "nl", Label: "Afdeling"},
					}},
					{Key: "role", Label: "Role", Type: "string", Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "Role"}, {Lang: "nl", Label: "Functie"},
					}},
				},
			},
			templateName: "Employee of Yivi B.V.",
		},
		{
			// An organization-subject credential: delivered over QERDS to the
			// recipient business wallet's digital address (from the address book).
			schema: attestation.Schema{
				VCT:                "nl.yivi.supplier",
				DisplayName:        "Approved supplier",
				CredentialConfigID: "YiviSupplierSdJwt",
				SubjectType:        attestation.SubjectOrganization,
				Display: []attestation.LocalizedName{
					{Lang: "en", Name: "Approved supplier"},
					{Lang: "nl", Name: "Erkende leverancier"},
				},
				Attributes: []attestation.AttributeDef{
					{Key: "name", Label: "Legal name", Type: "string", Required: true, Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "Legal name"}, {Lang: "nl", Label: "Statutaire naam"},
					}},
					{Key: "kvkNumber", Label: "KVK number", Type: "string", Display: []attestation.LocalizedLabel{
						{Lang: "en", Label: "KVK number"}, {Lang: "nl", Label: "KVK-nummer"},
					}},
				},
			},
			templateName: "Approved supplier",
		},
	}

	for _, d := range demoSchemas {
		schema, err := store.CreateSchema(ctx, orgID, d.schema)
		if err != nil {
			return fmt.Errorf("seed: create attestation schema %q: %w", d.schema.VCT, err)
		}
		if _, err := store.CreateTemplate(ctx, orgID, attestation.Template{
			SchemaID: schema.ID,
			Name:     d.templateName,
		}); err != nil {
			return fmt.Errorf("seed: create attestation template %q: %w", d.templateName, err)
		}
	}

	slog.Info("seeded attestation schemas + templates", slog.Int("count", len(demoSchemas)))
	return nil
}

// seedRulebookSchemas imports every WE BUILD rulebook into an org, with a template
// each, skipping the ones it already holds.
func seedRulebookSchemas(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	store := attestation.NewStore(pool, audit.NewDBRecorder())
	existing, err := store.ListSchemas(ctx, orgID)
	if err != nil {
		return fmt.Errorf("seed: list attestation schemas: %w", err)
	}
	held := make(map[string]bool, len(existing))
	for _, s := range existing {
		held[s.VCT] = true
	}
	created := 0
	for _, rb := range rulebook.All() {
		if held[rb.VCT] {
			continue
		}
		in, err := attestation.SchemaFromRulebook(rb.ID, "")
		if err != nil {
			return fmt.Errorf("seed: rulebook schema %q: %w", rb.ID, err)
		}
		schema, err := store.CreateSchema(ctx, orgID, in)
		if err != nil {
			return fmt.Errorf("seed: create rulebook schema %q: %w", rb.ID, err)
		}
		if _, err := store.CreateTemplate(ctx, orgID, attestation.Template{SchemaID: schema.ID, Name: in.DisplayName}); err != nil {
			return fmt.Errorf("seed: create rulebook template %q: %w", rb.ID, err)
		}
		created++
	}
	if created > 0 {
		slog.Info("seeded WE BUILD rulebook schemas + templates", slog.Int("count", created))
	}
	return nil
}

// seedEmailSettings points an org's SMTP at the dev Mailpit service (no auth),
// so person-facing credential-offer e-mails are captured and viewable at
// http://localhost:8025 out of the box. Dev seed only: staging has no Mailpit.
// Idempotent.
func seedEmailSettings(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID, fromName, fromAddress string) error {
	const insert = `INSERT INTO org_email_settings (organization_id, host, port, from_name, from_address, enabled)
		VALUES ($1, 'mailpit', 1025, $2, $3, true)
		ON CONFLICT (organization_id) DO NOTHING`
	if _, err := pool.Exec(ctx, insert, orgID, fromName, fromAddress); err != nil {
		return fmt.Errorf("seed: email settings: %w", err)
	}
	return nil
}

// seedIssuerSettings gives an org its own Veramo issuer instance with branding,
// so its attestations issue from a per-org issuer and the generated GitOps bundle
// (org settings → Issuer) is populated out of the box. Idempotent.
func seedIssuerSettings(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID, instanceName, displayName string) error {
	const insert = `INSERT INTO org_issuer_settings (organization_id, instance_name, display_name, enabled)
		VALUES ($1, $2, $3, true)
		ON CONFLICT (organization_id) DO NOTHING`
	if _, err := pool.Exec(ctx, insert, orgID, instanceName, displayName); err != nil {
		return fmt.Errorf("seed: issuer settings: %w", err)
	}
	return nil
}

// seedKVKRegisterAttestation gives the KVK register org the nl.kvk.registration
// schema + template it issues to a bootstrapped business wallet — an
// organization-subject credential carrying the org's owner identification data
// (Art 8): its legal name + KVK number + EUID. Idempotent: skips when the register
// org already has schemas. The CredentialConfigID maps to the Veramo issuer's
// registered credentialId (the GitOps bundle for the "kvk" instance).
func seedKVKRegisterAttestation(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	store := attestation.NewStore(pool, audit.NewDBRecorder())

	existing, err := store.ListSchemas(ctx, orgID)
	if err != nil {
		return fmt.Errorf("seed: list kvk register schemas: %w", err)
	}
	if len(existing) > 0 {
		return nil
	}

	schema, err := store.CreateSchema(ctx, orgID, attestation.Schema{
		VCT:                "nl.kvk.registration",
		DisplayName:        "KVK registration",
		CredentialConfigID: "KvkRegistrationSdJwt",
		SubjectType:        attestation.SubjectOrganization,
		Display: []attestation.LocalizedName{
			{Lang: "en", Name: "KVK registration"},
			{Lang: "nl", Name: "KVK-inschrijving"},
		},
		Attributes: []attestation.AttributeDef{
			{Key: "legalName", Label: "Legal name", Type: "string", Required: true, Display: []attestation.LocalizedLabel{
				{Lang: "en", Label: "Legal name"}, {Lang: "nl", Label: "Statutaire naam"},
			}},
			{Key: "kvkNumber", Label: "KVK number", Type: "string", Required: true, Display: []attestation.LocalizedLabel{
				{Lang: "en", Label: "KVK number"}, {Lang: "nl", Label: "KVK-nummer"},
			}},
			{Key: "euid", Label: "EUID", Type: "string", Display: []attestation.LocalizedLabel{
				{Lang: "en", Label: "EUID"}, {Lang: "nl", Label: "EUID"},
			}},
		},
	})
	if err != nil {
		return fmt.Errorf("seed: create kvk registration schema: %w", err)
	}
	if _, err := store.CreateTemplate(ctx, orgID, attestation.Template{
		SchemaID: schema.ID,
		Name:     "KVK registration",
	}); err != nil {
		return fmt.Errorf("seed: create kvk registration template: %w", err)
	}

	slog.Info("seeded KVK registration schema + template")
	return nil
}

// nijmegenApvSchema is the APV standplaatsvergunning (market-stall permit)
// Gemeente Nijmegen issues to another business wallet — an organization-subject
// credential, the first schema owned by a public-sector tenant rather than Yivi
// or the KVK register (issue #245). The attribute set mirrors that issue's
// schema table; the schema/store carry no per-attribute selective-disclosure
// flag today, so every claim is disclosable, matching every other schema.
var nijmegenApvSchema = attestation.Schema{
	VCT:                "nl.nijmegen.apv.standplaatsvergunning",
	DisplayName:        "APV standplaatsvergunning",
	CredentialConfigID: "NijmegenApvStandplaatsvergunningSdJwt",
	SubjectType:        attestation.SubjectOrganization,
	Display: []attestation.LocalizedName{
		{Lang: "en", Name: "Market stall permit (APV)"},
		{Lang: "nl", Name: "APV standplaatsvergunning"},
	},
	Attributes: []attestation.AttributeDef{
		{Key: "vergunningnummer", Label: "Permit number", Type: attestation.AttributeTypeString, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Permit number"}, {Lang: "nl", Label: "Vergunningnummer"},
		}},
		{Key: "vergunninghouder_kvk", Label: "Permit holder KVK number", Type: attestation.AttributeTypeString, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Permit holder KVK number"}, {Lang: "nl", Label: "KVK-nummer vergunninghouder"},
		}},
		{Key: "vergunninghouder_naam", Label: "Permit holder name", Type: attestation.AttributeTypeString, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Permit holder name"}, {Lang: "nl", Label: "Naam vergunninghouder"},
		}},
		{Key: "markt", Label: "Market", Type: attestation.AttributeTypeString, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Market"}, {Lang: "nl", Label: "Markt"},
		}},
		{Key: "standplaats", Label: "Stall", Type: attestation.AttributeTypeString, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Stall"}, {Lang: "nl", Label: "Standplaats"},
		}},
		// dagen is a comma-separated day list (e.g. "ma,wo,za"): AttributeDef has no
		// array type, only the SupportedAttributeTypes scalars.
		{Key: "dagen", Label: "Days", Type: attestation.AttributeTypeString, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Days"}, {Lang: "nl", Label: "Dagen"},
		}},
		{Key: "branche", Label: "Trade", Type: attestation.AttributeTypeString, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Trade"}, {Lang: "nl", Label: "Branche"},
		}},
		{Key: "geldig_van", Label: "Valid from", Type: attestation.AttributeTypeDate, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Valid from"}, {Lang: "nl", Label: "Geldig van"},
		}},
		{Key: "geldig_tot", Label: "Valid until", Type: attestation.AttributeTypeDate, Required: true, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Valid until"}, {Lang: "nl", Label: "Geldig tot"},
		}},
		{Key: "voorschriften_url", Label: "Conditions URL", Type: attestation.AttributeTypeString, Display: []attestation.LocalizedLabel{
			{Lang: "en", Label: "Conditions URL"}, {Lang: "nl", Label: "Voorschriften"},
		}},
	},
}

// nijmegenLogoPNG is Gemeente Nijmegen's mark (assets/README.md).
//
//go:embed assets/nijmegen-logo.png
var nijmegenLogoPNG []byte

// nijmegenRed is nijmegen.nl's brand red, its web manifest's theme colour.
const nijmegenRed = "#A80A2D"

// nijmegenTheme is nijmegen.nl's red (the web manifest's theme colour, and the
// site's darker shade for the chrome), so the dev demo's municipality is told
// apart from the court and the office at a glance, logo in the org switcher
// included. Dev seed only: on staging the partner sets its own theme.
var nijmegenTheme = &demoTheme{
	settings: themesettings.SettingsInput{
		PrimaryColor: nijmegenRed, AccentColor: "#830823", TextColor: "#2B1A1E", SurfaceColor: "#FBF6F7",
		BorderColor: "#E8D5DA", LinkColor: nijmegenRed, SidebarColor: "#830823", TopbarColor: nijmegenRed,
		FontFamily: fontSystemUI,
	},
	logo: nijmegenLogoPNG,
}

// nijmegenApvTemplateName names the template over nijmegenApvSchema, matching
// the template name issue #245's scenario runs the issue wizard with.
const nijmegenApvTemplateName = "APV standplaatsvergunning"

// seedNijmegenAttestation gives the Gemeente Nijmegen tenant the APV
// standplaatsvergunning schema + template (issue #245). Idempotent: skips when
// the org already has that schema. The guard is per VCT because the bewind
// demo adds a schema of its own to the same tenant, in either order.
func seedNijmegenAttestation(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	store := attestation.NewStore(pool, audit.NewDBRecorder())
	if err := ensureSchemaTemplate(ctx, store, orgID, nijmegenApvSchema, attestation.Template{Name: nijmegenApvTemplateName}); err != nil {
		return err
	}

	slog.Info("seeded Nijmegen APV standplaatsvergunning schema + template")
	return nil
}

// nijmegenApvVerificationTemplate is the presentation request a Nijmegen
// handhaver runs at a market stall (issue #245, flow B): the permit's identifying
// and location claims, enough to compare with the stall in front of them and to
// find the permit in Nijmegen's own issuance ledger. The conditions URL is not
// asked for: a check needs no more than that (data minimisation).
var nijmegenApvVerificationTemplate = verification.Template{
	Name:    nijmegenApvTemplateName,
	VCT:     nijmegenApvSchema.VCT,
	Claims:  []string{"vergunningnummer", "vergunninghouder_kvk", "vergunninghouder_naam", "markt", "standplaats", "dagen", "geldig_van", "geldig_tot"},
	Purpose: "Controle standplaatsvergunning op de markt",
}

// seedNijmegenVerification gives the Gemeente Nijmegen tenant its APV
// verification template (issue #245). Idempotent: skips when the org already
// has a template by that name, like ensureRequestTemplate, so a template an
// admin added since does not stop the seed.
func seedNijmegenVerification(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	store := verification.NewStore(pool, audit.NewDBRecorder())

	existing, err := store.ListTemplates(ctx, orgID)
	if err != nil {
		return fmt.Errorf("seed: list nijmegen verification templates: %w", err)
	}
	if slices.ContainsFunc(existing, func(t verification.Template) bool { return t.Name == nijmegenApvVerificationTemplate.Name }) {
		return nil
	}
	if _, err := store.CreateTemplate(ctx, orgID, nijmegenApvVerificationTemplate); err != nil {
		return fmt.Errorf("seed: create nijmegen verification template: %w", err)
	}

	slog.Info("seeded Nijmegen APV verification template")
	return nil
}

// seedHeldAttestations gives the demo org one held credential — its KVK
// registration attestation, the first credential a bootstrapped wallet holds
// (Art 5(1)(a)) — so the Held tab is populated out of the box. Idempotent: only
// inserts when the org holds nothing yet.
func seedHeldAttestations(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	const insert = `INSERT INTO held_attestations (organization_id, credential_ref, vct, issuer, source)
		SELECT $1, 'demo-kvk-registration', 'nl.kvk.registration', 'KVK', 'bootstrap'
		WHERE NOT EXISTS (SELECT 1 FROM held_attestations WHERE organization_id = $1)`
	if _, err := pool.Exec(ctx, insert, orgID); err != nil {
		return fmt.Errorf("seed: held attestations: %w", err)
	}
	return nil
}

func hasInvitedEvents(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) (bool, error) {
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_events WHERE organization_id = $1 AND action = $2`,
		orgID, audit.MembershipInvited).Scan(&n); err != nil {
		return false, fmt.Errorf("seed: count invited events: %w", err)
	}
	return n > 0, nil
}

// spreadAuditTimestamps backdates the org's audit events across the last two
// weeks so the log reads like real history rather than one bulk import. setseed
// keeps random() deterministic; it must share the transaction with the update.
func spreadAuditTimestamps(ctx context.Context, pool *pgxpool.Pool, orgID uuid.UUID) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("seed: spread timestamps: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT setseed(0.4242)`); err != nil {
		return fmt.Errorf("seed: setseed: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE audit_events SET occurred_at = now() - (random() * interval '14 days') WHERE organization_id = $1`,
		orgID); err != nil {
		return fmt.Errorf("seed: spread timestamps: %w", err)
	}
	return tx.Commit(ctx)
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// optionalDate parses a "2006-01-02" birth date into a nullable date. An empty or
// unparseable value seeds NULL rather than failing the whole seed run.
func optionalDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

// slugify reduces a name to lowercase ASCII letters so it is safe in an email
// local-part (faker names may carry apostrophes, hyphens or accents).
func slugify(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
