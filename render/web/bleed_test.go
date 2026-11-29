package web

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/render/route"
)

// 블리드한 도형의 그림 svg는 잰 배치 상자 기준의 음수 오프셋으로 스테이지 끝까지 늘어난다. 박스 div(배치 상자)에는
// 아무것도 더하지 않는다 — 흐름이 그대로여야 잰 좌표가 이 HTML의 좌표다. 잰 박스가 없는 렌더(측정용)는 늘리지 않는다.
func TestBleedShapeInkReachesTheStageEdge(t *testing.T) {
	deck := subsetDeck(t, `<shape type="rect" w="400" h="80" bleed="x top"/>`)
	boxes := map[string]route.Rect{"s0.0": {X: 64, Y: 100, W: 400, H: 80}}
	files, err := NewWithBoxes(func(id string) (route.Rect, bool) { r, ok := boxes[id]; return r, ok }).Render(deck)
	if err != nil {
		t.Fatal(err)
	}
	out := string(files[IndexFile])
	ink := inkOf(t, out, "s0.0")
	for _, want := range []string{"left: -64px", "top: -100px", "width: 1280px", "height: 180px"} {
		if !strings.Contains(ink, want) {
			t.Errorf("늘린 그림에 %q가 없다: %s", want, ink)
		}
	}
	if box := openTagOf(t, out, "s0.0"); strings.Contains(box, "left:") || strings.Contains(box, "margin") {
		t.Errorf("배치 상자에 블리드 선언이 실렸다: %s", box)
	}
	if measured := inkOf(t, renderString(t, deck), "s0.0"); strings.Contains(measured, "left:") {
		t.Errorf("잰 박스 없는 렌더가 그림을 늘렸다: %s", measured)
	}
}

// 블리드한 그림은 `<img>`를 늘린 상자 크기로 두고 음수 margin으로 margin 상자를 배치 상자와 같게 둔다 — 저자 박스가
// 보는 항목 크기는 그대로다. 그림은 늘린 상자를 채운다 (cover).
func TestBleedImageCoversTheGrownBox(t *testing.T) {
	deck := imageDeck(t, `<image src="assets/wide.png" w="400" h="200" bleed="right"/>`)
	boxes := map[string]route.Rect{"s0.0": {X: 800, Y: 64, W: 400, H: 200}}
	files, err := NewWithBoxes(func(id string) (route.Rect, bool) { r, ok := boxes[id]; return r, ok }).Render(deck)
	if err != nil {
		t.Fatal(err)
	}
	img := openTagOf(t, string(files[IndexFile]), "s0.0")
	for _, want := range []string{"width: 480px", "height: 200px", "max-width: none", "margin: 0px -80px 0px 0px", "object-fit: cover"} {
		if !strings.Contains(img, want) {
			t.Errorf("늘린 그림에 %q가 없다: %s", want, img)
		}
	}
	if measured := openTagOf(t, renderString(t, deck), "s0.0"); strings.Contains(measured, "margin") {
		t.Errorf("잰 박스 없는 렌더가 그림을 늘렸다: %s", measured)
	}
}
