package backend

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatchdogScriptSyntaxAndContent(t *testing.T) {
	s := watchdogScript("greeter", "sddm.service")
	if !strings.Contains(s, `PREV_DM="sddm.service"`) || !strings.Contains(s, `GREETER_USER="greeter"`) {
		t.Fatal("script missing baked-in values")
	}
	f := filepath.Join(t.TempDir(), "wd.sh")
	if err := os.WriteFile(f, []byte(s), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("sh", "-n", f).CombinedOutput(); err != nil {
		t.Fatalf("sh -n: %v\n%s", err, out)
	}
}
