package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSuppressOutput(t *testing.T) {
	input := filepath.Join(t.TempDir(), "data.yaml")
	if err := os.WriteFile(input, []byte("ready: yes\n"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"eval", "eval-all"} {
		t.Run(name, func(t *testing.T) {
			for _, tc := range []struct {
				expr string
				fail bool
			}{
				{expr: ".ready"},
				{expr: ".missing", fail: true},
				{expr: "[", fail: true},
			} {
				cmd := New()
				out := &bytes.Buffer{}
				cmd.SetOut(out)
				cmd.SetErr(&bytes.Buffer{})
				cmd.SetArgs([]string{name, "--suppress-output", "--exit-status", tc.expr, input})
				if err := cmd.Execute(); (err != nil) != tc.fail {
					t.Fatalf("%s %q: got %v, want error = %t", name, tc.expr, err, tc.fail)
				}
				if out.Len() != 0 {
					t.Fatalf("%s %q unexpectedly wrote to stdout: %q", name, tc.expr, out.String())
				}
			}
		})
	}

	cmd := New()
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetArgs([]string{"eval", "--suppress-output", "-i", ".ready = true", input})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), "ready: true") || out.Len() != 0 {
		t.Fatalf("in-place output = %q, stdout = %q", string(contents), out.String())
	}
}
