package metadata

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
)

func TestHiddenProcessHasNoConsole(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestConsoleProbe$")
	cmd.Env = append(os.Environ(), "PIC_ANALYZER_CONSOLE_PROBE=1")
	hideConsole(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "console=0") {
		t.Fatalf("hidden process console probe: %s, error: %v", output, err)
	}
}

func TestConsoleProbe(t *testing.T) {
	if os.Getenv("PIC_ANALYZER_CONSOLE_PROBE") != "1" {
		return
	}
	console, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
	fmt.Printf("console=%d\n", console)
}
