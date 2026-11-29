package core

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/k2sebeom/balpyo/soml"
)

// arcadeTokens는 heading의 라틴 이름에 테마의 글꼴 파일을 잇는 토큰 표다 (files는 JSON 조각).
func arcadeTokens(files string) string {
	return `{"font":[{"name":"heading","latin":"Press Start 2P","ea":"Noto Sans CJK KR","generic":"monospace","scheme":"major",
  "files":` + files + `}]}`
}

// arcadeProject는 minimal을 물려받아 글꼴 파일을 싣는 로컬 테마 하나다.
func arcadeProject(t *testing.T, files string) fstest.MapFS {
	t.Helper()
	fsys := localTheme("arcade", `{"name":"arcade","extends":"minimal"}`, arcadeTokens(files), "", nil)
	fsys["themes/arcade/fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	fsys["themes/arcade/fonts/OFL.txt"] = &fstest.MapFile{Data: []byte("SIL Open Font License")}
	return fsys
}

// 토큰의 files가 테마의 파일을 그 이름에 잇는다: 가족 이름은 토큰의 이름이고, 굵기 · 기울기는 파일에서 온다.
// 가리키지 않은 파일(라이선스 글)은 읽지 않는다.
func TestThemeFontFilesLinkTokenNames(t *testing.T) {
	pkg := mustLoadLocal(t, arcadeProject(t, `{"latin":["fonts/PressStart2P-Regular.ttf"]}`), "arcade")
	faces := pkg.tokens.FontFaces
	if len(faces) != 1 {
		t.Fatalf("faces = %d, want 1", len(faces))
	}
	f := faces[0]
	if f.Family != "Press Start 2P" || f.Weight != 400 || f.Italic || f.Format != soml.FontTrueType ||
		f.Source != "themes/arcade/fonts/PressStart2P-Regular.ttf" || len(f.Bytes) == 0 {
		t.Errorf("face = %s %d %v %s %s (%d bytes)", f.Family, f.Weight, f.Italic, f.Format, f.Source, len(f.Bytes))
	}
	if heading, _ := pkg.tokens.Font(soml.FontHeading); heading.Latin != "Press Start 2P" {
		t.Errorf("토큰은 이름으로 남아야 한다: %+v", heading)
	}
}

// 선언의 잘못은 tokens.json의 그 자리를 가리키는 에러다 — 없는 파일 · fonts/ 밖의 경로 · 이름 없는 슬롯 ·
// 임베딩 금지 · 한 가족에 같은 면 둘.
func TestThemeFontFilesDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files string
		patch func(fstest.MapFS)
		want  string
	}{
		{"없는 파일", `{"latin":["fonts/Missing.ttf"]}`, nil,
			`font token "heading" files.latin points to "fonts/Missing.ttf", which is not in the theme package`},
		{"fonts 밖", `{"latin":["assets/PressStart2P-Regular.ttf"]}`, nil,
			`must be a path under the theme's fonts/`},
		{"정규화되지 않은 경로", `{"latin":["fonts/../fonts/PressStart2P-Regular.ttf"]}`, nil,
			`must be a path under the theme's fonts/`},
		{"이름 없는 슬롯", `{"ea":[]}`, func(fsys fstest.MapFS) {
			fsys["themes/arcade/tokens.json"] = &fstest.MapFile{Data: []byte(`{"font":[{"name":"mono","latin":"Noto Sans Mono","files":{"ea":["fonts/PressStart2P-Regular.ttf"]}}]}`)}
		}, `font token "mono" files.ea links files, but the token has no ea font name`},
		{"임베딩 금지", `{"latin":["fonts/PressStart2P-Regular.ttf"]}`, func(fsys fstest.MapFS) {
			fsys["themes/arcade/fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: sfntPatch(t, pressStartBytes(t), "OS/2", 8, 0x0002)}
		}, `themes/arcade/fonts/PressStart2P-Regular.ttf forbids embedding: OS/2 fsType is 0x0002 (bit 1, restricted license embedding)`},
		{"형식이 틀린 파일", `{"latin":["fonts/Broken.ttf"]}`, func(fsys fstest.MapFS) {
			fsys["themes/arcade/fonts/Broken.ttf"] = &fstest.MapFile{Data: []byte("not a font at all")}
		}, `themes/arcade/fonts/Broken.ttf is not a TrueType or OpenType font`},
		{"같은 면 둘", `{"latin":["fonts/PressStart2P-Regular.ttf","fonts/Copy.ttf"]}`, func(fsys fstest.MapFS) {
			fsys["themes/arcade/fonts/Copy.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
		}, `font "Press Start 2P" has two files for 400 normal (themes/arcade/fonts/PressStart2P-Regular.ttf and themes/arcade/fonts/Copy.ttf)`},
	} {
		project := arcadeProject(t, tc.files)
		if tc.patch != nil {
			tc.patch(project)
		}
		_, diags := themeDeckIn(t, project, "arcade", `<slide><p>본문</p></slide>`)
		if len(diags) != 1 || diags[0].Severity != soml.SeverityError {
			t.Fatalf("%s: diags = %v, want one error", tc.name, diags)
		}
		d := diags[0]
		if !strings.Contains(d.Message, tc.want) {
			t.Errorf("%s: message = %q, want %q", tc.name, d.Message, tc.want)
		}
		if d.File != "themes/arcade/tokens.json" || d.Span.Start.Line == 0 {
			t.Errorf("%s: 자리 = %s:%d, want themes/arcade/tokens.json의 줄", tc.name, d.File, d.Span.Start.Line)
		}
	}
}

// 한 가족은 한 번만 잇는다 — 같은 목록이면 한 번으로 치고, 다른 목록이면 어느 쪽이 그 이름을 그리는지 정할
// 수 없으므로 에러다.
func TestThemeFontFamilyLinkedOnce(t *testing.T) {
	same := localTheme("arcade", `{"name":"arcade","extends":"minimal"}`, `{"font":[
  {"name":"heading","latin":"Press Start 2P","scheme":"major","files":{"latin":["fonts/PressStart2P-Regular.ttf"]}},
  {"name":"body","latin":"Press Start 2P","scheme":"minor","files":{"latin":["fonts/PressStart2P-Regular.ttf"]}}]}`, "", nil)
	same["themes/arcade/fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	if faces := mustLoadLocal(t, same, "arcade").tokens.FontFaces; len(faces) != 1 {
		t.Errorf("같은 목록을 두 번 이으면 면은 하나다: %d", len(faces))
	}

	differ := localTheme("arcade", `{"name":"arcade","extends":"minimal"}`, `{"font":[
  {"name":"heading","latin":"Press Start 2P","scheme":"major","files":{"latin":["fonts/PressStart2P-Regular.ttf"]}},
  {"name":"body","latin":"Press Start 2P","scheme":"minor","files":{"latin":["fonts/Other.ttf"]}}]}`, "", nil)
	differ["themes/arcade/fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	differ["themes/arcade/fonts/Other.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	_, err := loadThemeNamed(differ, "arcade")
	if err == nil || !strings.Contains(err.Error(), `font token "body" files.latin links font "Press Start 2P" again with different files (font token "heading" files.latin already links it)`) {
		t.Errorf("err = %v", err)
	}
}

// 상속: 자식은 부모의 글꼴 파일을 물려받는다 — 토큰을 다시 적지 않으면 부모의 링크가 그대로이고, 다시 적은
// 토큰은 부모의 fonts/ 파일을 가리킬 수 있다 (파일의 자리는 그 파일을 가진 테마다).
func TestThemeFontFilesInheritThroughExtends(t *testing.T) {
	parent := arcadeProject(t, `{"latin":["fonts/PressStart2P-Regular.ttf"]}`)
	plain := mergeFS(parent, localTheme("arcade-dark", `{"name":"arcade-dark","extends":"arcade"}`, "", "", nil))
	faces := mustLoadLocal(t, plain, "arcade-dark").tokens.FontFaces
	if len(faces) != 1 || faces[0].Source != "themes/arcade/fonts/PressStart2P-Regular.ttf" {
		t.Errorf("물려받은 면 = %+v", faces)
	}

	relinked := mergeFS(parent, localTheme("arcade-dark", `{"name":"arcade-dark","extends":"arcade"}`,
		`{"font":[{"name":"body","latin":"Press Start 2P","ea":"Noto Sans CJK KR","scheme":"minor","files":{"latin":["fonts/PressStart2P-Regular.ttf"]}}]}`, "", nil))
	faces = mustLoadLocal(t, relinked, "arcade-dark").tokens.FontFaces
	if len(faces) != 1 || faces[0].Source != "themes/arcade/fonts/PressStart2P-Regular.ttf" {
		t.Errorf("부모의 파일을 가리킨 면 = %+v", faces)
	}

	// 자식이 같은 경로에 파일을 두면 파일 단위 병합으로 자식의 파일이 이긴다.
	shadow := mergeFS(relinked, fstest.MapFS{"themes/arcade-dark/fonts/PressStart2P-Regular.ttf": &fstest.MapFile{Data: pressStartBytes(t)}})
	faces = mustLoadLocal(t, shadow, "arcade-dark").tokens.FontFaces
	if len(faces) != 1 || faces[0].Source != "themes/arcade-dark/fonts/PressStart2P-Regular.ttf" {
		t.Errorf("자식의 파일 = %+v", faces)
	}
}

// fontDeck은 project의 테마로 덱을 해석한다 (에셋 패스는 시험이 돈다).
func fontDeck(t *testing.T, project fstest.MapFS, theme string) *soml.Deck {
	t.Helper()
	deck, diags := themeDeckIn(t, project, theme, `<slide><p>본문</p></slide>`)
	if len(diags) != 0 {
		t.Fatalf("값 층 진단: %v", diags)
	}
	return deck
}

// 프로젝트의 fonts/는 파일이 스스로 부르는 가족 이름으로 토큰에 잇는다 — 테마를 고치지 않고(내장 테마도)
// 이름뿐인 글꼴을 싣는다. 쓰이지 않는 파일은 판정만 하고 싣지 않는다 (임베딩 금지여도 에러가 아니다).
func TestProjectFontsLinkByFamilyName(t *testing.T) {
	project := localTheme("plain", `{"name":"plain","extends":"minimal"}`,
		`{"font":[{"name":"heading","latin":"Press Start 2P","ea":"Noto Sans CJK KR","scheme":"major"}]}`, "", nil)
	project["fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	project["fonts/OFL.txt"] = &fstest.MapFile{Data: []byte("license")}
	restricted := sfntPatch(t, pressStartBytes(t), "OS/2", 8, 0x0002)
	deck := fontDeck(t, project, "plain")
	if d := ResolveAssets(deck, project); len(d) != 0 {
		t.Fatalf("에셋 진단: %v", d)
	}
	faces := deck.Theme.FontFaces
	if len(faces) != 1 || faces[0].Source != "fonts/PressStart2P-Regular.ttf" || faces[0].Family != "Press Start 2P" {
		t.Fatalf("faces = %+v", faces)
	}

	// 실리는 파일이 임베딩을 금지하면 그 파일을 가리키는 에러다.
	project["fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: restricted}
	deck = fontDeck(t, project, "plain")
	d := ResolveAssets(deck, project)
	if len(d) != 1 || d[0].File != "fonts/PressStart2P-Regular.ttf" || !strings.Contains(d[0].Message, "bit 1, restricted license embedding") {
		t.Errorf("diags = %v", d)
	}

	// 받지 않는 형식은 쓰이는지 알 수 없어도 에러다 — 저자는 그 파일이 쓰인다고 믿는다.
	project["fonts/PressStart2P-Regular.ttf"] = &fstest.MapFile{Data: pressStartBytes(t)}
	project["fonts/Other.woff2"] = &fstest.MapFile{Data: []byte("wOF2")}
	deck = fontDeck(t, project, "plain")
	d = ResolveAssets(deck, project)
	if len(d) != 1 || d[0].File != "fonts/Other.woff2" || !strings.Contains(d[0].Message, "font file is a WOFF2 file") {
		t.Errorf("diags = %v", d)
	}
}

// 우선순위: 프로젝트의 fonts/ > 테마가 실은 파일 > 빌드에 붙인 글꼴 디렉토리 > 설치된 글꼴(링크 없음).
// 한 가족은 한 자리에서 통째로 온다.
func TestFontLinkPrecedence(t *testing.T) {
	bold := sfntPatch(t, pressStartBytes(t), "OS/2", 4, 700)
	fontDir := fstest.MapFS{
		"PressStart2P-Regular.ttf": &fstest.MapFile{Data: pressStartBytes(t)},
		"PressStart2P-Bold.ttf":    &fstest.MapFile{Data: bold},
		"README.md":                &fstest.MapFile{Data: []byte("test fonts")},
	}
	sources := func(deck *soml.Deck) string {
		var out []string
		for _, f := range deck.Theme.FontFaces {
			out = append(out, f.Source)
		}
		return strings.Join(out, ",")
	}
	run := func(project fstest.MapFS, theme string, dir fstest.MapFS) string {
		t.Helper()
		fsys := WithFontDir(project, nil, "")
		if dir != nil {
			fsys = WithFontDir(project, dir, "/opt/fonts")
		}
		deck, diags := themeDeckIn(t, fsys, theme, `<slide><p>본문</p></slide>`)
		if len(diags) != 0 {
			t.Fatalf("값 층 진단: %v", diags)
		}
		if d := ResolveAssets(deck, fsys); len(d) != 0 {
			t.Fatalf("에셋 진단: %v", d)
		}
		return sources(deck)
	}

	// 테마가 실었으면 글꼴 디렉토리보다 테마의 파일이다.
	themed := arcadeProject(t, `{"latin":["fonts/PressStart2P-Regular.ttf"]}`)
	if got := run(themed, "arcade", fontDir); got != "themes/arcade/fonts/PressStart2P-Regular.ttf" {
		t.Errorf("테마 > 글꼴 디렉토리: %s", got)
	}
	// 프로젝트의 fonts/는 테마의 파일도 이긴다.
	withProject := mergeFS(themed, fstest.MapFS{"fonts/my/PressStart2P.ttf": &fstest.MapFile{Data: pressStartBytes(t)}})
	if got := run(withProject, "arcade", fontDir); got != "fonts/my/PressStart2P.ttf" {
		t.Errorf("프로젝트 > 테마: %s", got)
	}
	// 이름뿐인 테마에서는 글꼴 디렉토리가 그 가족의 면을 전부 싣는다 (경로순).
	named := localTheme("plain", `{"name":"plain","extends":"minimal"}`,
		`{"font":[{"name":"heading","latin":"Press Start 2P","ea":"Noto Sans CJK KR","scheme":"major"}]}`, "", nil)
	if got := run(named, "plain", fontDir); got != "/opt/fonts/PressStart2P-Bold.ttf,/opt/fonts/PressStart2P-Regular.ttf" {
		t.Errorf("글꼴 디렉토리: %s", got)
	}
	// 아무 데도 없으면 링크가 없다 — 측정이 설치된 글꼴을 묻는다.
	if got := run(named, "plain", nil); got != "" {
		t.Errorf("링크 없음: %s", got)
	}
}
