package core

import (
	"reflect"
	"strings"
	"testing"
)

// 테마의 컴포넌트 목록: extends 체인 전체에서 물려받은 것까지, 이름순으로, 각 정의가 어느 테마의 어느
// 파일에서 왔는지와 인자(선택 여부) · 자식을 받는지를 담는다. 자식이 같은 이름을 다시 정의하면 자식의 것이다.

// componentRow는 목록 한 줄을 비교하기 쉬운 값으로 편 것이다.
type componentRow struct {
	name, params string
	slot         bool
	theme, file  string
}

func componentRows(components []ThemeComponent) []componentRow {
	var rows []componentRow
	for _, c := range components {
		var params []string
		for _, p := range c.Params {
			s := p.Name
			if p.Optional {
				s += "?"
			}
			params = append(params, s)
		}
		rows = append(rows, componentRow{c.Name, strings.Join(params, " "), c.HasSlot, c.Theme, c.File})
	}
	return rows
}

func TestThemeInfoListsInheritedComponents(t *testing.T) {
	fsys := withFiles(mergeFS(installedChild("base"), localTheme("corp", `{"name":"corp","extends":"base"}`, "", "", nil)),
		map[string]string{
			"themes/base/components/step.slide":  stepDefine,
			"themes/base/components/steps.slide": stepsDefine,
			// 자식은 파일 이름이 달라도 같은 이름이면 부모의 정의를 통째로 대체한다.
			"themes/corp/components/zstep.slide": stepDefineV2,
			"themes/corp/components/marker.slide": `<define name="marker" params="tone? label">
  <shape type="ellipse" fill="{tone}"><text>{label}</text></shape>
</define>
`,
			// 프로젝트의 components/는 테마의 것이 아니다 — 목록에 오르지 않는다.
			"components/callout.slide": `<define name="callout"><text><slot/></text></define>`,
		})
	info, err := ReadThemeInfo(fsys, "corp")
	if err != nil {
		t.Fatal(err)
	}
	if info.ComponentsErr != nil {
		t.Fatalf("ComponentsErr = %v", info.ComponentsErr)
	}
	want := []componentRow{
		{"marker", "tone? label", false, "corp", "components/marker.slide"},
		{"step", "icon label", false, "corp", "components/zstep.slide"},
		{"steps", "", true, "base", "components/steps.slide"},
	}
	if got := componentRows(info.Components); !reflect.DeepEqual(got, want) {
		t.Errorf("components =\n%v\nwant\n%v", got, want)
	}
}

func TestThemeInfoBuiltinThemesHaveNoComponents(t *testing.T) {
	for _, name := range BuiltinThemes() {
		info, err := ReadThemeInfo(nil, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(info.Components) != 0 || info.ComponentsErr != nil {
			t.Errorf("%s: components = %v, err = %v", name, info.Components, info.ComponentsErr)
		}
	}
}

// 부모를 찾지 못해도 README는 읽힌다 — 컴포넌트 목록만 에러로 남는다.
func TestThemeInfoComponentsOfAnOrphanTheme(t *testing.T) {
	orphan := withReadme(localTheme("corp", `{"name":"corp","extends":"nope"}`, "", "", nil), "corp", "# corp\n")
	info, err := ReadThemeInfo(orphan, "corp")
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasReadme || info.ComponentsErr == nil || len(info.Components) != 0 {
		t.Errorf("부모 없는 테마: readme=%v err=%v components=%v", info.HasReadme, info.ComponentsErr, info.Components)
	}
}

// 파싱에 실패한 정의 파일은 목록에서 빠진다 — 쓸 수 없는 컴포넌트를 쓸 수 있다고 말하지 않는다.
func TestThemeInfoSkipsBrokenDefinitions(t *testing.T) {
	bad := withFiles(installedChild("corp"), map[string]string{
		"themes/corp/components/step.slide":   stepDefine,
		"themes/corp/components/broken.slide": `<define name="broken">`,
	})
	info, err := ReadThemeInfo(bad, "corp")
	if err != nil {
		t.Fatal(err)
	}
	if info.ComponentsErr != nil || len(info.Components) != 1 || info.Components[0].Name != "step" {
		t.Errorf("깨진 정의: err=%v components=%v", info.ComponentsErr, componentRows(info.Components))
	}
}
