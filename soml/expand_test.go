package soml

import (
	"strings"
	"testing"
)

const badgeDefine = `<define name="badge" params="label tone?">
  <text variant="badge" color="{tone}">{label}</text>
</define>
`

const calloutDefine = `<define name="callout" params="label">
  <p>{label}: <slot/> (end)</p>
</define>
`

const cardDefine = `<define name="card" params="title">
  <col gap="sm" grow="2">
    <h3>{title}</h3>
    <slot/>
  </col>
</define>
`

const glyphDefine = `<define name="glyph" params="name">
  <image src="theme:icons/{name}.svg" alt="{name} icon"/>
</define>
`

const snippetDefine = `<define name="snippet" params="code">
  <pre lang="go">{code}</pre>
</define>
`

// expandComponents는 펼침 테스트의 어휘다 — step · steps · marker에 치환 · slot · 배치 속성의
// 경우마다 정의 하나씩을 더한다.
func expandComponents(t *testing.T) *Components {
	t.Helper()
	comps, diags := NewComponents(
		mustComponent(t, "themes/corp/components/step.slide", stepDefine),
		mustComponent(t, "themes/corp/components/steps.slide", stepsDefine),
		mustComponent(t, "themes/corp/components/marker.slide", markerDefine),
		mustComponent(t, "themes/corp/components/badge.slide", badgeDefine),
		mustComponent(t, "themes/corp/components/callout.slide", calloutDefine),
		mustComponent(t, "themes/corp/components/card.slide", cardDefine),
		mustComponent(t, "themes/corp/components/glyph.slide", glyphDefine),
		mustComponent(t, "themes/corp/components/snippet.slide", snippetDefine),
	)
	if len(diags) != 0 {
		t.Fatalf("어휘 진단이 없어야 한다:\n%s", diags.Err())
	}
	return comps
}

// parseWithOK는 진단이 없어야 하는 슬라이드를 컴포넌트 어휘로 파싱한다.
func parseWithOK(t *testing.T, src string, comps *Components) *SlideDoc {
	t.Helper()
	doc, diags := ParseWith("slides/001.slide", src, comps)
	if len(diags) != 0 {
		t.Fatalf("파서 진단이 없어야 한다:\n%s", diags.Err())
	}
	return doc
}

// 펼친 트리는 저자가 펼친 마크업을 직접 썼을 때 파서가 낼 트리와 같다 — 치환 · slot · 공백 정규화 ·
// 배치 속성 이전을 모두 이 한 기준으로 본다.
func TestExpandMatchesLiteralMarkup(t *testing.T) {
	comps := expandComponents(t)
	tests := []struct{ name, use, literal string }{
		{"속성과 글자의 치환",
			`<badge label="New" tone="accent"/>`,
			`<text variant="badge" color="accent">New</text>`},
		{"속성 값 전체였던 선택 인자를 생략하면 속성이 빠진다",
			`<badge label="New"/>`,
			`<text variant="badge">New</text>`},
		{"인자 값 안의 중괄호는 다시 치환되지 않는다",
			`<badge label="{tone}" tone="accent"/>`,
			`<text variant="badge" color="accent">{tone}</text>`},
		{"글자 치환은 공백을 접는다",
			`<badge label="  New   item "/>`,
			`<text variant="badge">  New   item </text>`},
		{"속성 값 일부의 치환",
			`<glyph name="rocket"/>`,
			`<image src="theme:icons/rocket.svg" alt="rocket icon"/>`},
		{"pre 안의 치환은 공백을 지킨다",
			`<snippet code="x  :=  1"/>`,
			`<pre lang="go">x  :=  1</pre>`},
		{"인라인 slot — 앞뒤의 한 칸이 남는다",
			`<callout label="Note">  see <em>this</em>  </callout>`,
			`<p>Note:   see <em>this</em>   (end)</p>`},
		{"인라인 slot — 자식이 없으면 slot이 사라지고 공백이 하나로 접힌다",
			`<callout label="Note"/>`,
			`<p>Note:  (end)</p>`},
		{"인라인 slot — 사용처 자식의 양 끝 공백은 정의의 글자와 이어진다",
			`<step icon="a.png" label="Go" note="Ready">
      set
    </step>`,
			`<col gap="sm"><stack w="84" h="84"><shape type="rect" variant="icon-tile"/><image src="a.png" w="48" alt="Go"/></stack><text variant="label">Go</text><text>Ready
      set
    </text></col>`},
		{"생략한 선택 인자로 빈 글자가 되면 글자 노드가 사라진다",
			`<step icon="a.png" label="Go"/>`,
			`<col gap="sm"><stack w="84" h="84"><shape type="rect" variant="icon-tile"/><image src="a.png" w="48" alt="Go"/></stack><text variant="label">Go</text><text></text></col>`},
		{"블록 slot과 배치 속성 — 사용처가 뿌리의 같은 속성을 이긴다",
			`<card title="Plan" grow="1" slot="body"><p>one</p><p>two</p></card>`,
			`<col gap="sm" grow="1" slot="body"><h3>Plan</h3><p>one</p><p>two</p></col>`},
		{"중첩 — slot에 끼운 자식도 펼친다",
			`<steps><step icon="a.png" label="A"/><marker year="2021"/></steps>`,
			`<row gap="lg"><col gap="sm"><stack w="84" h="84"><shape type="rect" variant="icon-tile"/><image src="a.png" w="48" alt="A"/></stack><text variant="label">A</text><text></text></col><shape type="ellipse" w="24" h="24"><text>2021</text></shape></row>`},
		{"slot 없는 정의",
			`<row><marker year="2021"/></row>`,
			`<row><shape type="ellipse" w="24" h="24"><text>2021</text></shape></row>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := parseWithOK(t, "<slide>"+tc.use+"</slide>", comps)
			got := dumpNodes(Expand(doc.File, doc.Content, comps))
			want := dumpNodes(parseOK(t, "<slide>"+tc.literal+"</slide>").Content)
			if got != want {
				t.Errorf("펼친 트리 = %s\nwant      %s", got, want)
			}
		})
	}
}

// 펼친 트리에는 컴포넌트 태그도 `<slot>`도 남지 않는다.
func TestExpandLeavesOnlyBuiltinTags(t *testing.T) {
	comps := expandComponents(t)
	doc := parseWithOK(t, `<slide><steps><step icon="a" label="b">x</step></steps><callout label="c"/></slide>`, comps)
	var walk func(nodes []Node)
	walk = func(nodes []Node) {
		for _, node := range nodes {
			elem, ok := node.(*Element)
			if !ok {
				continue
			}
			if _, builtin := elementSpecs[elem.Name]; !builtin {
				t.Errorf("펼친 트리에 내장 어휘 밖의 태그 <%s>가 남았다", elem.Name)
			}
			walk(elem.Children)
		}
	}
	walk(Expand(doc.File, doc.Content, comps))
}

// 펼침은 순수하다 — 입력 트리를 바꾸지 않고, 컴포넌트를 쓰지 않은 하위 트리는 그대로 돌려준다.
func TestExpandIsPure(t *testing.T) {
	comps := expandComponents(t)
	doc := parseWithOK(t, `<slide><h1>Title</h1><steps><step icon="a" label="b">  x  </step></steps><callout label="c">  y  </callout></slide>`, comps)
	before := dumpNodes(doc.Content)
	first := dumpNodes(Expand(doc.File, doc.Content, comps))
	if after := dumpNodes(doc.Content); after != before {
		t.Errorf("입력 트리가 바뀌었다:\n%s\nwant %s", after, before)
	}
	if again := dumpNodes(Expand(doc.File, doc.Content, comps)); again != first {
		t.Errorf("두 번 펼친 결과가 다르다:\n%s\n%s", again, first)
	}
	out := Expand(doc.File, doc.Content, comps)
	if out[0] != doc.Content[0] {
		t.Error("컴포넌트를 쓰지 않은 노드는 그대로 돌려줘야 한다")
	}

	plain := parseOK(t, `<slide><h1>Title</h1><row><p>x</p></row></slide>`)
	for i, node := range Expand(plain.File, plain.Content, nil) {
		if node != plain.Content[i] {
			t.Errorf("어휘가 없으면 노드[%d]가 그대로여야 한다", i)
		}
	}
}

// 펼친 노드의 구간은 어디서 왔는지를 기억한다 — 정의 안의 노드는 정의 파일의 좌표와 사용처를,
// 사용처 인자 값 하나로 된 속성은 사용처의 인자 값과 정의 안의 자리를.
func TestExpandRemembersOrigin(t *testing.T) {
	comps := expandComponents(t)
	src := `<slide>
  <step icon="a.png" label="Go"><em>now</em></step>
</slide>`
	doc := parseWithOK(t, src, comps)
	use := doc.Content[0].(*Element)
	root := Expand(doc.File, doc.Content, comps)[0].(*Element)

	origin := root.NameSpan.Origin
	if origin == nil {
		t.Fatal("정의에서 온 뿌리의 구간에 출처가 없다")
	}
	if origin.File != "themes/corp/components/step.slide" || origin.Component != "step" || origin.Param != "" {
		t.Errorf("출처 = %+v", origin)
	}
	if origin.ViaFile != "slides/001.slide" || origin.Via.Start != use.NameSpan.Start {
		t.Errorf("사용처 = %s:%s, want slides/001.slide:%s", origin.ViaFile, origin.Via.Start, use.NameSpan.Start)
	}
	if root.NameSpan.Start.String() != "2:4" {
		t.Errorf("뿌리의 좌표는 정의 파일의 것이어야 한다: %s", root.NameSpan.Start)
	}

	image := root.Children[0].(*Element).Children[1].(*Element)
	src2, _ := image.Attr("src")
	icon, _ := use.Attr("icon")
	if src2.ValueSpan.Start != icon.ValueSpan.Start || src2.ValueSpan.End != icon.ValueSpan.End {
		t.Errorf("인자 값 하나로 된 속성은 사용처의 인자 값을 가리켜야 한다: %s, want %s", src2.ValueSpan.Start, icon.ValueSpan.Start)
	}
	if o := src2.ValueSpan.Origin; o == nil || o.File != "slides/001.slide" || o.Param != "icon" ||
		o.ViaFile != "themes/corp/components/step.slide" || o.Via.Start.String() != "5:19" {
		t.Errorf("인자 값의 출처 = %+v", o)
	}

	text := root.Children[2].(*Element)
	em := text.Children[0].(*Element)
	if em.NameSpan.Origin != nil || em.NameSpan.Start.String() != "2:34" {
		t.Errorf("slot에 끼운 사용처 자식은 슬라이드 파일의 구간 그대로다: %+v @ %s", em.NameSpan.Origin, em.NameSpan.Start)
	}
}

// 출처가 있는 구간의 진단은 그 좌표의 파일을 가리키고 다른 한쪽 자리를 함께 말한다.
func TestDiagnosticCitesOrigin(t *testing.T) {
	body := Span{Start: Pos{Offset: 30, Line: 3, Col: 5}, End: Pos{Offset: 34, Line: 3, Col: 9}}
	body.Origin = &Origin{
		File: "themes/corp/components/step.slide", Component: "step",
		ViaFile: "slides/001.slide", Via: Span{Start: Pos{Line: 2, Col: 4}},
	}
	d := Warningf("slides/001.slide", body, "unknown variant %q", "x")
	if d.File != "themes/corp/components/step.slide" || d.Span.Start.String() != "3:5" {
		t.Errorf("진단 위치 = %s:%s", d.File, d.Span.Start)
	}
	if want := `unknown variant "x" (in <step> used at slides/001.slide:2:4)`; d.Message != want {
		t.Errorf("진단 = %q\nwant %q", d.Message, want)
	}

	arg := Span{Start: Pos{Line: 2, Col: 15}}
	arg.Origin = &Origin{
		File: "slides/001.slide", Component: "step", Param: "icon",
		ViaFile: "themes/corp/components/step.slide", Via: Span{Start: Pos{Line: 5, Col: 19}},
	}
	d = Errorf("ignored.slide", arg, "bad src")
	if d.File != "slides/001.slide" {
		t.Errorf("진단 파일 = %q", d.File)
	}
	if want := "bad src (argument icon of <step>, substituted at themes/corp/components/step.slide:5:19)"; d.Message != want {
		t.Errorf("진단 = %q\nwant %q", d.Message, want)
	}

	// 구간을 잘라도 출처는 따라간다 — 값 하나가 여러 조각을 담는 속성의 진단.
	if sliced := body.Slice("abcd", 1, 2); sliced.Origin != body.Origin {
		t.Error("Slice가 출처를 잃었다")
	}
	if !strings.Contains(Errorf("", Span{}, "plain").Message, "plain") {
		t.Error("출처 없는 진단은 그대로다")
	}
}
