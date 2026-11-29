// Package testfonts는 테스트가 재는 글꼴의 자리다 — 저장소의 testdata/fonts/.
//
// 테스트는 운영체제에 설치된 글꼴로 재지 않는다: 설치 목록은 기계마다 다르고(윈도우 러너는 설치된 Noto를
// 측정 브라우저가 간헐적으로 "없다"로 보았다), 그 차이가 경고 0 게이트와 TestDrift를 흔든다. 대신 빌드에
// 글꼴 디렉토리를 붙여(pipeline.FontDirEnv) 테마의 Noto 이름이 저장소의 파일로 실리게 한다 — 같은 바이트가
// 모든 기계에서 같은 면으로 재진다.
//
// 측정하는 테스트를 가진 패키지는 TestMain에서 Use를 부른다.
package testfonts

import (
	"os"
	"path/filepath"
	"runtime"
)

// Env는 빌드에 글꼴 디렉토리를 붙이는 환경 변수다 — pipeline.FontDirEnv와 같은 이름이다 (테스트가 지킨다).
// 이 패키지가 pipeline을 임포트하지 않는 이유: pipeline 자신의 내부 테스트도 이 패키지를 쓴다.
const Env = "BALPYO_FONT_DIR"

// Dir는 testdata/fonts/의 절대 경로다. 이 파일의 자리에서 찾는다 — 테스트의 작업 디렉토리는 패키지마다 다르다.
func Dir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("testfonts: cannot locate the source file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "fonts")
}

// Use는 이 프로세스의 빌드에 저장소의 글꼴 디렉토리를 붙인다. 이미 정한 값(BALPYO_FONT_DIR)은 그대로 둔다 —
// 다른 판의 글꼴로 재 보려는 사람의 선택이다. 프로세스가 띄우는 CLI도 같은 변수를 물려받는다.
func Use() {
	if os.Getenv(Env) != "" {
		return
	}
	if err := os.Setenv(Env, Dir()); err != nil {
		panic(err)
	}
}
