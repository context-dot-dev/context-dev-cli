package cli

import (
	"math"
	"strings"
)

const (
	logoWidth, logoHeight = 28, 20 // Two vertical pixels share one terminal cell.
	sweepFrames           = 63     // One pass of light across the logo.
)

// Banner colors from docs/assets/context-dev-cli.png, dark to light. Wide
// steps between neighbors keep the dither visible.
var (
	logoTrueColor = []string{"2;29;60;186", "2;54;98;227", "2;128;170;248", "2;255;255;255"}
	logo256       = []string{"5;26", "5;27", "5;111", "5;231"}
	bayer         = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
)

// inLogo is the brand SVG, a rounded square with a round cutout plus a circle,
// snapped to whole pixels so the cutout stays round and its lower edge closed.
func inLogo(x, y float64) bool {
	if math.Hypot(x-5.5, y-13.5) <= 5.6 {
		return true
	}
	if x < 9 || y > 19 || math.Hypot(x-15, y-12.5) <= 5.5 {
		return false
	}
	corner := (x < 10 || x > 27) && (y < 1 || y > 18)
	return !corner
}

// logoRows draws one frame as half blocks. The logo dissolves in over the
// first frames, then light sweeps across it.
func logoRows(frame int, colors []string) []string {
	var px [logoHeight][logoWidth]int
	sweep := float64(frame%sweepFrames)*0.035 - 0.4
	for y := range px {
		for x := range px[y] {
			px[y][x] = -1
			threshold := (bayer[y%4][x%4] + .5) / 16
			if !inLogo(float64(x)+.5, float64(y)+.5) || float64(frame)/8 < threshold {
				continue
			}
			across := (float64(x)/logoWidth + float64(y)/logoHeight) / 2
			light := math.Exp(-math.Pow((across-sweep)/0.13, 2))
			px[y][x] = max(0, min(int(2.35-2.5*across+1.5*light+threshold), len(colors)-1))
		}
	}
	rows := make([]string, logoHeight/2)
	for y := range rows {
		var b strings.Builder
		for x := range logoWidth {
			top, bottom := px[2*y][x], px[2*y+1][x]
			switch {
			case top < 0 && bottom < 0:
				b.WriteString("\x1b[0m ")
			case bottom < 0:
				b.WriteString("\x1b[0;38;" + colors[top] + "m▀")
			case top < 0:
				b.WriteString("\x1b[0;38;" + colors[bottom] + "m▄")
			default:
				b.WriteString("\x1b[0;38;" + colors[top] + ";48;" + colors[bottom] + "m▀")
			}
		}
		rows[y] = b.String() + "\x1b[0m"
	}
	return rows
}
