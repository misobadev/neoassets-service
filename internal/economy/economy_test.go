package economy

import (
	"testing"

	"neoassets/internal/models"
	"neoassets/internal/progression"
)

func TestThreadsForUser(t *testing.T) {
	d := Default()
	// Level 1 base = 2 threads.
	if got := d.ThreadsForUser(models.RoleUser, models.DonorNone, 0); got != 2 {
		t.Errorf("free level 1 = %d, want 2", got)
	}
	// Additive donor bonus: 2 + 8 / 2 + 12.
	if got := d.ThreadsForUser(models.RoleUser, models.DonorSupporter, 0); got != 10 {
		t.Errorf("supporter level 1 = %d, want 10", got)
	}
	if got := d.ThreadsForUser(models.RoleUser, models.DonorMonthlySupporter, 0); got != 14 {
		t.Errorf("monthly supporter level 1 = %d, want 14", got)
	}
	// Level 25 base = 6 threads; supporter +8 -> 14.
	if got := d.ThreadsForUser(models.RoleUser, models.DonorSupporter, progression.XPForLevel(25)); got != 14 {
		t.Errorf("supporter level 25 = %d, want 14", got)
	}
	// Hard cap at the top rank (20) even with the donor bonus.
	if got := d.ThreadsForUser(models.RoleUser, models.DonorMonthlySupporter, progression.XPForLevel(100)); got != 20 {
		t.Errorf("monthly supporter level 100 = %d, want 20 (capped)", got)
	}
	// Admins are always maxed.
	if got := d.ThreadsForUser(models.RoleAdmin, models.DonorNone, 0); got != d.AdminThreads {
		t.Errorf("admin = %d, want %d", got, d.AdminThreads)
	}
}

func TestApplyXPBonus(t *testing.T) {
	cases := []struct{ base, pct, want int }{
		{100, 0, 100},
		{100, 25, 125},
		{100, 50, 150},
		{40, 25, 50},
		{10, 25, 13}, // 12.5 rounds to 13
		{5, 50, 8},   // 7.5 rounds to 8
	}
	for _, c := range cases {
		if got := ApplyXPBonus(c.base, c.pct); got != c.want {
			t.Errorf("ApplyXPBonus(%d, %d) = %d, want %d", c.base, c.pct, got, c.want)
		}
	}
}

func TestDonorBonusAndXP(t *testing.T) {
	d := Default()
	if d.DonorBonusThreads(models.DonorSupporter) != 8 || d.DonorBonusThreads(models.DonorMonthlySupporter) != 12 {
		t.Error("unexpected donor bonus threads")
	}
	if d.DonorXPBonusPct(models.DonorSupporter) != 25 || d.DonorXPBonusPct(models.DonorMonthlySupporter) != 50 {
		t.Error("unexpected donor XP bonus")
	}
	if d.DonorBonusThreads(models.DonorNone) != 0 || d.DonorXPBonusPct(models.DonorNone) != 0 {
		t.Error("none donor should grant nothing")
	}
}

func TestReviewerGetsMonthlySupporterBonus(t *testing.T) {
	d := Default()
	for _, donor := range []string{models.DonorNone, models.DonorSupporter, models.DonorMonthlySupporter} {
		if got := d.BonusThreads(models.RoleReviewer, donor); got != 12 {
			t.Errorf("reviewer %s bonus threads = %d, want 12 (larger bonus wins, no stacking)", donor, got)
		}
		if got := d.XPBonusPct(models.RoleReviewer, donor); got != 50 {
			t.Errorf("reviewer %s XP bonus = %d, want 50", donor, got)
		}
	}
	if got := d.BonusThreads(models.RoleUser, models.DonorSupporter); got != 8 {
		t.Errorf("user supporter bonus threads = %d, want 8", got)
	}
	if got := d.XPBonusPct(models.RoleUser, models.DonorNone); got != 0 {
		t.Errorf("user none XP bonus = %d, want 0", got)
	}
	// Explorer (6 base threads) reviewer without donation: 6 + 12.
	if got := d.ThreadsForUser(models.RoleReviewer, models.DonorNone, progression.XPForLevel(27)); got != 18 {
		t.Errorf("explorer reviewer threads = %d, want 18", got)
	}
	if got := d.ThreadsForUser(models.RoleReviewer, models.DonorMonthlySupporter, progression.XPForLevel(27)); got != 18 {
		t.Errorf("explorer reviewer monthly threads = %d, want 18", got)
	}
}

func TestOverrideKeepsDefaultsForUnsetValues(t *testing.T) {
	c := Default().Override(Config{GuestThreads: 3, Points: Points{NewGame: 250}, RPMPerThread: -1})
	if c.GuestThreads != 3 || c.Points.NewGame != 250 {
		t.Fatalf("overrides not applied: %+v", c)
	}
	if c.RPMPerThread != 60 || c.GuestRPMPerThread != 30 || c.AdminThreads != 20 || c.Points.TextMetadata != 10 || c.DonorGraceDays != 40 {
		t.Fatalf("defaults not kept: %+v", c)
	}
}
