package core

import (
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// `divider`는 도형 `border`와 같은 문법으로 확정 선이 되고, 색은 토큰 이름으로 남는다.
func TestResolveDivider(t *testing.T) {
	cases := []struct {
		name, src string
		want      soml.Border
	}{
		{"row 실선", layoutSlide(`<row gap="xl" divider="2 solid fg"><p>가</p><p>나</p></row>`),
			soml.Border{Width: 2, Style: soml.BorderSolid, Color: soml.TokenColor("fg")}},
		{"col 파선", layoutSlide(`<col divider="1 dashed muted"><p>가</p><p>나</p></col>`),
			soml.Border{Width: 1, Style: soml.BorderDashed, Color: soml.TokenColor("muted")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deck, diags := resolveSlide(t, tc.src)
			if len(diags) != 0 {
				t.Fatalf("진단이 없어야 한다: %v", diags)
			}
			var elem *soml.Element
			for _, node := range deck.Slides[0].Content {
				elem = node.(*soml.Element)
			}
			c := elem.Container()
			if c == nil || c.Divider == nil {
				t.Fatalf("구분선이 확정되지 않았다: %s", show(c))
			}
			if *c.Divider != tc.want {
				t.Errorf("구분선 = %s, want %s", show(*c.Divider), show(tc.want))
			}
			if !elem.HasDividerBefore(1) || elem.HasDividerBefore(0) {
				t.Errorf("선은 둘째 자식 앞에만 있어야 한다")
			}
		})
	}
}

// `divider="none"`은 선이 없다는 뜻이다 — 컴포넌트가 넘긴 값으로 선을 끌 수 있다.
func TestResolveDividerNone(t *testing.T) {
	elem := resolvedElement(t, layoutSlide(`<row divider="none"><p>가</p><p>나</p></row>`), "row")
	if c := elem.Container(); c == nil || c.Divider != nil {
		t.Errorf("none은 선을 싣지 않는다: %s", show(c))
	}
}

// 선이 자식 사이가 아닌 자리에 그려지게 하는 배치는 진단이다 — 고칠 자리를 가리킨다.
func TestResolveDividerDiagnostics(t *testing.T) {
	l := layoutSlide
	cases := []struct {
		name      string
		src       string
		line, col int
		contains  []string
	}{
		{"wrap과 함께", l(`<row wrap divider="1 solid fg"><p>가</p><p>나</p></row>`), 2, 22,
			[]string{"divider cannot be combined with wrap on <row>"}},
		{"백분율 gap", l(`<col gap="5%" divider="1 solid fg"><p>가</p><p>나</p></col>`), 2, 13,
			[]string{"takes gap as a space token or a number, not a percentage"}},
		{"자식의 order", l(`<row divider="1 solid fg"><p>가</p><p order="1">나</p></row>`), 2, 40,
			[]string{"order cannot be used on a child of a <row> with a divider"}},
		{"그라디언트", l(`<row divider="2 gradient(accent1 accent2)"><p>가</p><p>나</p></row>`), 2, 17,
			[]string{"a divider is one color"}},
		{"조각 수", l(`<row divider="2 solid"><p>가</p><p>나</p></row>`), 2, 17,
			[]string{"`<width> <style> <color>`"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deck, diag := oneDiag(t, tc.src)
			assertDiag(t, diag, tc.line, tc.col, tc.contains...)
			for _, node := range deck.Slides[0].Content {
				if c := node.(*soml.Element).Container(); c != nil && c.Divider != nil && tc.name != "자식의 order" {
					t.Errorf("진단을 받은 구분선이 실렸다: %s", show(*c.Divider))
				}
			}
		})
	}
}
