package geom_test

import (
	"testing"

	"github.com/k2sebeom/balpyo/render/geom"
)

// 구분선 박스는 브라우저가 놓는다 — 선의 가운데가 두 이웃 자식 사이 간격의 가운데이고, 자식 사이의 거리는
// 저자가 쓴 gap 그대로이며, 선은 컨테이너의 교차축을 가로지른다. PPTX는 이 rect의 가운데에 선을 놓으므로
// 여기가 "두 타깃이 같은 자리에 선을 긋는다"의 측정 쪽 절반이다.
func TestMeasureDividerSitsInTheMiddleOfTheGap(t *testing.T) {
	deck := layoutDeck(t, `
  <row gap="2xl" divider="2 solid muted" align="center">
    <text w="200">95%</text>
    <col><text w="160">4.5x</text><text w="160">faster</text></col>
  </row>
  <col gap="md" divider="1 dashed muted">
    <text>Overview</text>
    <text>Solution</text>
  </col>
  <row justify="between" divider="3 dotted fg">
    <text w="100">a</text>
    <text w="100">b</text>
  </row>
  <col divider="4 solid fg"><text>no gap</text><text>below</text></col>`)
	g := measureLayout(t, deck)
	gap := spaceToken(t, deck, "2xl")

	row, a, line, b := boxOf(t, g, "s0.0").Rect, boxOf(t, g, "s0.0.0").Rect, boxOf(t, g, "s0.0.d1").Rect, boxOf(t, g, "s0.0.1").Rect
	if !near(b.X-a.Right(), gap) {
		t.Errorf("자식 사이 거리 = %.2f, want gap %.2f", b.X-a.Right(), gap)
	}
	if !near(line.W, 2) || !near(line.X+line.W/2, (a.Right()+b.X)/2) {
		t.Errorf("세로선 %s이 간격 [%.2f, %.2f]의 가운데에 있지 않다", line, a.Right(), b.X)
	}
	if !near(line.Y, row.Y) || !near(line.H, row.H) {
		t.Errorf("세로선 %s이 row %s의 높이를 가로지르지 않는다 (align=center여도)", line, row)
	}

	col, top, hline, bottom := boxOf(t, g, "s0.1").Rect, boxOf(t, g, "s0.1.0").Rect, boxOf(t, g, "s0.1.d1").Rect, boxOf(t, g, "s0.1.1").Rect
	if md := spaceToken(t, deck, "md"); !near(bottom.Y-top.Bottom(), md) {
		t.Errorf("col 자식 사이 거리 = %.2f, want %.2f", bottom.Y-top.Bottom(), md)
	}
	if !near(hline.H, 1) || !near(hline.Y+hline.H/2, (top.Bottom()+bottom.Y)/2) || !near(hline.W, col.W) {
		t.Errorf("가로선 %s이 간격의 가운데 · col 폭 %s에 있지 않다", hline, col)
	}

	left, dot, right := boxOf(t, g, "s0.2.0").Rect, boxOf(t, g, "s0.2.d1").Rect, boxOf(t, g, "s0.2.1").Rect
	if !near(dot.X+dot.W/2, (left.Right()+right.X)/2) {
		t.Errorf("justify=between의 선 %s이 남는 공간의 가운데에 있지 않다 [%.2f, %.2f]", dot, left.Right(), right.X)
	}

	// 간격보다 굵은 선은 자기 굵기만큼 자리를 차지하고 두 자식에 붙는다.
	above, thick, below := boxOf(t, g, "s0.3.0").Rect, boxOf(t, g, "s0.3.d1").Rect, boxOf(t, g, "s0.3.1").Rect
	if !near(thick.Y, above.Bottom()) || !near(below.Y, thick.Bottom()) || !near(thick.H, 4) {
		t.Errorf("gap 없는 선 %s이 두 자식 %s · %s 사이를 채우지 않는다", thick, above, below)
	}

	// 배치 검사는 선에 대해 말하지 않는다 — 선은 컨테이너 안이고 형제와 겹치지 않는다.
	if diags := geom.Diagnose(deck, g); len(diags) != 0 {
		t.Errorf("구분선 덱에 배치 경고가 났다: %v", diags)
	}
}
