package web

import (
	"strings"
	"testing"
)

// 구분선은 이웃한 두 자식 사이마다 흐름 안의 빈 박스 하나다 — 첫 자식 앞과 마지막 자식 뒤에는 없고,
// 컨테이너의 gap은 0으로 내려가 선 박스의 바깥 여백이 그 간격을 낸다.
func TestRenderDividerBetweenChildren(t *testing.T) {
	out := renderString(t, subsetDeck(t, `
  <row gap="xl" divider="2 solid fg">
    <p>가</p>
    <p>나</p>
    <p>다</p>
  </row>`))
	row := openTagOf(t, out, "s0.0")
	if !strings.Contains(row, "gap: 0") || strings.Contains(row, "var(--balpyo-space-xl)") {
		t.Errorf("구분선 컨테이너의 gap은 0이다: %s", row)
	}
	for _, id := range []string{"s0.0.d1", "s0.0.d2"} {
		open := openTagOf(t, out, id)
		for _, want := range []string{`class="balpyo-divider"`, `data-balpyo-el="divider"`,
			"border-left: 2px solid var(--balpyo-color-fg)", "margin: 0 calc((var(--balpyo-space-xl) - 2px) / 2)"} {
			if !strings.Contains(open, want) {
				t.Errorf("%s에 %q가 없다: %s", id, want, open)
			}
		}
	}
	if strings.Contains(out, `data-balpyo-id="s0.0.d0"`) || strings.Contains(out, `data-balpyo-id="s0.0.d3"`) {
		t.Errorf("첫 자식 앞 · 마지막 자식 뒤에 선이 생겼다")
	}
	// 문서 순서: 자식 · 선 · 자식 · 선 · 자식.
	order := []string{"s0.0.0", "s0.0.d1", "s0.0.1", "s0.0.d2", "s0.0.2"}
	last := -1
	for _, id := range order {
		at := strings.Index(out, `data-balpyo-id="`+id+`"`)
		if at < last {
			t.Errorf("%s가 문서 순서의 자리에 없다", id)
		}
		last = at
	}
	if !strings.Contains(out, ".balpyo-divider { flex: none; align-self: stretch; }") {
		t.Errorf("구분선의 엔진 CSS가 없다")
	}
}

// `<col>`의 선은 위 테두리이고 여백은 세로축이다. 간격이 선보다 좁으면(또는 없으면) 여백은 0이다 — 선이
// 자기 굵기만큼 자리를 차지한다.
func TestRenderDividerColumnAndNarrowGap(t *testing.T) {
	out := renderString(t, subsetDeck(t, `
  <col gap="16" divider="1 dashed muted"><p>가</p><p>나</p></col>
  <col divider="3 dotted accent2"><p>가</p><p>나</p></col>`))
	if open := openTagOf(t, out, "s0.0.d1"); !strings.Contains(open, "border-top: 1px dashed var(--balpyo-color-muted)") ||
		!strings.Contains(open, "margin: calc((16px - 1px) / 2) 0") {
		t.Errorf("col 구분선: %s", open)
	}
	if open := openTagOf(t, out, "s0.1.d1"); !strings.Contains(open, "border-top: 3px dotted") || !strings.Contains(open, "margin: 0 0") {
		t.Errorf("gap 없는 col 구분선: %s", open)
	}
}

// 구분선을 쓰지 않은 덱의 산출물은 움직이지 않는다 — 엔진 CSS 절이 나가지 않는다.
func TestNoDividerCSSWithoutDividers(t *testing.T) {
	out := renderString(t, subsetDeck(t, `<row gap="xl"><p>가</p><p>나</p></row>`))
	if strings.Contains(out, "balpyo-divider") {
		t.Errorf("구분선이 없는 덱에 구분선 CSS가 나갔다")
	}
}
