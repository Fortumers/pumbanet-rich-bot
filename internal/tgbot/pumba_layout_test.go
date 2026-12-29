package tgbot

import (
	"subsbot/internal/tgate"
	"testing"
)

func TestCompactConditionalRows(t *testing.T) {
	buy := tgate.Button{Text: "Tariffs", CallbackData: "b"}
	about := tgate.Button{Text: "About", CallbackData: "a"}
	docs := tgate.Button{Text: "Documents", CallbackData: "k:docs"}
	support := tgate.Button{Text: "Support", URL: "https://t.me/PumbaHelp"}
	rows := appendVisibleMenuRow(nil, []tgate.Button{buy}, false)
	rows = appendVisibleMenuRow(rows, []tgate.Button{about}, true)
	rows = appendVisibleMenuRow(rows, []tgate.Button{docs, support}, false)
	if len(rows) != 2 || len(rows[0]) != 2 || rows[0][0].CallbackData != "b" || rows[0][1].CallbackData != "a" || len(rows[1]) != 2 {
		t.Fatalf("unbalanced no-trial menu: %+v", rows)
	}
	trial := tgate.Button{Text: "Trial", CallbackData: "f"}
	rows = appendVisibleMenuRow(nil, []tgate.Button{buy}, false)
	rows = appendVisibleMenuRow(rows, []tgate.Button{trial, about}, false)
	if len(rows) != 2 || len(rows[0]) != 1 || len(rows[1]) != 2 {
		t.Fatalf("available trial changed: %+v", rows)
	}
	native := tgate.Button{Text: "Promo", WebApp: &tgate.WebApp{URL: "https://example.test/"}}
	rows = appendVisibleMenuRow(nil, []tgate.Button{buy}, false)
	rows = appendVisibleMenuRow(rows, []tgate.Button{native}, true)
	if len(rows) != 2 {
		t.Fatalf("native action was unexpectedly moved: %+v", rows)
	}
}

func TestDisplayMenuBrandDoesNotChangeLinks(t *testing.T) {
	got := displayMenuBrand("<b>Pumba.NET | Account</b>\nhttps://pumba.net/path\n<a href=\"https://pumba.net/path\">Support</a>\nPUMBA.NET!")
	want := "<b>Pumba\u2024NET | Account</b>\nhttps://pumba.net/path\n<a href=\"https://pumba.net/path\">Support</a>\nPUMBA\u2024NET!"
	if got != want {
		t.Fatalf("brand display: got %q; want %q", got, want)
	}
}
