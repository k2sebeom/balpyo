package core

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// markTheme은 minimal을 잇고 형광펜 variant 둘을 정한 로컬 테마다 — callout은 면과 글자를 함께
// 바꾸고, ink는 글자색만 바꿔 면은 text.mark.highlight를 물려받는다.
const markTheme = `{"text":{"mark":{"variants":[
  {"name":"callout","highlight":"accent1","color":"bg"},
  {"name":"ink","color":"accent2"}
]}}}`

func resolveMarkDeck(t *testing.T, comps, src string) (*soml.Deck, soml.Diagnostics) {
	t.Helper()
	project := localTheme("corp", `{"name":"corp","extends":"minimal"}`, "", comps, nil)
	return themeDeckIn(t, project, "corp", src)
}

// <mark variant>는 테마의 이름 붙은 형광펜에서 면 색(highlight)과 글자색(color)을 받는다. 안의 런은
// 상속-복사로 같은 두 색을 받고, variant가 정하지 않은 필드는 기본 형광펜 · 부모 글자색이 남는다.
func TestResolveMarkVariant(t *testing.T) {
	deck, diags := resolveMarkDeck(t, markTheme,
		"<slide>\n  <h1>Emphasis <mark variant=\"callout\">call <em>out</em></mark> and <mark variant=\"ink\">ink</mark></h1>\n</slide>\n")
	if len(diags) != 0 {
		t.Fatalf("진단 = %v", diags)
	}
	h1 := findElement(t, deck, "h1")
	marks := childElements(h1, soml.MarkElement)
	if len(marks) != 2 {
		t.Fatalf("<mark> %d개, want 2", len(marks))
	}
	callout := marks[0].TextStyle()
	if callout.Highlight == nil || callout.Highlight.Token != "accent1" || callout.Highlight.Mod != nil {
		t.Errorf("callout Highlight = %+v, want accent1", callout.Highlight)
	}
	if callout.Color.Token != "bg" {
		t.Errorf("callout Color = %+v, want bg", callout.Color)
	}
	if em := findElement(t, deck, "em").TextStyle(); em.Highlight == nil || em.Highlight.Token != "accent1" || em.Color.Token != "bg" || !em.Italic {
		t.Errorf("<em> = %+v, want accent1 면 · bg 글자 · 이탤릭 (상속-복사)", em)
	}
	ink := marks[1].TextStyle()
	if ink.Highlight == nil || ink.Highlight.Token != "accent4" || ink.Highlight.Mod == nil {
		t.Errorf("ink Highlight = %+v, want minimal의 tint(accent4, …)", ink.Highlight)
	}
	if ink.Color.Token != "accent2" {
		t.Errorf("ink Color = %+v, want accent2", ink.Color)
	}
	if h1.TextStyle().Highlight != nil {
		t.Errorf("<h1> Highlight = %+v, want nil", h1.TextStyle().Highlight)
	}
}

// 모르는 mark variant는 텍스트 variant와 같은 규칙이다 — 값 자리를 가리키는 경고이고, 나열하는
// 목록은 형광펜 variant 표다. 런은 기본 형광펜으로 계속한다.
func TestResolveMarkVariantUnknown(t *testing.T) {
	deck, diags := resolveMarkDeck(t, markTheme,
		"<slide>\n  <p>a <mark variant=\"calout\">b</mark></p>\n</slide>\n")
	if len(diags) != 1 {
		t.Fatalf("진단 %d개, want 1: %v", len(diags), diags)
	}
	d := diags[0]
	if d.Severity != soml.SeverityWarning {
		t.Errorf("severity = %s, want warning", d.Severity)
	}
	if d.Span.Start.String() != "2:23" {
		t.Errorf("위치 = %s, want 2:23 (variant 값)", d.Span.Start)
	}
	for _, want := range []string{`variant "calout" is not in the theme (did you mean "callout"?)`, "variants in this theme: callout, ink"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("진단 = %q, want %q 포함", d.Message, want)
		}
	}
	if hl := findElement(t, deck, "mark").TextStyle().Highlight; hl == nil || hl.Token != "accent4" {
		t.Errorf("Highlight = %+v, want 기본 형광펜으로 계속", hl)
	}
}

// 형광펜이 없는 테마에서도 variant가 면 색을 정하면 그 variant는 쓸 수 있다 — 면 색이 어디서도
// 오지 않을 때만 에러다.
func TestResolveMarkVariantWithoutBaseHighlight(t *testing.T) {
	r := &resolver{theme: soml.Theme{Name: "bare"}}
	r.comps.markVariants = []markVariant{
		{name: "callout", highlight: &soml.Color{Token: "accent1"}},
		{name: "ink", color: &soml.Color{Token: "accent2"}},
	}
	bare, _ := resolveSlide(t, "<slide>\n  <p><mark variant=\"callout\">x</mark> <mark variant=\"ink\">y</mark></p>\n</slide>\n")
	r.resolveInlines(findElement(t, bare, "p"), &soml.TextStyle{Size: 24})
	if len(r.diags) != 1 || !strings.Contains(r.diags[0].Message, `<mark> needs a highlight color, and theme "bare" defines none`) {
		t.Fatalf("진단 = %v, want ink에만 형광펜 없는 테마 에러", r.diags)
	}
	if r.diags[0].Span.Start.String() != "2:40" {
		t.Errorf("위치 = %s, want 2:40 (둘째 <mark>)", r.diags[0].Span.Start)
	}
}

// 형광펜 variant의 색은 테마 로딩에서 멈춘다 — 면은 단색 토큰 참조, 글자는 토큰 참조다. 둘 다
// components.json 안의 자리를 가리킨다. 가로 여백(pad)은 PPTX 런 하이라이트가 그릴 수 없어
// 스키마에 없다 — 모르는 키다.
func TestLoadMarkVariantErrors(t *testing.T) {
	for _, tc := range []struct{ name, comps, want string }{
		{"면 그라디언트", `{"text":{"mark":{"variants":[{"name":"c","highlight":"gradient(accent1 accent2)"}]}}}`,
			`text.mark variant "c" highlight "gradient(accent1 accent2)" cannot be a gradient`},
		{"면 토큰 오타", `{"text":{"mark":{"variants":[{"name":"c","highlight":"acent1"}]}}}`,
			`text.mark variant "c" highlight: color token "acent1" is not in the theme — did you mean "accent1"?`},
		{"글자색 리터럴", `{"text":{"mark":{"variants":[{"name":"c","color":"#FFFFFF"}]}}}`,
			`text.mark variant "c" color`},
		{"여백", `{"text":{"mark":{"variants":[{"name":"c","highlight":"accent1","pad":"0 sm"}]}}}`,
			`unknown key "pad"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := resolveMarkDeck(t, tc.comps, themeProbe)
			if len(diags) != 1 || diags[0].Severity != soml.SeverityError {
				t.Fatalf("진단 = %v, want 에러 1개", diags)
			}
			d := diags[0]
			if !strings.Contains(d.Message, tc.want) {
				t.Errorf("진단이 %q를 말하지 않는다: %s", tc.want, d.Message)
			}
			if d.File != "themes/corp/components.json" || !d.Span.Start.IsValid() || d.Span.Start.Line != 1 {
				t.Errorf("진단은 components.json의 자리를 가리켜야 한다: %s", d)
			}
		})
	}
}

// text.mark는 필드 단위로 병합된다 — 자식이 variant만 적으면 부모의 highlight가 남고, variant는
// 이름 단위로 갈린다.
func TestMergeMarkVariants(t *testing.T) {
	parent := localTheme("base", `{"name":"base","extends":"minimal"}`, "",
		`{"text":{"mark":{"highlight":"accent3","variants":[{"name":"callout","highlight":"accent1"},{"name":"ink","color":"accent2"}]}}}`, nil)
	child := localTheme("corp", `{"name":"corp","extends":"base"}`, "",
		`{"text":{"mark":{"variants":[{"name":"callout","color":"bg"},{"name":"alert","highlight":"accent2"}]}}}`, nil)
	pkg := mustLoadLocal(t, mergeFS(parent, child), "corp")
	if hl := pkg.components.markHighlight; hl == nil || hl.Token != "accent3" {
		t.Errorf("markHighlight = %+v, want 부모의 accent3", hl)
	}
	var names []string
	for _, v := range pkg.components.markVariants {
		names = append(names, v.name)
	}
	if got := strings.Join(names, ","); got != "callout,ink,alert" {
		t.Errorf("variant 순서 = %s, want callout,ink,alert (부모 순서 뒤에 새 이름)", got)
	}
	callout := pkg.components.markVariants[0]
	if callout.highlight != nil || callout.color == nil || callout.color.Token != "bg" {
		t.Errorf("callout = %+v, want 자식의 한 벌 (면 없음 · bg 글자)", callout)
	}
}

func childElements(parent *soml.Element, name string) []*soml.Element {
	var out []*soml.Element
	for _, child := range parent.Children {
		if elem, ok := child.(*soml.Element); ok && elem.Name == name {
			out = append(out, elem)
		}
	}
	return out
}
