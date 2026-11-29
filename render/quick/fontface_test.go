package quick

import (
	"encoding/base64"
	"os"
	"testing"
)

// 문서의 @font-face(데이터 URI)를 읽어 그 면으로 잰다 — 브라우저가 그 면으로 재기 때문이다. 이 글꼴(Press Start
// 2P, 30_theme_fonts 픽스처의 테마가 실은 파일)은 모든 글리프의 폭이 1em이라 열 글자의 폭이 10em이다. 시스템에
// 설치되어 있지 않으므로 실린 면을 쓰지 않았다면 대체 글꼴의 폭이 나온다.
func TestLayoutUsesInlinedFontFace(t *testing.T) {
	data, err := os.ReadFile("../../testdata/fixtures/30_theme_fonts/themes/arcade/fonts/PressStart2P-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	css := baseCSS + `
@font-face { font-family: "Arcade Face"; font-weight: 400; font-style: normal; src: url("data:font/ttf;base64,` + base64.StdEncoding.EncodeToString(data) + `") format("truetype"); }
#t { font-family: "Arcade Face", sans-serif; font-size: 20px; position: absolute; white-space: nowrap; }`
	_, boxes := layoutBody(t, css, `<span id="t">MMMMMMMMMM</span>`)
	b, ok := boxes["t"]
	if !ok {
		t.Fatal("상자가 없다")
	}
	if !near(b.w, 200) {
		t.Errorf("폭 = %.2f, want 200 (10글자 × 20px)", b.w)
	}

	faces := parseFontFaces([]string{css})
	if len(faces) != 1 || faces[0].family != "Arcade Face" || len(faces[0].data) != len(data) {
		t.Errorf("faces = %d", len(faces))
	}
	// 데이터 URI가 아닌 src는 읽지 않는다 — 미리보기는 디스크 · 네트워크를 읽지 않는다.
	if got := parseFontFaces([]string{`@font-face { font-family: X; src: url(x.ttf); }`}); len(got) != 0 {
		t.Errorf("바깥 파일을 읽었다: %d", len(got))
	}
}
