package core

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/k2sebeom/balpyo/soml"
)

// opaquePNG는 알파 채널이 없는 w×h PNG다 — Go의 인코더는 불투명한 그림을 RGB(색 유형 2)로 쓴다.
func opaquePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if buf.Bytes()[25] != 2 {
		t.Fatalf("불투명 PNG의 색 유형 = %d, want 2", buf.Bytes()[25])
	}
	return buf.Bytes()
}

// paletteAlphaPNG는 투명 항목이 있는 팔레트 PNG다 — 알파가 tRNS 청크에 있다.
func paletteAlphaPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.RGBA{}, color.RGBA{A: 255}})
	img.SetColorIndex(1, 1, 1)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("tRNS")) {
		t.Fatal("팔레트 PNG에 tRNS가 없다")
	}
	return buf.Bytes()
}

const tintSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><circle cx="4" cy="4" r="4"/></svg>`

// 알파 없는 그림을 칠하면 그림 전체가 토큰 색의 사각형이 된다 — 두 타깃이 같은 사각형을 그리므로 에러가
// 아니라 경고이고, 진단은 무엇이 칠해지는지와 고칠 방법을 말한다. 알파가 있는 그림(RGBA · tRNS 팔레트 · SVG)과
// 칠하지 않는 그림에는 진단이 없다.
func TestResolveAssetsTintNeedsAlpha(t *testing.T) {
	fsys := fstest.MapFS{
		"assets/alpha.png":   {Data: pngBytes(t, 4, 4)},
		"assets/palette.png": {Data: paletteAlphaPNG(t)},
		"assets/opaque.png":  {Data: opaquePNG(t, 4, 4)},
		"assets/photo.jpg":   {Data: jpegBytes(t, 4, 4)},
		"assets/logo.svg":    {Data: []byte(tintSVG)},
	}
	cases := []struct {
		name, attrs string
		warn        []string // 비면 진단이 없다
	}{
		{"RGBA PNG", `src="assets/alpha.png" tint="fg"`, nil},
		{"tRNS 팔레트 PNG", `src="assets/palette.png" tint="fg"`, nil},
		{"SVG", `src="assets/logo.svg" tint="fg"`, nil},
		{"tint 없는 불투명 PNG", `src="assets/opaque.png"`, nil},
		{"불투명 PNG", `src="assets/opaque.png" tint="fg"`,
			[]string{"assets/opaque.png has no alpha channel", `solid "fg" rectangle`, "transparent background"}},
		{"JPEG", `src="assets/photo.jpg" tint="accent1"`,
			[]string{"assets/photo.jpg has no alpha channel", `solid "accent1" rectangle`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deck, diags := resolveImageDeck(t, imageSlide(tc.attrs))
			if len(diags) != 0 {
				t.Fatalf("외관 해석 진단: %v", diags)
			}
			diags = ResolveAssets(deck, fsys)
			if tc.warn == nil {
				if len(diags) != 0 {
					t.Fatalf("진단이 없어야 한다: %v", diags)
				}
				return
			}
			if len(diags) != 1 {
				t.Fatalf("진단 %d개, want 1개: %v", len(diags), diags)
			}
			d := diags[0]
			if d.Severity != soml.SeverityWarning {
				t.Errorf("severity = %s, want warning", d.Severity)
			}
			// 진단은 tint 값을 가리킨다 — 저자가 고칠 자리는 그림 파일이거나 그 속성이다.
			if col := imageCol(tc.attrs, `tint="`) + len(`tint="`); d.Span.Start.Line != 2 || d.Span.Start.Col != col {
				t.Errorf("위치 = %s, want 2:%d", d.Span.Start, col)
			}
			for _, want := range tc.warn {
				if !strings.Contains(d.Message, want) {
					t.Errorf("진단 = %q, want %q 포함", d.Message, want)
				}
			}
		})
	}

	// 같은 그림을 두 번 칠하면 경고도 두 번이다 — 표 항목은 하나지만 칠한 자리가 둘이다.
	deck, _ := resolveImageDeck(t,
		"<slide id=\"a\">\n  <image src=\"assets/opaque.png\" tint=\"fg\"/>\n  <image src=\"assets/opaque.png\" tint=\"fg\"/>\n</slide>\n")
	if diags := ResolveAssets(deck, fsys); len(diags) != 2 {
		t.Errorf("진단 %d개, want 2개: %v", len(diags), diags)
	}
}

// pngHasAlpha는 IHDR의 색 유형과 tRNS 청크로 판정한다 — 픽셀을 디코드하지 않는다.
func TestPNGHasAlpha(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := png.Encode(&buf, gray); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		data []byte
		want bool
	}{
		{"RGBA", pngBytes(t, 2, 2), true},
		{"tRNS 팔레트", paletteAlphaPNG(t), true},
		{"RGB", opaquePNG(t, 2, 2), false},
		{"회색", buf.Bytes(), false},
		{"잘린 바이트", []byte("\x89PNG\r\n\x1a\n"), false},
	}
	for _, tc := range cases {
		if got := pngHasAlpha(tc.data); got != tc.want {
			t.Errorf("%s: pngHasAlpha = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// 테마의 그림 variant는 tint를 받는다 — 덱 저자가 `variant` 하나로 테마를 따라가는 로고를 쓰는 자리다. 값 문법은
// 슬라이드의 `tint`와 같은 함수라 리터럴은 테마 파일에서도 막힌다.
func TestThemeImageVariantTint(t *testing.T) {
	project := localTheme("corp", `{"name":"corp","extends":"minimal"}`, "",
		`{"image":{"variants":[{"name":"logo","tint":"fg"}]}}`, nil)
	deck, diags := themeDeckIn(t, project, "corp",
		`<slide id="s"><image src="assets/logo.png" variant="logo"/><image src="assets/logo.png" variant="logo" tint="accent1"/></slide>`)
	if len(diags) != 0 {
		t.Fatalf("진단이 없어야 한다: %v", diags)
	}
	styles := imageStyles(t, deck)
	if len(styles) != 2 {
		t.Fatalf("그림 %d개, want 2", len(styles))
	}
	if got := styles[0].Tint; got == nil || *got != soml.TokenColor("fg") {
		t.Errorf("variant tint = %v, want fg", got)
	}
	// 인라인이 variant를 이긴다.
	if got := styles[1].Tint; got == nil || *got != soml.TokenColor("accent1") {
		t.Errorf("인라인 tint = %v, want accent1", got)
	}

	bad := localTheme("corp", `{"name":"corp","extends":"minimal"}`, "",
		`{"image":{"variants":[{"name":"logo","tint":"#000000"}]}}`, nil)
	_, diags = themeDeckIn(t, bad, "corp", themeProbe)
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "tint takes a color token, not a literal") {
		t.Errorf("리터럴 tint 진단 = %v", diags)
	}
}
