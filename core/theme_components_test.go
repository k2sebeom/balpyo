package core

import (
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/k2sebeom/balpyo/soml"
)

// 구조 컴포넌트의 어휘: 테마 패키지의 `components/*.slide`(extends 체인을 따라 이름 단위로 자식이
// 이긴다)와 프로젝트 루트의 `components/*.slide`가 한 어휘가 된다. 프로젝트는 테마의 이름을 대체하지
// 못한다.

const stepDefine = `<define name="step" params="label">
  <col><text>{label}</text></col>
</define>
`

// stepDefineV2는 같은 이름을 다른 모양으로 다시 정의한다 — 대체가 통째인지 보는 데 쓴다.
const stepDefineV2 = `<define name="step" params="icon label">
  <row><text>{icon}</text><text>{label}</text></row>
</define>
`

const stepsDefine = `<define name="steps">
  <row gap="lg"><slot/></row>
</define>
`

// stepTypo는 인자 이름의 오타다 — `{lable}`은 2행 14칸에 있다.
const stepTypo = `<define name="step" params="label">
  <col><text>{lable}</text></col>
</define>
`

// stepUnused는 쓰지 않는 인자를 선언한다 — 정의 쪽 경고 하나.
const stepUnused = `<define name="step" params="label extra?">
  <col><text>{label}</text></col>
</define>
`

// withFiles는 fsys에 파일을 더한 사본이다.
func withFiles(fsys fstest.MapFS, files map[string]string) fstest.MapFS {
	out := mergeFS(fsys)
	for name, src := range files {
		out[name] = &fstest.MapFile{Data: []byte(src)}
	}
	return out
}

// loadComponents는 I/O 에러가 없어야 하는 로드다.
func loadComponents(t *testing.T, fsys fs.FS, theme string) (*soml.Components, soml.Diagnostics) {
	t.Helper()
	comps, diags, err := LoadComponents(fsys, theme)
	if err != nil {
		t.Fatalf("LoadComponents: %v", err)
	}
	return comps, diags
}

func mustDefinition(t *testing.T, comps *soml.Components, name string) *soml.Component {
	t.Helper()
	def, ok := comps.Lookup(name)
	if !ok {
		t.Fatalf("<%s>가 어휘에 없다 (names: %v)", name, comps.Names())
	}
	return def
}

func TestLoadComponentsBuiltinThemeIsEmpty(t *testing.T) {
	for _, theme := range append(BuiltinThemes(), "") {
		comps, diags := loadComponents(t, nil, theme)
		if len(diags) != 0 {
			t.Errorf("%q: 진단이 없어야 한다: %v", theme, diags)
		}
		if names := comps.Names(); len(names) != 0 {
			t.Errorf("%q: 컴포넌트가 없는 테마의 어휘는 비어야 한다: %v", theme, names)
		}
	}
}

func TestLoadComponentsFromLocalTheme(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/step.slide":  stepDefine,
		"themes/corp/components/steps.slide": stepsDefine,
		"themes/corp/components/_wip.slide":  "<define", // `_` 접두 파일은 읽지 않는다
		"themes/corp/components/notes.txt":   "not a definition",
		"themes/corp/components/old/x.slide": stepTypo, // 하위 디렉토리는 읽지 않는다
	})
	comps, diags := loadComponents(t, fsys, "corp")
	if len(diags) != 0 {
		t.Fatalf("진단이 없어야 한다: %v", diags)
	}
	if got, want := comps.Names(), []string{"step", "steps"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	if def := mustDefinition(t, comps, "step"); def.File != "themes/corp/components/step.slide" {
		t.Errorf("step.File = %q", def.File)
	}
}

// 자식 테마는 부모의 컴포넌트를 물려받고, 같은 이름은 통째로 대체한다.
func TestLoadComponentsChildReplacesParent(t *testing.T) {
	fsys := withFiles(mergeFS(standaloneLocal("corp"),
		localTheme("corp-dark", `{"name":"corp-dark","extends":"corp"}`, "", "", nil)),
		map[string]string{
			// 부모의 step은 경고를 가진다 — 자식이 대체하므로 산출물에 닿지 않고 진단도 나지 않는다.
			"themes/corp/components/step.slide":       stepUnused,
			"themes/corp/components/steps.slide":      stepsDefine,
			"themes/corp-dark/components/step.slide":  stepDefineV2,
			"themes/corp-dark/components/badge.slide": `<define name="badge" params="label"><text>{label}</text></define>`,
		})
	comps, diags := loadComponents(t, fsys, "corp-dark")
	if len(diags) != 0 {
		t.Fatalf("진단이 없어야 한다: %v", diags)
	}
	if got, want := comps.Names(), []string{"badge", "step", "steps"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	step := mustDefinition(t, comps, "step")
	if step.File != "themes/corp-dark/components/step.slide" || len(step.Params) != 2 || step.Body.Name != "row" {
		t.Errorf("step은 자식의 정의여야 한다: file=%q params=%v body=<%s>", step.File, step.Params, step.Body.Name)
	}
	if steps := mustDefinition(t, comps, "steps"); steps.File != "themes/corp/components/steps.slide" {
		t.Errorf("steps는 부모에서 물려받아야 한다: %q", steps.File)
	}
	// 부모를 직접 고르면 부모의 정의와 그 경고가 그대로다.
	comps, diags = loadComponents(t, fsys, "corp")
	if def := mustDefinition(t, comps, "step"); def.File != "themes/corp/components/step.slide" {
		t.Errorf("corp의 step = %q", def.File)
	}
	if len(diags) != 1 || diags[0].Severity != soml.SeverityWarning ||
		diags[0].File != "themes/corp/components/step.slide" {
		t.Errorf("부모를 고르면 부모 정의의 경고가 나야 한다: %v", diags)
	}
}

// 한 테마 안에서 같은 이름을 두 파일이 정의하면 에러다 (대체는 상속에서만 일어난다).
func TestLoadComponentsDuplicateInOneTheme(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/a.slide": stepDefine,
		"themes/corp/components/b.slide": stepDefineV2,
	})
	_, diags := loadComponents(t, fsys, "corp")
	if len(diags) != 1 || diags[0].Severity != soml.SeverityError ||
		diags[0].File != "themes/corp/components/b.slide" ||
		!strings.Contains(diags[0].Message, "already defined at themes/corp/components/a.slide:1:15") {
		t.Errorf("뒤의 파일에 중복 에러 하나여야 한다: %v", diags)
	}
}

func TestLoadComponentsFromProject(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/steps.slide": stepsDefine,
		"components/step.slide":              stepDefine,
		"components/_draft.slide":            "<define",
	})
	comps, diags := loadComponents(t, fsys, "corp")
	if len(diags) != 0 {
		t.Fatalf("진단이 없어야 한다: %v", diags)
	}
	if got, want := comps.Names(), []string{"step", "steps"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	if def := mustDefinition(t, comps, "step"); def.File != "components/step.slide" {
		t.Errorf("프로젝트 컴포넌트의 File은 프로젝트 상대 경로여야 한다: %q", def.File)
	}
	// 내장 테마 위에서도 프로젝트 컴포넌트를 읽는다.
	comps, _ = loadComponents(t, withFiles(fstest.MapFS{}, map[string]string{"components/step.slide": stepDefine}), "ink")
	mustDefinition(t, comps, "step")
}

// 프로젝트 컴포넌트가 테마의 이름을 다시 정의하면 대체가 아니라 에러다.
func TestLoadComponentsProjectThemeClash(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/step.slide": stepDefine,
		"components/step.slide":             stepDefineV2,
	})
	comps, diags := loadComponents(t, fsys, "corp")
	if len(diags) != 1 || diags[0].Severity != soml.SeverityError {
		t.Fatalf("충돌 에러 하나여야 한다: %v", diags)
	}
	d := diags[0]
	if d.File != "components/step.slide" || d.Span.Start.String() != "1:15" {
		t.Errorf("에러는 프로젝트 파일의 name 값을 가리켜야 한다: %s", d)
	}
	for _, want := range []string{"<step>", `theme "corp"`, "components/step.slide"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("메시지에 %q가 없다: %s", want, d.Message)
		}
	}
	if def := mustDefinition(t, comps, "step"); def.File != "themes/corp/components/step.slide" {
		t.Errorf("테마의 정의가 남아야 한다: %q", def.File)
	}
}

// 정의 쪽 오류는 고칠 파일의 line:col을 가리킨다 — 로컬 테마도 프로젝트도 프로젝트 상대 경로다.
func TestLoadComponentsDefinitionErrorPosition(t *testing.T) {
	cases := map[string]string{
		"themes/corp/components/step.slide": "themes/corp/components/step.slide",
		"components/step.slide":             "components/step.slide",
	}
	for file, want := range cases {
		fsys := withFiles(standaloneLocal("corp"), map[string]string{file: stepTypo})
		_, diags := loadComponents(t, fsys, "corp")
		if len(diags) != 1 {
			t.Fatalf("%s: 진단 하나여야 한다: %v", file, diags)
		}
		if got := diags[0].String(); !strings.HasPrefix(got, want+":2:14: error: unknown parameter {lable}") {
			t.Errorf("%s: 진단 = %s", file, got)
		}
	}
}

// 루트가 없는 파일처럼 정의가 되지 못한 파일도 진단을 남기고, 나머지 어휘는 그대로다.
func TestLoadComponentsBrokenFileKeepsTheRest(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/broken.slide": `<define name="Broken"><col/></define>`,
		"themes/corp/components/steps.slide":  stepsDefine,
	})
	comps, diags := loadComponents(t, fsys, "corp")
	if !diags.HasErrors() || diags[0].File != "themes/corp/components/broken.slide" {
		t.Errorf("깨진 파일의 에러여야 한다: %v", diags)
	}
	if got := comps.Names(); !reflect.DeepEqual(got, []string{"steps"}) {
		t.Errorf("names = %v, want [steps]", got)
	}
}

// 설치한 테마의 정의 오류는 빌드를 멈추지만, 그 파일은 홈에 있으므로 프로젝트 파일 자리로 찍지 않는다 —
// 테마 이름과 테마 안의 파일 · line:col을 메시지에 담고 `balpyo.json`을 가리킨다. 경고는 빌드에서 나지
// 않는다 (덱 저자가 고칠 수 없는 파일이다).
func TestLoadComponentsInstalledThemeDiagnostics(t *testing.T) {
	home := withFiles(installedChild("acme"), map[string]string{
		"themes/acme/components/step.slide":  stepTypo,
		"themes/acme/components/steps.slide": strings.Replace(stepUnused, `"step"`, `"steps"`, 1),
	})
	_, diags := loadComponents(t, WithInstalledThemes(fstest.MapFS{}, home), "acme")
	if len(diags) != 1 {
		t.Fatalf("에러 하나여야 한다 (경고는 빠진다): %v", diags)
	}
	d := diags[0]
	if d.Severity != soml.SeverityError || d.File != ConfigFile {
		t.Errorf("설치한 테마의 에러는 balpyo.json에 실린다: %s", d)
	}
	if !strings.HasPrefix(d.Message, `theme "acme": themes/acme/components/step.slide:2:14: unknown parameter {lable}`) {
		t.Errorf("메시지 = %s", d.Message)
	}
}

// 읽지 못한 테마는 빈 어휘이고 진단은 없다 — 같은 체인을 읽는 Resolve가 그 에러를 한 번 낸다.
func TestLoadComponentsUnknownTheme(t *testing.T) {
	comps, diags := loadComponents(t, fstest.MapFS{}, "nope")
	if len(diags) != 0 {
		t.Errorf("테마 로드 에러는 Resolve의 몫이다: %v", diags)
	}
	if _, resolved := themeDeckIn(t, fstest.MapFS{}, "nope", "<slide/>"); len(resolved) != 1 ||
		resolved[0].File != ConfigFile || !strings.Contains(resolved[0].Message, `unknown theme "nope"`) {
		t.Errorf("모르는 테마는 Resolve가 balpyo.json의 에러로 낸다: %v", resolved)
	}
	if names := comps.Names(); len(names) != 0 {
		t.Errorf("names = %v", names)
	}
}

func TestLoadComponentsDeterministic(t *testing.T) {
	fsys := withFiles(standaloneLocal("corp"), map[string]string{
		"themes/corp/components/z.slide": stepUnused,
		"themes/corp/components/a.slide": strings.Replace(stepUnused, `"step"`, `"alpha"`, 1),
		"components/m.slide":             strings.Replace(stepUnused, `"step"`, `"mid"`, 1),
	})
	_, first := loadComponents(t, fsys, "corp")
	if len(first) != 3 {
		t.Fatalf("경고 셋이어야 한다: %v", first)
	}
	wantFiles := []string{"themes/corp/components/a.slide", "themes/corp/components/z.slide", "components/m.slide"}
	for i, w := range wantFiles {
		if first[i].File != w {
			t.Errorf("진단[%d].File = %q, want %q", i, first[i].File, w)
		}
	}
	for run := 0; run < 5; run++ {
		if _, again := loadComponents(t, fsys, "corp"); !reflect.DeepEqual(first, again) {
			t.Fatalf("진단이 실행마다 다르다:\n%v\n%v", first, again)
		}
	}
}

// 설치 검사는 설치한 테마의 정의 파일을 파싱해 오류와 경고를 홈 기준 경로(`themes/<이름>/…`)로 낸다 —
// 설치하는 쪽이 그 경로를 원본의 파일로 바꾼다.
func TestCheckInstalledThemeReportsComponentDiagnostics(t *testing.T) {
	home := withFiles(installedChild("acme"), map[string]string{
		"themes/acme/components/step.slide":  stepTypo,
		"themes/acme/components/steps.slide": strings.Replace(stepUnused, `"step"`, `"steps"`, 1),
	})
	diags, err := CheckInstalledTheme(home, "acme")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range diags {
		got = append(got, d.String())
	}
	want := []string{
		"themes/acme/layouts/title.css: warning:",
		"themes/acme/components/step.slide:2:14: error: unknown parameter {lable}",
		// 설명 없는 테마 컴포넌트는 설치 검사에서만 경고다.
		"themes/acme/components/step.slide:1:15: warning: component <step> has no description",
		"themes/acme/components/steps.slide:1:36: warning: parameter extra is never used",
		"themes/acme/components/steps.slide:1:15: warning: component <steps> has no description",
	}
	if len(got) != len(want) {
		t.Fatalf("진단 = %v", got)
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("진단[%d] = %q, want prefix %q", i, got[i], w)
		}
	}
}

// 덱의 테마가 정의하지 않는 컴포넌트를 다른 테마(로컬 · 설치 · 상속으로 물려받은 것까지)가 정의하면
// 어휘가 그 테마들을 안다 — 파서가 "모르는 태그" 대신 무엇이 없고 어디에 있는지를 말한다. 읽을 수
// 없는 다른 테마는 조용히 빠진다 (그 테마를 고르지 않은 빌드가 그 테마 때문에 멈추지 않는다).
func TestLoadComponentsKnowsComponentsOfOtherThemes(t *testing.T) {
	project := withFiles(mergeFS(standaloneLocal("corp"),
		localTheme("corp-dark", `{"name":"corp-dark","extends":"corp"}`, "", "", nil),
		localTheme("broken", `{"name":"broken","extends":"nowhere"}`, "", "", nil)),
		map[string]string{
			"themes/corp/components/step.slide":       stepDefine,
			"themes/corp-dark/components/badge.slide": `<define name="badge" params="label"><text>{label}</text></define>`,
			"themes/broken/components/step.slide":     stepDefine,
			"components/note-card.slide":              `<define name="note-card"><col><slot/></col></define>`,
		})
	home := withFiles(installedChild("acme"), map[string]string{"themes/acme/components/step.slide": stepDefine})
	fsys := WithInstalledThemes(project, home)

	tests := []struct {
		theme, src, want string
	}{
		{"minimal", `<slide><step label="a"/></slide>`,
			`<step> is a component that theme "minimal" does not define (defined by: acme, corp, corp-dark)`},
		{"corp", `<slide><badge label="a"/></slide>`,
			`<badge> is a component that theme "corp" does not define (defined by: corp-dark)`},
		{"minimal", `<slide><stepp label="a"/></slide>`, "unknown tag <stepp>"},
	}
	for _, tc := range tests {
		comps, diags := loadComponents(t, fsys, tc.theme)
		if len(diags) != 0 {
			t.Fatalf("%s: 어휘 진단이 없어야 한다: %v", tc.theme, diags)
		}
		_, parsed := soml.ParseWith("slides/001.slide", tc.src, comps)
		if len(parsed) != 1 || parsed[0].Severity != soml.SeverityError || !strings.HasPrefix(parsed[0].Message, tc.want) {
			t.Errorf("%s: 진단 = %v, want %q", tc.theme, parsed, tc.want)
		}
	}
	// 프로젝트의 컴포넌트는 어느 테마에서나 어휘다.
	comps, _ := loadComponents(t, fsys, "minimal")
	if _, parsed := soml.ParseWith("slides/001.slide", `<slide><note-card><text>x</text></note-card></slide>`, comps); len(parsed) != 0 {
		t.Errorf("프로젝트 컴포넌트가 진단을 냈다: %v", parsed)
	}
}
