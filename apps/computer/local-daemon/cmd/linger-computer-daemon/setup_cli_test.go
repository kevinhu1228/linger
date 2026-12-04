package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSetupCheckAcceptsModelIDBeforeFlags(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fake tool")
	}
	root := t.TempDir()
	python := filepath.Join(root, "python")
	script := `#!/bin/sh
out=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--out" ]; then
    out="$arg"
  fi
  prev="$arg"
done
if [ -n "$out" ]; then
  printf '%s\n' '{"llm":{"model":{"id":"qwen3-8b","quant":"Q4_K_M"}},"budget":{"ram_needed_bytes":4,"ram_available_bytes":8,"download_bytes":1,"disk_needed_bytes":1,"disk_free_bytes":9}}' > "$out"
fi
exit 0
`
	if err := os.WriteFile(python, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(root, "state")
	base := filepath.Join(root, "models")
	module := filepath.Join(root, "kit")
	for _, dir := range []string{state, base, module} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{
		"qwen3-8b:Q4_K_M",
		"--json",
		"--state-dir", state,
		"--base-dir", base,
		"--python", python,
		"--module-dir", module,
	}
	var out bytes.Buffer
	code := runLocalModelsSetupCheckCLI(context.Background(), args, nil, &out)
	if code != 0 || strings.Contains(out.String(), "INVALID_ARGUMENTS") || !strings.Contains(out.String(), `"fits":true`) {
		t.Fatalf("code=%d stdout=%s", code, out.String())
	}
}

func TestSetupCLIRejectsRelativeDaemonStateDir(t *testing.T) {
	root := t.TempDir()
	python := filepath.Join(root, "python")
	if err := os.WriteFile(python, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := runLocalModelsPrepareCLI(context.Background(), []string{
		"--state-dir", filepath.Join(root, "state"),
		"--base-dir", filepath.Join(root, "models"),
		"--python", python,
		"--module-dir", filepath.Join(root, "kit"),
		"--daemon-state-dir", "relative/state",
		"qwen3-8b:Q4_K_M",
	}, nil, &out)
	if code != 2 || !strings.Contains(out.String(), "absolute path") {
		t.Fatalf("code=%d stdout=%s", code, out.String())
	}
	if !strings.Contains(out.String(), localmodelsPrepareSchema()) {
		t.Fatalf("wrong schema: %s", out.String())
	}
}

func localmodelsPrepareSchema() string {
	return "linger.localmodels-prepare/v1"
}
