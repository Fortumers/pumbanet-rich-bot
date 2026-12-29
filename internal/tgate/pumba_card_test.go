package tgate

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRichCardMultipart(t *testing.T) {
	t.Setenv("PUMBANET_RICH_MENU", "1")
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if !strings.HasSuffix(r.URL.Path, "/editMessageText") {
			t.Error("wrong method")
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		if r.FormValue("chat_id") != "7" || r.FormValue("message_id") != "9" {
			t.Error("wrong destination")
		}
		var rich map[string]any
		if e := json.Unmarshal([]byte(r.FormValue("rich_message")), &rich); e != nil {
			t.Error(e)
		}
		html, _ := rich["html"].(string)
		if !strings.Contains(html, `tg://photo?id=profile`) || !strings.Contains(html, `data="m"`) {
			t.Error("photo or button missing")
		}
		if !strings.Contains(r.FormValue("rich_message"), "attach://profile_png") {
			t.Error("attachment reference missing")
		}
		f, _, e := r.FormFile("profile_png")
		if e != nil {
			t.Error(e)
		} else {
			data, _ := io.ReadAll(f)
			f.Close()
			if string(data) != "test-png" {
				t.Error("image not transferred")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true,"result":true}`)
	}))
	defer server.Close()
	c := NewClient(server.URL, "fake-token", nil)
	ok, e := c.EditRichCard(context.Background(), 7, 9, "Home", &Keyboard{InlineKeyboard: [][]Button{{{Text: "Back", CallbackData: "m"}}}}, []byte("test-png"))
	if !ok || e != nil || calls != 1 {
		t.Fatalf("result %v %v %d", ok, e, calls)
	}
}
func TestPrivateProfileScope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true,"result":{"id":8,"type":"private","username":"other"}}`)
	}))
	defer server.Close()
	c := NewClient(server.URL, "fake-token", nil)
	if _, err := c.PrivateProfile(context.Background(), 7); err == nil {
		t.Fatal("accepted a different user's identity")
	}
}
