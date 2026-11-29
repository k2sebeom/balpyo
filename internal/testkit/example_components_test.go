package testkit_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/internal/pipeline"
	"github.com/k2sebeom/balpyo/internal/testkit"
	"github.com/k2sebeom/balpyo/render"
	"github.com/k2sebeom/balpyo/soml"
)

// TestExampleThemeComponents는 예제 테마가 정의한 구조 컴포넌트의 게이트다.
//
// 컴포넌트를 쓰는 덱은 그것을 정의하지 않은 테마에서 빌드되지 않는다(폴백이 없다). 예제 덱은 모든 예제
// 테마로 빌드되어야 하므로 테마의 컴포넌트를 쓸 수 없고, 그러면 덱 게이트는 정의를 읽기만 할 뿐 펼친
// 결과를 보지 않는다. 그래서 여기서는 테마의 README가 덱 저자에게 보여 주는 견본(`## Components` 절의
// 첫 html 블록)을 슬라이드 한 장으로 빌드한다.
//
//   - 견본은 그 테마로 두 타깃이 **진단 없이** 빌드된다 (Strict라 넘침 · 겹침 · 모르는 variant가 실패다).
//   - 견본은 그 테마의 컴포넌트를 **전부** 쓴다 — README가 빠뜨린 컴포넌트는 덱 저자에게 보이지 않는다.
//   - 컴포넌트가 없는 다른 예제 테마로는 빌드가 멈추고, 진단마다 없는 컴포넌트와 그것을 정의하는 테마를
//     말한다.
func TestExampleThemeComponents(t *testing.T) {
	themes := testkit.ExampleThemes(t)
	tested := 0
	for _, theme := range themes {
		names := exampleComponentNames(t, theme)
		if len(names) == 0 {
			continue
		}
		tested++
		t.Run(theme.Name, func(t *testing.T) {
			sample := readmeSample(t, theme)
			for _, name := range names {
				if !strings.Contains(sample, "<"+name+" ") && !strings.Contains(sample, "<"+name+">") {
					t.Errorf("README 견본이 <%s>를 쓰지 않는다 — 컴포넌트마다 견본에 한 번은 나와야 한다", name)
				}
			}
			slide := "<slide id=\"components\">\n  <h2>Components</h2>\n" + sample + "</slide>\n"

			built := buildSample(t, themes, theme.Name, slide)
			if built.err != nil {
				t.Fatalf("README 견본이 %s로 빌드되지 않았다: %v\n%s", theme.Name, built.err, built.diags)
			}
			for _, d := range built.diags {
				t.Errorf("README 견본(테마 %s)에 진단이 남았다: %s", theme.Name, d.String())
			}

			for _, other := range themes {
				if other.Name == theme.Name || len(exampleComponentNames(t, other)) > 0 {
					continue
				}
				failed := buildSample(t, themes, other.Name, slide)
				if failed.err == nil {
					t.Errorf("컴포넌트를 정의하지 않은 테마 %s로 견본이 빌드됐다 — 폴백은 없어야 한다", other.Name)
					continue
				}
				if len(failed.diags) == 0 {
					t.Errorf("테마 %s: 진단 없이 실패했다: %v", other.Name, failed.err)
				}
				want := fmt.Sprintf("is a component that theme %q does not define (defined by: %s)", other.Name, theme.Name)
				for _, d := range failed.diags {
					if !strings.Contains(d.Message, want) {
						t.Errorf("테마 %s의 진단 = %s, want …%s", other.Name, d.String(), want)
					}
				}
			}
		})
	}
	if tested == 0 {
		t.Fatal("구조 컴포넌트를 정의한 예제 테마가 없다 — 이 게이트가 아무것도 보지 않는다")
	}
}

// exampleComponentNames는 예제 테마의 `components/*.slide`가 정의하는 이름이다.
func exampleComponentNames(t *testing.T, theme testkit.ExampleTheme) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(theme.Dir, "components", "*.slide"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		def, diags := soml.ParseComponent(filepath.Base(file), string(data))
		if def == nil || diags.HasErrors() {
			t.Fatalf("%s의 정의를 읽을 수 없다: %v", file, diags)
		}
		names = append(names, def.Name)
	}
	return names
}

// readmeSample은 README의 `## Components` 절에서 첫 html 코드 블록을 꺼낸다.
func readmeSample(t *testing.T, theme testkit.ExampleTheme) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(theme.Dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(data), "\n## Components")
	if !found {
		t.Fatalf("%s의 README에 ## Components 절이 없다 — 컴포넌트를 정의한 테마는 그 쓰임새를 README에 적는다", theme.Name)
	}
	if next := strings.Index(section, "\n## "); next >= 0 {
		section = section[:next]
	}
	_, block, found := strings.Cut(section, "```html\n")
	if !found {
		t.Fatalf("%s의 README ## Components 절에 html 견본이 없다", theme.Name)
	}
	block, _, found = strings.Cut(block, "```")
	if !found {
		t.Fatalf("%s의 README html 견본이 닫히지 않았다", theme.Name)
	}
	return block
}

type sampleBuild struct {
	diags soml.Diagnostics
	err   error
}

// buildSample은 예제 테마 전부를 `themes/`에 둔 프로젝트에서 slide 한 장을 themeName으로 빌드한다 —
// 모든 테마가 보여야 진단이 "어느 테마가 정의하는가"를 말할 수 있다. 성공한 빌드는 두 타깃의 산출물과
// PPTX의 유효성까지 본다.
func buildSample(t *testing.T, themes []testkit.ExampleTheme, themeName, slide string) sampleBuild {
	t.Helper()
	project := t.TempDir()
	for _, theme := range themes {
		if err := os.CopyFS(filepath.Join(project, "themes", theme.Name), os.DirFS(theme.Dir)); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"balpyo.json":                 `{"title": "components", "author": "balpyo", "lang": "en", "aspect": "16:9"}`,
		"slides/001_components.slide": slide,
	}
	for name, body := range files {
		path := filepath.Join(project, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	result, err := pipeline.Build(pipeline.Options{
		ProjectDir: project,
		Targets:    []render.Target{render.TargetHTML, render.TargetPPTX},
		OutDir:     t.TempDir(),
		Measurer:   testkit.SharedSession(t),
		Strict:     true,
		Theme:      themeName,
	})
	out := sampleBuild{err: err}
	if result == nil {
		return out
	}
	out.diags = result.Diagnostics
	if err != nil {
		return out
	}
	if len(result.Written) < 2 {
		t.Errorf("산출물이 %v다 — 웹과 PPTX 둘 다 나와야 한다", result.Written)
	}
	for _, name := range result.Written {
		if !strings.HasSuffix(name, ".pptx") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(result.OutDir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		testkit.AssertValidPPTX(t, data)
	}
	return out
}
