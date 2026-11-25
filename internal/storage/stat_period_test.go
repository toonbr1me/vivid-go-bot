package storage_test

import (
	"context"
	"testing"

	"github.com/toonbr1me/vivid-go-bot/internal/storage"
	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

func TestStatsPeriodSelection(t *testing.T) {
	for key, days := range map[string]int{"1d": 1, "7d": 7, "30d": 30, "90d": 90, "all": 0, "": 7, "invalid": 7} {
		if got := storage.ParseStatsPeriod(key); got.Days != days {
			t.Errorf("period %q: got %+v, want %d days", key, got, days)
		}
	}
}

func TestStatsHistoryPeriods(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	// Include website-only accounts and history older than the largest preset.
	for _, days := range []int{0, 3, 20, 60, 120} {
		_, err := db.Pool.Exec(ctx, `INSERT INTO accounts(created_at) VALUES(now()-make_interval(days=>$1));`, days)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Pool.Exec(ctx, `INSERT INTO funnel_daily(day,step,hits) VALUES(current_date-$1::int,'period_test',1)`, days)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ days, want int }{{1, 1}, {7, 2}, {30, 3}, {90, 4}, {0, 5}} {
		stats, err := db.Stats(ctx, tc.days)
		if err != nil || stats.Users != tc.want {
			t.Fatalf("%d days: %+v, %v; want %d accounts", tc.days, stats, err, tc.want)
		}
		funnel, err := db.FunnelSteps(ctx, tc.days)
		if err != nil || len(funnel) != 1 || funnel[0].Hits != int64(tc.want) {
			t.Fatalf("%d days: funnel %+v, %v", tc.days, funnel, err)
		}
		if _, err := db.CustomerExperience(ctx, tc.days); err != nil {
			t.Fatal(err)
		}
	}
}
