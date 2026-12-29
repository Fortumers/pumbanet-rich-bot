package tgbot

import (
	"context"
	"regexp"
	"strings"

	"subsbot/internal/plus"
	"subsbot/internal/qr"
	"subsbot/internal/tgate"
)

type menuPage struct {
	text  string
	kb    *tgate.Keyboard
	media *plus.Media
	qr    string
	rich  bool
	card  []byte
}

func textPage(text string, kb *tgate.Keyboard) menuPage { return menuPage{text: text, kb: kb} }
func (p menuPage) send(ctx context.Context, c *tgate.Client, chat int64) (tgate.Message, error) {
	if p.qr != "" {
		data, err := qr.PNG(p.qr)
		if err != nil {
			return tgate.Message{}, err
		}
		return c.UploadPhoto(ctx, chat, data, p.kb)
	}
	if p.media != nil {
		return c.SendMedia(ctx, chat, p.media.Kind, p.media.Source, p.text, p.kb, false)
	}
	sent, err := c.Send(ctx, chat, p.text, p.kb, false)
	// The original native menu is already usable. Editing it into rich form
	// is optional, and failure never causes a duplicate message.
	if err == nil && p.rich && sent.MessageID != 0 {
		if len(p.card) > 0 {
			_ = c.CompactCardEdit(ctx, chat, sent.MessageID, p.text, p.kb, p.card)
		} else {
			_, _ = c.EditRichMenu(ctx, chat, sent.MessageID, p.text, p.kb)
		}
	}
	return sent, err
}

// A dot that looks like a full stop but is not a DNS separator prevents
// Telegram's automatic URL detection. Match a standalone brand only, never
// the host of an actual link or a URL attribute.
var menuBrand = regexp.MustCompile(`(?i)(^|[\s>])pumba\.net($|[\s<!?;,|:])`)

func displayMenuBrand(s string) string {
	return menuBrand.ReplaceAllStringFunc(s, func(match string) string {
		return strings.Replace(match, ".", "\u2024", 1)
	})
}
