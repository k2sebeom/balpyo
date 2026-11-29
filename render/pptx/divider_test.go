package pptx

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/render/geom"
)

// 구분선은 잰 선 박스의 가운데를 지나는 끝이 붙지 않은 직선(`p:cxnSp prst="line"`)이다 — `<row>`는 세로
// 중심선, `<col>`은 가로 중심선이다. 칠 순서는 두 자식 도형 사이다.
func TestRenderDividerLine(t *testing.T) {
	deck := resolvedDeck(t, `<slide id="d">
  <row gap="xl" divider="2 dashed accent1"><p>가</p><p>나</p></row>
  <col divider="1 solid muted"><p>다</p><p>라</p></col>
</slide>
`)
	// 순서: row · p · 선 · p · col · p · 선 · p (geom.Refs의 문서 순서).
	g := measuredGeometry(t, deck,
		geom.Rect{X: 64, Y: 64, W: 400, H: 40},
		geom.Rect{X: 64, Y: 64, W: 100, H: 40},
		geom.Rect{X: 180, Y: 64, W: 2, H: 40},
		geom.Rect{X: 198, Y: 64, W: 100, H: 40},
		geom.Rect{X: 64, Y: 200, W: 300, H: 81},
		geom.Rect{X: 64, Y: 200, W: 300, H: 40},
		geom.Rect{X: 64, Y: 240, W: 300, H: 1},
		geom.Rect{X: 64, Y: 241, W: 300, H: 40},
	)
	xml := slideXML(t, deck, g)
	for _, want := range []string{
		`<p:cNvPr id="3" name="divider s0.0.d1"/>`,
		// 세로선: x = 180 + 1, 폭 0, 높이는 선 박스의 높이.
		`<a:off x="1724025" y="609600"/>`, `<a:ext cx="0" cy="381000"/>`,
		`<a:prstGeom prst="line">`, `<a:ln w="19050">`, `<a:schemeClr val="accent1"/>`, `<a:prstDash val="dash"/>`,
		`<p:cNvPr id="6" name="divider s0.1.d1"/>`,
		// 가로선: y = 240 + 0.5, 높이 0.
		`<a:off x="609600" y="2290763"/>`, `<a:ext cx="2857500" cy="0"/>`,
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("슬라이드에 %q가 없다:\n%s", want, xml)
		}
	}
	first, line, second := strings.Index(xml, `name="p s0.0.0"`), strings.Index(xml, `name="divider s0.0.d1"`), strings.Index(xml, `name="p s0.0.1"`)
	if !(first < line && line < second) {
		t.Errorf("선은 두 자식 도형 사이에 칠해져야 한다 (%d, %d, %d)", first, line, second)
	}
}

// 컨테이너의 등장은 그 안의 선에도 걸린다 — 웹에서 선 박스가 컨테이너와 함께 나타나는 것과 같다.
func TestDividerEntersWithContainer(t *testing.T) {
	deck := resolvedDeck(t, `<slide id="d">
  <row divider="1 solid fg" enter="fade"><p>가</p><p>나</p></row>
</slide>
`)
	g := measuredGeometry(t, deck,
		geom.Rect{X: 64, Y: 64, W: 400, H: 40},
		geom.Rect{X: 64, Y: 64, W: 100, H: 40},
		geom.Rect{X: 164, Y: 64, W: 1, H: 40},
		geom.Rect{X: 165, Y: 64, W: 100, H: 40},
	)
	xml := slideXML(t, deck, g)
	for _, id := range []string{"2", "3", "4"} {
		if !strings.Contains(xml, `<p:spTgt spid="`+id+`"/>`) {
			t.Errorf("도형 %s에 등장 효과가 없다", id)
		}
	}
	if strings.Contains(xml, `<p:bldP spid="3"`) {
		t.Errorf("선은 짓기 목록에 오지 않는다 (연결선과 같다)")
	}
}
