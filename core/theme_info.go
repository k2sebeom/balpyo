package core

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **테마 README**의 자리다 — 테마를 만든 사람이 덱 저자에게 쓰는 글(어떤 덱에 맞는지,
// variant와 그림을 무슨 뜻으로 넣었는지)을 테마 디렉토리의 README.md에서 읽는다.
//
// README는 로더도 렌더러도 읽지 않는다: 테마 파일이 담는 것은 값이고 README가 담는 것은 의도다. 그래서
// 없어도 테마는 올바르고, 빌드는 그 사실을 경고하지 않는다 (설치한 테마의 README는 덱 저자가 고칠 수
// 없다). 파일 이름은 정확히 README.md 하나다 — 대소문자 변형까지 찾으면 어느 파일을 읽었는지가 파일
// 시스템마다 갈린다.

// themeReadme는 테마 디렉토리 안 README의 파일 이름이다.
const themeReadme = "README.md"

// ThemeSource는 이름이 풀린 자리다 — 내장, 프로젝트의 themes/, 설치한 테마의 홈.
type ThemeSource string

const (
	ThemeBuiltin     ThemeSource = "built-in"
	ThemeFromProject ThemeSource = "project"
	ThemeInstalled   ThemeSource = "installed"
)

// ThemeInfo는 테마 하나를 덱 저자에게 소개하는 데 필요한 사실이다.
type ThemeInfo struct {
	Name    string
	Extends string
	Source  ThemeSource
	// Dir는 그 자리의 루트에서 본 테마 디렉토리다 (`themes/<이름>`) — 내장이면 바이너리 안의 경로다.
	Dir string
	// Readme는 README.md의 바이트 그대로다 (HasReadme가 false면 nil).
	Readme    []byte
	HasReadme bool
	// Components는 이 테마로 빌드한 덱이 쓸 수 있는 테마 컴포넌트다 — extends 체인에서 물려받은 것을
	// 포함하고(자식이 같은 이름을 다시 정의했으면 자식의 것), 이름순이다. 프로젝트의 components/는
	// 덱 한 벌의 것이라 들지 않는다. 파싱에 실패한 정의 파일은 빠진다 (쓸 수 없는 이름이다).
	Components []ThemeComponent
	// ComponentsErr는 체인을 읽지 못해 Components를 만들 수 없었다는 뜻이다 (없는 부모 · 순환 · 깨진
	// 매니페스트). README는 그래도 읽는다 — 깨진 테마의 README가 고칠 길을 말할 수 있다.
	ComponentsErr error
}

// ThemeComponent는 테마가 제공하는 구조 컴포넌트 하나를 덱 저자에게 소개하는 사실이다.
type ThemeComponent struct {
	Name string
	// Params는 선언 순서의 인자다 (Optional이면 사용처가 생략할 수 있다).
	Params []soml.ComponentParam
	// HasSlot은 사용처의 자식을 받는지다 — 받지 않으면 사용처는 빈 태그다 (`<marker/>`).
	HasSlot bool
	// Theme은 이 정의를 가진 체인 안의 테마 이름이다 (물려받았으면 부모의 이름).
	Theme string
	// File은 그 테마 루트 기준의 정의 파일 경로다 (`components/step.slide`).
	File string
	// Description은 정의의 `description` 한 줄이다 (없으면 빈 값).
	Description string
}

// ReadThemeInfo는 이름을 **빌드와 같은 해석**으로 찾아 매니페스트의 이름·부모와 README를 읽는다.
// fsys는 Resolve가 받는 것과 같은 프로젝트 루트다 (nil이면 내장 테마만, WithInstalledThemes로 감쌌으면
// 설치한 테마도). 테마 전체를 로드하지는 않는다 — 깨진 테마의 README도 읽을 수 있어야 고칠 길을 찾는다.
func ReadThemeInfo(fsys fs.FS, name string) (ThemeInfo, error) {
	if err := checkThemeShadowing(fsys); err != nil {
		return ThemeInfo{}, err
	}
	loc, ok, err := locateTheme(fsys, name)
	if err != nil {
		return ThemeInfo{}, err
	}
	if !ok {
		return ThemeInfo{}, unknownThemeError(fsys, name)
	}
	header, err := ReadThemeHeader(loc.fsys, loc.dir)
	if err != nil {
		return ThemeInfo{}, fmt.Errorf("theme %q: %w", name, err)
	}
	if header.Name != name {
		return ThemeInfo{}, fmt.Errorf("%s/theme.json has name %q — it must match the directory name %q",
			loc.dir, header.Name, name)
	}
	info := ThemeInfo{Name: name, Extends: header.Extends, Source: loc.origin.source(), Dir: loc.dir}
	data, err := readExactFile(loc.fsys, loc.dir, themeReadme)
	switch {
	case err == nil:
		info.Readme, info.HasReadme = data, true
	case !errors.Is(err, fs.ErrNotExist):
		return ThemeInfo{}, fmt.Errorf("theme %q: cannot read %s: %w", name, themeReadme, err)
	}
	info.Components, info.ComponentsErr = themeComponentList(fsys, name)
	return info, nil
}

// themeComponentList는 빌드가 어휘로 쓰는 것과 같은 병합(themeComponents)으로 테마의 컴포넌트를 모아
// 이름순으로 편다. 이름순인 이유는 목록을 읽는 쪽(사람 · 에이전트 · 스크립트)이 이름으로 찾기 때문이고,
// 같은 테마면 언제나 같은 순서여야 출력이 결정적이다.
func themeComponentList(fsys fs.FS, name string) ([]ThemeComponent, error) {
	chain, err := readComponentChain(fsys, name)
	if err != nil {
		return nil, err
	}
	defs, owners, _ := themeComponents(chain)
	list := make([]ThemeComponent, 0, len(defs))
	for _, def := range defs {
		owner := owners[def.Name]
		list = append(list, ThemeComponent{
			Name:    def.Name,
			Params:  append([]soml.ComponentParam(nil), def.Params...),
			HasSlot: def.HasSlot(),
			Theme:   owner.theme,
			File:    owner.file,
			// 설명은 정의의 것이다 — 물려받은 컴포넌트는 부모의 설명, 대체한 것은 자식의 설명.
			Description: def.Description,
		})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// readExactFile은 dir/name을 읽되 디렉토리 목록에서 **바이트가 같은 이름**을 확인한 뒤에만 연다 —
// 대소문자를 가리지 않는 파일 시스템(macOS·Windows)에서 readme.md가 README.md로 열리지 않게 한다.
func readExactFile(fsys fs.FS, dir, name string) ([]byte, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.Name() == name && e.Type().IsRegular() {
			return fs.ReadFile(fsys, path.Join(dir, name))
		}
	}
	return nil, fs.ErrNotExist
}

func (o themeOrigin) source() ThemeSource {
	switch o {
	case originLocal:
		return ThemeFromProject
	case originInstalled:
		return ThemeInstalled
	}
	return ThemeBuiltin
}
