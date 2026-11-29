package pptx

import (
	"fmt"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/render/geom"
)

// 칠한 그림은 blip의 `a:duotone`이다 — 두 색이 같은 테마 색 참조라 모든 픽셀이 그 색이 되고 알파는 남는다.
// 색은 schemeClr로 남아 테마 색을 바꾸거나 장을 뒤집으면(overrideClrMapping) 따라간다. 불투명도는 재색칠 뒤에
// 온다 (칠한 색을 흐리게 한다).
func TestRenderPicTintIsDuotone(t *testing.T) {
	deck := imageDeck(t, fmt.Sprintf("<slide>\n  <image %s tint=\"fg\" opacity=\"0.5\" w=\"320\" h=\"160\"/>\n</slide>", wideSrc))
	pic := picOf(t, slideXML(t, deck, measuredGeometry(t, deck, geom.Rect{X: 64, Y: 64, W: 320, H: 160})))
	want := indentedXML(2, `<a:blip r:embed="rId3">`) +
		indentedXML(3, "<a:duotone>") +
		indentedXML(4, `<a:schemeClr val="tx1"/>`) +
		indentedXML(4, `<a:schemeClr val="tx1"/>`) +
		indentedXML(3, "</a:duotone>") +
		indentedXML(3, `<a:alphaModFix amt="50000"/>`) +
		indentedXML(2, "</a:blip>")
	if !strings.Contains(pic, want) {
		t.Errorf("p:pic에 duotone blip이 없다\nwant%s\n%s", want, pic)
	}
	// 칠하지 않은 그림에는 재색칠이 없다.
	plain := imageDeck(t, fmt.Sprintf("<slide>\n  <image %s w=\"320\" h=\"160\"/>\n</slide>", wideSrc))
	if pic := picOf(t, slideXML(t, plain, measuredGeometry(t, plain, geom.Rect{X: 64, Y: 64, W: 320, H: 160}))); strings.Contains(pic, "duotone") {
		t.Errorf("칠하지 않은 그림에 duotone이 있다\n%s", pic)
	}
}

// 칠한 SVG는 대체 PNG만 가리킨다 — svgBlip을 그리는 소비자(PowerPoint)는 벡터를 그리며 blip의 재색칠을 적용한다고
// 보장되지 않고, 대체 PNG는 모든 소비자가 재색칠해 그린다. 칠하지 않은 쓰임이 없는 SVG의 원본 파트는 패키지에
// 넣지 않는다 (아무 관계도 가리키지 않는 파트가 된다). 같은 SVG를 칠하지 않고도 쓰면 원본 파트가 남는다.
func TestRenderPicTintedSVGUsesTheFallback(t *testing.T) {
	const svgSrc = `src="assets/chip.svg"`
	fallbacks := []geom.Fallback{{Key: "assets/chip.svg", PNG: []byte("\x89PNG\r\n\x1a\nfallback")}}

	tinted := imageDeck(t, fmt.Sprintf("<slide>\n  <image %s tint=\"accent1\"/>\n</slide>", svgSrc))
	g := measuredGeometry(t, tinted, geom.Rect{X: 64, Y: 64, W: 120, H: 120})
	g.Fallbacks = fallbacks
	parts, _ := renderPackage(t, NewWithGeometry(g), tinted)
	pic := picOf(t, parts[slidePart(1)])
	if strings.Contains(pic, "svgBlip") {
		t.Errorf("칠한 SVG가 svgBlip을 가리킨다\n%s", pic)
	}
	if !strings.Contains(pic, `<a:schemeClr val="accent1"/>`) {
		t.Errorf("칠한 SVG에 duotone이 없다\n%s", pic)
	}
	if _, ok := parts["ppt/media/image1.svg"]; ok {
		t.Error("칠한 쓰임뿐인 SVG의 원본 파트가 패키지에 남았다")
	}
	if _, ok := parts["ppt/media/image1.png"]; !ok {
		t.Error("대체 PNG 파트가 없다")
	}
	if strings.Contains(parts[contentTypesPart], `Extension="svg"`) {
		t.Errorf("SVG 파트가 없는데 svg Default가 있다\n%s", parts[contentTypesPart])
	}

	both := imageDeck(t, fmt.Sprintf("<slide>\n  <image %s tint=\"fg\"/>\n  <image %s/>\n</slide>", svgSrc, svgSrc))
	g = measuredGeometry(t, both, geom.Rect{X: 64, Y: 64, W: 120, H: 120}, geom.Rect{X: 300, Y: 64, W: 120, H: 120})
	g.Fallbacks = fallbacks
	parts, _ = renderPackage(t, NewWithGeometry(g), both)
	if _, ok := parts["ppt/media/image1.svg"]; !ok {
		t.Error("칠하지 않은 쓰임이 있는 SVG의 원본 파트가 없다")
	}
	if got := strings.Count(parts[slidePart(1)], "svgBlip"); got != 1 {
		t.Errorf("svgBlip %d개, want 1 (칠하지 않은 그림만)", got)
	}
}
