package quick

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/k2sebeom/balpyo/internal/testfonts"
)

// vendoredFamilies는 저장소의 테스트 글꼴 파일 이름(`-`까지의 접두) → 가족 이름이다.
var vendoredFamilies = map[string]string{
	"NotoSans-":          "Noto Sans",
	"NotoSerif-":         "Noto Serif",
	"NotoSansDisplay-":   "Noto Sans Display",
	"NotoSansMono-":      "Noto Sans Mono",
	"NotoSansCJKkr-":     "Noto Sans CJK KR",
	"NotoSansCJKjp-":     "Noto Sans CJK JP",
	"NotoSansMonoCJKkr-": "Noto Sans Mono CJK KR",
	"NotoSerifCJKkr-":    "Noto Serif CJK KR",
}

var (
	vendoredOnce sync.Once
	vendoredCSS  string
)

// vendoredFontCSS는 저장소의 테스트 글꼴을 `@font-face`로 싣는 CSS다 — 엔진 테스트가 가족 이름으로 적은 Noto를
// 기계에 설치된 글꼴이 아니라 이 파일로 잰다 (웹 산출물이 실린 글꼴을 싣는 것과 같은 길). 굵기 · 기울기 서술자는
// 적지 않는다: 엔진은 파일의 OS/2를 읽는다.
func vendoredFontCSS(t *testing.T) string {
	t.Helper()
	vendoredOnce.Do(func() {
		files, _ := filepath.Glob(filepath.Join(testfonts.Dir(), "*.[ot]tf"))
		sort.Strings(files)
		var b strings.Builder
		for _, file := range files {
			name := filepath.Base(file)
			family := ""
			for prefix, f := range vendoredFamilies {
				if strings.HasPrefix(name, prefix) {
					family = f
				}
			}
			if family == "" {
				continue
			}
			data, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			b.WriteString(`@font-face { font-family: "` + family + `"; src: url("data:font/ttf;base64,` + base64.StdEncoding.EncodeToString(data) + `"); }` + "\n")
		}
		vendoredCSS = b.String()
	})
	if vendoredCSS == "" {
		t.Fatal("no vendored test fonts in " + testfonts.Dir())
	}
	return vendoredCSS
}
