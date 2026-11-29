package core

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/k2sebeom/balpyo/soml"
)

// 이 파일은 **프로젝트가 잇는 글꼴**이다 — 덱의 `fonts/` 아래 파일, 그리고 빌드에 붙인 글꼴 디렉토리
// (WithFontDir)의 파일을 폰트 토큰의 이름에 잇는다.
//
// 테마와 달리 선언이 없다: 파일이 스스로 부르는 가족 이름(name 표)이 토큰의 `latin` · `ea`와 같으면 그
// 이름에 이어진다. 저자는 파일을 디렉토리에 놓기만 한다 — 테마를 고치지 않고(내장 · 설치한 테마도) 그
// 테마가 이름으로만 적은 글꼴을 이 덱에 싣는 길이다.
//
// 한 가족의 파일은 **한 자리에서만** 온다 — 우선순위가 높은 자리가 그 가족을 통째로 가진다:
//
//  1. 프로젝트의 `fonts/` — 덱의 주인이 고른 파일이다 (테마가 같은 이름을 실었어도 이긴다).
//  2. 테마가 실은 파일 (`files`).
//  3. 빌드에 붙인 글꼴 디렉토리 — 기계의 글꼴 공급이다 (운영체제에 설치하는 것을 대신한다).
//  4. 어디에도 없으면 지금처럼 설치된 글꼴이다 (측정이 없는 글꼴을 경고한다).
//
// 가족 단위인 이유: 자리를 섞으면 Regular는 프로젝트의 판, Bold는 테마의 판이 되어 한 가족이 두 버전의
// 메트릭을 갖는다.

// projectFontDir는 프로젝트에서 글꼴 파일이 사는 디렉토리다 (테마 패키지의 `fonts/`와 같은 이름).
const projectFontDir = "fonts"

// dirFont는 글꼴 디렉토리의 파일 하나다 — 판정이 끝났고, 실릴 때 쓸 바이트를 담는다.
type dirFont struct {
	source    string
	inProject bool
	info      fontFileInfo
	data      []byte
}

// linkFonts는 토큰의 가족마다 글꼴 파일을 고른다 (우선순위는 파일 주석). 테마가 실은 파일은 이미
// deck.Theme.FontFaces에 있다 (테마 로딩) — 그 표를 우선순위대로 다시 짓는다.
func (p *assetPass) linkFonts() {
	theme := &p.deck.Theme
	families := tokenFamilies(*theme)
	if len(families) == 0 {
		return
	}
	var root fs.FS = p.fsys
	if pfs, ok := p.fsys.(*projectFS); ok {
		root = pfs.root
	}
	project := p.scanFontDir(root, projectFontDir, "", true)
	extraFS, extraName := fontDirOf(p.fsys)
	extra := p.scanFontDir(extraFS, ".", extraName, false)

	var out soml.FontFaces
	for _, family := range families {
		if faces, ok := p.dirFaces(project, family); ok {
			out = append(out, faces...)
			continue
		}
		var fromTheme soml.FontFaces
		for _, face := range theme.FontFaces {
			if strings.EqualFold(face.Family, family) {
				fromTheme = append(fromTheme, face)
			}
		}
		if len(fromTheme) > 0 {
			out = append(out, fromTheme...)
			continue
		}
		if faces, ok := p.dirFaces(extra, family); ok {
			out = append(out, faces...)
		}
	}
	theme.FontFaces = out
}

// tokenFamilies는 폰트 토큰이 적은 가족 이름이다 (토큰 순서, latin → ea, 대소문자를 무시한 중복 없음).
func tokenFamilies(theme soml.Theme) []string {
	var out []string
	seen := map[string]bool{}
	for _, token := range theme.Fonts {
		for _, name := range []string{token.Latin, token.EastAsian} {
			if name != "" && !seen[strings.ToLower(name)] {
				seen[strings.ToLower(name)] = true
				out = append(out, name)
			}
		}
	}
	return out
}

// scanFontDir는 fsys의 dir 아래 글꼴 파일을 판정한다 (경로순). 글꼴 확장자가 아닌 파일(라이선스 글 등)은
// 건너뛴다 — 받지 않는 글꼴 형식(`.woff2` · `.ttc` …)과 읽지 못하는 파일은 에러 진단이다.
//
// inProject면 파일의 자리가 프로젝트 상대 경로라 진단이 그 파일을 가리킨다. 프로젝트 밖의 디렉토리는
// 진단의 파일 자리가 없으므로 prefix(디렉토리 이름)를 붙인 경로를 메시지에 적는다.
func (p *assetPass) scanFontDir(fsys fs.FS, dir, prefix string, inProject bool) []dirFont {
	if fsys == nil {
		return nil
	}
	if _, err := fs.Stat(fsys, dir); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			p.fontErr(path.Join(prefix, dir), inProject, fmt.Sprintf("cannot read the font directory: %v", err))
		}
		return nil
	}
	var out []dirFont
	err := fs.WalkDir(fsys, dir, func(rel string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		source := path.Join(prefix, rel)
		ext := strings.ToLower(path.Ext(rel))
		if _, unsupported := unsupportedFontExts[ext]; !unsupported && !isFontExt(rel) {
			return nil
		}
		data, err := fs.ReadFile(fsys, rel)
		if err != nil {
			p.fontErr(source, inProject, fmt.Sprintf("cannot read the font file: %v", err))
			return nil
		}
		info, err := readFontFile(rel, data)
		if err != nil {
			p.fontErr(source, inProject, "font file "+err.Error())
			return nil
		}
		out = append(out, dirFont{source: source, inProject: inProject, info: info, data: data})
		return nil
	})
	if err != nil {
		p.fontErr(path.Join(prefix, dir), inProject, fmt.Sprintf("cannot read the font directory: %v", err))
	}
	return out
}

// dirFaces는 디렉토리에서 family라고 불리는 파일을 고른다. 고른 파일의 라이선스 비트와 면 겹침을 여기서
// 본다 — 실리는 파일만 판정한다.
func (p *assetPass) dirFaces(files []dirFont, family string) (soml.FontFaces, bool) {
	var faces soml.FontFaces
	for _, f := range files {
		if !f.info.matches(family) {
			continue
		}
		if err := f.info.checkEmbedding(); err != nil {
			p.fontErr(f.source, f.inProject, fmt.Sprintf("font file for %q %v", family, err))
			continue
		}
		faces = append(faces, fontFace(family, f.source, f.info, f.data))
	}
	if err := checkFaceClash(faces); err != nil {
		p.fontErr("", false, err.Error())
		return nil, false
	}
	return faces, len(faces) > 0
}

// fontErr는 글꼴 파일의 에러 진단이다. 프로젝트 안의 파일(`fonts/…`)은 그 파일을 가리키고, 프로젝트 밖의
// 파일(글꼴 디렉토리)은 자리를 메시지에 적는다 — 진단의 파일은 프로젝트 상대 경로다.
func (p *assetPass) fontErr(source string, inProject bool, msg string) {
	if !inProject {
		if source != "" {
			msg = source + ": " + msg
		}
		p.diags = append(p.diags, soml.Errorf("", soml.Span{}, "%s", msg))
		return
	}
	p.diags = append(p.diags, soml.Errorf(source, soml.Span{}, "%s", msg))
}
