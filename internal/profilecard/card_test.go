package profilecard

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestPNG(t *testing.T) {
	a := Data{Name: "Алексей Смирнов", Username: "demo_user", Subs: []Subscription{{Name: "Клык", Until: "Действует до 15.01.2027", Remaining: "17 дн."}, {Name: "Новогодний", Until: "Действует до 31.12.2026", Remaining: "2 дн.", Urgent: true}, {Name: "Прайд", Until: "Без срока действия", Remaining: "БЕССРОЧНО"}}}
	p, e := PNG(a)
	if e != nil {
		t.Fatal(e)
	}
	img, e := png.Decode(bytes.NewReader(p))
	if e != nil {
		t.Fatal(e)
	}
	if img.Bounds().Dx() != 1000 || img.Bounds().Dy() != 678 {
		t.Fatalf("bad dimensions %v", img.Bounds())
	}
	a.Name = "Другой клиент"
	q, e := PNG(a)
	if e != nil || bytes.Equal(p, q) {
		t.Fatal("card is not personalized")
	}
	if len(p) > 2<<20 {
		t.Fatal("oversized PNG")
	}
	if path := os.Getenv("PUMBA_CARD_PREVIEW"); path != "" {
		if e := os.WriteFile(path, p, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
