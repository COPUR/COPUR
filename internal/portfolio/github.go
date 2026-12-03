package portfolio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GhVisibilityGateway reads repository visibility through the gh CLI.
type GhVisibilityGateway struct{}

func (GhVisibilityGateway) Fetch(owner string) (map[string]string, bool, error) {
	if vis, ok := paginated("user/repos?affiliation=owner&per_page=100"); ok && len(vis) > 0 {
		return vis, true, nil
	}
	if vis, ok := paginated("users/" + owner + "/repos?per_page=100&type=all"); ok {
		return vis, false, nil
	}
	cmd := exec.Command("gh", "repo", "list", owner, "--limit", "1000", "--json", "name,visibility")
	out, err := runTimeout(cmd)
	if err != nil {
		return nil, false, fmt.Errorf("gh repo list failed: %s", strings.TrimSpace(err.Error()))
	}
	var data []struct {
		Name       string `json:"name"`
		Visibility string `json:"visibility"`
	}
	if err := json.Unmarshal(out, &data); err != nil {
		return nil, false, err
	}
	if len(data) >= 950 {
		return nil, false, fmt.Errorf("gh repo list approached 1000 limit; paginated API required")
	}
	vis := map[string]string{}
	hasPrivate := false
	for _, item := range data {
		value := strings.ToUpper(item.Visibility)
		vis[item.Name] = value
		if value == "PRIVATE" {
			hasPrivate = true
		}
	}
	return vis, hasPrivate, nil
}

func paginated(endpoint string) (map[string]string, bool) {
	cmd := exec.Command("gh", "api", "--paginate", "--slurp", endpoint)
	out, err := runTimeout(cmd)
	if err != nil || strings.TrimSpace(string(out)) == "" {
		return map[string]string{}, false
	}
	var pages []any
	if err := json.Unmarshal(out, &pages); err != nil {
		return map[string]string{}, false
	}
	var items []map[string]any
	for _, entry := range pages {
		switch row := entry.(type) {
		case []any:
			for _, child := range row {
				if obj, ok := child.(map[string]any); ok {
					items = append(items, obj)
				}
			}
		case map[string]any:
			items = append(items, row)
		}
	}
	vis := map[string]string{}
	for _, item := range items {
		name, _ := item["name"].(string)
		if name == "" {
			continue
		}
		private, _ := item["private"].(bool)
		if private {
			vis[name] = "PRIVATE"
		} else {
			vis[name] = "PUBLIC"
		}
	}
	return vis, true
}

func runTimeout(cmd *exec.Cmd) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	timer := time.AfterFunc(30*time.Second, func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})
	defer timer.Stop()
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return stdout.Bytes(), nil
}

// VerifyVisibility compares the catalog with a visibility gateway.
func VerifyVisibility(catalog *Catalog, gateway VisibilityGateway, strict bool) (VerifyResult, error) {
	vis, _, err := gateway.Fetch(catalog.Metadata.Owner.GitHubHandle)
	if err != nil {
		return VerifyResult{}, err
	}
	result := VerifyResult{OK: true}
	for _, repo := range catalog.Repos {
		if repo.GitHubName == nil {
			continue
		}
		result.Checked++
		name := *repo.GitHubName
		actual, found := vis[name]
		switch repo.Visibility {
		case "PUBLIC":
			if !found || actual != "PUBLIC" {
				shown := "None"
				if found {
					shown = "'" + actual + "'"
				}
				result.Errors = append(result.Errors, fmt.Sprintf("Expected PUBLIC repo %s, live GitHub returned %s", name, shown))
			}
		case "PRIVATE":
			if found && actual == "PUBLIC" {
				result.Errors = append(result.Errors, fmt.Sprintf("UNEXPECTED_PUBLIC_EXPOSURE: catalog marks %s PRIVATE, live GitHub is PUBLIC", name))
			} else if !found {
				msg := fmt.Sprintf("Cannot verify PRIVATE repo %s with current token scope", name)
				if strict {
					result.Errors = append(result.Errors, msg)
				} else {
					result.Warnings = append(result.Warnings, msg)
				}
			}
		case "IN_DESIGN":
			if found {
				result.Errors = append(result.Errors, fmt.Sprintf("STALE_IN_DESIGN: %s exists on GitHub as %s", name, actual))
			}
		case "PENDING_REPO_VERIFICATION":
			msg := fmt.Sprintf("Pending repository verification: %s", name)
			if strict {
				result.Errors = append(result.Errors, msg)
			} else {
				result.Warnings = append(result.Warnings, msg)
			}
		}
	}
	result.OK = len(result.Errors) == 0
	return result, nil
}
