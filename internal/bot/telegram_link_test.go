package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/toonbr1me/vivid-go-bot/internal/config"
	"github.com/toonbr1me/vivid-go-bot/internal/testdb"
)

func TestTelegramLinkConfirmation(t *testing.T) {
	db := testdb.Open(t)
	ctx := (&telegohandler.Context{}).WithContext(context.Background())
	api, err := telego.NewBot("123456789:"+strings.Repeat("a", 35), telego.WithAPICaller(&scriptedCaller{}))
	if err != nil {
		t.Fatal(err)
	}
	b := New(api, db, &config.Settings{BotStyle: "legacy"}, nil)
	web, err := db.UpsertGoogleSubject(ctx, "example-sub", "", "Example")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetRemnawaveUsername(ctx, web.ID, "original"); err != nil {
		t.Fatal(err)
	}
	code, err := db.CreateLinkCode(ctx, web.ID)
	if err != nil {
		t.Fatal(err)
	}
	msg := telego.Message{From: &telego.User{ID: 7}, Chat: telego.Chat{ID: 7, Type: "private"}, Text: "/start link_" + code}
	t.Run("deep link alone cannot bind", func(t *testing.T) {
		if err := b.handleStart(ctx, msg); err != nil {
			t.Fatal(err)
		}
		if id, err := db.PeekLinkCode(ctx, code); err != nil || id == nil {
			t.Fatal("deep link consumed invitation", err)
		}
	})
	tg, err := db.EnsureTelegramSubject(ctx, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateWebSession(ctx, "old-session", tg.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	t.Run("confirmed conflict creates one private staff review", func(t *testing.T) {
		code, err := db.CreateLinkCode(ctx, web.ID)
		if err != nil {
			t.Fatal(err)
		}
		msg.From = &telego.User{ID: 8}
		msg.Text = "/confirm_link " + code
		msg.Chat = telego.Chat{ID: -10, Type: "group"}
		if err := b.handleConfirmLink(ctx, msg); err != nil {
			t.Fatal(err)
		}
		if id, err := db.PeekLinkCode(ctx, code); err != nil || id == nil {
			t.Fatal("group accepted", err)
		}
		if _, err := db.RequestLinkReview(ctx, code, web.ID, tg.ID, 9); err == nil {
			t.Fatal("wrong Telegram accepted")
		}
		msg.Chat = telego.Chat{ID: 8, Type: "private"}
		for range 2 {
			if err := b.handleConfirmLink(ctx, msg); err != nil {
				t.Fatal(err)
			}
		}
		tickets, err := db.TicketsForSubject(ctx, tg.ID, 5)
		if err != nil || len(tickets) != 1 {
			t.Fatal("expected one review", tickets, err)
		}
		ticket := tickets[0]
		staff, err := db.StaffTicketHistory(ctx, ticket.ID)
		if err != nil || len(staff) != 2 || !staff[1].Internal || !strings.Contains(staff[1].Text, fmt.Sprintf("Google #%d", web.ID)) || strings.Contains(staff[1].Text, code) {
			t.Fatal("missing private reference", err)
		}
		public, err := db.TicketHistory(ctx, ticket.ID)
		if err != nil || len(public) != 1 || strings.Contains(public[0].Text, code) {
			t.Fatal("unexpected public history", err)
		}
		if id, err := db.PeekLinkCode(ctx, code); err != nil || id != nil {
			t.Fatal("code still live", err)
		}
		after, err := db.SubjectByID(ctx, web.ID)
		if err != nil || after.TelegramID != nil || after.RemnawaveUser == nil || *after.RemnawaveUser != "original" {
			t.Fatal("web identity changed", err)
		}
		owner, err := db.SubjectBySession(ctx, "old-session")
		if err != nil || owner.ID != tg.ID || owner.TelegramID == nil || *owner.TelegramID != 8 || owner.MergedInto != nil {
			t.Fatal("session or owner changed", err)
		}
	})
}
