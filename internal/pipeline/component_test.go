package pipeline

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// 구조 컴포넌트가 파이프라인을 지나는 길: 덱 테마의 어휘를 읽고 → 그 어휘로 파싱하고 → 해석 전에
// 펼친다. 펼친 덱에는 컴포넌트 태그가 남지 않는다.

const pipelineStep = `<define name="step" params="label note?">
  <col gap="sm">
    <text variant="label">{label}</text>
    <text>{note}<slot/></text>
  </col>
</define>
`

// componentProject는 로컬 테마 corp가 step을 정의하고 덱이 그것을 쓰는 프로젝트다.
func componentProject(t *testing.T, slide string, extra map[string]string) string {
	t.Helper()
	files := map[string]string{
		"balpyo.json":                       `{"theme": "corp"}`,
		"themes/corp/theme.json":            `{"name":"corp","extends":"minimal"}`,
		"themes/corp/components.json":       `{"text":{"variants":[{"name":"label","weight":700}]}}`,
		"themes/corp/components/step.slide": pipelineStep,
		"slides/001_steps.slide":            slide,
	}
	for name, body := range extra {
		files[name] = body
	}
	return newProject(t, files)
}

// walkNames는 트리의 요소 이름을 문서 순서로 모은다.
func walkNames(nodes []soml.Node) []string {
	var names []string
	for _, node := range nodes {
		if elem, ok := node.(*soml.Element); ok {
			names = append(names, elem.Name)
			names = append(names, walkNames(elem.Children)...)
		}
	}
	return names
}

func TestLoadDeckExpandsThemeComponents(t *testing.T) {
	dir := componentProject(t, `<slide id="phases">
  <row>
    <step label="Plan" grow="1">first</step>
    <step label="Ship"/>
  </row>
  <note>Speaker notes stay.</note>
</slide>
`, nil)
	deck, diags, err := LoadDeck(Options{ProjectDir: dir})
	if err != nil {
		t.Fatalf("컴포넌트를 쓴 덱이 로드되지 않았다: %v\n%s", err, diags)
	}
	if len(diags) != 0 {
		t.Fatalf("진단이 없어야 한다: %v", diags)
	}
	slide := deck.Slides[0]
	if got, want := strings.Join(walkNames(slide.Content), " "), "row col text text col text text"; got != want {
		t.Errorf("펼친 트리 = %s, want %s", got, want)
	}
	if slide.ID != "phases" || slide.Notes != "Speaker notes stay." {
		t.Errorf("슬라이드 속성이 펼침에 흔들렸다: id=%q notes=%q", slide.ID, slide.Notes)
	}
	first := slide.Content[0].(*soml.Element).Children[0].(*soml.Element)
	if grow, _ := first.Attr("grow"); grow.Value != "1" {
		t.Errorf("사용처의 grow가 뿌리로 가지 않았다: %v", first.Attrs)
	}
	if style := first.Children[0].(*soml.Element).TextStyle(); style == nil {
		t.Error("펼친 <text>가 해석되지 않았다 — 펼침이 Resolve 뒤에 있다")
	}
}

// 폴백은 없다: 덱이 쓴 컴포넌트를 고른 테마가 정의하지 않으면 에러이고, 그 이름을 정의하는 테마를
// 말한다. `--theme`으로 고른 테마에도 같은 규칙이다.
func TestLoadDeckComponentTheThemeLacks(t *testing.T) {
	slide := "<slide>\n  <step label=\"Plan\"/>\n</slide>\n"
	for _, opts := range []struct {
		name   string
		config string
		theme  string
	}{
		{"설정", `{"theme": "minimal"}`, ""},
		{"플래그", `{"theme": "corp"}`, "minimal"},
	} {
		t.Run(opts.name, func(t *testing.T) {
			dir := componentProject(t, slide, map[string]string{"balpyo.json": opts.config})
			_, diags, err := LoadDeck(Options{ProjectDir: dir, Theme: opts.theme})
			if err == nil {
				t.Fatal("테마에 없는 컴포넌트가 빌드를 멈추지 않았다")
			}
			want := `slides/001_steps.slide:2:4: error: <step> is a component that theme "minimal" does not define (defined by: corp)`
			if len(diags) != 1 || diags[0].String() != want {
				t.Errorf("진단 = %v\nwant %s", diags, want)
			}
		})
	}
}

// 사용처의 오타는 모르는 태그이고, 어휘의 컴포넌트를 후보로 말한다.
func TestLoadDeckComponentUseSiteTypo(t *testing.T) {
	dir := componentProject(t, "<slide>\n  <row><stpe label=\"Plan\"/></row>\n</slide>\n", nil)
	_, diags, err := LoadDeck(Options{ProjectDir: dir})
	if err == nil {
		t.Fatal("오타가 빌드를 멈추지 않았다")
	}
	want := "slides/001_steps.slide:2:9: error: unknown tag <stpe> — did you mean <step>?"
	if len(diags) != 1 || !strings.HasPrefix(diags[0].String(), want) {
		t.Errorf("진단 = %v\nwant %s…", diags, want)
	}
}

// 정의 안의 오타가 값 층에서 걸리면 진단은 정의 파일을 가리키고 사용처를 함께 말한다 — 사용처마다 하나다.
func TestLoadDeckComponentDefinitionTypoCitesBothSites(t *testing.T) {
	dir := componentProject(t, "<slide>\n  <row>\n    <step label=\"Plan\"/>\n    <step label=\"Ship\"/>\n  </row>\n</slide>\n",
		map[string]string{"themes/corp/components/step.slide": strings.Replace(pipelineStep, `variant="label"`, `variant="lable"`, 1)})
	_, diags, err := LoadDeck(Options{ProjectDir: dir})
	if err != nil {
		t.Fatalf("경고는 빌드를 멈추지 않는다: %v", err)
	}
	if len(diags) != 2 {
		t.Fatalf("진단 %d개, want 사용처마다 하나: %v", len(diags), diags)
	}
	for i, line := range []string{"3:6", "4:6"} {
		d := diags[i]
		if d.Severity != soml.SeverityWarning || d.File != "themes/corp/components/step.slide" || d.Span.Start.String() != "3:20" {
			t.Errorf("진단[%d] = %s, want 정의 파일 3:20의 경고", i, d)
		}
		if want := "(in <step> used at slides/001_steps.slide:" + line + ")"; !strings.Contains(d.Message, want) {
			t.Errorf("진단[%d] = %q, want %q 포함", i, d.Message, want)
		}
	}
}

// 프로젝트의 `components/`는 테마와 무관하게 덱의 어휘다.
func TestLoadDeckExpandsProjectComponents(t *testing.T) {
	dir := newProject(t, map[string]string{
		"slides/001_card.slide": "<slide>\n  <card><text>x</text></card>\n</slide>\n",
		"components/card.slide": "<define name=\"card\">\n  <col pad=\"md\"><slot/></col>\n</define>\n",
	})
	deck, diags, err := LoadDeck(Options{ProjectDir: dir})
	if err != nil || len(diags) != 0 {
		t.Fatalf("프로젝트 컴포넌트를 쓴 덱: err=%v diags=%v", err, diags)
	}
	if got := strings.Join(walkNames(deck.Slides[0].Content), " "); got != "col text" {
		t.Errorf("펼친 트리 = %s", got)
	}
}

// 덱 테마를 읽지 못하면 그 에러는 한 번만 나온다 — 어휘를 읽는 단계와 외관을 해석하는 단계가 같은
// 테마 체인을 읽지만, 같은 실수를 두 번 세면 저자는 고칠 것이 둘이라고 읽는다.
func TestLoadDeckBrokenThemeIsReportedOnce(t *testing.T) {
	dir := newProject(t, map[string]string{
		"balpyo.json":            `{"theme": "bad"}`,
		"themes/bad/theme.json":  `{"name":"bad","extends":"minimal"}`,
		"themes/bad/tokens.json": `{ broken`,
		"slides/001_title.slide": "<slide><h1>Title</h1></slide>\n",
	})
	_, diags, err := LoadDeck(Options{ProjectDir: dir})
	if err == nil {
		t.Fatal("깨진 테마가 빌드를 멈추지 않았다")
	}
	if len(diags) != 1 || !strings.HasPrefix(diags[0].String(), "themes/bad/tokens.json:1:3: error: ") {
		t.Errorf("진단 = %v, want themes/bad/tokens.json의 에러 하나", diags)
	}
}
