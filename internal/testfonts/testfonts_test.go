package testfonts_test

import (
	"testing"

	"github.com/k2sebeom/balpyo/internal/pipeline"
	"github.com/k2sebeom/balpyo/internal/testfonts"
)

// 이 패키지는 pipeline을 임포트하지 않고 변수 이름을 따로 적는다 — 두 이름이 갈리면 테스트가 글꼴 디렉토리 없이
// 재고, 그 사실은 글꼴이 설치된 기계에서는 드러나지 않는다.
func TestEnvMatchesPipeline(t *testing.T) {
	if testfonts.Env != pipeline.FontDirEnv {
		t.Errorf("testfonts.Env = %q, pipeline.FontDirEnv = %q", testfonts.Env, pipeline.FontDirEnv)
	}
}
