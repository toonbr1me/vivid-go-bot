package web

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/toonbr1me/vivid-go-bot/internal/storage"
)

type adminFunnelStep struct {
	Key        string
	Title      string
	Source     string
	Count      int64
	Conversion string
}

type adminWinbackStep struct {
	Step       int
	Sent       int
	Returned   int
	Conversion string
}

type adminFunnelData struct {
	Period       storage.StatsPeriod
	Periods      []storage.StatsPeriod
	Steps        []adminFunnelStep
	Winback      []adminWinbackStep
	Error        bool
	WinbackError bool
}

func funnelPeriods() []storage.StatsPeriod {
	return []storage.StatsPeriod{
		{Key: "7d", Label: "7 дней", Days: 7},
		{Key: "30d", Label: "30 дней", Days: 30},
		{Key: "90d", Label: "90 дней", Days: 90},
	}
}

func parseFunnelPeriod(key string) storage.StatsPeriod {
	for _, period := range funnelPeriods() {
		if period.Key == key {
			return period
		}
	}
	return funnelPeriods()[0]
}

// adminFunnelPage — воронка продаж подписки по событиям существующих таблиц.
func (s *Server) adminFunnelPage(w http.ResponseWriter, r *http.Request) {
	session, ok := s.adminAccess(w, r)
	if !ok {
		return
	}
	if !session.Can("stats.view") {
		s.renderError(w, r, http.StatusForbidden, "Нет доступа", "Воронка доступна сотрудникам с правом просмотра статистики.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	period := parseFunnelPeriod(r.URL.Query().Get("period"))
	data := adminFunnelData{Period: period, Periods: funnelPeriods()}
	stats, err := s.db.SalesFunnel(ctx, period.Days)
	if err != nil {
		s.log.Error("админка: воронка продаж", "err", err)
		data.Error = true
		s.renderPage(w, r, "admin_funnel.html", http.StatusInternalServerError, pageMeta{Title: "Воронка продаж"}, data)
		return
	}
	data.Steps = buildAdminFunnelSteps(stats)
	winback, err := s.db.WinbackStats(ctx)
	if err != nil {
		s.log.Error("админка: возвраты winback", "err", err)
		data.WinbackError = true
	} else {
		data.Winback = buildAdminWinbackSteps(winback)
	}
	s.renderPage(w, r, "admin_funnel.html", http.StatusOK, pageMeta{Title: "Воронка продаж"}, data)
}

func buildAdminWinbackSteps(stats []storage.WinbackStepStats) []adminWinbackStep {
	steps := make([]adminWinbackStep, 0, len(stats))
	for _, stat := range stats {
		steps = append(steps, adminWinbackStep{
			Step: stat.Step, Sent: stat.Sent, Returned: stat.Returned,
			Conversion: funnelConversion(int64(stat.Returned), int64(stat.Sent)),
		})
	}
	return steps
}

func buildAdminFunnelSteps(stats storage.SalesFunnelStats) []adminFunnelStep {
	steps := []adminFunnelStep{
		{Key: "registered", Title: "Старт бота / регистрация", Source: "accounts.created_at", Count: stats.Registered},
		{Key: "viewed", Title: "Просмотр подписки и тарифов", Source: "customer_journey: subscription_viewed", Count: stats.Viewed},
		{Key: "ordered", Title: "Создан заказ на подписку", Source: "orders.created_at", Count: stats.Ordered},
		{Key: "paid", Title: "Оплачена подписка", Source: "orders.paid_at", Count: stats.Paid},
		{Key: "renewed", Title: "Повторная оплата / продление", Source: "orders: вторая и далее оплата", Count: stats.Renewed},
	}
	for i := 1; i < len(steps); i++ {
		steps[i].Conversion = funnelConversion(steps[i].Count, steps[i-1].Count)
	}
	return steps
}

func funnelConversion(current, previous int64) string {
	if previous <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", float64(current)*100/float64(previous))
}
