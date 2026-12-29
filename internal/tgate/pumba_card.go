package tgate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"
)

// PrivateProfile checks the result refers to the current private conversation.
type PrivateProfile struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

func (c *Client) PrivateProfile(ctx context.Context, chat int64) (PrivateProfile, error) {
	var p PrivateProfile
	if chat <= 0 {
		return p, errors.New("not a private chat")
	}
	err := c.call(ctx, "getChat", map[string]any{"chat_id": chat}, &p)
	if err != nil {
		return PrivateProfile{}, err
	}
	if p.ID != chat || p.Type != "private" {
		return PrivateProfile{}, errors.New("not the requesting private chat")
	}
	return p, nil
}

// EditRichCard uploads directly to Telegram using Mikan's existing permitted
// editMessageText method. The file is not put on a website or stored in KV.
func (c *Client) EditRichCard(ctx context.Context, chat, msg int64, text string, kb *Keyboard, png []byte) (bool, error) {
	if !RichMenuEnabled() || len(png) == 0 || chat <= 0 || len(png) > 2<<20 {
		return false, nil
	}
	body, native, ok := richMenu(text, kb)
	if !ok {
		return false, nil
	}
	rich := map[string]any{
		"html":  `<img src="tg://photo?id=profile"/>` + body,
		"media": []map[string]any{{"id": "profile", "media": map[string]string{"type": "photo", "media": "attach://profile_png"}}},
	}
	richJSON, err := json.Marshal(rich)
	if err != nil {
		return false, err
	}
	keyboard, err := json.Marshal(native)
	if err != nil {
		return false, err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range map[string]string{"chat_id": strconv.FormatInt(chat, 10), "message_id": strconv.FormatInt(msg, 10), "rich_message": string(richJSON), "reply_markup": string(keyboard)} {
		if err := w.WriteField(k, v); err != nil {
			return false, err
		}
	}
	part, err := w.CreateFormFile("profile_png", "pumbanet-account.png")
	if err != nil {
		return false, err
	}
	if _, err = part.Write(png); err != nil {
		return false, err
	}
	if err = w.Close(); err != nil {
		return false, err
	}
	call, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(call, http.MethodPost, c.base+"/bot"+c.token+"/editMessageText", &buf)
	if err != nil {
		return false, errors.New("card request invalid")
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if p := priorityOf(ctx); p != "" {
		req.Header.Set("X-Mikan-Priority", p)
	}
	err = notModified(c.do(ctx, req, nil))
	var ae *APIError
	if errors.As(err, &ae) && (ae.Code == 400 || ae.Code == 403 || ae.Code == 404) {
		return false, nil
	}
	return err == nil, err
}

func (c *Client) CompactCardEdit(ctx context.Context, chat, msg int64, text string, kb *Keyboard, png []byte) error {
	used, err := c.EditRichCard(ctx, chat, msg, text, kb, png)
	if used || err != nil {
		return err
	}
	return c.CompactMenuEdit(ctx, chat, msg, text, kb)
}
