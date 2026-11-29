package core

import (
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// 블리드 값은 방향 낱말의 합이다 — `x`는 좌우, `y`는 위아래.
func TestResolveBleed(t *testing.T) {
	cases := []struct {
		value string
		want  soml.Bleed
	}{
		{"x", soml.Bleed{Left: true, Right: true}},
		{"y", soml.Bleed{Top: true, Bottom: true}},
		{"right", soml.Bleed{Right: true}},
		{"top right", soml.Bleed{Top: true, Right: true}},
		{"  left   bottom ", soml.Bleed{Left: true, Bottom: true}},
		{"x top", soml.Bleed{Left: true, Top: true, Right: true}},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			shape := resolvedElement(t, shapeSlide(`type="rect" h="80" bleed="`+tc.value+`"`), soml.ShapeElement)
			if got := shape.BleedOf(); got == nil || *got != tc.want {
				t.Errorf("<shape bleed=%q>의 블리드 = %v, want %v", tc.value, got, tc.want)
			}
			image := resolvedElement(t, imageSlide(`src="assets/wide.png" bleed="`+tc.value+`"`), soml.ImageElement)
			if got := image.BleedOf(); got == nil || *got != tc.want {
				t.Errorf("<image bleed=%q>의 블리드 = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
	if got := resolvedElement(t, shapeSlide(`type="rect" h="80"`), soml.ShapeElement).BleedOf(); got != nil {
		t.Errorf("bleed를 쓰지 않은 도형의 블리드 = %v, want nil", got)
	}
}

// 틀린 값은 진단이고 블리드를 싣지 않는다. 회전과 함께 쓰면 그리는 상자가 스테이지 끝을 벗어나므로 막는다.
func TestResolveBleedDiagnostics(t *testing.T) {
	cases := []struct {
		name, attrs string
		contains    []string
	}{
		{"모르는 낱말", `type="rect" bleed="rigth"`, []string{`unknown bleed direction "rigth"`, `did you mean "right"?`, "x, y, left, right, top, bottom"}},
		{"값 없음", `type="rect" bleed`, []string{`the bleed attribute needs a value (bleed="x")`}},
		{"빈 값", `type="rect" bleed=""`, []string{"the bleed attribute is empty"}},
		{"공백만", `type="rect" bleed=" "`, []string{"bleed needs a direction"}},
		{"회전", `type="rect" rotate="15" bleed="x"`, []string{"bleed cannot be combined with rotate"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			deck, diags := resolveSlide(t, shapeSlide(tc.attrs))
			if len(diags) != 1 {
				t.Fatalf("진단 %d건, want 1: %v", len(diags), diags)
			}
			for _, want := range tc.contains {
				if !strings.Contains(diags[0].Message, want) {
					t.Errorf("진단 %q에 %q가 없다", diags[0].Message, want)
				}
			}
			if diags[0].Severity != soml.SeverityError {
				t.Errorf("심각도 = %v, want error", diags[0].Severity)
			}
			if got := findElement(t, deck, soml.ShapeElement).BleedOf(); got != nil {
				t.Errorf("틀린 블리드가 실렸다: %v", got)
			}
		})
	}
	// 블리드한 그림은 늘린 상자를 채운다 — fit을 적지 않으면 cover로 확정되고, contain은 모순이다.
	if fit := resolvedImage(t, `src="assets/wide.png" w="400" bleed="right"`).Fit; fit != soml.FitCover {
		t.Errorf("블리드한 그림의 fit = %q, want cover", fit)
	}
	_, contain := resolveSlide(t, imageSlide(`src="assets/wide.png" fit="contain" bleed="right"`))
	if len(contain) != 1 || !strings.Contains(contain[0].Message, "a bleeding image always covers its box") {
		t.Errorf(`fit="contain"과 블리드의 진단 = %v`, contain)
	}

	// 그림의 회전도 같은 규칙이다.
	_, diags := resolveSlide(t, imageSlide(`src="assets/wide.png" rotate="90" bleed="right"`))
	found := false
	for _, d := range diags {
		found = found || strings.Contains(d.Message, "bleed cannot be combined with rotate")
	}
	if !found {
		t.Errorf("회전한 그림의 블리드가 진단되지 않았다: %v", diags)
	}
}
