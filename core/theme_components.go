package core

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **구조 컴포넌트의 어휘**를 만든다 — 덱이 태그로 쓸 수 있는 컴포넌트 이름 전체와 그 정의.
//
// 어휘의 출처는 둘이다:
//
//  1. **테마 패키지의 `components/*.slide`** — 테마 이름은 빌드와 같은 자리(내장 ∪ 프로젝트
//     `themes/<이름>/` ∪ 설치한 홈)에서 찾고, `extends` 체인을 따른다. 규칙은 variant · 레이아웃과
//     같다: 자식은 부모의 컴포넌트를 물려받고, 같은 이름을 다시 정의하면 **통째로** 대체한다. 대체의
//     단위가 파일이 아니라 정의의 이름인 이유는 사용처가 이름으로 부르기 때문이다 — 자식이 파일 이름을
//     바꿔 적어도 같은 태그면 같은 컴포넌트다.
//  2. **프로젝트 루트의 `components/*.slide`** — 덱 한 벌만의 컴포넌트. 테마의 이름과 겹치면 대체가
//     아니라 에러다: 프로젝트가 테마의 컴포넌트를 조용히 갈아 끼우면 테마를 바꿔도 원고의 구조가
//     그대로라는 약속이 덱마다 다르게 깨진다. 테마의 것을 바꾸고 싶으면 테마를 상속한다.
//
// 어휘는 **파싱 전에** 정해진다 (파서가 어휘를 받아 사용처를 판정한다). 그래서 여기서는 테마의 다른
// 선언(토큰 · 외관 표)을 변환 · 검사하지 않는다 — 그것은 값 층(Resolve)의 몫이고, 어휘를 만드는 데
// 필요한 것은 체인과 정의 파일뿐이다.

// componentDir는 정의 파일이 사는 디렉토리 이름이다 — 테마 루트와 프로젝트 루트에서 같다.
const componentDir = "components"

// rawDefine은 정의 파일 하나의 원문이다. file은 그 파일을 읽은 FS 안의 경로다 (`themes/corp/
// components/step.slide`, `components/step.slide`) — 정의의 File이 되어 진단이 이 경로를 가리킨다.
type rawDefine struct {
	file string
	src  string
}

// readDefines는 dir/ 바로 아래의 `.slide` 파일을 이름순으로 읽는다. 디렉토리가 없으면 빈 목록이다 —
// 컴포넌트가 없는 테마와 프로젝트가 정상이다.
//
// 슬라이드 수집과 같은 규칙으로 `_` 접두 파일은 읽지 않는다 (만들다 만 정의를 치워 둘 자리).
// 하위 디렉토리는 보지 않는다: 정의는 이름 하나로 불리므로 디렉토리가 분류 이상의 뜻을 갖지 않고,
// 분류가 없으면 "같은 이름이 두 디렉토리에" 같은 질문도 생기지 않는다.
func readDefines(fsys fs.FS, dir string) ([]rawDefine, error) {
	if fsys == nil {
		return nil, nil
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("cannot read %s/: %w", dir, err)
	}
	var defines []rawDefine
	// fs.ReadDir은 이름순으로 돌려준다 — 진단 순서와 같은 이름의 중복을 어느 파일에서 말할지가 그 순서다.
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), "_") || path.Ext(e.Name()) != soml.Ext {
			continue
		}
		file := path.Join(dir, e.Name())
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("cannot read %s: %w", file, err)
		}
		defines = append(defines, rawDefine{file: file, src: string(data)})
	}
	return defines, nil
}

// LoadComponents는 덱의 컴포넌트 어휘를 만든다 — themeName 테마의 `extends` 체인 전체와 프로젝트
// 루트(fsys)의 `components/*.slide`. fsys는 Resolve와 같은 프로젝트 루트다 (nil이면 내장 테마만,
// WithInstalledThemes로 감쌌으면 설치한 테마도 보인다). 빈 이름은 기본 테마다.
//
// 진단은 고칠 파일을 가리킨다: 로컬 테마와 프로젝트의 정의는 그 파일의 line:col이다. 내장 · 설치한
// 테마의 파일은 프로젝트 안에 없으므로 `balpyo.json`에 실어 테마 이름과 테마 안의 파일 · line:col을
// 메시지에 담는다 (테마 로드 에러와 같은 표기). 그 테마들의 **경고**는 내지 않는다 — 덱 저자가 고칠 수
// 없는 파일이고, 설치한 테마는 설치할 때 검사한다 (CheckInstalledTheme).
//
// 테마 자체를 읽지 못하면(없는 이름 · 깨진 매니페스트나 토큰 · 없는 부모) 빈 어휘를 돌려주고 진단은 내지
// 않는다. 같은 체인을 Resolve가 읽어 같은 에러를 진단으로 내므로, 여기서도 내면 빌드 한 번에 같은 실수가
// 두 번 세어진다 — 테마 로드 에러의 출처는 Resolve 하나다. 그래서 이 함수를 부르는 쪽은 Resolve도 부른다.
//
// 어휘는 다른 테마가 정의하는 이름도 안다 (soml.Components.WithElsewhere) — 덱이 쓴 컴포넌트를 이
// 테마가 정의하지 않으면 파서가 그 이름을 정의하는 테마들을 말한다. 폴백은 아니다: 그 정의는 쓰지 않는다.
//
// 에러를 돌려주는 것은 프로젝트의 정의 파일을 읽지 못한 경우(I/O)뿐이다 — 테마의 정의 파일을 읽지 못한
// 것은 위와 같이 Resolve의 테마 로드 진단이 된다. 진단에 에러가 있어도 어휘는 nil이 아니다 — 정의가 된 것만 담는다.
func LoadComponents(fsys fs.FS, themeName string) (*soml.Components, soml.Diagnostics, error) {
	if themeName == "" {
		themeName = DefaultTheme
	}
	empty, _ := soml.NewComponents()
	chain, err := readComponentChain(fsys, themeName)
	if err != nil {
		return empty, nil, nil
	}
	project, err := readDefines(fsys, componentDir)
	if err != nil {
		return nil, nil, err
	}

	themeDefs, owners, parsed := themeComponents(chain)
	var diags soml.Diagnostics
	for _, p := range parsed {
		diags = append(diags, p.buildDiagnostics()...)
	}

	defs := themeDefs
	for _, raw := range project {
		def, defDiags := soml.ParseComponent(raw.file, raw.src)
		diags = append(diags, defDiags...)
		if def == nil {
			continue
		}
		if owner, clash := owners[def.Name]; clash {
			diags = append(diags, soml.Errorf(def.File, def.NameSpan,
				"component <%s> is already defined by theme %q (%s) — a project component cannot replace a theme component; choose another name",
				def.Name, owner.theme, owner.file))
			continue
		}
		defs = append(defs, def)
	}
	// 남은 중복은 프로젝트 안의 두 파일이다 — 테마의 것은 themeComponents가 이미 걸렀다.
	comps, dupDiags := soml.NewComponents(defs...)
	diags = append(diags, dupDiags...)
	return comps.WithElsewhere(themeName, componentsElsewhere(fsys, themeName)), diags, nil
}

// componentsElsewhere는 deckTheme이 아닌 테마들(내장 ∪ 프로젝트 ∪ 설치)의 컴포넌트 이름 → 그 이름을
// 정의하는 테마들(이름순)이다. 상속으로 물려받은 이름도 그 테마의 것이다 — 그 테마를 고르면 쓸 수 있다.
//
// 폴백이 없으므로 이 목록은 판정에 쓰이지 않고 **진단의 문장**에만 쓰인다: 덱이 쓴 태그를 이 테마가
// 모를 때 "모르는 태그" 대신 어느 테마가 그것을 정의하는지 말한다. 그래서 읽을 수 없는 테마(깨진
// 매니페스트 · 이름 겹침 · 없는 부모)와 그 정의 파일의 진단은 조용히 버린다 — 고르지 않은 테마가 이
// 빌드를 멈추면 에러가 고칠 자리에서 멀어진다.
func componentsElsewhere(fsys fs.FS, deckTheme string) map[string][]string {
	definedBy := map[string][]string{}
	for _, name := range ThemeNames(fsys) {
		if name == deckTheme {
			continue
		}
		chain, err := readComponentChain(fsys, name)
		if err != nil {
			continue
		}
		defs, _, _ := themeComponents(chain)
		for _, def := range defs {
			definedBy[def.Name] = append(definedBy[def.Name], name)
		}
	}
	return definedBy
}

// readComponentChain은 어휘에 필요한 만큼만 테마를 읽는다 — 이름 겹침 검사와 뿌리 → 잎 체인.
func readComponentChain(fsys fs.FS, name string) ([]rawTheme, error) {
	if err := checkThemeShadowing(fsys); err != nil {
		return nil, err
	}
	return readThemeChain(fsys, name)
}

// componentOwner는 어휘에 남은 테마 컴포넌트의 주인이다 — 프로젝트와 겹칠 때 어느 테마의 어느 파일인지
// 말한다. file은 테마 루트 기준 경로다 (설치한 테마의 홈 경로를 프로젝트 경로처럼 보이지 않게).
type componentOwner struct {
	theme string
	file  string
}

// parsedDefine은 테마 정의 파일 하나를 파싱한 결과다.
type parsedDefine struct {
	diags  soml.Diagnostics
	theme  string
	file   string // 테마 루트 기준 경로
	origin themeOrigin
	// def는 파싱된 정의다 (정의로 쓸 수 없는 파일이면 nil).
	def *soml.Component
	// replaced는 체인의 더 아래(잎 쪽) 테마가 같은 이름을 다시 정의했다는 뜻이다 — 이 정의는 어휘에
	// 닿지 않으므로 진단하지 않는다 (자식이 덮은 부모의 레이아웃 CSS를 검사하지 않는 것과 같다).
	replaced bool
}

// themeComponents는 체인(뿌리 → 잎)의 정의를 파싱해 이름 단위로 병합한다. 같은 테마 안에서 같은
// 이름이 두 번이면 뒤의 파일이 에러다 — 대체는 상속에서만 일어난다. 결과 순서는 병합 규칙 그대로다
// (부모 순서를 유지하고 자식이 더한 이름은 뒤에 붙는다).
func themeComponents(chain []rawTheme) ([]*soml.Component, map[string]componentOwner, []*parsedDefine) {
	var merged []*soml.Component
	var all []*parsedDefine
	byDef := map[*soml.Component]*parsedDefine{}
	for _, raw := range chain {
		var level []*soml.Component
		seen := map[string]*soml.Component{}
		for _, file := range raw.defines {
			def, diags := soml.ParseComponent(file.file, file.src)
			p := &parsedDefine{
				diags: diags, theme: raw.manifest.Name, origin: raw.origin,
				file: strings.TrimPrefix(file.file, raw.dir+"/"),
			}
			all = append(all, p)
			if def == nil {
				continue
			}
			p.def = def
			if prior, dup := seen[def.Name]; dup {
				p.diags = append(p.diags, soml.Errorf(def.File, def.NameSpan,
					"component <%s> is already defined at %s:%s", def.Name, prior.File, prior.NameSpan.Start))
				continue
			}
			seen[def.Name] = def
			level = append(level, def)
			byDef[def] = p
		}
		for _, def := range merged {
			if _, again := seen[def.Name]; again {
				byDef[def].replaced = true
			}
		}
		merged = mergeNamed(merged, level, func(c *soml.Component) string { return c.Name })
	}
	owners := map[string]componentOwner{}
	for _, def := range merged {
		p := byDef[def]
		owners[def.Name] = componentOwner{theme: p.theme, file: p.file}
	}
	return merged, owners, all
}

// buildDiagnostics는 빌드가 낼 이 파일의 진단이다. 로컬 테마는 파일의 진단 그대로이고, 내장 · 설치한
// 테마는 에러만 `balpyo.json`에 테마 이름과 함께 싣는다.
func (p *parsedDefine) buildDiagnostics() soml.Diagnostics {
	if p.replaced {
		return nil
	}
	if p.origin == originLocal {
		return p.diags
	}
	var out soml.Diagnostics
	for _, d := range p.diags {
		if d.Severity != soml.SeverityError {
			continue
		}
		at := d.File
		if d.Span.Start.IsValid() {
			at += ":" + d.Span.Start.String()
		}
		out = append(out, soml.Errorf(ConfigFile, soml.Span{}, "theme %q: %s: %s", p.theme, at, d.Message))
	}
	return out
}

// lintComponents는 설치 검사의 정의 진단이다 — 체인에서 upTo까지의 자리(내장 제외)에서 읽은 정의 파일의
// 진단을 FS 안의 경로(`themes/<이름>/components/…`) 그대로 낸다. 경고도 낸다: 설치하는 사람이 정의
// 파일을 볼 수 있는 자리가 여기뿐이다.
func lintComponents(chain []rawTheme, upTo themeOrigin) soml.Diagnostics {
	_, _, parsed := themeComponents(chain)
	var diags soml.Diagnostics
	for _, p := range parsed {
		if p.replaced || p.origin == originBuiltin || p.origin > upTo {
			continue
		}
		diags = append(diags, p.diags...)
		// 설명 없는 컴포넌트는 설치하는 사람에게만 경고한다 — 빌드는 덱 저자가 고칠 수 없는 파일을
		// 탓하지 않는다. 테마의 컴포넌트는 그것을 쓰는 모든 덱의 어휘라, 쓰임새가 `theme info`에 보여야
		// 덱 저자(와 에이전트)가 README를 맞춰 읽지 않고 고른다.
		if p.def != nil && p.def.Description == "" {
			diags = append(diags, soml.Warningf(p.def.File, p.def.NameSpan,
				"component <%s> has no description (add description=\"…\" to <define> — balpyo theme info shows it to deck authors)", p.def.Name))
		}
	}
	return diags
}
