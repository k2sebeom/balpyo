package soml

// 이 파일은 블리드(`bleed`)의 어휘다.
//
// 블리드는 **그리는 상자**를 스테이지 끝까지 늘리는 선언이다. 배치 상자(흐름이 정한 자리 — 형제가 그 옆 · 아래에
// 놓이는 기준)는 그대로 두고, 그 상자에서 고른 방향의 변만 스테이지의 같은 변으로 옮긴다. 요소가 슬라이드 어디에
// (중첩된 열 안, `<stack>` 안, 컴포넌트 본문 안) 놓였든 같은 뜻이어야 하므로 값은 좌표가 아니라 **방향**이고,
// 늘어난 상자는 측정이 끝난 뒤 잰 배치 상자와 스테이지 크기에서 계산된다 (Bleed.Extend — 두 렌더러와 동일성
// 판정이 같은 함수를 부른다).

// BleedAttr는 블리드 속성 이름이다 — `<shape>`와 `<image>`가 받는다.
const BleedAttr = "bleed"

// Bleed는 확정된 블리드 방향이다. 넷 다 거짓인 값은 블리드 없음이다 (확정 외관에는 nil로 실린다).
type Bleed struct {
	Left, Top, Right, Bottom bool
}

// BleedWords는 블리드 값의 낱말이다 (순서 = 진단 · 문서 순서). 값은 이 낱말을 공백으로 이은 것이고
// (`top right`), `x`는 `left right`, `y`는 `top bottom`이다.
func BleedWords() []string {
	return []string{"x", "y", "left", "right", "top", "bottom"}
}

// IsZero는 고른 방향이 없는지다.
func (b Bleed) IsZero() bool { return !b.Left && !b.Top && !b.Right && !b.Bottom }

// String은 정규 표기다 — 방향을 left · top · right · bottom 순서로 잇는다 (진단 · 트리 표기용).
func (b Bleed) String() string {
	var out string
	for _, side := range []struct {
		on   bool
		name string
	}{{b.Left, "left"}, {b.Top, "top"}, {b.Right, "right"}, {b.Bottom, "bottom"}} {
		if !side.on {
			continue
		}
		if out != "" {
			out += " "
		}
		out += side.name
	}
	return out
}

// Extend는 배치 상자(x, y, w, h — 슬라이드 상대 논리 px)를 이 블리드의 그리는 상자로 늘린다.
//
// 고른 변은 스테이지의 같은 변으로 간다. 이미 스테이지 밖에 있는 변(넘친 요소)은 줄이지 않는다 — 블리드는
// 상자를 키우기만 한다. 고르지 않은 변은 배치 상자의 변 그대로다.
func (b Bleed) Extend(x, y, w, h float64, stage Stage) (float64, float64, float64, float64) {
	left, top, right, bottom := x, y, x+w, y+h
	if b.Left && left > 0 {
		left = 0
	}
	if b.Top && top > 0 {
		top = 0
	}
	if sw := float64(stage.Width); b.Right && right < sw {
		right = sw
	}
	if sh := float64(stage.Height); b.Bottom && bottom < sh {
		bottom = sh
	}
	return left, top, right - left, bottom - top
}

// BleedOf는 요소의 확정 블리드다 (없거나 해석 전이면 nil).
func (e *Element) BleedOf() *Bleed {
	if e.Appearance == nil {
		return nil
	}
	return e.Appearance.Bleed
}
