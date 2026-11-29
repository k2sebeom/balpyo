package quick

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestParseLengthCalc(t *testing.T) {
	for _, tc := range []struct {
		in      string
		px, pct float64
	}{
		{"24px", 24, 0},
		{"50%", 0, 50},
		{"calc(36px + 7.0294px)", 43.0294, 0},
		{"calc(10% + 4px)", 4, 10},
		{"calc(-1 * 14px)", -14, 0},
		{"1.5em", 36, 0},
		{"0", 0, 0},
	} {
		l, ok := parseLength(tc.in, 24)
		if !ok || !near(l.px, tc.px) || !near(l.pct, tc.pct) {
			t.Errorf("parseLength(%q) = %+v, %v; want px %v pct %v", tc.in, l, ok, tc.px, tc.pct)
		}
	}
}

func TestParseColor(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want rgba
	}{
		{"#0F65F9", rgba{15.0 / 255, 101.0 / 255, 249.0 / 255, 1}},
		{"rgb(0 0 0 / 0.2)", rgba{0, 0, 0, 0.2}},
		{"rgba(255, 255, 255, 0.5)", rgba{1, 1, 1, 0.5}},
		// 웹 렌더러의 tint: 명도를 0.25배 + 75로 올린다
		{"hsl(from #000000 h s calc(l * 0.25 + 75))", rgba{0.75, 0.75, 0.75, 1}},
		{"color-mix(in srgb, #000000 15%, transparent)", rgba{0, 0, 0, 0.15}},
	} {
		got, ok := parseColor(tc.in, rgba{})
		if !ok || !near(got.r, tc.want.r) || !near(got.g, tc.want.g) || !near(got.b, tc.want.b) || !near(got.a, tc.want.a) {
			t.Errorf("parseColor(%q) = %+v, %v; want %+v", tc.in, got, ok, tc.want)
		}
	}
}

func TestSelectorMatching(t *testing.T) {
	root, _, err := parseHTML([]byte(`<html lang="ko"><body><div class="balpyo-row"><p class="balpyo-text" id="a">x</p></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	p := root.find(func(n *node) bool { return n.attrs["id"] == "a" })[0]
	for sel, want := range map[string]bool{
		":is(.balpyo-row, .balpyo-col) > :is(.balpyo-text, .balpyo-list)": true,
		".balpyo-row p":                      true,
		"body > p":                           false,
		"p:lang(ko)":                         true,
		"p:not(.balpyo-text)":                false,
		`html[data-balpyo-view="measure"] p`: false,
	} {
		sels := parseSelectorList(sel)
		if len(sels) != 1 {
			t.Fatalf("%q did not parse", sel)
		}
		if got := sels[0].matches(p); got != want {
			t.Errorf("%q matches = %v, want %v", sel, got, want)
		}
	}
	if a, b := parseComplex(":is(.a, #b) p").spec, parseComplex(".a .b p").spec; !b.less(a) {
		t.Errorf(":is() takes the specificity of its most specific argument: %v vs %v", a, b)
	}
}

// layoutBody는 슬라이드 하나짜리 문서를 배치한다 (스테이지 CSS 없이 주어진 마크업 그대로).
func layoutBody(t *testing.T, css, body string) (*Document, map[string]*box) {
	t.Helper()
	src := `<html lang="ko"><head><style>` + vendoredFontCSS(t) + css + `</style></head><body>` +
		`<section class="balpyo-slide" data-slide-index="0" style="position: relative; width: 1280px; height: 720px">` +
		body + `</section></body></html>`
	doc, err := Layout([]byte(src), func(string) ([]byte, bool) { return nil, false })
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*box{}
	for n, b := range doc.Slides[0].boxes {
		if id, ok := n.attrs["id"]; ok {
			byID[id] = b
		}
	}
	return doc, byID
}

const baseCSS = `* { box-sizing: border-box; } body { margin: 0; }`

// 줄어드는 몫은 inner flex base size(padding 제외)에 비례한다 — border-box에 비례하면 padding을
// 가진 항목이 더 많이 줄어든다.
func TestFlexShrinkUsesInnerBase(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="row" style="display: flex; gap: 36px; width: 1152px">`+
		`<div id="a" style="width: 100%; padding: 24px"></div><div id="b" style="width: 100%"></div></div>`)
	if !near(b["a"].w, 570.6383) || !near(b["b"].w, 545.3617) {
		t.Errorf("widths = %.4f, %.4f; want 570.6383, 545.3617", b["a"].w, b["b"].w)
	}
}

func TestGridTemplateAreas(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="g" style="display: grid; width: 1000px; height: 600px; gap: 20px; `+
		`grid-template-columns: 1fr 1fr; grid-template-rows: auto 1fr; grid-template-areas: 'title title' 'left right'">`+
		`<div id="t" style="grid-area: title; height: 80px"></div>`+
		`<div id="l" style="grid-area: left"></div><div id="r" style="grid-area: right"></div></div>`)
	if b["t"].w != 1000 || b["l"].y != 100 || !near(b["l"].h, 500) || !near(b["r"].x, 510) || !near(b["r"].w, 490) {
		t.Errorf("title %+v left %+v right %+v", *b["t"], *b["l"], *b["r"])
	}
}

// 행의 최소 기여는 min-height다 — 높이가 퍼센트(칸에 기댄다)이고 min-height: 0인 항목은 내용이
// 더 커도 `1fr` 행을 굳히지 않는다. 내용 높이를 바닥으로 삼으면 fr 행이 컨테이너를 다 먹고
// 아래 auto 행이 컨테이너 밖으로 밀려난다 (image-full의 media 그림 + caption).
func TestGridRowMinContributionUsesMinHeight(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="g" style="display: grid; width: 1280px; height: 720px; row-gap: 24px; `+
		`grid-template-rows: 1fr auto; grid-template-areas: 'media' 'caption'">`+
		`<div id="m" style="grid-area: media; height: 100%; min-height: 0"><div style="height: 900px"></div></div>`+
		`<div id="c" style="grid-area: caption; height: 25px"></div></div>`)
	if !near(b["m"].y, 0) || !near(b["m"].h, 671) || !near(b["c"].y, 695) || !near(b["c"].h, 25) {
		t.Errorf("media y=%.1f h=%.1f, caption y=%.1f h=%.1f; want media 0+671, caption 695+25",
			b["m"].y, b["m"].h, b["c"].y, b["c"].h)
	}
}

// 여러 auto 행에 걸친 항목이 모자란 높이를 채울 때 행은 성장 한계(내용 높이)까지만 먼저 자라고,
// 항목이 없는 행은 한계가 없어 나머지를 다 받는다. 모든 행이 한계에 닿았을 때만 고르게 넘친다.
// 기대값은 Chromium이 잰 값이다.
func TestGridSpanningItemGrowsRowsUpToLimits(t *testing.T) {
	_, b := layoutBody(t, baseCSS,
		// 둘째 행이 비었다: 첫 행은 내용 높이 40에 머물고 빈 행이 150을 받는다.
		`<div id="g1" style="display: grid; width: 400px; gap: 10px; grid-template-columns: 1fr 1fr">`+
			`<div style="grid-row: span 2; height: 200px"></div><div id="a1"><div style="height: 40px"></div></div></div>`+
			// 세 행 중 가운데만 비었다: 40 · 240 · 20.
			`<div id="g2" style="display: grid; width: 400px; grid-template-columns: 1fr 1fr 1fr; grid-template-rows: auto auto auto">`+
			`<div style="grid-row: span 3; height: 300px"></div><div id="a2" style="height: 40px"></div>`+
			`<div id="c2" style="grid-column: 3; grid-row: 3; height: 20px"></div></div>`+
			// 두 행 모두 한계(40 · 0)에 닿으면 남는 160을 고르게 나눈다: 120 · 80.
			`<div id="g3" style="display: grid; width: 400px; grid-template-columns: 1fr 1fr">`+
			`<div style="grid-row: span 2; height: 200px"></div><div style="height: 40px"></div><div id="b3"></div></div>`)
	if !near(b["a1"].h, 40) {
		t.Errorf("empty second row: first row item h=%.1f, want 40", b["a1"].h)
	}
	if !near(b["a2"].h, 40) || !near(b["c2"].y, 280) {
		t.Errorf("empty middle row: a h=%.1f, c y=%.1f; want 40, 280", b["a2"].h, b["c2"].y)
	}
	if !near(b["b3"].y, 120) || !near(b["b3"].h, 80) {
		t.Errorf("both rows at limit: second row y=%.1f h=%.1f; want 120, 80", b["b3"].y, b["b3"].h)
	}
}

// grid-auto-flow는 자동 배치의 방향과 채우기를 정한다: column은 열 우선으로 채우고, dense는 앞에 남은
// 빈칸으로 되돌아가 채운다. 한 축이 정해진 항목은 그 축이 흐름 방향의 줄이면 자동 항목보다 먼저 놓인다.
// 기대값은 Chromium이 잰 값이다 (x/y는 컨테이너 기준).
func TestGridAutoFlow(t *testing.T) {
	_, b := layoutBody(t, baseCSS,
		`<div style="display: grid; width: 600px; grid-template-columns: repeat(3, 1fr); grid-auto-flow: column; grid-template-rows: repeat(2, 60px)">`+
			`<div id="i1"></div><div id="i2"></div><div id="i3"></div><div id="i4"></div><div id="i5"></div></div>`+
			`<div style="display: grid; width: 600px; grid-auto-flow: column; grid-template-rows: repeat(2, 50px)">`+
			`<div id="j1"></div><div id="j2" style="grid-row: span 2"></div><div id="j3"></div><div id="j4" style="grid-row: 2"></div><div id="j5"></div></div>`+
			`<div style="display: grid; width: 600px; grid-template-columns: repeat(3, 1fr); grid-auto-flow: row dense">`+
			`<div id="d1" style="height: 24px"></div><div id="d2" style="grid-column: span 3; height: 24px"></div><div id="d3" style="height: 24px"></div>`+
			`<div id="d4" style="grid-column: span 2; height: 24px"></div><div id="d5" style="height: 24px"></div></div>`+
			`<div style="display: grid; width: 600px; grid-template-rows: repeat(3, 30px); grid-auto-flow: column dense">`+
			`<div id="e1"></div><div id="e2" style="grid-row: span 3"></div><div id="e3"></div><div id="e4" style="grid-column: 1"></div><div id="e5" style="grid-row: 3"></div></div>`+
			// 기본 흐름(row)에서도 행이 정해진 항목(f2 · f3)이 앞선 자동 항목보다 먼저 첫 행을 차지한다.
			`<div style="display: grid; width: 400px; grid-template-columns: 1fr 1fr; grid-auto-rows: 20px">`+
			`<div id="f1"></div><div id="f2" style="grid-row: 1"></div><div id="f3" style="grid-row: 1"></div><div id="f4" style="grid-column: 1"></div><div id="f5"></div></div>`)
	want := map[string][4]float64{
		"i1": {0, 0, 200, 60}, "i2": {0, 60, 200, 60}, "i3": {200, 0, 200, 60}, "i4": {200, 60, 200, 60}, "i5": {400, 0, 200, 60},
		"j1": {0, 0, 150, 50}, "j2": {150, 0, 150, 100}, "j3": {300, 0, 150, 50}, "j4": {300, 50, 150, 50}, "j5": {450, 0, 150, 50},
		"d1": {0, 0, 200, 24}, "d2": {0, 24, 600, 24}, "d3": {200, 0, 200, 24}, "d4": {0, 48, 400, 24}, "d5": {400, 0, 200, 24},
		"e1": {0, 30, 200, 30}, "e2": {200, 0, 200, 90}, "e3": {0, 60, 200, 30}, "e4": {0, 0, 200, 30}, "e5": {400, 60, 200, 30},
		"f1": {0, 20, 200, 20}, "f2": {0, 0, 200, 20}, "f3": {200, 0, 200, 20}, "f4": {0, 40, 200, 20}, "f5": {200, 40, 200, 20},
	}
	for id, r := range want {
		k := b[id]
		if !near(k.x, r[0]) || !near(k.y, r[1]) || !near(k.w, r[2]) || !near(k.h, r[3]) {
			t.Errorf("%s = (%.1f,%.1f %.1fx%.1f), want (%.0f,%.0f %.0fx%.0f)", id, k.x, k.y, k.w, k.h, r[0], r[1], r[2], r[3])
		}
	}
}

// 행의 최소 기여에 들어가는 퍼센트 padding은 항목의 grid 영역 폭에 대해 푼다 (CSS에서 퍼센트
// padding은 포함 블록의 inline 크기를 기준으로 한다). 0에 대해 풀면 padding이 빠져 `1fr` 행이
// 항목의 padding box보다 작아지고, 항목이 아래 auto 행과 겹친다.
func TestGridRowMinContributionResolvesPercentPadding(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="g" style="display: grid; width: 1280px; height: 150px; row-gap: 24px; `+
		`grid-template-rows: 1fr auto; grid-template-areas: 'media' 'caption'">`+
		`<div id="m" style="grid-area: media; height: 100%; min-height: 0; padding-top: 10%"><div style="height: 900px"></div></div>`+
		`<div id="c" style="grid-area: caption; height: 25px"></div></div>`)
	if !near(b["m"].y, 0) || !near(b["m"].h, 128) || !near(b["c"].y, 152) || !near(b["c"].h, 25) {
		t.Errorf("media y=%.1f h=%.1f, caption y=%.1f h=%.1f; want media 0+128, caption 152+25",
			b["m"].y, b["m"].h, b["c"].y, b["c"].h)
	}
}

// grid 컨테이너의 절대 배치 자식은 grid-area가 정한 영역을 포함 블록으로 쓴다 — 끝 줄이 auto인
// 변은 padding box 끝까지 간다.
func TestAbsoluteInGridArea(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="g" style="display: grid; position: relative; width: 1280px; height: 720px; padding: 64px">`+
		`<div id="k" style="grid-area: 1 / 1; position: absolute; left: 50%; top: 10px; width: 10px; height: 10px"></div></div>`)
	if !near(b["k"].x, 64+0.5*1216) || !near(b["k"].y, 74) {
		t.Errorf("abs child at (%.1f, %.1f), want (672, 74)", b["k"].x, b["k"].y)
	}
}

// 한국어 keep-all: 어절 사이(공백)에서만 접는다.
func TestKeepAllBreaksAtSpaces(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div id="p" style="width: 130px; font-size: 24px; line-height: 1.5; `+
		`font-family: 'Noto Sans', 'Noto Sans CJK KR', sans-serif; word-break: keep-all">슬라이드를 한 번 쓰면</div>`)
	p := b["p"]
	if len(p.lines) < 2 {
		t.Fatalf("want the paragraph to wrap, got %d line(s)", len(p.lines))
	}
	para := buildPara(p.inline)
	for _, w := range para.words() {
		word := strings.TrimSpace(string(para.runes[w.start:w.end]))
		if strings.Contains(word, " ") || (word != "슬라이드를" && word != "한" && word != "번" && word != "쓰면") {
			t.Errorf("break opportunity inside a word: %q", word)
		}
	}
}

// spanXs는 블록의 줄에서 인라인 요소(span)가 시작하는 x를 문서 순서대로 모은다 — 한 span이
// 여러 조각(CJK는 글자마다 끊을 수 있다)이면 첫 조각의 x다.
func spanXs(b *box) []float64 {
	var xs []float64
	prev := b.st
	for _, l := range b.lines {
		for _, f := range l.frags {
			if f.atomic == nil && f.st != b.st && f.st != prev && !f.space {
				xs = append(xs, f.x)
			}
			prev = f.st
		}
	}
	return xs
}

// text-align: justify는 마지막 줄과 강제 줄바꿈 앞 줄을 빼고 남는 폭을 확장 기회(공백, 한자 ·
// 가나 사이)에 고루 나눈다. 기댓값은 Chromium이 잰 span의 x다.
func TestJustifyDistributesSpace(t *testing.T) {
	const font = `width: 300px; font-size: 20px; line-height: 30px; text-align: justify; font-family: 'Noto Sans'`
	_, b := layoutBody(t, baseCSS,
		`<div id="j" style="`+font+`">one <span>two</span> three four <span>five</span> six seven <span>eight</span> nine</div>`+
			`<div id="k" style="`+font+`">one <span>two</span> three<br>four <span>five</span> six seven eight nine ten <span>eleven</span></div>`+
			`<div id="m" style="`+font+`, 'Noto Sans CJK KR'">슬라이드를 한 번 쓰면 <span>웹과</span> 편집 가능한 파워포인트가 <span>나온다</span></div>`+
			`<div id="n" style="`+font+`, 'Noto Sans CJK JP'; width: 290px">日本語の文章を<span>両端</span>揃えにすると文字の間が広がります</div>`+
			`<div id="r" style="`+font+`">one&nbsp;<span>two</span> three four five six seven eight nine</div>`+
			`<div style="`+font+`">one two<span id="ib" style="display: inline-block; width: 20px; height: 10px"></span>three four five six seven eight</div>`)
	for _, tc := range []struct {
		id   string
		want []float64
	}{
		// 첫 줄은 양 끝에 붙고, 마지막 줄은 시작 쪽에 붙는다.
		{"j", []float64{51.9, 225.0, 59.5}},
		// <br> 앞 줄과 마지막 줄은 늘리지 않는다.
		{"k", []float64{41.0, 51.2, 36.1}},
		// 한글은 어절 사이 공백만 늘어난다.
		{"m", []float64{193.9, 157.6}},
		// 한자 · 가나는 글자 사이가 늘어난다 (290px에 14자, 남는 10px을 13곳에).
		{"n", []float64{145.3}},
		// 줄바꿈 없는 공백도 늘어나는 자리다.
		{"r", []float64{51.9}},
	} {
		got := spanXs(b[tc.id])
		if len(got) != len(tc.want) {
			t.Errorf("%s: %d span fragments, want %d", tc.id, len(got), len(tc.want))
			continue
		}
		for i := range got {
			if math.Abs(got[i]-tc.want[i]) > 0.5 {
				t.Errorf("%s: span %d at x=%.1f, want %.1f", tc.id, i, got[i], tc.want[i])
			}
		}
	}
	// 인라인 블록은 늘어나는 자리가 아니고, 앞의 공백이 늘어난 만큼 밀린다.
	if math.Abs(b["ib"].x-86.0) > 0.5 {
		t.Errorf("inline-block at x=%.1f, want 86.0", b["ib"].x)
	}
	if r := b["j"].lines[0].textRect; math.Abs(r.right()-300) > 0.5 {
		t.Errorf("justified line ends at %.1f, want 300", r.right())
	}
}

// 두 문자가 모두 ASCII일 때 Chromium은 '/' 뒤에서 줄을 바꾸지 않는다 — 200px 칸의 긴 URL은
// 넘쳐도 한 줄이다. ASCII가 아닌 글자 앞에서는 UAX #14대로 끊는다.
func TestNoBreakAfterSlashBeforeASCII(t *testing.T) {
	const font = `font-size: 20px; line-height: 30px; font-family: 'Noto Sans'`
	_, b := layoutBody(t, baseCSS,
		`<div id="u" style="width: 200px; `+font+`">aaaaaaaaaa/bbbbbbbbbb</div>`+
			`<div id="v" style="width: 200px; `+font+`">https://example.com/path/to/some/long/resource</div>`+
			`<div id="w" style="width: 30px; `+font+`">1/a</div>`+
			`<div id="x" style="width: 40px; `+font+`">aaaaa/éaaaaa</div>`)
	for id, want := range map[string]float64{"u": 30, "v": 30, "w": 30, "x": 60} {
		if !near(b[id].h, want) {
			t.Errorf("%s: height %.1f, want %.1f", id, b[id].h, want)
		}
	}
}

// 줄에 꼭 맞는 내용. Chromium은 글리프 진행 폭을 1/64px보다 곱게 더한 내용 폭을 1/64px로 올리고,
// 줄 폭에는 1/64px을 더 허용해 견준다. 줄바꿈 기회 너머의 커닝(に와 す 사이 +0.2px)도 폭에 들고,
// 줄이 거기서 끝나면 빠진다. 기댓값은 Chromium이 잰 줄 수와 첫 줄의 텍스트 폭이다.
func TestExactFitLine(t *testing.T) {
	const jp = `日本語の文章を両端揃えにすると`
	const plain = `日本語日本語日本語日本語日本語`
	cases := []struct {
		w, family, text string
		lines           int
		first           float64 // 0이면 보지 않는다
	}{
		// 커닝 때문에 15자가 300px을 넘친다 — 정렬과 상관없다.
		{"300px", "'Noto Sans CJK JP'", jp, 2, 280.2},
		{"300px", "'Noto Sans CJK JP'; text-align: center", jp, 2, 280.2},
		// に가 들어가는지 볼 때도 뒤 글자와의 커닝이 든다.
		{"240px", "'Noto Sans CJK JP'", jp, 2, 220},
		// 줄이 に에서 끝나면 다음 줄 글자와의 커닝은 빠진다.
		{"250px", "'Noto Sans CJK JP'", jp, 2, 240},
		// 꼭 맞으면 한 줄이고, 1/64px 넘침까지는 봐준다.
		{"300px", "'Noto Sans CJK JP'", plain, 1, 300},
		{"299.984375px", "'Noto Sans CJK JP'", plain, 1, 300},
		{"299.96875px", "'Noto Sans CJK JP'", plain, 2, 0},
		// 1/64px보다 작은 진행 폭의 끝자리가 쌓인다.
		{"143.5px", "'Noto Sans'", "Hello world foo", 2, 0},
		{"143.515625px", "'Noto Sans'", "Hello world foo", 2, 0},
		{"143.53125px", "'Noto Sans'", "Hello world foo", 1, 0},
		{"99.25px", "'Noto Sans'", "aaaa bbbb", 2, 0},
		{"99.265625px", "'Noto Sans'", "aaaa bbbb", 1, 0},
	}
	var body string
	for i, c := range cases {
		body += fmt.Sprintf(`<div id="f%d" style="width: %s; font-size: 20px; line-height: 30px; font-family: %s">%s</div>`,
			i, c.w, c.family, c.text)
	}
	_, b := layoutBody(t, baseCSS, body)
	for i, c := range cases {
		box := b[fmt.Sprintf("f%d", i)]
		if len(box.lines) != c.lines {
			t.Errorf("%q in %s: %d lines, want %d", c.text, c.w, len(box.lines), c.lines)
			continue
		}
		if c.first != 0 && math.Abs(box.lines[0].textRect.w-c.first) > 0.05 {
			t.Errorf("%q in %s: first line %.3fpx wide, want %.1f", c.text, c.w, box.lines[0].textRect.w, c.first)
		}
	}
}

// flex 항목의 자동 최소 크기는 min(지정 크기, 내용 기반 최소)다 — 지정 크기가 있어도 내용이 비면
// 컨테이너에 맞게 줄어든다. 지정 크기를 바닥으로 삼으면 항목이 컨테이너 밖으로 넘친다.
// 기댓값은 Chromium이 같은 마크업에 낸 값이다.
func TestFlexAutoMinimumIsSmallerOfSpecifiedAndContent(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="display: flex; flex-direction: column; width: 500px; height: 400px">`+
		`<div id="a" style="height: 390px"></div><div id="b" style="height: 36px"></div></div>`+
		`<div style="display: flex; width: 400px; height: 100px">`+
		`<div id="c" style="width: 400px"></div><div id="d" style="width: 36px"></div></div>`)
	if !near(b["a"].h, 366.1972) || !near(b["b"].y, 366.1972) || !near(b["b"].h, 33.8028) {
		t.Errorf("column: a h=%.4f, b y=%.4f h=%.4f; want 366.1972, 366.1972 + 33.8028", b["a"].h, b["b"].y, b["b"].h)
	}
	if !near(b["c"].w, 366.9725) || !near(b["d"].x, 366.9725) || !near(b["d"].w, 33.0275) {
		t.Errorf("row: c w=%.4f, d x=%.4f w=%.4f; want 366.9725, 366.9725 + 33.0275", b["c"].w, b["d"].x, b["d"].w)
	}
}

// 내용의 min-content가 지정 크기보다 작으면 항목은 거기까지 줄고, 줄일 수 없는 낱말은 지켜진다
// (Chromium: 98.6 + 10.6 — 컨테이너 100px을 넘친다).
func TestFlexAutoMinimumKeepsContentMinimum(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="display: flex; width: 100px; font-size: 20px; font-family: 'Noto Sans'; line-height: 30px">`+
		`<div id="a" style="width: 300px">abcdefghij</div><div id="b" style="width: 300px">x</div></div>`)
	if math.Abs(b["a"].w-98.6) > 0.5 || math.Abs(b["b"].w-10.6) > 0.5 {
		t.Errorf("a w=%.2f, b w=%.2f; want about 98.6 and 10.6", b["a"].w, b["b"].w)
	}
}

// 교차 크기가 auto면 aspect-ratio가 있어도 stretch가 이긴다 — 비율 항목도 줄 높이로 늘어난다
// (Chromium: 208×150).
func TestFlexStretchBeatsAspectRatio(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="display: flex; width: 800px">`+
		`<div id="a" style="width: 208px; aspect-ratio: 16/9"></div><div id="b" style="width: 150px; height: 150px"></div></div>`)
	if !near(b["a"].w, 208) || !near(b["a"].h, 150) {
		t.Errorf("a = %.2f×%.2f; want 208×150", b["a"].w, b["a"].h)
	}
}

// align-items: baseline은 항목의 첫 줄 기준선을 맞춘다. 기준선이 없는 항목은 border box 아래 변이
// 기준선이고, 다른 정렬의 항목은 묶음 밖에서 제 자리에 선다. 중첩 flex 컨테이너의 기준선은 첫
// 항목의 것이다. 열 방향에서는 flex-start다. 기댓값은 Chromium의 값이다 — 글꼴 메트릭의 반올림
// 차이만큼 1px 안을 허용한다.
func TestFlexAlignBaseline(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="display: flex; align-items: baseline; width: 600px; font-family: 'Noto Sans'">`+
		`<div id="a" style="font-size: 48px; line-height: 1.5">Big</div>`+
		`<div id="b" style="font-size: 16px; line-height: 1.5; padding-top: 10px">small</div>`+
		`<div id="c" style="width: 30px; height: 20px"></div>`+
		`<div id="d" style="align-self: flex-start; font-size: 16px">top</div></div>`+
		`<div id="r2" style="display: flex; align-items: baseline; width: 600px; font-family: 'Noto Sans'">`+
		`<div style="font-size: 32px; display: flex"><div style="font-size: 16px; margin-top: 40px">nested</div></div>`+
		`<div id="h" style="font-size: 24px; margin-top: 5px">mid</div></div>`+
		`<div style="display: flex; flex-direction: column; align-items: baseline; width: 600px; font-family: 'Noto Sans'">`+
		`<div id="i" style="font-size: 16px">col</div></div>`)
	for id, want := range map[string]float64{"b": 26, "c": 34, "d": 0, "h": 31, "i": 0} {
		if math.Abs(b[id].y-want) > 1 {
			t.Errorf("%s y = %.2f; want about %.0f", id, b[id].y, want)
		}
	}
	if math.Abs(b["r2"].h-64) > 1 {
		t.Errorf("row height = %.2f; want about 64 (the baseline group's extent)", b["r2"].h)
	}
}

// 여러 줄 flex 컨테이너: 줄의 교차 크기는 항목의 가상 교차 크기(열 방향이면 fit-content 폭)로
// 정하고, align-content: normal이 남는 교차 공간을 줄마다 똑같이 더한 뒤 stretch 항목을 그 줄
// 크기로 늘린다. 줄이 하나여도 여러 줄 컨테이너면 align-content가 그 줄을 옮긴다.
// 기댓값은 Chromium의 값이다.
func TestFlexWrapLineSizes(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="display: flex; flex-wrap: wrap; width: 500px; height: 300px; gap: 10px">`+
		`<div id="a1" style="width: 200px"></div><div id="a2" style="width: 200px; height: 50px"></div>`+
		`<div id="a3" style="width: 200px; height: 80px"></div></div>`+
		`<div style="display: flex; flex-direction: column; flex-wrap: wrap; width: 832px; height: 160px; gap: 12px; font-size: 16px; font-family: 'Noto Sans'">`+
		`<div id="b1" style="height: 36px">w1</div><div id="b2" style="height: 36px">w2</div><div id="b3" style="height: 36px">w3</div>`+
		`<div id="b4" style="height: 36px; width: 100px">w4</div><div id="b5" style="height: 36px; align-self: flex-start">w5</div></div>`+
		`<div style="display: flex; flex-wrap: wrap; align-content: center; width: 500px; height: 100px">`+
		`<div id="c1" style="width: 200px; height: 20px"></div></div>`)
	type r struct{ x, y, w, h float64 }
	for id, want := range map[string]r{
		"a1": {0, 0, 200, 130}, "a2": {210, 0, 200, 50}, "a3": {0, 140, 200, 80},
		"b1": {0, 0, 370.9, 36}, "b3": {0, 96, 370.9, 36}, "b4": {382.9, 0, 100, 36},
		"c1": {0, 40, 200, 20},
	} {
		k := b[id]
		if math.Abs(k.x-want.x) > 0.5 || math.Abs(k.y-want.y) > 0.5 || math.Abs(k.w-want.w) > 0.5 || math.Abs(k.h-want.h) > 0.5 {
			t.Errorf("%s = (%.1f, %.1f %.1f×%.1f); want (%.1f, %.1f %.1f×%.1f)", id, k.x, k.y, k.w, k.h, want.x, want.y, want.w, want.h)
		}
	}
	if math.Abs(b["b5"].x-382.9) > 0.5 || b["b5"].w > 30 {
		t.Errorf("b5 = (%.1f, %.1f×%.1f); want a fit-content item at x 382.9", b["b5"].x, b["b5"].w, b["b5"].h)
	}
}

// fill-rule="evenodd"인 경로는 하위 경로가 겹친 곳을 비운다 — 같은 방향으로 감은 안쪽 사각형이
// 액자의 구멍이 된다. 규칙이 없으면(nonzero) 같은 경로가 꽉 찬다.
func TestSVGFillRuleEvenOdd(t *testing.T) {
	const frame = `M0,0 L100,0 L100,100 L0,100 Z M25,25 L75,25 L75,75 L25,75 Z`
	for _, tc := range []struct {
		name, svg string
		hole      bool
	}{
		{"attribute", `<path d="` + frame + `" fill="#000" fill-rule="evenodd"/>`, true},
		{"inherited property", `<g style="fill-rule: evenodd"><path d="` + frame + `" fill="#000"/></g>`, true},
		{"nonzero default", `<path d="` + frame + `" fill="#000"/>`, false},
	} {
		doc, _ := layoutBody(t, baseCSS, `<svg style="position: absolute; left: 0; top: 0" width="100" height="100" viewBox="0 0 100 100">`+
			tc.svg+`</svg>`)
		img := doc.Render(doc.Slides[0], 1)
		ring, center := img.RGBAAt(10, 50), img.RGBAAt(50, 50)
		if ring.A != 255 {
			t.Errorf("%s: ring not filled: %v", tc.name, ring)
		}
		if gotHole := center != ring; gotHole != tc.hole {
			t.Errorf("%s: center %v, ring %v; want hole %v", tc.name, center, ring, tc.hole)
		}
	}
}

// 걸친 트랙 수가 다른 무리 둘이 같은 트랙을 지날 때, 앞 무리(2행)가 성장 한계를 정해 준 트랙은 뒤
// 무리(3행)에서 다시 한계 없이 자라지 않는다 — 뒤 무리의 남는 높이는 아직 한계가 없던 셋째 행이
// 다 받는다. 행의 시작은 그 행에 놓은 absolute 상자로 잰다 (크기 계산에 끼지 않는다). 기대값은
// Chromium이 잰 값이다: 행 50 · 50 · 200.
func TestGridSpanGroupsDoNotShareGrowableTracks(t *testing.T) {
	_, b := layoutBody(t, baseCSS, `<div style="position: relative; display: grid; width: 300px; `+
		`grid-template-columns: 100px 100px 100px; grid-template-rows: minmax(10px, auto) minmax(10px, auto) minmax(10px, auto)">`+
		`<div style="grid-column: 1; grid-row: 1 / span 2; height: 100px"></div>`+
		`<div style="grid-column: 2; grid-row: 1 / span 3; height: 300px"></div>`+
		`<div id="r1" style="position: absolute; top: 0; grid-column: 3; grid-row: 2"></div>`+
		`<div id="r2" style="position: absolute; top: 0; grid-column: 3; grid-row: 3"></div></div>`)
	if !near(b["r1"].y, 50) || !near(b["r2"].y, 100) {
		t.Errorf("row starts = %.1f, %.1f; want 50, 100", b["r1"].y, b["r2"].y)
	}
}
