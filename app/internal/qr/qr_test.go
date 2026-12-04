package qr

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Known Reed-Solomon vector from the standard's worked example (1-M "01234567").
func TestReedSolomonVector(t *testing.T) {
	data := []byte{0x10, 0x20, 0x0C, 0x56, 0x61, 0x80, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11}
	want := []byte{0xA5, 0x24, 0xD4, 0xC1, 0xED, 0x36, 0xC7, 0x87, 0x2C, 0x55}
	got := rsRemainder(data, rsGenerator(10))
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ecc = % X, want % X", got, want)
		}
	}
}

func TestVersionChoiceAndLimit(t *testing.T) {
	cases := map[int]int{1: 1, 14: 1, 15: 2, 100: 6, 200: 10, 412: 15}
	for n, v := range cases {
		c, err := Encode(strings.Repeat("a", n))
		if err != nil || c.Version != v || c.Size != 17+4*v {
			t.Errorf("len %d: version %v err %v, want %d", n, c, err, v)
		}
	}
	if _, err := Encode(strings.Repeat("a", 413)); err != ErrTooLong {
		t.Errorf("413 bytes: err = %v", err)
	}
}

func TestSVGIsSelfContained(t *testing.T) {
	c, _ := Encode("otpauth://totp/X:y?secret=ABC")
	s := c.SVG(`a "label" <x>`)
	if strings.Contains(s, "style") || strings.Contains(s, "<script") || !strings.Contains(s, "&quot;label&quot;") {
		t.Errorf("unexpected SVG: %.200s", s)
	}
}

// TestDecodeWithZbar round-trips codes through zbarimg when it is installed
// (apt install zbar-tools). Without it the test is skipped.
func TestDecodeWithZbar(t *testing.T) {
	zbar, err := exec.LookPath("zbarimg")
	if err != nil {
		t.Skip("zbarimg not installed")
	}
	texts := []string{
		"hello",
		"otpauth://totp/OpenCert%20Academy:ana@example.com?algorithm=SHA1&digits=6&issuer=OpenCert+Academy&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
		"otpauth://totp/OpenCert%20Academy:" + strings.Repeat("x", 200) + "@example.com?secret=GEZDGNBVGY3TQOJQ",
		strings.Repeat("0123456789", 30),
	}
	dir := t.TempDir()
	for i, txt := range texts {
		c, err := Encode(txt)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, "q"+string(rune('a'+i))+".png")
		writePNG(t, c, p)
		out, err := exec.Command(zbar, "-q", "--raw", p).Output() // #nosec G204 -- test only
		if err != nil {
			t.Fatalf("version %d: zbarimg failed: %v", c.Version, err)
		}
		if got := strings.TrimRight(string(out), "\n"); got != txt {
			t.Errorf("version %d: decoded %q, want %q", c.Version, got, txt)
		}
	}
}

func writePNG(t *testing.T, c *Code, path string) {
	const scale, quiet = 6, 4
	w := (c.Size + 2*quiet) * scale
	img := image.NewGray(image.Rect(0, 0, w, w))
	for y := 0; y < w; y++ {
		for x := 0; x < w; x++ {
			mx, my := x/scale-quiet, y/scale-quiet
			v := uint8(255)
			if mx >= 0 && my >= 0 && mx < c.Size && my < c.Size && c.Dark(mx, my) {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	f, err := os.Create(path) // #nosec G304 -- test temp dir
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
