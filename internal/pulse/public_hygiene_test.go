package pulse

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type hygieneRule struct {
	name string
	re   *regexp.Regexp
}

func publicHygieneRules() []hygieneRule {
	// Construct forbidden operational host/path patterns from fragments so this
	// test file itself never embeds literal private hostnames or home paths.
	privateHosts := strings.Join([]string{
		"work" + "-mac",
		"m[1-9](?:pro|max|ultra)",
		"mac" + "-(?:studio|mini)",
		"mac" + "book",
		"local" + "-fallback",
	}, "|")
	return []hygieneRule{
		{
			name: "personal_users_path",
			re:   regexp.MustCompile(`/` + `Users/[A-Za-z0-9._-]+`),
		},
		{
			name: "personal_home_path",
			re:   regexp.MustCompile(`/` + `home/[A-Za-z0-9._-]+`),
		},
		{
			name: "private_ssh_host",
			re:   regexp.MustCompile(`(?i)\b(` + privateHosts + `)\b`),
		},
		{
			name: "mdns_local_host",
			re:   regexp.MustCompile(`(?i)\b[a-z0-9-]+\.local(?:-fallback)?\b`),
		},
		{
			name: "machine_agent_identity",
			re:   regexp.MustCompile(`(?i)\b(m[1-9](?:pro|max|ultra)|` + "work" + `_mac|mac_(?:studio|mini))_[A-Za-z0-9_-]+\b`),
		},
		{
			name: "private_ipv4",
			re:   regexp.MustCompile(`\b(10\.\d+\.\d+\.\d+|192\.168\.\d+\.\d+|172\.(1[6-9]|2\d|3[01])\.\d+\.\d+|100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d+\.\d+)\b`),
		},
	}
}

func scanPublicHygiene(path string, content []byte, rules []hygieneRule) []string {
	var hits []string
	for idx, line := range bytes.Split(content, []byte("\n")) {
		for _, rule := range rules {
			if m := rule.re.Find(line); m != nil {
				hits = append(hits, fmt.Sprintf("%s:%d [%s] matched %q", path, idx+1, rule.name, string(m)))
			}
		}
	}
	return hits
}

func repoTrackedFiles(t *testing.T, repoRoot string) []string {
	t.Helper()
	if info, err := os.Stat(filepath.Join(repoRoot, ".git")); err == nil && (info.IsDir() || info.Mode().IsRegular()) {
		cmd := exec.Command("git", "-C", repoRoot, "ls-files", "-z")
		out, err := cmd.Output()
		if err == nil {
			var files []string
			for _, entry := range bytes.Split(out, []byte{0}) {
				if len(entry) > 0 {
					files = append(files, string(entry))
				}
			}
			return files
		}
	}
	// Fallback for tracked-only offload staging trees without a .git directory.
	var files []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		name := d.Name()
		if d.IsDir() && (name == ".git" || name == ".temp" || name == ".task-board" || name == ".ctx") {
			return filepath.SkipDir
		}
		if d.IsDir() || name == ".axiloom.json" || name == ".DS_Store" {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo root %s: %v", repoRoot, err)
	}
	return files
}

func TestTrackedTreePublicHygiene(t *testing.T) {
	rules := publicHygieneRules()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	files := repoTrackedFiles(t, repoRoot)
	if len(files) == 0 {
		t.Fatal("no tracked files discovered for public-hygiene check")
	}

	var violations []string
	for _, rel := range files {
		full := filepath.Join(repoRoot, filepath.FromSlash(rel))
		info, err := os.Lstat(full)
		if err != nil {
			t.Fatalf("lstat %s: %v", rel, err)
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		violations = append(violations, scanPublicHygiene(rel, data, rules)...)
	}
	if len(violations) > 0 {
		t.Fatalf("public-tree hygiene violations (%d):\n%s", len(violations), strings.Join(violations, "\n"))
	}

	// Known-violation negative controls prove every forbidden category is detected.
	t.Run("negative-controls", func(t *testing.T) {
		samples := []struct {
			name    string
			payload string
			want    string
		}{
			{"personal-users", "path=/" + "Users/jdoe/src", "personal_users_path"},
			{"personal-home", "path=/" + "home/jdoe/src", "personal_home_path"},
			{"private-host", "offload to " + "work" + "-mac over ssh", "private_ssh_host"},
			{"mdns-host", "ssh buildbox" + ".local" + "-fallback", "mdns_local_host"},
			{"machine-agent", "A2A_AGENT=" + "m1" + "max_swarm_keeper", "machine_agent_identity"},
			{"private-ip", "endpoint=http://192" + ".168.1.42:8080", "private_ipv4"},
		}
		for _, tc := range samples {
			hits := scanPublicHygiene("synthetic.txt", []byte(tc.payload), rules)
			if len(hits) == 0 || !strings.Contains(strings.Join(hits, "\n"), tc.want) {
				t.Fatalf("control %s did not catch %s: hits=%v", tc.name, tc.want, hits)
			}
		}
	})
}
