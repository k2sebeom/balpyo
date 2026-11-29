package web

import (
	"github.com/k2sebeom/balpyo/render/route"
	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 블리드(`bleed`)의 웹 렌더다.
//
// 블리드한 요소의 **배치 상자는 흐름에 그대로 있다** — 측정용 HTML과 사용자가 받는 HTML의 배치가 같아야 잰 좌표가
// 그 HTML의 좌표다. 늘어나는 것은 그림을 그리는 층 하나다: 도형은 박스를 덮는 svg, 그림은 `<img>`다. 그 층을 배치
// 상자 기준의 음수 오프셋으로 스테이지 끝까지 끌어낸다. 오프셋은 CSS가 셀 수 없다 — 요소가 슬라이드 어디(중첩된 열,
// `<stack>`, 컴포넌트 본문)에 놓였는지는 측정이 끝나야 안다. 그래서 잰 박스를 받은 렌더(NewWithBoxes)만 늘리고,
// 측정용 렌더와 잰 박스 없는 렌더는 배치 상자에 그린다 (파이프라인은 블리드가 있는 덱을 언제나 잰다).
//
// 늘린 상자는 soml.Bleed.Extend가 잰 배치 상자와 스테이지 크기로 계산한다 — PPTX의 xfrm과 같은 함수다.

// drawnBox는 이 렌더에서 요소가 그려지는 상자의 조회와, 그 상자를 배치 상자 기준으로 놓는 CSS 틀이다.
//
// 조회는 잰 박스를 모르는 렌더에서 false다. 틀은 블리드가 없거나 잰 박스를 모르면 nil이다 — 그때 그림 층은 엔진 CSS
// 그대로 배치 상자를 덮는다.
func drawnBox(deck *soml.Deck, elem *soml.Element, id string) (func() (route.Rect, bool), []string) {
	box, ok := measuredBox(deck, id)
	drawn := box
	var frame []string
	if bleed := elem.BleedOf(); ok && bleed != nil {
		drawn.X, drawn.Y, drawn.W, drawn.H = bleed.Extend(box.X, box.Y, box.W, box.H, deck.Stage)
		frame = []string{
			"left: " + bleedPx(drawn.X-box.X),
			"top: " + bleedPx(drawn.Y-box.Y),
			"width: " + bleedPx(drawn.W),
			"height: " + bleedPx(drawn.H),
		}
	}
	return func() (route.Rect, bool) { return drawn, ok }, frame
}

// imageBleedCSS는 블리드한 `<img>`의 틀이다 — 늘린 상자의 크기에 음수 margin을 더해 **margin 상자가 잰 배치 상자와
// 같게** 둔다. 그래서 저자 박스(flex 가운데 정렬)가 보는 항목의 크기는 그대로이고, 그림의 테두리 상자만 늘린
// 상자에 놓인다. 확정 fit은 cover다 (블리드한 그림은 늘린 상자를 채운다 — 값 층이 정한다). 이 틀은 fit 선언을
// 대신한다 (imageInkCSS).
//
// `max-*: none`은 contain 계열 선언(`max-width: 100%`)이 늘린 폭을 저자 박스로 되돌리지 못하게 하고, `flex: none`은
// 반올림 몇 만분의 1px 때문에 항목이 줄어드는 것을 막는다.
func imageBleedCSS(deck *soml.Deck, elem *soml.Element, id string) []string {
	box, ok := measuredBox(deck, id)
	bleed := elem.BleedOf()
	if !ok || bleed == nil {
		return nil
	}
	x, y, w, h := bleed.Extend(box.X, box.Y, box.W, box.H, deck.Stage)
	top, right := y-box.Y, (box.X+box.W)-(x+w)
	bottom, left := (box.Y+box.H)-(y+h), x-box.X
	return []string{
		"flex: none",
		"width: " + bleedPx(w),
		"height: " + bleedPx(h),
		"max-width: none",
		"max-height: none",
		"margin: " + bleedPx(top) + " " + bleedPx(right) + " " + bleedPx(bottom) + " " + bleedPx(left),
		"object-fit: cover",
	}
}

// bleedPx는 논리 px 길이다 (소수 네 자리 — 산출물이 결정적이다). 음수 0은 0으로 쓴다.
func bleedPx(v float64) string {
	r := round4(v)
	if r == 0 {
		r = 0
	}
	return formatNumber(r) + "px"
}
