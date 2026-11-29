package soml

import "fmt"

// Pos는 소스 안의 한 지점이다.
//
// Offset은 0-based 바이트 오프셋, Line과 Col은 1-based다. Col은 **바이트가 아니라
// 룬(rune) 기준**으로 센다 — 진단 메시지가 사람에게 보이는 좌표계이므로 한글 한 글자가
// 세 칸으로 세어지면 안 된다. LSP가 요구하는 UTF-16 좌표 변환은 lsp 층의 몫이다.
type Pos struct {
	Offset int
	Line   int
	Col    int
}

// StartPos는 소스의 첫 지점이다.
func StartPos() Pos { return Pos{Offset: 0, Line: 1, Col: 1} }

// IsValid는 Pos가 실제 지점을 가리키는지 보고한다. 제로값은 무효다.
func (p Pos) IsValid() bool { return p.Line > 0 && p.Col > 0 }

// String은 "line:col" 형태로 포맷한다.
func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Col) }

// advance는 pos에서 s를 지난 뒤의 지점이다. 렉서와 파서가 같은 함수를 쓴다 — 위치 계산이
// 두 곳에 있으면 진단의 좌표와 토큰의 좌표가 갈라진다.
func advance(pos Pos, s string) Pos {
	for _, r := range s {
		if r == '\n' {
			pos.Line++
			pos.Col = 1
		} else {
			pos.Col++
		}
	}
	pos.Offset += len(s)
	return pos
}

// Span은 소스의 반열린 구간 [Start, End)다.
type Span struct {
	Start Pos
	End   Pos
	// Origin은 컴포넌트를 펼쳐 생긴 노드의 구간에서 **이 좌표가 어느 파일의 것이고 함께 말할 자리가
	// 어디인지**다 (Expand가 채운다). 파서가 만든 구간은 nil이다 — 좌표는 그 문서의 파일 것이다.
	//
	// 출처를 요소가 아니라 구간에 싣는 이유: 값 층의 진단은 요소가 아니라 구간(속성 값 · 태그 이름)을
	// 받아 만들어지고(Errorf), 배치 진단도 같은 함수를 지난다. 구간이 자기 파일을 알면 진단을 만드는
	// 모든 자리가 고치지 않고도 정의 파일과 사용처를 함께 말한다.
	Origin *Origin
}

// Origin은 펼친 노드의 구간이 어디서 왔는지다.
//
// 두 모양이 있다. 정의 몸체에서 복사된 구간은 File이 정의 파일이고 Via가 사용처 태그 이름이다.
// 사용처 인자 값 하나로 치환된 속성 값은 File이 사용처의 파일 · 구간이 그 인자 값이고(Param이
// 인자 이름) Via가 정의 안에서 그 `{name}`이 놓인 자리다 — 고칠 값은 사용처에 있다.
type Origin struct {
	// File은 이 구간의 좌표가 속한 파일이다.
	File string
	// Component는 펼친 컴포넌트의 이름이다.
	Component string
	// Param은 사용처 인자 값에서 온 구간일 때 그 인자 이름이다 (정의 몸체의 구간은 빈 값).
	Param string
	// ViaFile · Via는 진단이 함께 말할 다른 자리다 — 몸체 구간이면 사용처, 인자 값이면 정의 안의 자리.
	ViaFile string
	Via     Span
}

// note는 진단 문구 끝에 붙는 다른 자리다.
func (o *Origin) note() string {
	at := o.ViaFile + ":" + o.Via.Start.String()
	if o.Via.Origin != nil {
		at += o.Via.Origin.note()
	}
	if o.Param != "" {
		return fmt.Sprintf(" (argument %s of <%s>, substituted at %s)", o.Param, o.Component, at)
	}
	return fmt.Sprintf(" (in <%s> used at %s)", o.Component, at)
}

// SpanOf는 두 지점으로 Span을 만든다.
func SpanOf(start, end Pos) Span { return Span{Start: start, End: end} }

// Len은 구간의 바이트 길이다.
func (s Span) Len() int { return s.End.Offset - s.Start.Offset }

// IsEmpty는 구간이 비어 있는지 보고한다.
func (s Span) IsEmpty() bool { return s.Len() == 0 }

// Text는 원본 소스에서 이 구간의 문자열을 잘라낸다. 구간이 src 밖이면 빈 문자열이다.
func (s Span) Text(src string) string {
	if s.Start.Offset < 0 || s.End.Offset > len(src) || s.Start.Offset > s.End.Offset {
		return ""
	}
	return src[s.Start.Offset:s.End.Offset]
}

// String은 시작 지점을 포맷한다 — 진단 메시지의 앵커는 항상 시작 지점이다.
func (s Span) String() string { return s.Start.String() }

// Slice는 이 구간이 덮는 문자열 text의 [start:end) 부분에 해당하는 구간이다.
//
// 값 층(core)을 위해 있다: `pad="sm md"`나 `style="a: 1; b: 2"`처럼 **값 하나가 여러
// 선언을 담는** 속성에서 진단이 문제가 된 조각을 가리켜야 한다. 위치 계산을 여기 두는
// 이유는 advance를 렉서·파서와 공유하기 위함이다 — 좌표 계산이 두 곳에 있으면 진단의
// line:col이 층마다 갈라진다. 범위를 벗어난 요청은 원래 구간을 그대로 돌려준다 (진단이
// 위치를 잃는 것보다 덜 정밀한 위치가 낫다).
func (s Span) Slice(text string, start, end int) Span {
	if start < 0 || end < start || end > len(text) {
		return s
	}
	startPos := advance(s.Start, text[:start])
	return Span{Start: startPos, End: advance(startPos, text[start:end]), Origin: s.Origin}
}
