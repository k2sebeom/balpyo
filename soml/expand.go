package soml

import "strings"

// Expand는 컴포넌트 사용처를 정의의 몸체로 펼친 트리를 돌려준다. file은 nodes가 놓인 파일이다 —
// 펼친 노드가 사용처를 말할 때 그 경로를 쓴다. comps가 nil이면 nodes를 그대로 돌려준다.
//
// 펼친 트리에는 컴포넌트 태그도 `<slot/>`도 남지 않고 기존 어휘만 남는다. 그래서 값 층 · 측정 ·
// 렌더러는 컴포넌트를 모른다. 사용처 하나는 이렇게 펼쳐진다.
//
//   - 몸체를 깊은 복사하고, 속성 값과 글자의 `{name}`을 사용처의 인자 값으로 바꾼다. 생략한 선택
//     인자는 빈 문자열이다. 단 속성 값 **전체**가 생략된 인자 하나였으면 속성이 빠진다 —
//     `color="{tone}"`의 tone을 생략한 것은 색을 정하지 않은 것이지 빈 색을 쓴 것이 아니다.
//     치환은 한 번이다: 인자 값 안의 `{name}`은 글자 그대로 남는다.
//   - `<slot/>` 자리에 사용처의 자식(이것도 펼친 것)이 들어간다. 자식이 없으면 slot은 사라진다.
//   - 사용처의 배치 속성(Component.ForwardedAttrs)이 뿌리로 간다. 뿌리에 같은 속성이 있으면
//     사용처가 이긴다 — 배치는 놓이는 자리가 정한다.
//   - 인라인 흐름의 공백은 펼친 흐름 전체에서 파서와 같은 규칙으로 정규화된다 (deferFlow).
//
// 펼친 노드의 구간은 출처를 기억한다 (Span.Origin). 정의에서 온 노드는 정의 파일의 좌표와
// 사용처를, 인자 값 하나로 된 속성 값은 사용처의 그 인자 값을 가리킨다. 사용처의 자식은 슬라이드
// 파일의 구간 그대로다.
//
// 순수 함수다: nodes를 바꾸지 않는다. 컴포넌트를 쓰지 않은 하위 트리는 복사하지 않고 그대로
// 돌려준다 — 컴포넌트가 없는 덱은 입력과 같은 노드를 받는다. Element.Authored는 채우지 않는다:
// 정의 안의 노드는 정의 파일에 저자(테마 작성자)가 쓴 그 태그이고, 구간이 그 파일을 가리키므로
// 진단이 부르는 이름과 가리키는 자리가 어긋나지 않는다.
func Expand(file string, nodes []Node, comps *Components) []Node {
	if comps == nil || len(comps.names) == 0 {
		return nodes
	}
	x := &expander{file: file, comps: comps}
	return x.nodes(nodes, false)
}

type expander struct {
	file  string
	comps *Components
}

// nodes는 형제 노드를 펼친다. fresh면 모든 노드를 새로 만든다 — slot에 끼울 사용처 자식은 펼친
// 흐름의 정규화가 글자를 고치므로 입력과 나눠 가질 수 없다.
func (x *expander) nodes(nodes []Node, fresh bool) []Node {
	out := make([]Node, len(nodes))
	changed := false
	for i, node := range nodes {
		out[i] = x.node(node, fresh)
		changed = changed || out[i] != node
	}
	if !changed {
		return nodes
	}
	return out
}

func (x *expander) node(node Node, fresh bool) Node {
	switch n := node.(type) {
	case *Text:
		if !fresh {
			return n
		}
		copied := *n
		return &copied
	case *Element:
		if def, ok := x.comps.Lookup(n.Name); ok {
			return x.expand(n, def)
		}
		children := x.nodes(n.Children, fresh)
		if !fresh && sameNodes(children, n.Children) {
			return n
		}
		copied := *n
		copied.Attrs = append([]Attr(nil), n.Attrs...)
		copied.Children = children
		return &copied
	}
	return node
}

func sameNodes(a, b []Node) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// argument는 사용처 인자 하나다.
type argument struct {
	value string
	span  Span
	given bool
}

// expansion은 사용처 하나를 펼치는 동안의 상태다.
type expansion struct {
	def *Component
	// args는 인자 이름으로 찾는 사용처 값이다 (조회만 한다 — 출력 순서는 몸체가 정한다).
	args map[string]argument
	// useFile은 사용처가 놓인 파일이다.
	useFile string
	// body는 정의 몸체에서 복사한 구간에 붙는 출처다 (한 사용처의 노드가 나눠 가진다).
	body *Origin
	// kids는 slot 자리에 들어갈 사용처의 자식이다 (펼친 것).
	kids []Node
}

// expand는 사용처 하나를 몸체로 펼친다.
func (x *expander) expand(use *Element, def *Component) *Element {
	useFile := x.fileOf(use.NameSpan)
	e := &expansion{
		def:     def,
		args:    map[string]argument{},
		useFile: useFile,
		body:    &Origin{File: def.File, Component: def.Name, ViaFile: useFile, Via: use.NameSpan},
		kids:    x.nodes(use.Children, true),
	}
	for _, param := range def.Params {
		if attr, ok := use.Attr(param.Name); ok && attr.HasValue {
			e.args[param.Name] = argument{value: attr.Value, span: attr.ValueSpan, given: true}
		}
	}
	root := e.clone(def.Body)
	e.forward(root, use)
	return root
}

// fileOf는 구간의 좌표가 속한 파일이다.
func (x *expander) fileOf(span Span) string {
	if span.Origin != nil {
		return span.Origin.File
	}
	return x.file
}

// clone은 몸체 요소 하나를 치환하며 복사한다.
func (e *expansion) clone(elem *Element) *Element {
	copied := &Element{
		Name:     elem.Name,
		NameSpan: e.bodySpan(elem.NameSpan),
		Span:     e.bodySpan(elem.Span),
		Authored: elem.Authored,
		Part:     elem.Part,
	}
	for _, attr := range elem.Attrs {
		if out, keep := e.attr(attr); keep {
			copied.Attrs = append(copied.Attrs, out)
		}
	}
	spec := elementSpecs[elem.Name]
	for _, child := range elem.Children {
		switch node := child.(type) {
		case *Text:
			value := e.substitute(node.Value)
			if spec.model != modelPre {
				value = collapseSpace(value)
			}
			copied.Children = append(copied.Children, &Text{Value: value, Span: e.bodySpan(node.Span)})
		case *Element:
			if node.Name == SlotElement {
				copied.Children = append(copied.Children, e.kids...)
				continue
			}
			copied.Children = append(copied.Children, e.clone(node))
		}
	}
	switch spec.model {
	case modelText, modelInline:
		// 인라인 요소는 자기 양 끝을 자르지 않는다 — 흐름을 담은 바깥 요소가 펼친 흐름 전체를 한 번
		// 정규화한다 (파서의 closeElement와 같은 분담).
		if KindOf(elem.Name) != KindInline {
			copied.Children = mergeText(trimEdgeSpace(copied.Children))
		}
	case modelPre:
		copied.Children = dropEmptyText(copied.Children)
	}
	return copied
}

// attr는 몸체 속성 하나를 치환한다. keep이 false면 속성이 빠진다 (값 전체가 생략된 인자였다).
func (e *expansion) attr(attr Attr) (out Attr, keep bool) {
	out = attr
	out.NameSpan = e.bodySpan(attr.NameSpan)
	out.ValueSpan = e.bodySpan(attr.ValueSpan)
	if !attr.HasValue {
		return out, true
	}
	if name, whole := wholePlaceholder(attr.Value); whole && e.def.param(name) {
		arg, given := e.args[name]
		if !given {
			return out, false
		}
		// 고칠 값은 사용처에 있다 — 값 층의 진단이 사용처의 인자 값에 밑줄을 긋고, 정의 안의 자리를
		// 함께 말한다.
		out.Value = arg.value
		out.ValueSpan = arg.span
		out.ValueSpan.Origin = &Origin{
			File: e.useFile, Component: e.def.Name, Param: name,
			ViaFile: e.def.File, Via: attr.ValueSpan,
		}
		return out, true
	}
	out.Value = e.substitute(attr.Value)
	return out, true
}

// substitute는 선언된 인자의 `{name}`을 사용처 값으로 바꾼다. 선언되지 않은 이름(파스 진단이 이미
// 말했다)과 인자 값 안의 중괄호는 그대로 둔다.
func (e *expansion) substitute(s string) string {
	if !strings.Contains(s, "{") {
		return s
	}
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		name := m[1 : len(m)-1]
		if !e.def.param(name) {
			return m
		}
		return e.args[name].value
	})
}

// bodySpan은 몸체에서 복사한 구간에 출처를 붙인다.
func (e *expansion) bodySpan(span Span) Span {
	span.Origin = e.body
	return span
}

// forward는 사용처의 배치 속성을 뿌리로 옮긴다. 뿌리에 같은 속성이 있으면 그 자리에서 값을
// 바꾸고, 없으면 사용처의 순서대로 뒤에 붙인다. 구간은 사용처의 것이다 — 그 값을 쓴 곳이다.
func (e *expansion) forward(root *Element, use *Element) {
	forwarded := e.def.ForwardedAttrs()
	for _, attr := range use.Attrs {
		if e.def.param(attr.Name) || !containsString(forwarded, attr.Name) {
			continue
		}
		replaced := false
		for i := range root.Attrs {
			if root.Attrs[i].Name == attr.Name {
				root.Attrs[i] = attr
				replaced = true
				break
			}
		}
		if !replaced {
			root.Attrs = append(root.Attrs, attr)
		}
	}
}

// wholePlaceholder는 값 전체가 `{name}` 하나인지다.
func wholePlaceholder(value string) (string, bool) {
	m := placeholder.FindStringSubmatchIndex(value)
	if m == nil || m[0] != 0 || m[1] != len(value) {
		return "", false
	}
	return value[m[2]:m[3]], true
}

// mergeText는 이웃한 글자 노드를 하나로 잇는다 (인라인 하위 트리까지). 펼친 흐름에서는 slot이
// 사라진 자리 · 치환된 글자 · 사용처의 글자가 나란히 남는데, 저자가 같은 흐름을 직접 썼다면
// 파서는 글자 노드 하나를 낸다. 이은 노드의 구간은 앞 노드의 것이다.
func mergeText(children []Node) []Node {
	var out []Node
	for _, child := range children {
		switch node := child.(type) {
		case *Text:
			if len(out) > 0 {
				if prev, ok := out[len(out)-1].(*Text); ok {
					prev.Value += node.Value
					continue
				}
			}
		case *Element:
			if KindOf(node.Name) == KindInline {
				node.Children = mergeText(node.Children)
			}
		}
		out = append(out, child)
	}
	return out
}
