package testfonts

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// 글자를 모으는 규칙이다 — testdata/fonts/regenerate.py의 TEXT_ROOTS · TEXT_EXTS · SKIP_DIRS와 같다.
var (
	textRoots = []string{"cmd", "core", "internal", "render", "soml", "testdata", "examples"}
	textExts  = map[string]bool{".go": true, ".slide": true, ".json": true, ".css": true, ".html": true, ".md": true, ".txt": true, ".svg": true, ".js": true}
)

// 저장소의 글에 나오는 글자는 전부 서브셋 글꼴에 남아 있어야 한다. 남지 않은 글자는 측정에서 실린 면에 글리프가
// 없어 기계의 대체 글꼴로 그려지고 — 그 글꼴은 기계마다 다르다 — 테스트가 다시 설치 목록에 매인다. 새 글자를
// 쓴 테스트를 더했다면 서브셋을 다시 만든다.
func TestSubsetCoversRepositoryText(t *testing.T) {
	kept := map[rune]bool{}
	f, err := os.Open(filepath.Join(Dir(), "charset.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, "U+") {
			continue
		}
		cp, err := strconv.ParseInt(line[2:], 16, 32)
		if err != nil {
			t.Fatalf("charset.txt: %q", line)
		}
		kept[rune(cp)] = true
	}

	repo := filepath.Join(Dir(), "..", "..")
	skip := filepath.Join(repo, "testdata", "fonts")
	missing := map[rune]string{}
	for _, root := range textRoots {
		err := filepath.WalkDir(filepath.Join(repo, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p == skip || (strings.HasPrefix(d.Name(), ".") && p != filepath.Join(repo, root)) {
					return fs.SkipDir
				}
				return nil
			}
			if !textExts[strings.ToLower(filepath.Ext(p))] {
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for len(data) > 0 {
				r, size := utf8.DecodeRune(data)
				data = data[size:]
				if r == utf8.RuneError && size <= 1 || r < 0x20 || (r >= 0x7F && r < 0xA0) || kept[r] {
					continue
				}
				if _, seen := missing[r]; !seen {
					rel, _ := filepath.Rel(repo, p)
					missing[r] = filepath.ToSlash(rel)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(missing) > 0 {
		var lines []string
		for r, file := range missing {
			lines = append(lines, fmt.Sprintf("U+%04X %q (%s)", r, r, file))
		}
		sort.Strings(lines)
		if len(lines) > 20 {
			lines = append(lines[:20], fmt.Sprintf("… and %d more", len(lines)-20))
		}
		t.Errorf("the test fonts lack %d characters used in the repository — rerun `python3 testdata/fonts/regenerate.py`:\n%s",
			len(missing), strings.Join(lines, "\n"))
	}
}
