package docs

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var githubRepo = regexp.MustCompile(`(?i)^(?:https?://github\.com/|git@github\.com:)([\w.-]+)/([\w.-]+?)(?:\.git)?$`)

func ResolveSource(src string) (string, error) {
	src = strings.TrimSpace(src)
	if src == "" {
		return "", fmt.Errorf("point the app at a DSDS repository path or GitHub URL")
	}
	if match := githubRepo.FindStringSubmatch(src); match != nil {
		remote := fmt.Sprintf("https://github.com/%s/%s.git", match[1], match[2])
		cache := filepath.Join(os.TempDir(), "dsds-docs-cache")
		if err := os.MkdirAll(cache, 0o755); err != nil {
			return "", err
		}
		sum := sha1.Sum([]byte(remote))
		dir := filepath.Join(cache, hex.EncodeToString(sum[:]))
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			pull := exec.Command("git", "-C", dir, "pull", "--ff-only")
			if out, err := pull.CombinedOutput(); err != nil {
				_ = os.RemoveAll(dir)
				_ = out
			}
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			clone := exec.Command("git", "clone", "--depth", "1", remote, dir)
			if out, err := clone.CombinedOutput(); err != nil {
				return "", fmt.Errorf("could not clone %s: %s", remote, strings.TrimSpace(string(out)))
			}
		}
		return dir, nil
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "git@") {
		return "", fmt.Errorf("only local paths and github.com repository URLs are supported")
	}
	abs, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("path not found: %s", abs)
	}
	return abs, nil
}
