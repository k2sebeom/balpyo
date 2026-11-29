package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/internal/testfonts"
	"github.com/k2sebeom/balpyo/internal/themestore"
)

// TestMain은 이 패키지의 모든 테스트를 빈 홈에 묶는다 — 개발자가 ~/.balpyo에 설치한 테마가 CLI
// 테스트의 어휘에 새지 않는다.
func TestMain(m *testing.M) {
	// 저장소의 글꼴로 잰다 — 기계에 설치된 글꼴에 매이지 않는다.
	testfonts.Use()
	home, err := os.MkdirTemp("", "balpyo-home-")
	if err != nil {
		panic(err)
	}
	os.Setenv(themestore.HomeEnv, home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

// isolatedHome은 테스트 하나에 새 홈을 준다.
func isolatedHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv(themestore.HomeEnv, home)
	return home
}

// serveRepo는 codeload 모양으로 저장소 하나를 내는 서버를 themeClient에 건다.
func serveRepo(t *testing.T, files map[string]string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/acme/themes/tar.gz/HEAD" {
			http.NotFound(w, r)
			return
		}
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for name, data := range files {
			tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "themes-main/" + name, Mode: 0o644, Size: int64(len(data))})
			tw.Write([]byte(data))
		}
		tw.Close()
		gz.Close()
		w.Write(buf.Bytes())
	}))
	t.Cleanup(srv.Close)
	prev := themeClient
	themeClient = themestore.Client{BaseURL: srv.URL}
	t.Cleanup(func() { themeClient = prev })
}

// 설치 → 이름으로 빌드 → 목록 → 지우기 → 지운 이름은 알 수 없는 테마. 한 저장소의 테마 둘(상속 관계)이다.
func TestThemeInstallBuildListRemove(t *testing.T) {
	isolatedHome(t)
	serveRepo(t, map[string]string{
		"light/theme.json":       `{"name":"acme","extends":"ink"}`,
		"dark/theme.json":        `{"name":"acme-dark","extends":"acme"}`,
		"dark/layouts/title.css": "display: grid;\ncolor: red;",
	})
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "install", "github.com/acme/themes"}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	for _, want := range []string{"installed 2 themes", "acme", "acme-dark", `"theme": "acme"`} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("설치 출력에 %q가 없다:\n%s", want, stdout.String())
		}
	}
	if !strings.Contains(stderr.String(), "github.com/acme/themes/dark/layouts/title.css") {
		t.Errorf("설치가 CSS 경고를 내지 않았다:\n%s", stderr.String())
	}

	dir := newProject(t)
	if err := os.WriteFile(filepath.Join(dir, "balpyo.json"), []byte(`{"title":"t","theme":"acme-dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	// --strict: 설치한 테마의 CSS 경고는 빌드에서 나지 않는다 (덱 저자가 고칠 수 없다).
	if err := run([]string{"build", "--project", dir, "--strict"}, &stdout, &stderr); err != nil {
		t.Fatalf("설치한 테마로 빌드되지 않았다: %v\nstderr: %s", err, stderr.String())
	}
	html, _ := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	if !strings.Contains(string(html), "#15171B") {
		t.Error("산출물이 상속한 ink의 bg 토큰을 들고 있지 않다")
	}

	stdout.Reset()
	if err := run([]string{"theme", "list", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Built-in", "minimal", "Installed", "acme-dark", "github.com/acme/themes/dark"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("목록에 %q가 없다:\n%s", want, stdout.String())
		}
	}

	stdout.Reset()
	if err := run([]string{"theme", "remove", "acme", "acme-dark"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"build", "--project", dir}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), `unknown theme "acme-dark"`) ||
		!strings.Contains(err.Error(), "or an installed theme") {
		t.Errorf("지운 테마의 이름은 알 수 없는 테마여야 한다: %v", err)
	}
}

// 프로젝트 themes/와 설치한 테마가 겹쳐도 그 이름을 요청하지 않으면 빌드되고, 목록이 겹침을 표시한다.
func TestThemeListMarksClash(t *testing.T) {
	home := isolatedHome(t)
	dir := newProject(t)
	for _, root := range []string{home, dir} {
		theme := filepath.Join(root, "themes", "corp")
		if err := os.MkdirAll(theme, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(theme, "theme.json"), []byte(`{"name":"corp","extends":"minimal"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"build", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatalf("겹친 이름을 요청하지 않았는데 빌드가 멈췄다: %v", err)
	}
	if err := run([]string{"build", "--project", dir, "--theme", "corp"}, &stdout, &stderr); err == nil {
		t.Error("겹친 이름을 요청했는데 빌드됐다")
	}
	stdout.Reset()
	if err := run([]string{"theme", "list", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "no recorded source") || !strings.Contains(stdout.String(), "collides with project themes/") {
		t.Errorf("목록이 출처 없음 · 겹침을 표시하지 않았다:\n%s", stdout.String())
	}
}

func TestThemeCommandErrors(t *testing.T) {
	isolatedHome(t)
	var stdout, stderr bytes.Buffer
	cases := map[string][]string{
		"명령 없음":    {"theme"},
		"모르는 명령":   {"theme", "get"},
		"주소 없음":    {"theme", "install"},
		"GitHub 밖": {"theme", "install", "gitlab.com/acme/themes"},
		"이름 없음":    {"theme", "remove"},
		"없는 테마":    {"theme", "remove", "nope"},
	}
	for name, args := range cases {
		if err := run(args, &stdout, &stderr); err == nil {
			t.Errorf("%s: 에러여야 한다", name)
		}
	}
}

// 로컬 디렉토리에서 설치 → 이름으로 빌드 → 목록이 경로를 출처로 보인다 → 원본을 고치고 update.
// 설치한 것은 사본이라 원본 디렉토리를 지워도 빌드된다.
func TestThemeInstallFromLocalPath(t *testing.T) {
	isolatedHome(t)
	src := filepath.Join(t.TempDir(), "brand")
	for name, data := range map[string]string{
		"theme.json":        `{"name":"acme","extends":"ink"}`,
		"layouts/title.css": "/* v1 */",
	} {
		p := filepath.Join(src, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "install", src}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	for _, want := range []string{"copied and installed 1 theme", "acme", `"theme": "acme"`} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("설치 출력에 %q가 없다:\n%s", want, stdout.String())
		}
	}

	dir := newProject(t)
	if err := os.WriteFile(filepath.Join(dir, "balpyo.json"), []byte(`{"title":"t","theme":"acme"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if err := run([]string{"theme", "list", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "acme") || !strings.Contains(stdout.String(), "brand") {
		t.Errorf("목록이 로컬 출처를 보이지 않았다:\n%s", stdout.String())
	}

	if err := os.WriteFile(filepath.Join(src, "layouts", "title.css"), []byte("/* v2 */"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if err := run([]string{"theme", "update", "acme"}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	home := os.Getenv(themestore.HomeEnv)
	if css, _ := os.ReadFile(filepath.Join(home, "themes", "acme", "layouts", "title.css")); string(css) != "/* v2 */" {
		t.Errorf("update가 원본에서 다시 복사하지 않았다: %q", css)
	}

	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "--project", dir, "--strict"}, &stdout, &stderr); err != nil {
		t.Fatalf("원본을 지운 뒤 설치한 사본으로 빌드되지 않았다: %v\nstderr: %s", err, stderr.String())
	}
	html, _ := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	if !strings.Contains(string(html), "#15171B") {
		t.Error("산출물이 상속한 ink의 bg 토큰을 들고 있지 않다")
	}
}

// 설치한 테마의 그림을 `theme:`으로 가리킨다 — 프로젝트에는 themes/가 없다. 부모에만 있는 그림은 부모의
// 자리, 자식이 덮은 그림은 자식의 자리로 산출물에 놓이고, 쓰지 않은 그림은 나가지 않는다.
func TestInstalledThemeImagesBuildWithoutProjectThemes(t *testing.T) {
	isolatedHome(t)
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "install", filepath.Join("..", "..", "testdata", "fixtures", "19_theme_image", "themes")}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	dir := newProject(t)
	if err := os.WriteFile(filepath.Join(dir, "balpyo.json"), []byte(`{"title":"t","theme":"corp-dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	slide := `<slide><image src="theme:icons/check.png" w="64"/><image src="theme:icons/arrow.png" w="64"/></slide>`
	if err := os.WriteFile(filepath.Join(dir, "slides", "001_title.slide"), []byte(slide), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "--project", dir, "--target", "html", "--strict"}, &stdout, &stderr); err != nil {
		t.Fatalf("설치한 테마의 그림으로 빌드되지 않았다: %v\nstderr: %s", err, stderr.String())
	}
	for path, want := range map[string]bool{
		"themes/corp/assets/icons/check.png":      true,
		"themes/corp-dark/assets/icons/arrow.png": true,
		"themes/corp/assets/icons/arrow.png":      false,
		"themes/corp/assets/cover.png":            false,
	} {
		_, err := os.Stat(filepath.Join(dir, "dist", filepath.FromSlash(path)))
		if (err == nil) != want {
			t.Errorf("dist/%s 있음 = %v, want %v", path, err == nil, want)
		}
	}
}

// theme info: 이름을 빌드와 같은 해석으로 찾아 자리 한 줄 · 부모 한 줄 · README 그대로를 낸다.
func TestThemeInfoPrintsTheReadme(t *testing.T) {
	isolatedHome(t)
	readme := "# acme\n\nUse `theme:icons/alert.png` for incidents only.\n"
	serveRepo(t, map[string]string{
		"theme.json": `{"name":"acme","extends":"ink"}`,
		"README.md":  readme,
	})
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "install", "github.com/acme/themes"}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "see: balpyo theme info acme") {
		t.Errorf("설치 출력이 theme info를 가리키지 않는다:\n%s", stdout.String())
	}

	stdout.Reset()
	if err := run([]string{"theme", "info", "acme"}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	lines := strings.SplitN(stdout.String(), "\n", 4)
	if !strings.HasPrefix(lines[0], "acme — installed theme (") || !strings.HasSuffix(lines[0], filepath.Join("themes", "acme")+")") {
		t.Errorf("첫 줄 = %q", lines[0])
	}
	lines = strings.SplitN(stdout.String(), "\n", 5)
	if lines[1] != "extends ink — see: balpyo theme info ink" || lines[2] != "this theme has no components" || lines[3] != "" {
		t.Errorf("부모 줄 = %q, 컴포넌트 줄 = %q, 빈 줄 = %q", lines[1], lines[2], lines[3])
	}
	if lines[4] != readme {
		t.Errorf("README가 그대로 나오지 않았다: %q", lines[3])
	}
}

func TestThemeInfoBuiltinAndProject(t *testing.T) {
	isolatedHome(t)
	dir := newProject(t)
	theme := filepath.Join(dir, "themes", "corp")
	if err := os.MkdirAll(theme, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(theme, "theme.json"), []byte(`{"name":"corp","extends":"minimal"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "info", "minimal"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stdout.String(), "minimal — built-in theme\nthis theme has no components\n\n# minimal\n") {
		t.Errorf("내장 테마 출력:\n%s", stdout.String())
	}

	stdout.Reset()
	if err := run([]string{"theme", "info", "corp", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	want := "corp — project theme (" + theme + ")\nextends minimal — see: balpyo theme info minimal\n" +
		"this theme has no components\n\nthis theme has no README.md\n"
	if stdout.String() != want {
		t.Errorf("README 없는 프로젝트 테마 출력:\n%q\nwant\n%q", stdout.String(), want)
	}
}

// theme info의 컴포넌트 목록: 머리 줄들 안에 컴포넌트마다 한 줄, 이름순, 물려받은 것 포함. 프로젝트의
// components/(callout)는 테마의 것이 아니라 오르지 않는다.
func TestThemeInfoListsComponents(t *testing.T) {
	isolatedHome(t)
	project := filepath.Join("..", "..", "testdata", "fixtures", "24_components")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "info", "brand", "--project", project}, &stdout, &stderr); err != nil {
		t.Fatalf("%v\nstderr: %s", err, stderr.String())
	}
	want := "brand — project theme (" + filepath.Join(project, "themes", "brand") + ")\n" +
		"extends brand-base — see: balpyo theme info brand-base\n" +
		// 설명은 컴포넌트 줄 아래 두 칸 들여쓴 줄이다 — 대체한 컴포넌트(milestone)는 자식의 설명이다.
		"component milestone params=year slot=yes from=brand file=components/milestone.slide\n" +
		"  One point in time: a diamond marker on a bar, the year and what happened\n" +
		"component step params=icon,label slot=yes from=brand-base file=components/step.slide\n" +
		"  One step of a process: icon tile, label and the description written inside\n" +
		"component steps params= slot=yes from=brand-base file=components/steps.slide\n" +
		"  A row of steps\n" +
		"component timeline params= slot=yes from=brand-base file=components/timeline.slide\n" +
		"  A row of milestones joined into one rail\n" +
		"\nthis theme has no README.md\n"
	if stdout.String() != want {
		t.Errorf("출력:\n%s\nwant\n%s", stdout.String(), want)
	}
}

// 선택 인자는 `?`를 붙여 적고, 자식을 받지 않는 컴포넌트는 slot=no다. 부모를 찾지 못하는 테마도 README는
// 내고, 컴포넌트를 나열할 수 없다는 한 줄을 머리에 적는다.
func TestThemeInfoComponentParamsAndBrokenChain(t *testing.T) {
	isolatedHome(t)
	dir := newProject(t)
	files := map[string]string{
		"themes/corp/theme.json":              `{"name":"corp","extends":"minimal"}`,
		"themes/corp/components/marker.slide": `<define name="marker" params="label tone?"><shape type="ellipse" fill="{tone}"><text>{label}</text></shape></define>`,
		"themes/lost/theme.json":              `{"name":"lost","extends":"nowhere"}`,
		"themes/lost/README.md":               "# lost\n",
	}
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"theme", "info", "corp", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if line := "component marker params=label,tone? slot=no from=corp file=components/marker.slide\n"; !strings.Contains(stdout.String(), line) {
		t.Errorf("출력에 %q가 없다:\n%s", line, stdout.String())
	}

	stdout.Reset()
	if err := run([]string{"theme", "info", "lost", "--project", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	head, readme, _ := strings.Cut(stdout.String(), "\n\n")
	if !strings.Contains(head, "\ncomponents cannot be listed: ") || readme != "# lost\n" {
		t.Errorf("부모 없는 테마 출력:\n%s", stdout.String())
	}
}

func TestThemeInfoErrors(t *testing.T) {
	isolatedHome(t)
	var stdout, stderr bytes.Buffer
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"theme", "info"}, "theme info needs the name of a theme"},
		{[]string{"theme", "info", "a", "b"}, "theme info takes one theme name"},
		{[]string{"theme", "info", "nope"}, `unknown theme "nope"`},
	}
	for _, c := range cases {
		err := run(c.args, &stdout, &stderr)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want %q", c.args, err, c.want)
		}
	}
}
