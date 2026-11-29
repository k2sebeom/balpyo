package testkit

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/k2sebeom/balpyo/soml"
)

// 컴포넌트 픽스처(24_components) 수준의 검증이다. 종류 · 자리 · 글자는 동일성 판정이 이미 본다 — 여기서
// 보는 것은 **컴포넌트가 산출물에 흔적을 남기지 않는다**는 계약이다: 펼친 노드는 PPTX에서 그룹으로 묶이지
// 않은 평범한 개별 도형 · 그림 · 글상자이고, 그 이름도 기존 어휘의 것이다. 그래야 PowerPoint에서 단계의
// 타일 하나를 고칠 때 다른 도형과 똑같이 고친다.
const componentFixtureName = "24_components"

// componentTags는 픽스처가 쓰는 컴포넌트 태그다 (테마 넷 + 프로젝트 하나).
var componentTags = []string{"steps", "step", "timeline", "milestone", "callout"}

// cNvPrName은 슬라이드 파트의 도형 이름이다 (`name="shape s0.1.0.0.0"`).
var cNvPrName = regexp.MustCompile(`<p:cNvPr id="\d+" name="([^"]*)"`)

func TestComponentFixtureExpandsIntoPlainShapes(t *testing.T) {
	fixture := fixtureByName(t, componentFixtureName)
	result := fixture.Build(t)

	var walk func(nodes []soml.Node)
	walk = func(nodes []soml.Node) {
		for _, node := range nodes {
			if elem, ok := node.(*soml.Element); ok {
				for _, tag := range componentTags {
					if elem.Name == tag {
						t.Errorf("펼친 덱에 <%s>가 남았다", tag)
					}
				}
				walk(elem.Children)
			}
		}
	}
	for _, slide := range result.Deck.Slides {
		walk(slide.Content)
	}

	data, err := os.ReadFile(fixture.Output(t, result, ".pptx"))
	if err != nil {
		t.Fatal(err)
	}
	parts := PPTXParts(t, data)
	for i := range result.Deck.Slides {
		part := fmt.Sprintf("ppt/slides/slide%d.xml", i+1)
		xml := string(parts[part])
		if strings.Contains(xml, "<p:grpSp>") {
			t.Errorf("%s: 펼친 컴포넌트가 그룹 도형이 됐다", part)
		}
		names := cNvPrName.FindAllStringSubmatch(xml, -1)
		if len(names) < 10 {
			t.Errorf("%s: 도형 %d개 — 컴포넌트의 몸체가 개별 도형으로 펼쳐지지 않았다", part, len(names))
		}
		for _, m := range names {
			kind, _, _ := strings.Cut(m[1], " ")
			for _, tag := range componentTags {
				if kind == tag {
					t.Errorf("%s: 도형 이름 %q가 컴포넌트 태그다", part, m[1])
				}
			}
		}
	}
}
