package pptx

import (
	"testing"

	"github.com/k2sebeom/balpyo/render/geom"
	"github.com/k2sebeom/balpyo/soml"
)

// 블리드한 도형은 늘린 상자에 그려지지만 글은 배치 상자에 남는다 — 늘어난 몫이 변마다 본문 인셋에 더해진다.
func TestBleedGrowthIsAddedToTheBodyInsets(t *testing.T) {
	layout := geom.Rect{X: 856, Y: 64, W: 360, H: 544}
	drawn := geom.Rect{X: 856, Y: 0, W: 424, H: 608}
	growth := bleedGrowth(layout, drawn)
	if growth != [4]float64{0, 64, 64, 0} {
		t.Fatalf("bleedGrowth = %v, want [0 64 64 0]", growth)
	}
	pad := &soml.Pad{Left: soml.Px(32), Top: soml.Px(32), Right: soml.Px(32), Bottom: soml.Px(32)}
	got, err := bodyInsets(pad, growth)
	if err != nil {
		t.Fatal(err)
	}
	if want := `lIns="304800" tIns="914400" rIns="914400" bIns="304800"`; got != want {
		t.Errorf("bodyInsets = %s, want %s", got, want)
	}
}
