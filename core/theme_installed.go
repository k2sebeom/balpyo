package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **설치한 테마**의 자리다 — `balpyo theme install`이 홈(`~/.balpyo`)의 `themes/<이름>/`에
// 놓은 테마를 내장·프로젝트 로컬과 같은 어휘로 보이게 한다.
//
// 홈의 구조는 내장 테마의 임베드 FS · 프로젝트 루트와 같다 (`themes/<이름>/`). 그래서 로더는 세 번째
// 자리를 새 코드 없이 읽는다 — 다른 것은 "어느 FS인가"뿐이다.

// projectFS는 프로젝트 루트에 설치한 테마의 홈을 붙인 파일 시스템이다.
//
// 파일 열기는 전부 프로젝트 루트로 간다: 슬라이드 수집·에셋 해석·로컬 테마는 지금처럼 프로젝트 상대
// 경로를 읽는다. 홈은 테마 이름을 찾는 자리(locateTheme)만 본다. 인자 하나에 싣는 이유는
// Resolve·ResolveAssets의 시그니처가 이미 "프로젝트 루트 하나"이고, 설치한 테마를 몰라도 되는 호출자
// (테스트·프리뷰)가 nil이나 os.DirFS를 그대로 넘길 수 있어야 한다는 것이다.
type projectFS struct {
	root      fs.FS
	installed fs.FS
	// fontDir · fontDirName은 프로젝트 밖의 글꼴 디렉토리와 진단에 적을 그 이름이다 (WithFontDir).
	fontDir     fs.FS
	fontDirName string
}

// WithFontDir는 fsys에 **글꼴 디렉토리**(dir)를 붙인다 — 프로젝트의 `fonts/`와 같은 규칙(파일의 가족
// 이름으로 토큰에 잇는다)으로 읽히되, 우선순위는 프로젝트 · 테마의 링크 아래, 설치된 글꼴 위다
// (font_link.go). name은 진단에 적을 그 디렉토리의 이름이다. dir이 nil이면 fsys를 그대로 돌려준다.
//
// 기계 하나의 글꼴 공급이다: 빌드 · 테스트가 운영체제에 글꼴을 설치하는 대신 디렉토리 하나를 가리킨다.
func WithFontDir(fsys fs.FS, dir fs.FS, name string) fs.FS {
	if dir == nil {
		return fsys
	}
	if p, ok := fsys.(*projectFS); ok {
		cp := *p
		cp.fontDir, cp.fontDirName = dir, name
		return &cp
	}
	return &projectFS{root: fsys, fontDir: dir, fontDirName: name}
}

// fontDirOf는 fsys에 붙은 글꼴 디렉토리와 그 이름이다 (없으면 nil).
func fontDirOf(fsys fs.FS) (fs.FS, string) {
	if p, ok := fsys.(*projectFS); ok {
		return p.fontDir, p.fontDirName
	}
	return nil, ""
}

// WithInstalledThemes는 프로젝트 루트(project)에 설치한 테마의 홈(home)을 붙인다. home이 nil이면
// project를 그대로 돌려준다. project가 nil이면 프로젝트 파일은 없고 내장·설치한 테마만 보인다.
func WithInstalledThemes(project, home fs.FS) fs.FS {
	if home == nil {
		return project
	}
	if p, ok := project.(*projectFS); ok {
		cp := *p
		cp.installed = home
		return &cp
	}
	return &projectFS{root: project, installed: home}
}

func (p *projectFS) Open(name string) (fs.File, error) {
	if p.root == nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return p.root.Open(name)
}

// ReadLink와 Lstat은 프로젝트 루트의 링크를 그대로 보인다 — 감싼 FS가 링크를 숨기면 에셋 패스가
// 프로젝트 밖을 가리키는 링크를 빌드에서만 놓친다. 루트가 링크를 모르는 FS이면 링크가 없는 것과 같다.
func (p *projectFS) ReadLink(name string) (string, error) {
	if sym, ok := p.root.(fs.ReadLinkFS); ok {
		return sym.ReadLink(name)
	}
	return "", &fs.PathError{Op: "readlink", Path: name, Err: fs.ErrInvalid}
}

func (p *projectFS) Lstat(name string) (fs.FileInfo, error) {
	if sym, ok := p.root.(fs.ReadLinkFS); ok {
		return sym.Lstat(name)
	}
	if p.root == nil {
		return nil, &fs.PathError{Op: "lstat", Path: name, Err: fs.ErrNotExist}
	}
	return fs.Stat(p.root, name)
}

// installedFS는 fsys에 붙은 설치한 테마의 홈이다 (없으면 nil).
func installedFS(fsys fs.FS) fs.FS {
	if p, ok := fsys.(*projectFS); ok {
		return p.installed
	}
	return nil
}

// InstalledThemeNames는 fsys에 붙은 홈에 설치한 테마 이름이다 (정렬). 홈이 없거나 비었으면 빈 목록이다.
func InstalledThemeNames(fsys fs.FS) []string {
	return themeDirNames(installedFS(fsys))
}

// ThemeHeader는 테마 매니페스트에서 설치가 알아야 하는 두 필드다 — 부를 이름과 상속하는 부모.
type ThemeHeader struct {
	Name    string
	Extends string
}

// ReadThemeHeader는 fsys의 dir/theme.json에서 이름과 부모를 읽는다. 받은 저장소에서 테마를 찾는
// 쪽(설치)이 쓴다 — 매니페스트의 모양을 아는 자리가 이 패키지 하나여야 한다.
func ReadThemeHeader(fsys fs.FS, dir string) (ThemeHeader, error) {
	data, err := fs.ReadFile(fsys, path.Join(dir, "theme.json"))
	if err != nil {
		return ThemeHeader{}, fmt.Errorf("cannot read theme.json: %w", err)
	}
	var m themeManifest
	if err := json.Unmarshal(trimBOM(data), &m); err != nil {
		return ThemeHeader{}, fmt.Errorf("cannot parse %s/theme.json: %w", dir, err)
	}
	if m.Name == "" {
		return ThemeHeader{}, errors.New(dir + "/theme.json has no name")
	}
	return ThemeHeader{Name: m.Name, Extends: m.Extends}, nil
}

// CheckInstalledTheme은 홈에 설치한 테마 하나를 **빌드와 같은 로더로** 로드해 본다 — 완전성·`extends`
// 체인·이름이 맞지 않으면 에러다. 돌려주는 진단은 설치한 테마의 배치 CSS 검사(lint)와 구조 컴포넌트
// 정의(`components/*.slide`)의 진단이다: 빌드는 CSS 검사와 정의의 경고를 내지 않으므로(덱 저자가 고칠
// 수 없는 파일이다) 설치하는 사람이 보는 자리가 여기다.
func CheckInstalledTheme(home fs.FS, name string) (soml.Diagnostics, error) {
	fsys := WithInstalledThemes(nil, home)
	loc, ok, err := locateTheme(fsys, name)
	if err != nil {
		return nil, err
	}
	if !ok || loc.origin != originInstalled {
		return nil, fmt.Errorf("installed theme %q not found", name)
	}
	chain, err := readThemeChain(fsys, name)
	if err != nil {
		return nil, err
	}
	if _, err := buildThemeChain(chain); err != nil {
		// 선언의 자리를 찾은 에러는 이미 테마 이름과 파일을 말한다.
		var de *themeDeclError
		if errors.As(err, &de) {
			return nil, fmt.Errorf("theme %q: %w", name, err)
		}
		return nil, err
	}
	diags := lintThemeChain(chain, originInstalled)
	return append(diags, lintComponents(chain, originInstalled)...), nil
}
