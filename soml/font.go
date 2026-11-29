package soml

import "strings"

// 이 파일은 **글꼴 파일 표**다 — 폰트 토큰이 적은 가족 이름(`latin` · `ea`)에 이어진 파일의 바이트와,
// 그 파일에서 읽은 굵기 · 기울기.
//
// 토큰이 이름으로 남는 이유: PPTX의 fontScheme은 이름만 담고, 저자가 PowerPoint에서 테마 글꼴을 바꿔
// 쓰는 길이 그 이름이다. 파일은 이름의 **뜻을 고정**한다 — 웹 산출물과 측정 브라우저가 기계에 설치된
// 글꼴이 아니라 이 바이트로 그 이름을 그리므로, 같은 덱이 어느 기계에서나 같은 면으로 재진다.
//
// 표가 Theme에 있는 이유는 Assets와 같다: 렌더러는 덱 하나만 읽는 순수 함수이고, 파일을 읽는 자리는
// core 하나다.

// FontFormat은 글꼴 파일의 형식이다 — **내용이 판정한** 윤곽 형식이다 (확장자가 아니다).
//
// 값이 CSS `@font-face`의 `format()` 이름과 같은 문자열인 이유: 웹 렌더러가 그대로 적는다.
type FontFormat string

const (
	// FontTrueType은 TrueType 윤곽(`glyf`)의 sfnt다 (`.ttf`).
	FontTrueType FontFormat = "truetype"
	// FontOpenType은 CFF 윤곽의 sfnt다 (`.otf`).
	FontOpenType FontFormat = "opentype"
)

// MIME은 이 형식의 미디어 타입이다 — 데이터 URI가 적는다.
func (f FontFormat) MIME() string {
	if f == FontOpenType {
		return "font/otf"
	}
	return "font/ttf"
}

// FontFace는 글꼴 파일 하나다 — 한 가족의 한 굵기 · 기울기.
type FontFace struct {
	// Family는 이 면이 그리는 **토큰의 가족 이름**이다 (파일 안의 이름이 아니다). 웹의 `font-family`
	// 스택과 PPTX의 typeface가 이 이름을 적으므로, 면의 이름도 같아야 두 타깃이 한 가족을 가리킨다.
	Family string
	// Weight는 CSS font-weight다 (1~1000 — 파일의 OS/2 usWeightClass).
	Weight int
	// Italic은 기울인 면인지다 (파일의 OS/2 fsSelection · head macStyle).
	Italic bool
	// Format은 내용이 판정한 형식이다.
	Format FontFormat
	// Source는 파일의 자리다 — 진단이 가리키는 이름이다 (`themes/<테마>/fonts/…` · `fonts/…`).
	Source string
	// Bytes는 파일 내용 그대로다. 엔진은 바이트를 고치지 않는다 (서브셋 · 변환 없음).
	Bytes []byte
}

// FontFaces는 글꼴 파일 표다 — 토큰 순서(가족이 처음 나온 순서), 가족 안에서는 이은 순서다. 맵이 아닌
// 이유는 Assets와 같다: 웹 산출물의 `@font-face` 순서가 실행마다 같아야 한다.
type FontFaces []FontFace

// Linked는 family에 이어진 파일이 있는지다. 비교는 대소문자를 무시한다 — CSS의 가족 이름 비교가 그렇다.
func (f FontFaces) Linked(family string) bool {
	for _, face := range f {
		if strings.EqualFold(face.Family, family) {
			return true
		}
	}
	return false
}

// Sources는 family에 이어진 파일의 자리다 (표 순서).
func (f FontFaces) Sources(family string) []string {
	var out []string
	for _, face := range f {
		if strings.EqualFold(face.Family, family) {
			out = append(out, face.Source)
		}
	}
	return out
}
