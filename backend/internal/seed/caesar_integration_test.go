//go:build integration

package seed

import (
	"context"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/testdb"
)

// ViaNova asks every employee for a VOG every three years, and a policy its
// admins changed since stays as they left it.
func TestSeedVianovaScreening(t *testing.T) {
	pool, _ := testdb.Fresh(t)
	ctx := context.Background()
	var org organization.Organization
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (name, slug, kvk_number, euid, digital_address)
		VALUES ($1, $1, $1, $1, $1 || '@qerds.localhost') RETURNING id`, vianovaSlug).Scan(&org.ID); err != nil {
		t.Fatalf("create org: %v", err)
	}
	orgs := organization.NewStore(pool, audit.NopRecorder{})

	if err := seedProofingOrg(ctx, pool, org.ID, vianovaProofing); err != nil {
		t.Fatalf("seedProofingOrg: %v", err)
	}
	got, err := orgs.GetScreeningSettings(ctx, org.ID)
	if err != nil {
		t.Fatalf("screening settings: %v", err)
	}
	if got.RequiredFor != organization.ScreeningRequiredForEmployees {
		t.Errorf("requiredFor = %q, want employees", got.RequiredFor)
	}
	if got.EmployeeRecheckIntervalMonths == nil || *got.EmployeeRecheckIntervalMonths != vianovaVogRecheckMonths {
		t.Errorf("employee recheck = %v, want %d", got.EmployeeRecheckIntervalMonths, vianovaVogRecheckMonths)
	}

	changed := organization.ScreeningSettingsInput{
		RequiredFor: organization.ScreeningRequiredForBoth, RequiredCodes: got.RequiredCodes,
		RecheckAnchor: got.RecheckAnchor, ReminderDaysBefore: got.ReminderDaysBefore,
		OverdueReminderIntervalDays: got.OverdueReminderIntervalDays, OverdueReminderMaxCount: got.OverdueReminderMaxCount,
		OverdueConsequence: got.OverdueConsequence,
	}
	if _, err := orgs.SaveScreeningSettings(ctx, org.ID, changed); err != nil {
		t.Fatalf("change screening settings: %v", err)
	}
	if err := seedProofingOrg(ctx, pool, org.ID, vianovaProofing); err != nil {
		t.Fatalf("seedProofingOrg again: %v", err)
	}
	again, err := orgs.GetScreeningSettings(ctx, org.ID)
	if err != nil {
		t.Fatalf("screening settings again: %v", err)
	}
	if again.RequiredFor != organization.ScreeningRequiredForBoth {
		t.Errorf("requiredFor after re-seed = %q, want the admins' both", again.RequiredFor)
	}
}
