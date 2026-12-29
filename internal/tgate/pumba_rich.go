// Pumba.NET customization: compact Rich Messages for interactive menu pages.
// The panel's existing Bot API permission and all original callback routes stay intact.
package tgate

import (
	"context"
	"errors"
	"html"
	"os"
	"strings"
)

// RichMenuEnabled is an opt-out for operators with older Telegram gateways.
func RichMenuEnabled() bool {
	return os.Getenv("PUMBANET_RICH_MENU") != "0"
}

// richMenu constructs only the documented rich button types we need.
// Copy-text and WebApp buttons remain ordinary reply_markup so the panel's
// original URL/security validation and their specialized behavior still apply.
func richMenu(text string, kb *Keyboard) (string, *Keyboard, bool) {
	if kb == nil || len(kb.InlineKeyboard) == 0 || strings.TrimSpace(text) == "" {
		return "", nil, false
	}
	var out strings.Builder
	// Telegram's ordinary paragraph has no horizontal alignment. The
	// documented pullquote block centers and wraps inline rich text without
	// spacing hacks and preserves links and bold formatting.
	out.WriteString("<aside>")
	out.WriteString(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "<br>"))
	out.WriteString("</aside>")
	native := &Keyboard{InlineKeyboard: make([][]Button, 0)}
	count := 0
	for _, row := range kb.InlineKeyboard {
		var group strings.Builder
		var remainder []Button
		for _, btn := range row {
			if btn.Text == "" || btn.CopyText != nil || btn.WebApp != nil {
				remainder = append(remainder, btn)
				continue
			}
			typ, attr := "", ""
			switch {
			case btn.CallbackData != "" && len(btn.CallbackData) <= 64 && btn.URL == "":
				typ, attr = "callback_data", ` data="`+html.EscapeString(btn.CallbackData)+`"`
			case btn.CallbackData == "" && SafeURL(btn.URL):
				typ, attr = "url", ` url="`+html.EscapeString(btn.URL)+`"`
			default:
				remainder = append(remainder, btn)
				continue
			}
			style := btn.Style
			if style == "" && (strings.HasPrefix(btn.CallbackData, "tn:") || strings.HasPrefix(btn.CallbackData, "t:")) {
				style = "primary"
			}
			if style == "primary" || style == "success" || style == "danger" || (style == "link" && typ == "callback_data") {
				attr += ` style="` + style + `"`
			}
			group.WriteString(`<tg-button type="` + typ + `"` + attr + `>` + html.EscapeString(btn.Text) + `</tg-button>`)
			count++
		}
		if group.Len() > 0 {
			out.WriteString(`<tg-button-row align="center">` + group.String() + `</tg-button-row>`)
		}
		if len(remainder) > 0 {
			native.InlineKeyboard = append(native.InlineKeyboard, remainder)
		}
	}
	if count == 0 {
		return "", nil, false
	}
	return out.String(), native, true
}

// EditRichMenu edits an existing menu through the documented editMessageText
// method. The method is permitted by Mikan's current bot proxy; an old gateway
// may reject the rich_message field. Preserve the existing normal buttons then.
func (c *Client) EditRichMenu(ctx context.Context, chat, msg int64, text string, kb *Keyboard) (bool, error) {
	if !RichMenuEnabled() {
		return false, nil
	}
	body, native, ok := richMenu(text, kb)
	if !ok {
		return false, nil
	}
	in := map[string]any{"chat_id": chat, "message_id": msg, "rich_message": map[string]string{"html": body}, "reply_markup": native}
	err := notModified(c.call(ctx, "editMessageText", in, nil))
	var ae *APIError
	if errors.As(err, &ae) && (ae.Code == 400 || ae.Code == 403 || ae.Code == 404) {
		return false, nil
	}
	return err == nil, err
}

// CompactMenuEdit restores the original native keyboard when rich edit isn't
// supported, with no change to callback data, tariff IDs or payment processing.
func (c *Client) CompactMenuEdit(ctx context.Context, chat, msg int64, text string, kb *Keyboard) error {
	used, err := c.EditRichMenu(ctx, chat, msg, text, kb)
	if err != nil || used {
		return err
	}
	return c.Edit(ctx, chat, msg, text, kb)
}
