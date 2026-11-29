package soml

import "testing"

// 블리드는 도형과 그림의 속성이다 — 파서는 이름만 열고 값은 값 층이 본다.
func TestParseBleed(t *testing.T) {
	runTreeCases(t, []treeCase{
		{
			name: "도형과 그림",
			src:  `<slide><shape type="rect" bleed="x"/><image src="assets/wide.png" bleed="top right"/></slide>`,
			want: `shape[type=rect bleed=x] image[src=assets/wide.png bleed=top right]`,
		},
	})
	runDiagCases(t, []diagCase{
		{
			// 글 상자는 그리는 상자가 곧 글의 자리라 블리드가 없다.
			name: "텍스트에는 없다",
			src:  `<slide><text bleed="x">글</text></slide>`,
			want: []string{"1:14 unknown attribute bleed on <text>"},
		},
	})
}

// 늘린 상자는 고른 변만 스테이지의 같은 변으로 옮기고, 고르지 않은 변은 배치 상자 그대로다.
func TestBleedExtend(t *testing.T) {
	stage := Stage{Width: 1280, Height: 720}
	type rect struct{ x, y, w, h float64 }
	tests := []struct {
		name  string
		bleed Bleed
		in    rect
		want  rect
	}{
		{"없음", Bleed{}, rect{64, 100, 400, 200}, rect{64, 100, 400, 200}},
		{"가로 양쪽", Bleed{Left: true, Right: true}, rect{64, 100, 400, 200}, rect{0, 100, 1280, 200}},
		{"오른쪽", Bleed{Right: true}, rect{640, 64, 576, 592}, rect{640, 64, 640, 592}},
		{"위 오른쪽", Bleed{Top: true, Right: true}, rect{640, 64, 576, 300}, rect{640, 0, 640, 364}},
		{"아래", Bleed{Bottom: true}, rect{64, 500, 100, 100}, rect{64, 500, 100, 220}},
		// 이미 스테이지 밖으로 넘친 변은 줄이지 않는다 — 블리드는 상자를 키우기만 한다.
		{"넘친 변은 그대로", Bleed{Left: true, Right: true}, rect{-20, 0, 1400, 10}, rect{-20, 0, 1400, 10}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y, w, h := tc.bleed.Extend(tc.in.x, tc.in.y, tc.in.w, tc.in.h, stage)
			if got := (rect{x, y, w, h}); got != tc.want {
				t.Errorf("Extend = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestBleedString(t *testing.T) {
	if got := (Bleed{Right: true, Top: true}).String(); got != "top right" {
		t.Errorf("String = %q, want %q", got, "top right")
	}
	if !(Bleed{}).IsZero() || (Bleed{Bottom: true}).IsZero() {
		t.Error("IsZero가 고른 방향을 잘못 센다")
	}
}
