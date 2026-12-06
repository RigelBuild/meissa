// SPDX-License-Identifier: MIT OR Apache-2.0

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainDirRaiseAcknowledgement(t *testing.T) {
	const raiseBase = "files: {}\ndirs: \"wide\": {value: 11, reason: \"record decisions together\"}\n"
	const raiseHead = "files: {}\ndirs: \"wide\": {value: 12, reason: \"record decisions together\"}\n"
	run := func(t *testing.T, env map[string]string) (int, string, string) {
		t.Helper()
		root := newFixtureRepo(t)
		writeConfigFiles(t, root, validConfig, raiseBase)
		for index := range 12 {
			trackedFile(t, root, fmt.Sprintf("wide/file-%02d.txt", index), "text\n")
		}
		commitFiles(t, root)
		writeConfigFiles(t, root, validConfig, raiseHead)
		var stdout, stderr strings.Builder
		code := Main(t.Context(), []string{root}, func(key string) string { return env[key] }, &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}
	body := func(t *testing.T, lines ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "body.md")
		err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Run("matching single line passes", func(t *testing.T) {
		path := body(t, "Allowlist-raise: wide 12 RIG-16250")
		code, stdout, stderr := run(t, map[string]string{"GATE_BASE": "HEAD", "GATE_PR_BODY_FILE": path})
		if code != 0 || stdout != "" {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})
	t.Run("raise without a line fails", func(t *testing.T) {
		path := body(t, "No acknowledgement in this body.")
		code, stdout, stderr := run(t, map[string]string{"GATE_BASE": "HEAD", "GATE_PR_BODY_FILE": path})
		if code != 1 || !strings.Contains(stdout, "do not add or raise") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})
	t.Run("count that differs from head fails", func(t *testing.T) {
		path := body(t, "Allowlist-raise: wide 11 RIG-16250")
		code, stdout, stderr := run(t, map[string]string{"GATE_BASE": "HEAD", "GATE_PR_BODY_FILE": path})
		if code != 1 || !strings.Contains(stdout, "do not add or raise") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})
	t.Run("two matching lines fail", func(t *testing.T) {
		path := body(t, "Allowlist-raise: wide 12 RIG-16250", "Allowlist-raise: wide 12 RIG-16250")
		code, stdout, stderr := run(t, map[string]string{"GATE_BASE": "HEAD", "GATE_PR_BODY_FILE": path})
		if code != 1 || !strings.Contains(stdout, "do not add or raise") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})
	t.Run("unset body file keeps today's finding", func(t *testing.T) {
		code, stdout, stderr := run(t, map[string]string{"GATE_BASE": "HEAD"})
		want := "wide dirs value=12 limit=11 fix=do not add or raise allowlist entries in pull requests\n"
		if code != 1 || stdout != want {
			t.Fatalf("code=%d stdout=%q stderr=%q want=%q", code, stdout, stderr, want)
		}
	})
	t.Run("unreadable body file fails closed", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.md")
		code, _, stderr := run(t, map[string]string{"GATE_BASE": "HEAD", "GATE_PR_BODY_FILE": path})
		if code != 2 || !strings.Contains(stderr, "PR body") {
			t.Fatalf("code=%d stderr=%q", code, stderr)
		}
	})
}
