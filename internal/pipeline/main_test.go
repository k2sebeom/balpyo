package pipeline_test

import (
	"os"
	"testing"

	"github.com/k2sebeom/balpyo/internal/testfonts"
)

// TestMain은 이 패키지의 빌드에 저장소의 글꼴 디렉토리를 붙인다 — 측정이 기계에 설치된 글꼴에 매이지 않는다.
func TestMain(m *testing.M) {
	testfonts.Use()
	os.Exit(m.Run())
}
