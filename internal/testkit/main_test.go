package testkit

import (
	"os"
	"testing"

	"github.com/k2sebeom/balpyo/internal/testfonts"
)

// TestMain은 공유 브라우저 세션을 스위트가 끝난 뒤 닫는다 (SharedSession).
func TestMain(m *testing.M) {
	// 저장소의 글꼴로 잰다 — 기계에 설치된 글꼴에 매이지 않는다.
	testfonts.Use()
	code := m.Run()
	CloseSharedSession()
	os.Exit(code)
}
