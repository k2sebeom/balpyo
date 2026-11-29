package pipeline_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/internal/pipeline"
	"github.com/k2sebeom/balpyo/internal/testfonts"
	"github.com/k2sebeom/balpyo/internal/testkit"
)

// namedFontProject는 heading의 라틴 이름만 "Press Start 2P"로 적은(파일을 잇지 않은) 로컬 테마의 덱이다 —
// 그 글꼴은 이 기계에 설치되어 있지 않다.
func namedFontProject(t *testing.T) string {
	t.Helper()
	return project(t, map[string]string{
		"balpyo.json":              `{"title": "글꼴 디렉토리", "theme": "arcade"}`,
		"themes/arcade/theme.json": `{"name": "arcade", "extends": "minimal"}`,
		"themes/arcade/tokens.json": `{"font": [{"name": "heading", "latin": "Press Start 2P", "ea": "Noto Sans CJK KR",
  "generic": "monospace", "scheme": "major"}]}`,
		"themes/arcade/components.json": `{"text": {"roles": [
  {"name": "title", "font": "heading", "size": 48, "weight": 400, "lineHeight": 1.3, "color": "fg", "align": "start"},
  {"name": "heading", "font": "heading", "size": 32, "weight": 400, "lineHeight": 1.4, "color": "fg", "align": "start"}]}}`,
		"slides/001_title.slide": `<slide><h2 slot="title">PRESS START</h2><p slot="body">본문</p></slide>`,
	})
}

// 빌드에 붙인 글꼴 디렉토리는 운영체제 설치를 대신한다: 파일 안의 가족 이름이 토큰의 이름과 같은 파일이
// 실려, 그 글꼴이 설치되지 않은 기계에서도 --strict 측정이 경고 없이 지난다. 붙이지 않으면 지금처럼 경고다.
func TestFontDirSuppliesNamedFonts(t *testing.T) {
	testkit.RequireChromium(t)
	dir := namedFontProject(t)
	// 저장소의 테스트 글꼴(나머지 토큰의 Noto)에 Press Start 2P를 더한 디렉토리다 — 옵션은 환경 변수를 덮는다.
	fonts := t.TempDir()
	if err := os.CopyFS(fonts, os.DirFS(testfonts.Dir())); err != nil {
		t.Fatal(err)
	}
	press, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "30_theme_fonts", "themes", "arcade", "fonts", "PressStart2P-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fonts, "PressStart2P-Regular.ttf"), press, 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := pipeline.Check(pipeline.Options{ProjectDir: dir, FontDir: fonts, CheckLayout: true, Strict: true})
	if err != nil {
		t.Fatalf("글꼴 디렉토리가 있는데 실패했다: %v\n%s", err, result.Diagnostics)
	}
	if sources := result.Deck.Theme.FontFaces.Sources("Press Start 2P"); len(sources) != 1 || !strings.HasSuffix(sources[0], "/PressStart2P-Regular.ttf") {
		t.Errorf("Press Start 2P faces = %v", sources)
	}

	result, err = pipeline.Check(pipeline.Options{ProjectDir: dir, CheckLayout: true, Strict: true})
	if err == nil || !strings.Contains(fmt.Sprint(result.Diagnostics), `font "Press Start 2P" (heading.latin) is missing from the measuring browser`) {
		t.Errorf("글꼴 디렉토리 없이 경고가 없다: %v\n%s", err, result.Diagnostics)
	}
}

// 없는 글꼴 디렉토리는 조용히 건너뛰지 않는다 — 가리킨 사람은 그 글꼴로 잰다고 믿는다.
func TestFontDirMustExist(t *testing.T) {
	noBrowser(t)
	dir := namedFontProject(t)
	_, err := pipeline.Check(pipeline.Options{ProjectDir: dir, FontDir: filepath.Join(dir, "no-such-fonts")})
	if err == nil || !strings.Contains(err.Error(), "is not a directory") {
		t.Errorf("err = %v", err)
	}
}
