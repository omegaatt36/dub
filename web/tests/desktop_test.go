//go:build cgo && (darwin || linux)

package tests

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestDesktopUpdates(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx := newJSContext()
	defer ctx.close()
	for _, file := range []string{"desktop.test.js", "../static/js/desktop.js"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = ctx.eval(string(src)); err != nil {
			t.Fatal(err)
		}
	}
	if err := ctx.run("testDesktop()", 2*time.Second); err != nil {
		t.Fatal(err)
	}
}
