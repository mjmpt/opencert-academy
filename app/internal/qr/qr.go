// Package qr draws QR codes (ISO/IEC 18004) as SVG without any dependency.
//
// Scope is what the site needs: byte mode, error correction level M,
// versions 1 to 15 (up to 412 bytes), the mask with the lowest penalty.
// It is used for the otpauth:// link on the two-step sign-in setup page.
package qr

import (
	"errors"
	"fmt"
	"strings"
)

// Code is a square grid of modules; true means dark.
type Code struct {
	Size    int
	Version int
	mod     [][]bool
	fn      [][]bool // function patterns (finder, timing, alignment, format, version)
}

// Dark reports whether the module at column x, row y is dark.
func (c *Code) Dark(x, y int) bool { return c.mod[y][x] }

// ErrTooLong is returned when the text does not fit in version 15-M.
var ErrTooLong = errors.New("qr: text too long")

// block layout for error correction level M, versions 1 to 15:
// ECC codewords per block, then (blocks, data codewords) for group 1 and group 2.
var levelM = [16][5]int{
	{},
	{10, 1, 16, 0, 0},
	{16, 1, 28, 0, 0},
	{26, 1, 44, 0, 0},
	{18, 2, 32, 0, 0},
	{24, 2, 43, 0, 0},
	{16, 4, 27, 0, 0},
	{18, 4, 31, 0, 0},
	{22, 2, 38, 2, 39},
	{22, 3, 36, 2, 37},
	{26, 4, 43, 1, 44},
	{30, 1, 50, 4, 51},
	{22, 6, 36, 2, 37},
	{22, 8, 37, 1, 38},
	{24, 4, 40, 5, 41},
	{24, 5, 41, 5, 42},
}

var alignPos = [16][]int{
	{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34},
	{6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50},
	{6, 30, 54}, {6, 32, 58}, {6, 34, 62}, {6, 26, 46, 66}, {6, 26, 48, 70},
}

func dataCodewords(v int) int {
	b := levelM[v]
	return b[1]*b[2] + b[3]*b[4]
}

func countBits(v int) int {
	if v <= 9 {
		return 8
	}
	return 16
}

// Encode builds the smallest code (version 1 to 15, level M) holding text.
func Encode(text string) (*Code, error) {
	data := []byte(text)
	v := 0
	for ver := 1; ver <= 15; ver++ {
		if 4+countBits(ver)+8*len(data) <= 8*dataCodewords(ver) {
			v = ver
			break
		}
	}
	if v == 0 {
		return nil, ErrTooLong
	}

	// Bit stream: byte mode, count, data, terminator, padding.
	var bits bitBuf
	bits.add(0b0100, 4)
	bits.add(uint32(len(data)), countBits(v)) // #nosec G115 -- len(data) <= 412, checked by the version loop above
	for _, b := range data {
		bits.add(uint32(b), 8)
	}
	capBits := 8 * dataCodewords(v)
	bits.add(0, min(4, capBits-bits.n))
	bits.add(0, (8-bits.n%8)%8)
	for pad := uint32(0xEC); bits.n < capBits; pad ^= 0xEC ^ 0x11 {
		bits.add(pad, 8)
	}

	c := newCode(v)
	c.drawFunctionPatterns()
	c.drawCodewords(interleave(v, bits.bytes()))

	best, bestPenalty := 0, -1
	for m := 0; m < 8; m++ {
		c.applyMask(m)
		c.drawFormat(m)
		if p := c.penalty(); bestPenalty < 0 || p < bestPenalty {
			best, bestPenalty = m, p
		}
		c.applyMask(m) // XOR again undoes it
	}
	c.applyMask(best)
	c.drawFormat(best)
	return c, nil
}

func newCode(v int) *Code {
	size := 17 + 4*v
	c := &Code{Size: size, Version: v}
	c.mod = make([][]bool, size)
	c.fn = make([][]bool, size)
	for i := range c.mod {
		c.mod[i] = make([]bool, size)
		c.fn[i] = make([]bool, size)
	}
	return c
}

func (c *Code) set(x, y int, dark bool) {
	c.mod[y][x] = dark
	c.fn[y][x] = true
}

func (c *Code) drawFunctionPatterns() {
	n := c.Size
	for i := 0; i < n; i++ {
		c.set(6, i, i%2 == 0)
		c.set(i, 6, i%2 == 0)
	}
	c.finder(3, 3)
	c.finder(n-4, 3)
	c.finder(3, n-4)
	pos := alignPos[c.Version]
	last := len(pos) - 1
	for i, py := range pos {
		for j, px := range pos {
			if (i == 0 && j == 0) || (i == 0 && j == last) || (i == last && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					c.set(px+dx, py+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	c.drawFormat(0) // reserves the format area; redrawn per mask
	if c.Version >= 7 {
		rem := c.Version
		for i := 0; i < 12; i++ {
			rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
		}
		vbits := c.Version<<12 | rem
		for i := 0; i < 18; i++ {
			dark := (vbits>>i)&1 == 1
			a, b := n-11+i%3, i/3
			c.set(a, b, dark)
			c.set(b, a, dark)
		}
	}
}

func (c *Code) finder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || y < 0 || x >= c.Size || y >= c.Size {
				continue
			}
			d := max(abs(dx), abs(dy))
			c.set(x, y, d != 2 && d != 4)
		}
	}
}

// drawFormat writes the 15 format bits (level M = 00) for a mask, both copies.
func (c *Code) drawFormat(mask int) {
	data := 0<<3 | mask
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	f := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (f>>i)&1 == 1 }
	n := c.Size
	for i := 0; i <= 5; i++ {
		c.set(8, i, bit(i))
	}
	c.set(8, 7, bit(6))
	c.set(8, 8, bit(7))
	c.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		c.set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		c.set(n-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		c.set(8, n-15+i, bit(i))
	}
	c.set(8, n-8, true) // the dark module
}

func (c *Code) drawCodewords(data []byte) {
	n := c.Size
	i := 0
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				y := vert
				if (right+1)&2 == 0 {
					y = n - 1 - vert
				}
				if !c.fn[y][x] && i < len(data)*8 {
					c.mod[y][x] = (data[i>>3]>>(7-i&7))&1 == 1
					i++
				}
			}
		}
	}
}

func (c *Code) applyMask(m int) {
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.fn[y][x] {
				continue
			}
			var inv bool
			switch m {
			case 0:
				inv = (x+y)%2 == 0
			case 1:
				inv = y%2 == 0
			case 2:
				inv = x%3 == 0
			case 3:
				inv = (x+y)%3 == 0
			case 4:
				inv = (x/3+y/2)%2 == 0
			case 5:
				inv = x*y%2+x*y%3 == 0
			case 6:
				inv = (x*y%2+x*y%3)%2 == 0
			case 7:
				inv = ((x+y)%2+x*y%3)%2 == 0
			}
			if inv {
				c.mod[y][x] = !c.mod[y][x]
			}
		}
	}
}

// penalty scores a masked code with the four rules of the standard.
func (c *Code) penalty() int {
	n := c.Size
	p := 0
	line := func(get func(i int) bool) {
		run := 1
		for i := 1; i < n; i++ {
			if get(i) == get(i-1) {
				run++
				if run == 5 {
					p += 3
				} else if run > 5 {
					p++
				}
			} else {
				run = 1
			}
		}
		// finder-like 1:1:3:1:1 with four light modules on one side
		pat := []bool{true, false, true, true, true, false, true}
		for i := 0; i+7 <= n; i++ {
			ok := true
			for k := 0; k < 7; k++ {
				if get(i+k) != pat[k] {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			lightBefore, lightAfter := true, true
			for k := 1; k <= 4; k++ {
				if i-k >= 0 && get(i-k) {
					lightBefore = false
				}
				if i+6+k < n && get(i+6+k) {
					lightAfter = false
				}
			}
			if lightBefore || lightAfter {
				p += 40
			}
		}
	}
	for y := 0; y < n; y++ {
		line(func(i int) bool { return c.mod[y][i] })
	}
	for x := 0; x < n; x++ {
		line(func(i int) bool { return c.mod[i][x] })
	}
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if c.mod[y][x] {
				dark++
			}
			if x+1 < n && y+1 < n {
				v := c.mod[y][x]
				if c.mod[y][x+1] == v && c.mod[y+1][x] == v && c.mod[y+1][x+1] == v {
					p += 3
				}
			}
		}
	}
	total := n * n
	k := (abs(dark*20-total*10) + total - 1) / total // steps of 5% away from 50%
	p += max(0, k-1) * 10
	return p
}

// interleave splits data into blocks, adds Reed-Solomon codewords and
// interleaves them as the standard requires.
func interleave(v int, data []byte) []byte {
	b := levelM[v]
	ecLen := b[0]
	gen := rsGenerator(ecLen)
	var blocks, ecs [][]byte
	off := 0
	for g := 0; g < 2; g++ {
		count, size := b[1+2*g], b[2+2*g]
		for i := 0; i < count; i++ {
			blk := data[off : off+size]
			off += size
			blocks = append(blocks, blk)
			ecs = append(ecs, rsRemainder(blk, gen))
		}
	}
	var out []byte
	maxLen := max(b[2], b[4])
	for i := 0; i < maxLen; i++ {
		for _, blk := range blocks {
			if i < len(blk) {
				out = append(out, blk[i])
			}
		}
	}
	for i := 0; i < ecLen; i++ {
		for _, e := range ecs {
			out = append(out, e[i])
		}
	}
	return out
}

// ---- GF(256) and Reed-Solomon ----

var gfExp, gfLog = func() ([512]byte, [256]byte) {
	var e [512]byte
	var l [256]byte
	x := 1
	for i := 0; i < 255; i++ {
		e[i] = byte(x)
		l[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		e[i] = e[i-255]
	}
	return e, l
}()

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

// rsGenerator returns the coefficients (highest degree first, leading 1
// dropped) of the product of (x - a^i) for i in 0..n-1.
func rsGenerator(n int) []byte {
	g := []byte{1}
	for i := 0; i < n; i++ {
		next := make([]byte, len(g)+1)
		for j, c := range g {
			next[j] ^= c
			next[j+1] ^= gfMul(c, gfExp[i])
		}
		g = next
	}
	return g[1:]
}

func rsRemainder(data, gen []byte) []byte {
	rem := make([]byte, len(gen))
	for _, d := range data {
		factor := d ^ rem[0]
		copy(rem, rem[1:])
		rem[len(rem)-1] = 0
		for i, g := range gen {
			rem[i] ^= gfMul(g, factor)
		}
	}
	return rem
}

// ---- bit buffer ----

type bitBuf struct {
	buf []byte
	n   int
}

func (b *bitBuf) add(v uint32, count int) {
	for i := count - 1; i >= 0; i-- {
		if b.n%8 == 0 {
			b.buf = append(b.buf, 0)
		}
		if (v>>i)&1 == 1 {
			b.buf[b.n/8] |= 0x80 >> (b.n % 8)
		}
		b.n++
	}
}

func (b *bitBuf) bytes() []byte { return b.buf }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// SVG renders the code with a four-module quiet zone. Colors are fixed
// (dark on white) because scanners need that contrast in both site themes.
// The output uses presentation attributes only, so it passes a strict CSP.
func (c *Code) SVG(label string) string {
	const quiet = 4
	w := c.Size + 2*quiet
	var path strings.Builder
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if !c.mod[y][x] {
				continue
			}
			// merge horizontal runs into one rectangle
			run := 1
			for x+run < c.Size && c.mod[y][x+run] {
				run++
			}
			fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", x+quiet, y+quiet, run, run)
			x += run - 1
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="200" height="200" role="img" aria-label="%s" shape-rendering="crispEdges" class="qr"><rect width="%d" height="%d" fill="#ffffff"/><path d="%s" fill="#000000"/></svg>`,
		w, w, escapeAttr(label), w, w, path.String())
}

func escapeAttr(s string) string {
	r := strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}
