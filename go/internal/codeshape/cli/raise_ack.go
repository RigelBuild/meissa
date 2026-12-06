// SPDX-License-Identifier: MIT OR Apache-2.0

package cli

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/RigelBuild/meissa/go/internal/codeshape"
)

// raiseAckPrefix starts a PR body line that acknowledges one raised directory row.
const raiseAckPrefix = "Allowlist-raise:"

// raiseFix is the finding text codeshape.JudgeBaseEntries uses for new or raised rows.
const raiseFix = "do not add or raise allowlist entries in pull requests"

// judgeAcknowledged runs codeshape.Judge and drops each raised directory finding that the
// PR body acknowledges. An empty bodyPath keeps every finding. A bodyPath that cannot be
// read is reported to stderr and returns false, so the gate fails closed.
func judgeAcknowledged(
	stderr io.Writer, config codeshape.Config, allow, base codeshape.Allowlist,
	snapshot codeshape.Snapshot, bodyPath string,
) ([]codeshape.Finding, bool) {
	findings := codeshape.Judge(config, allow, base, snapshot)
	if bodyPath == "" {
		return findings, true
	}
	//nolint:gosec // The path is the CI-supplied PR body file, read once per run.
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		writeOutput(stderr, "code-shape-gate: read PR body %q: %v\n", bodyPath, err)
		return nil, false
	}
	acks := raiseAcks(string(body))
	kept := make([]codeshape.Finding, 0, len(findings))
	for _, finding := range findings {
		if !acknowledged(finding, base, snapshot, acks) {
			kept = append(kept, finding)
		}
	}
	return kept, true
}

// raiseAcks maps each directory named by an acknowledgement line to the counts it declares.
// A line that does not match the exact shape is ignored and acknowledges nothing.
func raiseAcks(body string) map[string][]int {
	acks := map[string][]int{}
	for line := range strings.Lines(body) {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), raiseAckPrefix)
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) != 3 || !validRuling(fields[2]) {
			continue
		}
		count, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		acks[fields[0]] = append(acks[fields[0]], count)
	}
	return acks
}

// validRuling reports whether ruling has the form RIG-<digits>.
func validRuling(ruling string) bool {
	digits, ok := strings.CutPrefix(ruling, "RIG-")
	if !ok {
		return false
	}
	_, err := strconv.ParseUint(digits, 10, 64)
	return err == nil
}

// acknowledged reports whether a finding is a raised directory row that the PR body
// acknowledges with exactly one line whose count equals the directory's direct file
// count at head. New rows, file rows and function rows are never acknowledged.
func acknowledged(
	finding codeshape.Finding, base codeshape.Allowlist, snapshot codeshape.Snapshot, acks map[string][]int,
) bool {
	if finding.Metric != codeshape.MetricDirs || finding.Fix != raiseFix {
		return false
	}
	key := dirKey(finding.Path)
	if _, raised := base.Dirs[key]; !raised {
		return false
	}
	counts := acks[finding.Path]
	return len(counts) == 1 && counts[0] == snapshot.Dirs[key]
}

// dirKey maps a displayed directory back to its allowlist key; the root displays as ".".
func dirKey(display string) string {
	if display == "." {
		return ""
	}
	return display
}
