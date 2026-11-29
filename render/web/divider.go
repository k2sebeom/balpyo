package web

import (
	"fmt"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 컨테이너 구분선(`<row divider>`·`<col divider>`)의 웹 렌더다.
//
// 선은 **흐름 안의 빈 박스**다: 이웃한 두 자식 사이마다 `<div>` 하나를 끼우고, 그 박스의 테두리 한 변이
// 선이다. 선의 자리를 좌표로 계산하지 않는 이유는 배치 태그의 계약과 같다 — 브라우저가 놓고, 지오메트리
// 패스가 그 박스를 다른 박스처럼 재고, PPTX가 잰 rect의 가운데에 선 도형을 놓는다. 그래서 두 타깃의 선은
// 같은 잰 자리에 있고, 측정 전에 정해지므로 웹 산출물은 지오메트리 없이 그려진다.
//
// 간격의 가운데에 놓이는 방법: 컨테이너의 `gap`을 0으로 내리고 선 박스의 주축 바깥 여백을
// `(gap − 굵기) / 2`로 둔다. 자식 · 여백 · 선 · 여백 · 자식이 차지하는 길이가 저자의 gap과 같고(gap이
// 굵기보다 작으면 선의 굵기만큼 늘어난다), 선은 그 가운데다. `justify`가 남는 공간을 항목 사이에 나눌 때도
// 선 박스가 양옆에서 같은 몫을 받으므로 가운데가 유지된다. 교차축은 `align-self: stretch`로 컨테이너의
// 줄을 가로지른다.

// DividerEl은 구분선 박스의 `data-balpyo-el` 값이다 — 구분선은 저자의 태그가 아니라 컨테이너 속성이
// 만든 박스이므로 태그 이름 대신 이 이름을 단다.
const DividerEl = "divider"

// dividerClass는 구분선 박스의 엔진 CSS 클래스다.
const dividerClass = "balpyo-divider"

// DividerID는 컨테이너 id의 자식 i **앞** 구분선의 식별자다 (`s0.1.d2`). 요소 식별자와 같은 문서 순서
// 대조(geom.Refs)에 들어가므로 규칙의 구현이 하나여야 한다 — 측정 대조 · PPTX · 테스트 하네스가 이
// 함수를 부른다.
func DividerID(containerID string, i int) string {
	return fmt.Sprintf("%s.d%d", containerID, i)
}

// writeDivider는 구분선 박스 하나를 쓴다.
func writeDivider(b *strings.Builder, deck *soml.Deck, container *soml.ContainerLayout, id string) error {
	decls, err := dividerCSS(container, deck.Theme)
	if err != nil {
		return err
	}
	fmt.Fprintf(b, "<div class=%q %s=%q %s=%q aria-hidden=\"true\"%s></div>\n",
		dividerClass, IDAttr, id, ElAttr, DividerEl, styleAttr(decls))
	return nil
}

// dividerCSS는 구분선 박스의 인라인 선언이다 — 선(테두리 한 변)과 주축 바깥 여백.
func dividerCSS(container *soml.ContainerLayout, theme soml.Theme) ([]string, error) {
	line := container.Divider
	style, err := borderStyleValue(line.Style)
	if err != nil {
		return nil, err
	}
	color, err := colorValue(line.Color, theme)
	if err != nil {
		return nil, err
	}
	side, margin := "border-left", "margin: 0 %s"
	if container.Flow == soml.FlowColumn {
		side, margin = "border-top", "margin: %s 0"
	}
	return []string{
		fmt.Sprintf("%s: %spx %s %s", side, formatNumber(line.Width), style, color),
		fmt.Sprintf(margin, dividerMargin(container)),
	}, nil
}

// dividerMargin은 선 박스 한쪽의 주축 바깥 여백이다 — `(gap − 굵기) / 2`. 토큰 간격은 변수 참조로 남는다
// (gap이 웹에서 테마의 리듬을 따르는 것과 같다). gap이 굵기 이하이거나 없으면 0이다: 선이 자기 굵기만큼
// 자리를 차지하고 이웃에 붙는다. 그 판정은 확정 px(Length.Value)로 한다 — `max()`를 CSS에 맡기면 같은 판정을
// 렌더 엔진마다 다시 하게 된다.
func dividerMargin(container *soml.ContainerLayout) string {
	gap := container.Gap
	if gap == nil || gap.Percent || gap.Value <= container.Divider.Width {
		return "0"
	}
	return fmt.Sprintf("calc((%s - %spx) / 2)", lengthValue(*gap), formatNumber(container.Divider.Width))
}

// dividerEngineCSS는 구분선 박스의 엔진 CSS다 — 구분선을 쓴 덱에만 낸다 (쓰지 않은 덱의 산출물이
// 움직이지 않는다). 박스는 줄지도 늘지도 않고(`flex: none` — 주축 크기는 테두리 굵기뿐이다), 교차축을
// 가로지른다.
func dividerEngineCSS() string {
	return `
  /* A divider is an empty in-flow box between two children of a row or col; one border side is
     the line. The container's gap goes to 0 and the box's main-axis margins are (gap - width) / 2,
     so the line sits in the middle of the gap the author wrote. It stretches across the cross axis. */
  .balpyo-divider { flex: none; align-self: stretch; }
`
}
