package web

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

func TestAdminStatsPeriodsRender(t *testing.T) {
	for _, dir := range []string{t.TempDir(), filepath.Join("..", "..", "web", "themes", "berloga")} {
		r, err := newRenderer(&config.Settings{WebDir: dir})
		if err != nil {
			t.Fatal(err)
		}
		for _, period := range storage.StatsPeriods() {
			rec := httptest.NewRecorder()
			data := adminDashboard{Period: period, Periods: storage.StatsPeriods(), Experience: &storage.ExperienceStats{}}
			if err := r.render(rec, 200, "admin.html", pageData{Site: r.theme, Staff: adminSession{Owner: true}, Now: time.Now(), Data: data}); err != nil {
				t.Fatal(err)
			}
			body := rec.Body.String()
			if !strings.Contains(body, `href="/admin?period=`+period.Key+`" aria-current="true"`) || !strings.Contains(body, "Путь клиента · "+period.Label) {
				t.Fatalf("selected period %s missing for %s", period.Key, dir)
			}
		}
	}
}
