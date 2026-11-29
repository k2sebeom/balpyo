package web

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// 이어진 글꼴 파일은 파일마다 @font-face 하나로 인라인된다 — 가족 이름은 토큰의 이름, 굵기 · 기울기는 파일에서
// 읽은 값, 바이트는 데이터 URI다. 같은 표는 같은 바이트를 내고(결정성), 이어진 파일이 없으면 아무것도 내지
// 않는다 (글꼴을 잇지 않은 덱의 산출물이 이 기능 때문에 바뀌지 않는다).
func TestFontFaceCSS(t *testing.T) {
	faces := soml.FontFaces{
		{Family: "Acme Sans", Weight: 400, Format: soml.FontOpenType, Bytes: []byte("regular")},
		{Family: `Odd "Name"`, Weight: 700, Italic: true, Format: soml.FontTrueType, Bytes: []byte("bold")},
	}
	css := fontFaceCSS(faces)
	for _, want := range []string{
		`@font-face { font-family: "Acme Sans"; font-weight: 400; font-style: normal; font-display: block; src: url("data:font/otf;base64,` +
			base64.StdEncoding.EncodeToString([]byte("regular")) + `") format("opentype"); }`,
		`@font-face { font-family: "Odd \"Name\""; font-weight: 700; font-style: italic; font-display: block; src: url("data:font/ttf;base64,` +
			base64.StdEncoding.EncodeToString([]byte("bold")) + `") format("truetype"); }`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS에 %q가 없다:\n%s", want, css)
		}
	}
	if strings.Index(css, "Acme Sans") > strings.Index(css, "Odd") {
		t.Error("규칙 순서가 표의 순서가 아니다")
	}
	if fontFaceCSS(faces) != css {
		t.Error("같은 표가 다른 CSS를 냈다")
	}
	if fontFaceCSS(nil) != "" {
		t.Error("이어진 파일이 없는데 CSS를 냈다")
	}
}
