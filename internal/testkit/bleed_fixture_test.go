package testkit

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/k2sebeom/balpyo/render/geom"
	"github.com/k2sebeom/balpyo/render/web"
	"github.com/k2sebeom/balpyo/soml"
)

// 블리드 픽스처(29_bleed) 수준의 검증이다. 동일성 판정은 덱 + 지오메트리에서 계산한 그리는 상자와 PPTX의 xfrm을
// 맞댄다 — 여기서는 그 판정이 보지 못하는 두 가지를 본다. (1) 사용자가 받는 HTML이 **실제로** 그 상자에 그린다
// (도형은 그림 svg, 그림은 `<img>`). (2) 늘린 상자가 배치를 바꾸지 않는다: 그 HTML을 다시 잰 배치 상자가 측정용
// HTML의 것과 같다.
const bleedFixtureName = "29_bleed"

// bleedTarget은 픽스처에서 블리드를 가진 요소 하나다.
type bleedTarget struct {
	id    string
	elem  *soml.Element
	drawn geom.Rect
}

func TestBleedFixtureDrawsToTheStageEdge(t *testing.T) {
	fixture := fixtureByName(t, bleedFixtureName)
	result := fixture.Build(t)
	deck, g := result.Deck, result.Geometry
	stage := deck.Stage

	var targets []bleedTarget
	for _, slide := range deck.Slides {
		var walk func(node soml.Node, path []int)
		walk = func(node soml.Node, path []int) {
			elem, ok := node.(*soml.Element)
			if !ok {
				return
			}
			if bleed := elem.BleedOf(); bleed != nil {
				id := web.ElementID(slide.Index, path)
				box, ok := g.Box(id)
				if !ok {
					t.Fatalf("%s: 잰 상자가 없다", id)
				}
				drawn := geom.DrawnRect(stage, elem, box.Rect)
				// 고른 변은 스테이지의 같은 변에 닿고, 그 변은 배치 상자보다 바깥이다 (픽스처는 콘텐츠 여백 안에서 시작한다).
				for _, side := range []struct {
					on        bool
					name      string
					got, edge float64
					inside    bool
				}{
					{bleed.Left, "left", drawn.X, 0, box.Rect.X > 0},
					{bleed.Top, "top", drawn.Y, 0, box.Rect.Y > 0},
					{bleed.Right, "right", drawn.Right(), float64(stage.Width), box.Rect.Right() < float64(stage.Width)},
					{bleed.Bottom, "bottom", drawn.Bottom(), float64(stage.Height), box.Rect.Bottom() < float64(stage.Height)},
				} {
					if side.on && (side.got != side.edge || !side.inside) {
						t.Errorf("%s: %s 변 = %v (배치 상자 %s), want 스테이지 끝 %v", id, side.name, side.got, box.Rect, side.edge)
					}
				}
				targets = append(targets, bleedTarget{id: id, elem: elem, drawn: drawn})
			}
			for i, child := range elem.Children {
				walk(child, web.ChildPath(path, i))
			}
		}
		for i, node := range slide.Content {
			walk(node, []int{i})
		}
	}
	if len(targets) < 4 {
		t.Fatalf("블리드한 요소 %d개 — 픽스처의 띠 · 사진 · 패널 · 아래 띠가 다 실리지 않았다", len(targets))
	}

	// PPTX의 객체가 늘린 상자에 놓였다 (EMU 반올림 안에서).
	data, err := os.ReadFile(fixture.Output(t, result, ".pptx"))
	if err != nil {
		t.Fatal(err)
	}
	slides, err := PPTXLayout(PPTXParts(t, data), len(deck.Slides), deck.Theme)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range targets {
		found := false
		for _, s := range slides {
			for _, n := range s.Nodes {
				if n.Name != target.elem.Name+" "+target.id {
					continue
				}
				found = true
				x, y, w, h := rectEMU(target.drawn)
				if n.X != x || n.Y != y || n.W != w || n.H != h {
					t.Errorf("PPTX %s = (%d,%d %d×%d), want 늘린 상자 (%d,%d %d×%d)", n.Name, n.X, n.Y, n.W, n.H, x, y, w, h)
				}
			}
		}
		if !found {
			t.Errorf("PPTX에 %s가 없다", target.id)
		}
	}

	browser := NewBrowser(t)
	browser.Load(t, filepath.Join(result.OutDir, web.IndexFile))

	// (1) 사용자가 받는 HTML의 그림 층이 늘린 상자에 있다. 도형은 박스를 덮는 svg를, 그림은 `<img>` 자신을 잰다.
	for _, target := range targets {
		layer := fmt.Sprintf(`[data-balpyo-id=%q]`, target.id)
		if target.elem.Name == soml.ShapeElement {
			layer += " > svg"
		}
		got := slideRect(t, browser, layer)
		if !nearRect(got, target.drawn) {
			t.Errorf("웹 %s의 그림 = %s, want 늘린 상자 %s", target.id, got, target.drawn)
		}
	}

	// (2) 블리드는 배치를 바꾸지 않는다 — 다른 요소의 상자는 측정용 HTML에서 잰 것과 같다. 블리드한 그림은 잰
	// 요소(`<img>`)가 곧 그림 층이라 늘어난 것이 정상이므로 뺀다. 블리드한 도형의 박스 div는 배치 상자 그대로다.
	skip := map[string]bool{}
	for _, target := range targets {
		if target.elem.Name == soml.ImageElement {
			skip[target.id] = true
		}
	}
	for _, box := range g.Boxes {
		if skip[box.ID] {
			continue
		}
		got := slideRect(t, browser, fmt.Sprintf(`[data-balpyo-id=%q]`, box.ID))
		if !nearRect(got, box.Rect) {
			t.Errorf("웹 %s의 배치 상자 = %s, want 측정한 %s — 블리드가 흐름을 움직였다", box.ID, got, box.Rect)
		}
	}
}

// slideRect는 선택자에 맞는 첫 요소의 슬라이드 상대 사각형이다.
func slideRect(t *testing.T, browser *Browser, selector string) geom.Rect {
	t.Helper()
	var raw json.RawMessage
	browser.Eval(t, fmt.Sprintf(`(() => {
  const el = document.querySelector(%q);
  if (!el) return null;
  const s = el.closest(".balpyo-slide").getBoundingClientRect();
  const r = el.getBoundingClientRect();
  return {x: r.left - s.left, y: r.top - s.top, w: r.width, h: r.height};
})()`, selector), &raw)
	var rect *geom.Rect
	if err := json.Unmarshal(raw, &rect); err != nil || rect == nil {
		t.Fatalf("%s를 찾지 못했다 (%s)", selector, raw)
	}
	return *rect
}

// nearRect는 두 사각형이 반 px 안에서 같은지다 — 브라우저는 1/64px 단위로 배치하고, 산출 CSS는 소수 넷째 자리다.
func nearRect(a, b geom.Rect) bool {
	const eps = 0.5
	return math.Abs(a.X-b.X) < eps && math.Abs(a.Y-b.Y) < eps && math.Abs(a.W-b.W) < eps && math.Abs(a.H-b.H) < eps
}
