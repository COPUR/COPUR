package portfolio

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

func credentialPattern() *regexp.Regexp {
	return regexp.MustCompile(`(AIza[0-9A-Za-z_-]{20,}|ghp_[0-9A-Za-z]{20,}|gho_[0-9A-Za-z]{20,}|sk-[0-9A-Za-z]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----)`)
}

func excludedPattern() *regexp.Regexp {
	parts := []string{
		"JFor" + "ce",
		"Üm" + "it",
		"Ay" + "şe",
		"steer" + "f[0o]cus",
	}
	return regexp.MustCompile(`(?i)(` + strings.Join(parts, "|") + `)`)
}

var (
	credRE    = credentialPattern()
	excludeRE = excludedPattern()
	tenureRE  = regexp.MustCompile(`(?i)(16\+?\s*[Yy]ears?|16-year)`)
	unsafeRE  = regexp.MustCompile(`(innerHTML|outerHTML|insertAdjacentHTML|document\.write\s*\(|\beval\s*\()`)
	gitHubRE  = regexp.MustCompile(`https://github\.com/([A-Za-z0-9_-]+)/([A-Za-z0-9_.-]+)`)
)

// ScanHygiene applies the single-source hygiene policy.
func ScanHygiene(catalog *Catalog, files map[string]string, strict bool) []Finding {
	nonPublic := map[string]string{}
	for _, repo := range catalog.Repos {
		if repo.GitHubName != nil && repo.Visibility != "PUBLIC" {
			nonPublic[pythonLower(*repo.GitHubName)] = *repo.GitHubName
		}
	}
	ownerPrefix := "https://github.com/" + pythonLower(catalog.Metadata.Owner.GitHubHandle) + "/"
	var findings []Finding
	// Stable location order: caller passes a map. Tests use one file or we sort keys.
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	// Match Python insertion order when the caller uses an ordered slice via sorted keys
	// only if the map has a single file. Multi-file scans from Render sort explicitly
	// before calling this function. Here we sort so results are deterministic.
	sortStrings(keys)
	for _, location := range keys {
		content := files[location]
		for i, line := range splitLines(content) {
			lineNo := i + 1
			if credRE.MatchString(line) {
				findings = append(findings, Finding{"CRITICAL", "CREDENTIAL_SIGNATURE", fmt.Sprintf("%s:%d", location, lineNo), "Credential pattern detected"})
			}
			if excludeRE.MatchString(line) {
				findings = append(findings, Finding{"CRITICAL", "EXCLUDED_METADATA", fmt.Sprintf("%s:%d", location, lineNo), "Excluded metadata pattern detected"})
			}
			if tenureRE.MatchString(line) {
				findings = append(findings, Finding{"CRITICAL", "PROHIBITED_TENURE_CLAIMS", fmt.Sprintf("%s:%d", location, lineNo), "Excluded tenure string detected"})
			}
			if strings.HasSuffix(location, ".html") && unsafeRE.MatchString(line) {
				findings = append(findings, Finding{"CRITICAL", "UNSAFE_DOM_PATTERN", fmt.Sprintf("%s:%d", location, lineNo), "Unsafe DOM manipulation API detected"})
			}
			for _, match := range gitHubRE.FindAllStringSubmatch(line, -1) {
				full := match[0]
				repoName := strings.TrimRight(match[2], ".,);")
				if strings.HasPrefix(pythonLower(full), ownerPrefix) {
					if _, bad := nonPublic[pythonLower(repoName)]; bad {
						findings = append(findings, Finding{
							"CRITICAL",
							"NON_PUBLIC_URL_LEAK",
							fmt.Sprintf("%s:%d", location, lineNo),
							fmt.Sprintf("Clickable URL to non-PUBLIC repo: %s", repoName),
						})
					}
				}
			}
			if strict && strings.Contains(line, "http://") && !strings.Contains(line, "localhost") && !strings.Contains(line, "127.0.0.1") && !strings.Contains(line, "xmlns") {
				findings = append(findings, Finding{"WARNING", "PLAIN_HTTP_LINK", fmt.Sprintf("%s:%d", location, lineNo), "Plain HTTP link detected outside localhost"})
			}
		}
	}
	return findings
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	lines := strings.Split(content, "\n")
	if strings.HasSuffix(content, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func pythonLower(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r == 'İ' {
			b.WriteString("i\u0307")
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func sortStrings(items []string) {
	for i := 1; i < len(items); i++ {
		j := i
		for j > 0 && items[j] < items[j-1] {
			items[j], items[j-1] = items[j-1], items[j]
			j--
		}
	}
}
