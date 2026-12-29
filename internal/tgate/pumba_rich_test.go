package tgate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPumbaRichMenuPreservesActions(t *testing.T) {
	kb := &Keyboard{InlineKeyboard: [][]Button{
		{{Text: "A & B", CallbackData: "tn:42", Style: "primary"}, {Text: "Support", URL: "https://t.me/PumbaHelp"}},
		{{Text: "Promo", WebApp: &WebApp{URL: "https://example.test/"}}, {Text: "Copy", CopyText: &CopyText{Text: "https://example.test/sub"}}},
		{{Text: "Back", CallbackData: "m"}},
	}}
	body, native, ok := richMenu("<b>Account</b>\nWelcome", kb)
	if !ok || !strings.Contains(body, `<aside><b>Account</b><br>Welcome</aside>`) || !strings.Contains(body, `data="tn:42" style="primary">A &amp; B`) || !strings.Contains(body, `url="https://t.me/PumbaHelp"`) || !strings.Contains(body, `data="m"`) {
		t.Fatalf("bad rich payload: %s", body)
	}
	if strings.Count(body, `<tg-button-row align="center">`) != 2 || strings.Contains(body, `align="left"`) {
		t.Fatalf("rows are not centered: %s", body)
	}
	if len(native.InlineKeyboard) != 1 || len(native.InlineKeyboard[0]) != 2 || native.InlineKeyboard[0][0].WebApp == nil || native.InlineKeyboard[0][1].CopyText == nil {
		t.Fatalf("special native buttons lost: %+v", native)
	}
	if strings.Contains(body, "example.test") {
		t.Fatal("special action improperly converted")
	}
}
func TestPumbaRichEditFallback(t *testing.T) {
	t.Setenv("PUMBANET_RICH_MENU", "1")
	for _, code := range []int{200, 400, 403, 429} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			calls := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if !strings.HasSuffix(r.URL.Path, "/editMessageText") {
					t.Errorf("unexpected method %s", r.URL.Path)
				}
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				if calls == 1 {
					if body["rich_message"] == nil || body["text"] != nil {
						t.Error("rich payload missing")
					}
					if code != 200 {
						json.NewEncoder(w).Encode(map[string]any{"ok": false, "error_code": code, "description": "gateway refusal"})
						return
					}
				} else {
					if body["text"] == nil || body["reply_markup"] == nil || body["rich_message"] != nil {
						t.Error("native fallback missing")
					}
				}
				json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
			}))
			defer s.Close()
			c := NewClient(s.URL, "fake-token", nil)
			kb := &Keyboard{InlineKeyboard: [][]Button{{{Text: "Plan", CallbackData: "tn:42"}}}}
			err := c.CompactMenuEdit(context.Background(), 7, 9, "Plan", kb)
			if code == 429 {
				if err == nil || calls != 1 {
					t.Fatalf("rate limit must not retry: %v %d", err, calls)
				}
				return
			}
			want := 1
			if code != 200 {
				want = 2
			}
			if err != nil || calls != want {
				t.Fatalf("err=%v calls=%d want=%d", err, calls, want)
			}
		})
	}
}
func TestPumbaRichOptOut(t *testing.T) {
	t.Setenv("PUMBANET_RICH_MENU", "0")
	c := NewClient("http://127.0.0.1:1", "fake", nil)
	used, err := c.EditRichMenu(context.Background(), 1, 1, "test", &Keyboard{InlineKeyboard: [][]Button{{{Text: "A", CallbackData: "m"}}}})
	if used || err != nil {
		t.Fatalf("opt-out called API: %v %v", used, err)
	}
}
