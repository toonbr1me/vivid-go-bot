package web

import (
	"net/http"
	"strings"
)

func (s *Server) adminRefunds(w http.ResponseWriter, r *http.Request) {
	a, ok := s.requirePermission(w, r, "refund.manage")
	if !ok {
		return
	}
	if r.Method == http.MethodPost {
		orderID := strings.TrimSpace(r.PostFormValue("order"))
		status := r.PostFormValue("status")
		err := s.db.UpdateRefundCase(r.Context(), telegramIDOf(a), orderID, strings.TrimSpace(r.PostFormValue("reason")), status, strings.TrimSpace(r.PostFormValue("reference")))
		if err != nil {
			s.renderError(w, r, 409, "Возврат не сохранён", err.Error())
			return
		}
		// При завершённом возврате отзываем доступ в панели.
		// Ошибка отзыва не откатывает возврат — админ сможет повторить вручную.
		if status == "completed" {
			if revErr := s.pay.RevokeAccessForRefund(r.Context(), orderID); revErr != nil {
				s.log.Warn("не удалось отозвать доступ при возврате", "order", orderID, "err", revErr)
			}
		}
		s.flashRedirect(w, r, "/admin/refunds", "ok", "Решение по возврату сохранено.")
		return
	}
	cases, err := s.db.RefundCases(r.Context())
	if err != nil {
		s.operationError(w, r, err)
		return
	}
	s.renderPage(w, r, "admin_refunds.html", 200, pageMeta{Title: "Возвраты"}, cases)
}
