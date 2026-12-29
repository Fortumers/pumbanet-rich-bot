package profilecard

import (
	"bytes"
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/png"
	"strings"
	"unicode"
)

type Subscription struct {
	Name, Until, Remaining string
	Urgent                 bool
}
type Data struct {
	Name, Username string
	Subs           []Subscription
	English        bool
}

var regular, _ = opentype.Parse(goregular.TTF)
var bold, _ = opentype.Parse(gobold.TTF)
var ink = color.RGBA{235, 239, 247, 255}
var quiet = color.RGBA{155, 172, 196, 255}
var orange = color.RGBA{255, 175, 79, 255}
var green = color.RGBA{105, 232, 174, 255}
var red = color.RGBA{255, 141, 111, 255}

func rounded(im *image.RGBA, x, y, w, h, r int, c color.RGBA) {
	for py := max(y, 0); py < min(y+h, im.Bounds().Dy()); py++ {
		for px := max(x, 0); px < min(x+w, im.Bounds().Dx()); px++ {
			dx := max(max(x+r-px, px-(x+w-r-1)), 0)
			dy := max(max(y+r-py, py-(y+h-r-1)), 0)
			if dx*dx+dy*dy <= r*r {
				im.SetRGBA(px, py, c)
			}
		}
	}
}
func clean(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsPrint(r) && !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
func text(im *image.RGBA, s string, x, y, size, maxWidth int, c color.RGBA, heavy bool) {
	f := regular
	if heavy {
		f = bold
	}
	if f == nil {
		return
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return
	}
	defer face.Close()
	s = clean(s)
	var printable strings.Builder
	for _, r := range s {
		if _, ok := face.GlyphAdvance(r); ok {
			printable.WriteRune(r)
		}
	}
	s = printable.String()
	if font.MeasureString(face, s).Ceil() > maxWidth {
		runes := []rune(s)
		for len(runes) > 0 && font.MeasureString(face, string(runes)+"…").Ceil() > maxWidth {
			runes = runes[:len(runes)-1]
		}
		s = string(runes) + "…"
	}
	d := font.Drawer{Dst: im, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}
func initials(s string) string {
	var a []rune
	for _, p := range strings.Fields(clean(strings.TrimPrefix(s, "@"))) {
		for _, r := range p {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				a = append(a, unicode.ToUpper(r))
				break
			}
		}
		if len(a) == 2 {
			break
		}
	}
	if len(a) == 0 {
		return "P"
	}
	return string(a)
}

func PNG(d Data) ([]byte, error) {
	// Limit matches Mikan's max linked subscriptions (5). No remote images/files.
	if len(d.Subs) > 5 {
		d.Subs = d.Subs[:5]
	}
	const width = 1000
	height := 302 + 112*max(1, len(d.Subs)) + 40
	im := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			fall := max(0, 180-(x+y)/5)
			im.SetRGBA(x, y, color.RGBA{uint8(12 + fall/14), uint8(19 + fall/24), uint8(31 + fall/30), 255})
		}
	}
	rounded(im, 24, 24, 952, height-48, 30, color.RGBA{22, 33, 49, 255})
	rounded(im, 47, 45, 7, 48, 3, orange)
	text(im, "PUMBA.NET", 67, 81, 31, 420, orange, true)
	title := "ЛИЧНЫЙ КАБИНЕТ"
	active := "АКТИВНЫЕ ПОДПИСКИ"
	none := "Нет активных подписок"
	note := "Срок действия · время UTC"
	if d.English {
		title = "PERSONAL ACCOUNT"
		active = "ACTIVE SUBSCRIPTIONS"
		none = "No active subscriptions"
		note = "Expiration · UTC"
	}
	text(im, title, 638, 79, 21, 290, quiet, true)
	rounded(im, 54, 112, 126, 126, 63, color.RGBA{77, 53, 34, 255})
	rounded(im, 59, 117, 116, 116, 58, color.RGBA{234, 144, 61, 255})
	label := initials(d.Name)
	if len([]rune(label)) == 1 {
		text(im, label, 101, 194, 50, 78, color.RGBA{33, 27, 23, 255}, true)
	} else {
		text(im, label, 79, 194, 45, 95, color.RGBA{33, 27, 23, 255}, true)
	}
	text(im, d.Name, 209, 165, 44, 713, ink, true)
	if d.Username != "" {
		text(im, "@"+strings.TrimPrefix(d.Username, "@"), 212, 211, 27, 713, quiet, false)
	}
	text(im, fmt.Sprintf("%s  /  %02d", active, len(d.Subs)), 55, 280, 25, 890, green, true)
	if len(d.Subs) == 0 {
		rounded(im, 49, 302, 902, 91, 16, color.RGBA{30, 44, 63, 255})
		text(im, none, 73, 356, 28, 840, quiet, false)
	}
	for i, s := range d.Subs {
		y := 302 + i*112
		rounded(im, 49, y, 902, 94, 17, color.RGBA{31, 45, 65, 255})
		accent := green
		if s.Urgent {
			accent = red
		}
		rounded(im, 49, y+10, 5, 74, 2, accent)
		text(im, s.Name, 73, y+38, 30, 570, ink, true)
		text(im, s.Until, 73, y+73, 24, 570, quiet, false)
		text(im, s.Remaining, 650, y+59, 31, 275, accent, true)
	}
	text(im, note, 53, height-39, 19, 900, quiet, false)
	var buf bytes.Buffer
	err := png.Encode(&buf, im)
	return buf.Bytes(), err
}
