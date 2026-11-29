package core

import (
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 블리드(`bleed`)의 값 층이다.
//
// 값은 방향 낱말을 공백으로 이은 것이고(soml.BleedWords), 확정 값은 네 변의 합이다. 늘린 상자의 좌표는 여기서
// 정하지 않는다 — 측정이 끝나야 배치 상자를 알기 때문이다. 값 층이 정하는 것은 **어느 변이 스테이지 끝까지
// 가는가**뿐이고, 두 렌더러가 그 값과 잰 배치 상자로 같은 상자를 계산한다 (soml.Bleed.Extend).

// resolveBleed는 `<shape>` · `<image>`의 `bleed`를 확정한다 — 외관 해석(resolveShape · resolveImage) 뒤에
// 불린다: 회전은 테마의 variant에서도 올 수 있으므로 확정 외관을 보아야 조합을 판정할 수 있다.
func (r *resolver) resolveBleed(elem *soml.Element) {
	attr, ok := elem.Attr(soml.BleedAttr)
	if !ok || !r.hasValue(attr) {
		return
	}
	var bleed soml.Bleed
	for _, word := range strings.Fields(attr.Value) {
		switch word {
		case "x":
			bleed.Left, bleed.Right = true, true
		case "y":
			bleed.Top, bleed.Bottom = true, true
		case "left":
			bleed.Left = true
		case "right":
			bleed.Right = true
		case "top":
			bleed.Top = true
		case "bottom":
			bleed.Bottom = true
		default:
			r.errorf(attr.ValueSpan, "unknown bleed direction %q%s (available values: %s — combine them with spaces, e.g. bleed=%q)",
				word, didYouMean(word, bleedWordList()), bleedWordList(), "top right")
			return
		}
	}
	if bleed.IsZero() {
		r.errorf(attr.ValueSpan, "bleed needs a direction (available values: %s)", bleedWordList())
		return
	}
	if rotated(elem) {
		// 늘린 상자는 축을 따라 스테이지 끝에 닿는 사각형이다. 돌린 상자는 그 끝을 벗어나거나 모서리를 남기므로
		// 두 타깃이 "끝까지"를 같은 뜻으로 그릴 수 없다.
		r.errorf(attr.NameSpan, "bleed cannot be combined with rotate — a rotated box would not meet the stage edge (remove one of them)")
		return
	}
	if style := elem.ImageStyle(); style != nil {
		// 블리드한 그림은 늘린 상자를 **채운다** (cover). contain은 그림을 상자 안에 맞추고 남는 자리를 비우므로
		// 끝까지 닿아야 할 변에 빈 띠가 남는다. 저자가 contain을 적었으면 그 모순을 말하고, 적지 않았으면 언어의
		// 기본값(contain) 대신 cover로 확정한다 — 렌더러는 확정 fit만 읽는다.
		if fit, ok := elem.Attr("fit"); ok && fit.Value == string(soml.FitContain) {
			r.errorf(fit.ValueSpan, "a bleeding image always covers its box — fit=%q would leave a gap at the stage edge (remove fit)", fit.Value)
			return
		}
		style.Fit = soml.FitCover
	}
	elemAppearance(elem).Bleed = &bleed
}

// rotated는 확정 외관이 회전을 가졌는지다 (도형 · 그림).
func rotated(elem *soml.Element) bool {
	if s := elem.ShapeStyle(); s != nil && s.Rotate != nil {
		return true
	}
	if s := elem.ImageStyle(); s != nil && s.Rotate != nil {
		return true
	}
	return false
}

// bleedWordList는 진단에 실을 블리드 낱말 목록이다.
func bleedWordList() string {
	return strings.Join(soml.BleedWords(), ", ")
}
