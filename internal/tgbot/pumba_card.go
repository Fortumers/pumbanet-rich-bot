package tgbot

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"subsbot/internal/db"
	"subsbot/internal/profilecard"
	"subsbot/internal/tgate"
)

// profileImage is generated from the same authorized list already used by the
// account menu. Never query users other than the requesting private chat.
func (b *Bot) profileImage(ctx context.Context, cfg Config, chat int64, list []db.User) []byte {
	if os.Getenv("PUMBANET_PROFILE_CARD") == "0" || chat <= 0 || b.d.Client == nil {
		return nil
	}
	if len(list) == 0 {
		acc, err := b.d.Backend.Context(ctx, chat)
		if err != nil {
			return nil
		}
		list = acc.Links
	}
	now := b.d.Now()
	en := strings.HasPrefix(strings.ToLower(cfg.Lang), "en")
	name := b.firstName(chat)
	username := ""
	// getChat is supported by Mikan's Bot API proxy. It provides current identity,
	// NOT the downloadable avatar bytes (getFile is not available in this proxy).
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	p, err := b.d.Client.PrivateProfile(pctx, chat)
	cancel()
	if err == nil {
		if x := strings.TrimSpace(p.FirstName + " " + p.LastName); x != "" {
			name = x
		}
		username = p.Username
	}
	if name == "" {
		name = "Клиент"
		if en {
			name = "Customer"
		}
	}
	data := profilecard.Data{Name: name, Username: username, English: en}
	for _, u := range list {
		if u.Status == "disabled" || u.Status == "expired" || u.ExpiresAt.Valid && u.ExpiresAt.Int64 <= now.Unix() {
			continue
		}
		name := b.tariffName(ctx, u.TariffID.Int64, u.TariffID.Valid)
		if name == "" {
			name = u.Name
		} else if u.Name != "" && u.Name != name {
			name += " · " + u.Name
		}
		if name == "" {
			name = "VPN"
		}
		s := profilecard.Subscription{Name: name, Until: "Без срока действия", Remaining: "БЕССРОЧНО"}
		if en {
			s.Until = "No expiration"
			s.Remaining = "UNLIMITED"
		}
		if u.ExpiresAt.Valid {
			expire := time.Unix(u.ExpiresAt.Int64, 0).UTC()
			days := (u.ExpiresAt.Int64 - now.Unix() + 86399) / 86400
			s.Until = "Действует до " + expire.Format("02.01.2006")
			s.Remaining = fmt.Sprintf("%d дн.", days)
			if en {
				s.Until = "Valid until " + expire.Format("02 Jan 2006")
				s.Remaining = fmt.Sprintf("%d days", days)
			}
			s.Urgent = days <= 3
		}
		data.Subs = append(data.Subs, s)
	}
	png, err := profilecard.PNG(data)
	if err != nil {
		return nil
	}
	return png
}

func (b *Bot) withProfileImage(ctx context.Context, cfg Config, chat int64, list []db.User, p menuPage) menuPage {
	if p.media != nil || p.qr != "" || p.kb == nil || !tgate.RichMenuEnabled() {
		return p
	}
	p.card = b.profileImage(ctx, cfg, chat, list)
	if len(p.card) > 0 {
		p.rich = true
	}
	return p
}
