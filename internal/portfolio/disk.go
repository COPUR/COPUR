package portfolio

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// WriteAll atomically writes UTF-8 LF artifacts and removes orphan briefs.
func WriteAll(root string, artifacts map[string]string) (int, int, error) {
	written, unchanged := 0, 0
	expected := map[string]struct{}{}
	keys := sortedKeys(artifacts)
	for _, rel := range keys {
		target := filepath.Join(root, filepath.FromSlash(rel))
		expected[target] = struct{}{}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return 0, 0, err
		}
		data := []byte(strings.ReplaceAll(artifacts[rel], "\r\n", "\n"))
		if existing, err := os.ReadFile(target); err == nil && string(existing) == string(data) {
			unchanged++
			continue
		}
		tmp, err := os.CreateTemp(filepath.Dir(target), ".tmp_")
		if err != nil {
			return 0, 0, err
		}
		tmpName := tmp.Name()
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			os.Remove(tmpName)
			return 0, 0, err
		}
		if err := tmp.Sync(); err != nil {
			tmp.Close()
			os.Remove(tmpName)
			return 0, 0, err
		}
		if err := tmp.Close(); err != nil {
			os.Remove(tmpName)
			return 0, 0, err
		}
		if err := os.Chmod(tmpName, 0o644); err != nil {
			os.Remove(tmpName)
			return 0, 0, err
		}
		if err := os.Rename(tmpName, target); err != nil {
			os.Remove(tmpName)
			return 0, 0, err
		}
		written++
	}
	for _, existing := range managedBriefs(root) {
		if _, ok := expected[existing]; !ok {
			if err := os.Remove(existing); err != nil {
				return 0, 0, err
			}
		}
	}
	return written, unchanged, nil
}

// CheckAll reports byte drift against artifacts.
func CheckAll(root string, artifacts map[string]string) []string {
	var diffs []string
	expected := map[string]struct{}{}
	for _, rel := range sortedKeys(artifacts) {
		target := filepath.Join(root, filepath.FromSlash(rel))
		expected[target] = struct{}{}
		want := []byte(strings.ReplaceAll(artifacts[rel], "\r\n", "\n"))
		got, err := os.ReadFile(target)
		if err != nil {
			diffs = append(diffs, "MISSING generated file: "+rel)
			continue
		}
		if string(got) != string(want) {
			diff := unified(rel, string(got), string(want))
			if len(diff) > 1200 {
				diff = diff[:1200]
			}
			diffs = append(diffs, fmt.Sprintf("DRIFT detected in %s:\n%s", rel, diff))
		}
	}
	orphans := managedBriefs(root)
	sort.Strings(orphans)
	for _, existing := range orphans {
		if _, ok := expected[existing]; !ok {
			rel, err := filepath.Rel(root, existing)
			if err != nil {
				rel = existing
			}
			diffs = append(diffs, "ORPHAN managed brief file: "+filepath.ToSlash(rel))
		}
	}
	return diffs
}

func managedBriefs(root string) []string {
	var paths []string
	for _, spec := range []struct{ dir, suffix string }{{"briefs", ".md"}, {filepath.Join("docs", "briefs"), ".html"}} {
		folder := filepath.Join(root, spec.dir)
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if strings.HasSuffix(entry.Name(), spec.suffix) {
				paths = append(paths, filepath.Join(folder, entry.Name()))
			}
		}
	}
	return paths
}

func sortedKeys(artifacts map[string]string) []string {
	keys := make([]string, 0, len(artifacts))
	for key := range artifacts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func unified(rel, disk, want string) string {
	diskLines := splitKeep(disk)
	wantLines := splitKeep(want)
	var b strings.Builder
	fmt.Fprintf(&b, "--- disk/%s\n+++ ssot/%s\n", rel, rel)
	// A short context diff is enough for the failure message. Compare line by line.
	max := len(diskLines)
	if len(wantLines) > max {
		max = len(wantLines)
	}
	for i := 0; i < max; i++ {
		var left, right string
		if i < len(diskLines) {
			left = diskLines[i]
		}
		if i < len(wantLines) {
			right = wantLines[i]
		}
		if left != right {
			if left != "" {
				b.WriteString("-" + left)
				if !strings.HasSuffix(left, "\n") {
					b.WriteByte('\n')
				}
			}
			if right != "" {
				b.WriteString("+" + right)
				if !strings.HasSuffix(right, "\n") {
					b.WriteByte('\n')
				}
			}
		}
	}
	return b.String()
}

func splitKeep(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.SplitAfter(value, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}
