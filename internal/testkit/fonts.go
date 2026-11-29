package testkit

import (
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// AssertFontsLinked는 덱의 테마가 이름으로 적은 글꼴이 **전부 파일로 실렸는지** 본다 (테마 · 프로젝트 · 글꼴
// 디렉토리 어느 자리든).
//
// 픽스처와 예제의 빌드가 이것을 지나는 이유: 실리지 않은 이름은 그 기계에 설치된 글꼴로 재지고, 글꼴이 깔린
// 개발 기계에서는 그 사실이 경고 하나 없이 지나간다 — 테스트가 저장소의 글꼴(testdata/fonts/)이 아니라 설치
// 목록으로 잰 것을 CI에서만, 그것도 간헐적으로 알게 된다. 그래서 글꼴 디렉토리를 붙이지 않은 테스트 실행
// (TestMain에서 testfonts.Use를 빠뜨렸다)이나 저장소에 없는 글꼴을 쓴 테마는 여기서 바로 실패한다.
func AssertFontsLinked(t testing.TB, name string, deck *soml.Deck) {
	t.Helper()
	for _, token := range deck.Theme.Fonts {
		for _, family := range []string{token.Latin, token.EastAsian} {
			if family != "" && !deck.Theme.FontFaces.Linked(family) {
				t.Errorf("%s: theme %q font %q (%s) is not linked to a font file — the build measured with the fonts installed on this machine. "+
					"Tests measure with testdata/fonts/ (testfonts.Use in TestMain); add the family there with testdata/fonts/regenerate.py",
					name, deck.Theme.Name, family, token.Name)
			}
		}
	}
}
