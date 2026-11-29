package pptx

import (
	"fmt"
	"strings"

	"github.com/k2sebeom/balpyo/render/geom"
	"github.com/k2sebeom/balpyo/render/web"
	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 컨테이너 구분선(`<row divider>`·`<col divider>`)의 PPTX 렌더다 — 선 하나가 `p:cxnSp`
// (`prst="line"`, 끝이 붙지 않은 직선) 하나다. PowerPoint에서 "선"을 그리면 생기는 것과 같은 객체라
// 저자가 그대로 선택 · 편집한다.
//
// 자리는 잰 선 박스의 가운데다: 웹은 자식 사이에 흐름 안의 빈 박스를 끼우고 그 테두리 한 변을 선으로
// 칠하므로(render/web/divider.go), 박스의 rect가 곧 선이 차지하는 띠다. `<row>`의 선은 그 띠의 세로
// 중심선, `<col>`의 선은 가로 중심선이고, 굵기는 띠의 폭 · 높이와 같다. 칠 순서는 문서 순서다 — 선은
// 앞 자식의 도형 뒤, 다음 자식의 도형 앞에 온다 (웹에서 선 박스가 두 자식 사이에 있는 것과 같다).

// DividerLine은 잰 선 박스에서 선 도형의 프레임(오프셋 · 크기, px)을 낸다. 세로선은 폭이 0, 가로선은
// 높이가 0인 프레임이다.
func DividerLine(flow soml.ContainerFlow, box geom.Rect) geom.Rect {
	if flow == soml.FlowColumn {
		return geom.Rect{X: box.X, Y: box.Y + box.H/2, W: box.W}
	}
	return geom.Rect{X: box.X + box.W/2, Y: box.Y, H: box.H}
}

// writeDividerShape는 컨테이너 elem의 자식 i 앞 구분선을 쓴다.
func writeDividerShape(b *strings.Builder, deck *soml.Deck, slide *soml.Slide, elem *soml.Element, containerID string, i, shapeID int, g *geom.Geometry) error {
	container := elem.Container()
	id := web.DividerID(containerID, i)
	box, ok := g.Box(id)
	if !ok {
		return fmt.Errorf("%s: %s divider has no measured coordinates", slide.Source, id)
	}
	frame := DividerLine(container.Flow, box.Rect)
	w := func(depth int, line string) {
		b.WriteString("\n" + shapeIndent + strings.Repeat("  ", depth) + line)
	}
	w(0, "<p:cxnSp>")
	w(1, "<p:nvCxnSpPr>")
	w(2, fmt.Sprintf(`<p:cNvPr id="%d" name="%s"/>`, shapeID, escapeXML("divider "+id)))
	w(2, "<p:cNvCxnSpPr/>")
	w(2, "<p:nvPr/>")
	w(1, "</p:nvCxnSpPr>")
	w(1, "<p:spPr>")
	w(2, "<a:xfrm>")
	w(3, fmt.Sprintf(`<a:off x="%d" y="%d"/>`, EMU(frame.X), EMU(frame.Y)))
	w(3, fmt.Sprintf(`<a:ext cx="%d" cy="%d"/>`, EMU(frame.W), EMU(frame.H)))
	w(2, "</a:xfrm>")
	w(2, `<a:prstGeom prst="line">`)
	w(3, "<a:avLst/>")
	w(2, "</a:prstGeom>")
	// 선은 연결선의 `a:ln`과 같다 — 굵기 · 색 · 대시, 양 끝 표식 없음.
	line := soml.ConnectorStyle{Line: *container.Divider, Start: soml.EndNone, End: soml.EndNone}
	if err := writeConnectorLine(w, 2, &line, deck.Theme); err != nil {
		return fmt.Errorf("%s:%s <%s> divider: %w", slide.Source, elem.Span, elem.Name, err)
	}
	w(1, "</p:spPr>")
	w(0, "</p:cxnSp>")
	return nil
}
