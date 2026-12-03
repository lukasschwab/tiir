package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

// The flag uses Kong's process exit hook, so exercise it in a subprocess.
func TestVersionWithoutCommandOrConfig(t *testing.T) {
	const child = "TIIR_TEST_VERSION_CHILD"
	if os.Getenv(child) == "1" {
		os.Args = []string{"tir", "--version"}
		Execute()
		t.Fatal("expected --version to exit")
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestVersionWithoutCommandOrConfig$")
	cmd.Env = append(os.Environ(), child+"=1", "TIR_STORE_TYPE=invalid")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("tir --version: %v", err)
	}

	var body struct {
		Go       string            `json:"go"`
		Path     *string           `json:"path"`
		Settings map[string]string `json:"settings"`
	}
	if err := json.Unmarshal(output, &body); err != nil {
		t.Fatalf("decode tir --version: %v; output: %q", err, output)
	}
	if body.Go == "" || body.Path == nil || body.Settings == nil {
		t.Errorf("incomplete version body: %+v", body)
	}
}
