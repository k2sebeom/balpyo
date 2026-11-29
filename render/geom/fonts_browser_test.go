package geom_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/internal/testkit"
	"github.com/k2sebeom/balpyo/render/geom"
	"github.com/k2sebeom/balpyo/soml"
)

// 없는 이름은 없다고, 있는 이름은 있다고 읽는다. "있는" 글꼴은 이 기계의 설치 목록을 가정하지
// 않고 브라우저에게서 얻는다 — 제네릭이 고른 면은 언제나 설치된 면이다. 같은 이름을 두 번
// 물어도 한 번 말하고, 탐침은 문서에 남지 않는다 (같은 세션이 뒤이어 스크린샷을 찍는다).
func TestMissingFontsTellsAbsentFromInstalled(t *testing.T) {
	testkit.RequireChromium(t)
	session := testkit.SharedSession(t)
	deck := layoutDeck(t, `<text>본문</text>`)
	if err := session.Open(renderHTML(t, deck, nil)); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []string{geom.LatinSample, geom.EastAsianSample} {
		used, err := geom.UsedFamilies(session, "sans-serif", sample)
		if err != nil {
			t.Fatal(err)
		}
		if len(used) == 0 {
			t.Fatalf("제네릭으로 그린 면이 없다 (%q)", sample)
		}
		installed := used[0]
		const absent = "Balpyo No Such Font"
		missing, err := session.MissingFonts([]geom.FontProbe{
			{Family: installed, Sample: sample},
			{Family: absent, Sample: sample},
			{Family: absent, Sample: sample},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(missing) != 1 || missing[0] != absent {
			t.Errorf("설치된 %q · 없는 %q → missing = %v, want [%s]", installed, absent, missing, absent)
		}
	}
	var left int
	if err := session.Eval(`document.querySelectorAll(".balpyo-font-probe").length`, &left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("탐침 %d개가 문서에 남았다", left)
	}
}

// 측정이 테마의 글꼴을 묻고, 배치 진단이 없는 글꼴을 경고한다 — 빌드가 실제로 타는 길이다.
func TestMeasureWarnsAboutMissingThemeFont(t *testing.T) {
	deck := layoutDeck(t, `<text>본문</text>`)
	for i := range deck.Theme.Fonts {
		if deck.Theme.Fonts[i].Name == soml.FontBody {
			deck.Theme.Fonts[i].EastAsian = "Balpyo No Such Font"
		}
	}
	g := measureLayout(t, deck)
	found := false
	for _, f := range g.MissingFonts {
		found = found || f == "Balpyo No Such Font"
	}
	if !found {
		t.Fatalf("없는 글꼴을 기록하지 않았다: %v", g.MissingFonts)
	}
	var warned bool
	for _, d := range geom.Diagnose(deck, g) {
		warned = warned || (d.Severity == soml.SeverityWarning && strings.Contains(d.Message, `"Balpyo No Such Font" (body.ea)`))
	}
	if !warned {
		t.Errorf("배치 진단에 글꼴 경고가 없다: %v", geom.Diagnose(deck, g))
	}
}

// pressStart는 30_theme_fonts 픽스처의 테마가 실은 글꼴이다 — CI 러너에 설치되어 있지 않은 픽셀 글꼴이고,
// 모든 글리프의 폭이 1em이라 잰 줄 폭으로 어느 면을 썼는지 알 수 있다.
func pressStart(t *testing.T) soml.FontFace {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "30_theme_fonts", "themes", "arcade", "fonts", "PressStart2P-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	return soml.FontFace{Family: "Press Start 2P", Weight: 400, Format: soml.FontTrueType, Source: "fonts/PressStart2P-Regular.ttf", Bytes: data}
}

// 실린 글꼴로 잰다: body의 라틴 이름에 파일을 이으면, 그 글꼴이 설치되지 않은 기계에서도 측정이 그 면을 쓴다.
// 줄 폭이 글자 수 × 글자 크기(이 글꼴의 고정 폭)와 맞는 것이 그 증거이고, 탐침은 그 이름을 없다고 하지 않는다.
func TestMeasureUsesLinkedFontFile(t *testing.T) {
	deck := layoutDeck(t, `<text>MMMMMMMMMM</text>`)
	for i := range deck.Theme.Fonts {
		if deck.Theme.Fonts[i].Name == soml.FontBody {
			deck.Theme.Fonts[i].Latin = "Press Start 2P"
		}
	}
	deck.Theme.FontFaces = soml.FontFaces{pressStart(t)}
	g := measureLayout(t, deck)
	for _, f := range g.MissingFonts {
		if f == "Press Start 2P" {
			t.Errorf("실린 글꼴을 없다고 했다: %v", g.MissingFonts)
		}
	}
	box := boxOf(t, g, "s0.0")
	if len(box.Lines) != 1 {
		t.Fatalf("줄 박스가 %d개다, want 1", len(box.Lines))
	}
	size := deck.Slides[0].Content[0].(*soml.Element).TextStyle().Size
	if want := 10 * size; math.Abs(box.Lines[0].W-want) > 0.5 {
		t.Errorf("잰 줄 폭 = %.2f, want %.2f (10글자 × %gpx) — 실린 면이 아닌 글꼴로 쟀다", box.Lines[0].W, want, size)
	}
}

// 브라우저가 거절한 파일은 조용히 대체 글꼴로 재지 않고 측정을 멈춘다.
func TestMeasureStopsOnRejectedFontFile(t *testing.T) {
	testkit.RequireChromium(t)
	deck := layoutDeck(t, `<text>본문</text>`)
	face := pressStart(t)
	face.Bytes = face.Bytes[:len(face.Bytes)/3]
	deck.Theme.FontFaces = soml.FontFaces{face}
	_, err := testkit.SharedSession(t).Measure(deck, renderHTML(t, deck, nil))
	if err == nil || !strings.Contains(err.Error(), "rejected linked font files: Press Start 2P") {
		t.Fatalf("err = %v, want the rejected font", err)
	}
}
