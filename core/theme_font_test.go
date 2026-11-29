package core

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// 글꼴과 줄높이는 역할만의 것이 아니다 — variant와 컴포넌트 기본값(태그 · 슬롯)도 이 테마의 글꼴
// 토큰 이름과 줄높이 배수를 받는다. 역할은 그대로 남는다: 고정폭 키커는 여전히 본문·제목 역할의
// 크기 규칙 위에 얹힌다.

// fontComponents는 fullComponents에 기본값 · variant 줄을 끼운 components.json이다.
func fontComponents(defaults, variants string) string {
	comps := fullComponents
	if defaults != "" {
		comps = strings.Replace(comps, `"text": { "roles": [`, `"text": { "componentDefaults": [`+defaults+`], "roles": [`, 1)
	}
	if variants != "" {
		comps = strings.Replace(comps, `"text": {`, `"text": { "variants": [`+variants+`],`, 1)
	}
	return comps
}

// 세 자리(태그 기본값 · 슬롯 기본값 · variant)가 같은 두 필드를 패치로 읽는다.
func TestLoadComponentsFontAndLineHeight(t *testing.T) {
	theme, err := loadTheme(memTheme(fullTokens, fontComponents(
		`{"tag":"h3","font":"mono","lineHeight":1.1},{"layout":"stat","slot":"value","font":"heading"}`,
		`{"name":"kicker","font":"mono","size":18},{"name":"tight","lineHeight":1.05}`)), "t")
	if err != nil {
		t.Fatalf("유효한 글꼴 · 줄높이가 실패했다: %v", err)
	}
	comps := theme.components
	if got := comps.textComponentDefaults["h3"]; got.font == nil || *got.font != soml.FontMono || got.lineHeight == nil || *got.lineHeight != 1.1 {
		t.Errorf("h3 기본값 = %+v, want mono · 1.1", got)
	}
	if got := comps.textSlotDefaults["stat/value"]; got.font == nil || *got.font != soml.FontHeading || got.lineHeight != nil {
		t.Errorf("stat/value 기본값 = %+v, want heading · 줄높이 없음", got)
	}
	variants := map[string]textPatch{}
	for _, v := range comps.textVariants {
		variants[v.name] = v.patch
	}
	if got := variants["kicker"]; got.font == nil || *got.font != soml.FontMono || got.lineHeight != nil {
		t.Errorf("kicker = %+v, want mono · 줄높이 없음", got)
	}
	if got := variants["tight"]; got.font != nil || got.lineHeight == nil || *got.lineHeight != 1.05 {
		t.Errorf("tight = %+v, want 글꼴 없음 · 1.05", got)
	}
}

// 없는 글꼴 토큰과 0 이하의 줄높이는 테마 로드 에러다 — 그 variant를 쓴 슬라이드가 없어도 멈춘다.
// 글꼴 에러는 이 테마가 가진 이름을 나열한다.
func TestLoadComponentsFontAndLineHeightErrors(t *testing.T) {
	for _, tc := range []struct{ name, defaults, variants, want string }{
		{"variant의 없는 글꼴", "", `{"name":"kicker","font":"display"}`,
			`text variant "kicker" font "display" is not a font token of this theme (this theme: heading, body, mono)`},
		{"태그 기본값의 없는 글꼴", `{"tag":"h3","font":"serif"}`, "",
			`text.componentDefaults "h3" font "serif" is not a font token of this theme`},
		{"슬롯 기본값의 없는 글꼴", `{"layout":"quote","slot":"quote","font":"serif"}`, "",
			`text.componentDefaults "quote/quote" font "serif" is not a font token of this theme`},
		{"variant의 줄높이 0", "", `{"name":"tight","lineHeight":0}`,
			`text variant "tight" lineHeight 0 must be greater than 0`},
		{"기본값의 음수 줄높이", `{"tag":"h3","lineHeight":-1}`, "",
			`text.componentDefaults "h3" lineHeight -1 must be greater than 0`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadTheme(memTheme(fullTokens, fontComponents(tc.defaults, tc.variants)), "t")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("에러 = %v, want %q", err, tc.want)
			}
		})
	}
}

// 틀린 글꼴 · 줄높이는 고칠 파일의 그 값을 가리킨다 (키 이름이 아니라 값의 줄:칸 — 다른 값 에러와 같다).
func TestFontAndLineHeightErrorsNameTheKey(t *testing.T) {
	for _, tc := range []struct{ name, comps, pos, want string }{
		{"variant 글꼴", "{\"text\": {\"variants\": [\n  {\"name\": \"kicker\", \"font\": \"display\"}\n]}}",
			"2:30", `text variant "kicker" font "display"`},
		{"슬롯 기본값 글꼴", "{\"text\": {\"componentDefaults\": [\n  {\"layout\": \"stat\", \"slot\": \"value\", \"font\": \"serif\"}\n]}}",
			"2:47", `text.componentDefaults "stat/value" font "serif"`},
		{"variant 줄높이", "{\"text\": {\"variants\": [\n  {\"name\": \"tight\", \"lineHeight\": 0}\n]}}",
			"2:35", `text variant "tight" lineHeight 0`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := localTheme("corp", `{"name":"corp","extends":"minimal"}`, "", tc.comps, nil)
			_, diags := themeDeckIn(t, project, "corp", themeProbe)
			if len(diags) != 1 {
				t.Fatalf("진단 %d개, want 1: %v", len(diags), diags)
			}
			d := diags[0]
			if d.File != "themes/corp/components.json" || d.Span.Start.String() != tc.pos {
				t.Errorf("자리 = %s:%s, want themes/corp/components.json:%s (%s)", d.File, d.Span.Start, tc.pos, d.Message)
			}
			if !strings.Contains(d.Message, tc.want) {
				t.Errorf("진단이 %q를 말하지 않는다: %s", tc.want, d.Message)
			}
		})
	}
}

// 캐스케이드: 역할 < 태그 기본값 < 슬롯 기본값 < variant. 역할은 바뀌지 않는다 — 글꼴을 바꾼
// variant를 받은 요소도 자기 역할의 나머지 값(굵기 · 색) 위에 있다.
func TestResolveFontAndLineHeightCascade(t *testing.T) {
	project := localTheme("corp", `{"name":"corp","extends":"minimal"}`, "",
		`{"text": {
		   "componentDefaults": [
		     {"tag": "h3", "font": "mono"},
		     {"layout": "stat", "slot": "value", "font": "heading", "lineHeight": 1.0}
		   ],
		   "variants": [
		     {"name": "kicker", "font": "mono", "size": 18},
		     {"name": "airy", "lineHeight": 1.8},
		     {"name": "plain", "font": "body"}
		   ]}}`, nil)
	tests := []struct {
		name, src, tag string
		role           soml.TextRole
		font           soml.FontRole
		lineHeight     float64
		weight         int
	}{
		{"역할의 글꼴", `<slide><h2>제목</h2></slide>`, "h2", soml.RoleHeading, soml.FontHeading, 1.3, 700},
		{"태그 기본값", `<slide><h3>소제목</h3></slide>`, "h3", soml.RoleHeading, soml.FontMono, 1.3, 700},
		{"variant가 태그 기본값을 이긴다", `<slide><h3 variant="plain">소제목</h3></slide>`, "h3", soml.RoleHeading, soml.FontBody, 1.3, 700},
		{"variant는 역할을 바꾸지 않는다", `<slide><text role="heading" variant="kicker">키커</text></slide>`, "text", soml.RoleHeading, soml.FontMono, 1.3, 700},
		{"슬롯 기본값", `<slide layout="stat"><p slot="value">42%</p></slide>`, "p", soml.RoleBody, soml.FontHeading, 1.0, 400},
		{"variant가 슬롯을 이긴다", `<slide layout="stat"><p slot="value" variant="airy">42%</p></slide>`, "p", soml.RoleBody, soml.FontHeading, 1.8, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deck, diags := themeDeckIn(t, project, "corp", tc.src)
			if len(diags) != 0 {
				t.Fatalf("진단이 없어야 한다: %v", diags)
			}
			style := findElement(t, deck, tc.tag).TextStyle()
			if style == nil {
				t.Fatalf("<%s>의 외관이 해석되지 않았다", tc.tag)
			}
			if style.Role != tc.role || style.Font != tc.font || style.LineHeight != tc.lineHeight || style.Weight != tc.weight {
				t.Errorf("<%s> = %s/%s/%g/%d, want %s/%s/%g/%d", tc.tag,
					style.Role, style.Font, style.LineHeight, style.Weight, tc.role, tc.font, tc.lineHeight, tc.weight)
			}
		})
	}
}

// extends: variant는 이름 단위 한 벌이다 — 자식이 같은 이름을 적으면 부모의 글꼴은 남지 않고, 적지 않은
// 이름은 부모의 글꼴을 물려받는다. 글꼴 이름은 병합된 토큰 표에서 찾는다: 자식이 더한 글꼴 토큰을 부모의
// 표에 없던 이름으로 쓸 수 있다.
func TestExtendsMergesVariantFonts(t *testing.T) {
	parent := localTheme("brine", `{"name":"brine","extends":"minimal"}`, "",
		`{"text":{"variants":[{"name":"kicker","font":"mono","size":18},{"name":"label","font":"mono","lineHeight":1.1}]}}`, nil)
	child := localTheme("b", `{"name":"b","extends":"brine"}`,
		`{"font":[{"name":"display","latin":"Noto Serif","ea":"Noto Serif CJK KR","generic":"serif"}]}`,
		`{"text":{"variants":[{"name":"kicker","size":20},{"name":"hero","font":"display"}]}}`, nil)
	pkg := mustLoadLocal(t, mergeFS(parent, child), "b")
	got := map[string]textPatch{}
	for _, v := range pkg.components.textVariants {
		got[v.name] = v.patch
	}
	if p := got["kicker"]; p.font != nil || p.size == nil || *p.size != 20 {
		t.Errorf("kicker = %+v, want 자식의 한 벌 (글꼴 없음 · 20px)", p)
	}
	if p := got["label"]; p.font == nil || *p.font != soml.FontMono || p.lineHeight == nil || *p.lineHeight != 1.1 {
		t.Errorf("label = %+v, want 부모의 mono · 1.1", p)
	}
	if p := got["hero"]; p.font == nil || *p.font != "display" {
		t.Errorf("hero = %+v, want 자식이 더한 display", p)
	}
}
