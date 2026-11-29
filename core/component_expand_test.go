package core

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

const tagDefine = `<define name="tag" params="label tone?">
  <row gap="sm">
    <text variant="no-such-variant" color="{tone}">{label}</text>
  </row>
</define>
`

// resolveExpanded는 컴포넌트 어휘로 파싱한 슬라이드를 펼쳐 해석한다 — 파이프라인이 할 순서
// (어휘 → 파싱 → 펼침 → 해석)를 그대로 밟는다.
func resolveExpanded(t *testing.T, src string) (*soml.Deck, soml.Diagnostics) {
	t.Helper()
	def, diags := soml.ParseComponent("themes/corp/components/tag.slide", tagDefine)
	if len(diags) != 0 {
		t.Fatalf("정의 진단이 없어야 한다: %v", diags)
	}
	comps, diags := soml.NewComponents(def)
	if len(diags) != 0 {
		t.Fatalf("어휘 진단이 없어야 한다: %v", diags)
	}
	doc, diags := soml.ParseWith("slides/001_tag.slide", src, comps)
	if len(diags) != 0 {
		t.Fatalf("파서 진단이 없어야 한다: %v", diags)
	}
	deck := &soml.Deck{Slides: []*soml.Slide{{
		ID:      "tag",
		Source:  doc.File,
		Content: soml.Expand(doc.File, doc.Content, comps),
		Tokens:  doc.Tokens,
	}}}
	return deck, Resolve(deck, nil)
}

// 정의 안에서 난 값 층 진단은 정의 파일의 자리를 가리키고 사용처를 함께 말한다.
func TestExpandedDefinitionDiagnosticCitesBothSites(t *testing.T) {
	_, diags := resolveExpanded(t, `<slide>
  <tag label="Beta"/>
</slide>`)
	if len(diags) != 1 {
		t.Fatalf("진단 %d개, want 1개: %v", len(diags), diags)
	}
	d := diags[0]
	if d.Severity != soml.SeverityWarning || d.File != "themes/corp/components/tag.slide" || d.Span.Start.String() != "3:20" {
		t.Errorf("진단 = %s", d)
	}
	for _, want := range []string{`variant "no-such-variant" is not in the theme`, "(in <tag> used at slides/001_tag.slide:2:4)"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("진단 = %q, want %q 포함", d.Message, want)
		}
	}
}

// 인자 값 하나로 치환된 속성의 진단은 사용처의 인자 값을 가리키고 정의 안의 자리를 함께 말한다.
func TestExpandedArgumentDiagnosticPointsAtUseSite(t *testing.T) {
	_, diags := resolveExpanded(t, `<slide>
  <tag label="Beta" tone="nope(1)"/>
</slide>`)
	var found *soml.Diagnostic
	for i := range diags {
		if diags[i].Severity == soml.SeverityError {
			found = &diags[i]
		}
	}
	if found == nil {
		t.Fatalf("색 에러가 없다: %v", diags)
	}
	if found.File != "slides/001_tag.slide" || found.Span.Start.String() != "2:27" {
		t.Errorf("진단 = %s", found)
	}
	for _, want := range []string{`unknown color function "nope"`, "(argument tone of <tag>, substituted at themes/corp/components/tag.slide:3:44)"} {
		if !strings.Contains(found.Message, want) {
			t.Errorf("진단 = %q, want %q 포함", found.Message, want)
		}
	}
}

// 생략한 선택 인자로 빠진 속성은 진단을 내지 않는다 — 외관은 기본값으로 간다.
func TestExpandedOmittedOptionalArgumentResolves(t *testing.T) {
	deck, _ := resolveExpanded(t, `<slide>
  <tag label="Beta"/>
</slide>`)
	row := deck.Slides[0].Content[0].(*soml.Element)
	text := row.Children[0].(*soml.Element)
	if text.TextStyle() == nil {
		t.Fatal("펼친 <text>가 해석되지 않았다")
	}
	if _, ok := text.Attr("color"); ok {
		t.Error("생략한 선택 인자 하나였던 color가 남았다")
	}
	if got := text.TextContent(); got != "Beta" {
		t.Errorf("글자 = %q", got)
	}
}
