package portfolio

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadLive(t *testing.T) (map[string]any, *Catalog) {
	t.Helper()
	root := repoRoot(t)
	raw, err := LoadRaw(filepath.Join(root, "catalog/portfolio-catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if errs := ValidateSchema(raw, filepath.Join(root, "catalog/portfolio-catalog.schema.json")); len(errs) > 0 {
		t.Fatalf("schema: %v", errs)
	}
	cat, errs := Parse(raw)
	if len(errs) > 0 || cat == nil {
		t.Fatalf("parse: %v", errs)
	}
	return raw, cat
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func TestLiveCatalog(t *testing.T) {
	_, cat := loadLive(t)
	if errs := ValidateInvariants(cat, true); len(errs) > 0 {
		t.Fatalf("%v", errs)
	}
}

func TestDuplicateRepoNameRejected(t *testing.T) {
	raw, _ := loadLive(t)
	repos := raw["repositories"].([]any)
	first := repos[0].(map[string]any)
	second := repos[1].(map[string]any)
	second["githubRepoName"] = first["githubRepoName"]
	cat, errs := Parse(raw)
	if len(errs) > 0 || cat == nil {
		t.Fatal(errs)
	}
	if !hasPrefixIn(ValidateInvariants(cat, false), "VAL-04") {
		t.Fatal("expected VAL-04")
	}
}

func TestSuite7And8CrossReferenceRejected(t *testing.T) {
	raw, _ := loadLive(t)
	for _, item := range raw["repositories"].([]any) {
		repo := item.(map[string]any)
		if repo["canonicalSuiteId"] == "suite-07-consent-ev-pnc" {
			repo["referencedBySuites"] = []any{"suite-08-wallet-pnc-ev"}
			break
		}
	}
	cat, _ := Parse(raw)
	if !hasPrefixIn(ValidateInvariants(cat, false), "VAL-06") {
		t.Fatal("expected VAL-06")
	}
}

func TestMissingProofRejected(t *testing.T) {
	raw, _ := loadLive(t)
	var kept []any
	for _, item := range raw["proofLinks"].([]any) {
		proof := item.(map[string]any)
		if proof["suiteId"] != "suite-10-serverless-news-observability" {
			kept = append(kept, item)
		}
	}
	raw["proofLinks"] = kept
	cat, _ := Parse(raw)
	if !hasPrefixIn(ValidateInvariants(cat, false), "VAL-07") {
		t.Fatal("expected VAL-07")
	}
}

func TestHygieneFlags(t *testing.T) {
	_, cat := loadLive(t)
	findings := ScanHygiene(cat, map[string]string{
		"docs/index.html": "<a href=\"https://github.com/COPUR/MasruFi_Framework\">bad</a>\n<script>el.innerHTML = x;</script>",
	}, true)
	rules := map[string]struct{}{}
	for _, finding := range findings {
		rules[finding.RuleID] = struct{}{}
	}
	if _, ok := rules["NON_PUBLIC_URL_LEAK"]; !ok {
		t.Fatal("missing leak finding")
	}
	if _, ok := rules["UNSAFE_DOM_PATTERN"]; !ok {
		t.Fatal("missing unsafe DOM finding")
	}
	tenure := strings.Join([]string{"16+", "Years", "Experience"}, " ")
	excluded := "steer" + "f0cus"
	findings = ScanHygiene(cat, map[string]string{"README.md": tenure + "\n" + excluded}, true)
	rules = map[string]struct{}{}
	for _, finding := range findings {
		rules[finding.RuleID] = struct{}{}
	}
	if _, ok := rules["PROHIBITED_TENURE_CLAIMS"]; !ok {
		t.Fatal("missing tenure finding")
	}
	if _, ok := rules["EXCLUDED_METADATA"]; !ok {
		t.Fatal("missing excluded finding")
	}
}

func TestRenderedOutputs(t *testing.T) {
	_, cat := loadLive(t)
	artifacts := RenderAll(cat)
	for _, name := range []string{"README.md", "PROJECTS.md", "docs/index.html", "docs/.nojekyll", "briefs/suite-10-serverless-c4.md", "docs/briefs/suite-10-serverless-c4.html"} {
		if _, ok := artifacts[name]; !ok {
			t.Fatalf("missing %s", name)
		}
	}
	if findings := ScanHygiene(cat, artifacts, true); len(findings) > 0 {
		t.Fatalf("%v", findings)
	}
	html := artifacts["docs/index.html"]
	if strings.Count(html, `<article class="card"`) != 10 {
		t.Fatalf("card count")
	}
	if !strings.Contains(html, `property="og:url" content="https://copur.github.io/"`) {
		t.Fatal("og:url")
	}
	var proof Proof
	for _, item := range cat.Proofs {
		if item.ID == "proof-suite-10-brief" {
			proof = item
		}
	}
	if resolveProof(cat, proof, "MARKDOWN").Href != "./briefs/suite-10-serverless-c4.md" {
		t.Fatal("markdown proof href")
	}
	if resolveProof(cat, proof, "HTML_SHOWCASE").Href != "briefs/suite-10-serverless-c4.html" {
		t.Fatal("html proof href")
	}
}

func TestByteParityAndRoundTrip(t *testing.T) {
	root := repoRoot(t)
	_, cat := loadLive(t)
	artifacts := RenderAll(cat)
	if diffs := CheckAll(root, artifacts); len(diffs) > 0 {
		t.Fatalf("%s", diffs[0])
	}
	dir := t.TempDir()
	written, unchanged, err := WriteAll(dir, artifacts)
	if err != nil {
		t.Fatal(err)
	}
	if written != len(artifacts) || unchanged != 0 {
		t.Fatalf("written=%d unchanged=%d", written, unchanged)
	}
	if diffs := CheckAll(dir, artifacts); len(diffs) > 0 {
		t.Fatal(diffs)
	}
	readme := filepath.Join(dir, "README.md")
	body, err := os.ReadFile(readme)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(readme, append(body, []byte("\nmanual-edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	diffs := CheckAll(dir, artifacts)
	if len(diffs) != 1 || !strings.Contains(diffs[0], "README.md") {
		t.Fatalf("%v", diffs)
	}
}

func TestVisibilityVerifier(t *testing.T) {
	_, cat := loadLive(t)
	vis := map[string]string{}
	for _, repo := range cat.Repos {
		if repo.GitHubName != nil {
			vis[*repo.GitHubName] = repo.Visibility
		}
	}
	ok, err := VerifyVisibility(cat, fakeGateway{vis: vis}, true)
	if err != nil || !ok.OK {
		t.Fatalf("%v %v", err, ok.Errors)
	}
	vis["MasruFi_Framework"] = "PUBLIC"
	bad, err := VerifyVisibility(cat, fakeGateway{vis: vis}, true)
	if err != nil || bad.OK {
		t.Fatal("expected exposure failure")
	}
	found := false
	for _, msg := range bad.Errors {
		if strings.Contains(msg, "UNEXPECTED_PUBLIC_EXPOSURE") {
			found = true
		}
	}
	if !found {
		t.Fatal(bad.Errors)
	}
}

func TestDomainFileHasNoIOImports(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "internal/portfolio/domain.go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	forbidden := map[string]struct{}{"os": {}, "os/exec": {}, "net": {}, "net/http": {}, "path/filepath": {}}
	for _, imp := range file.Imports {
		name := strings.Trim(imp.Path.Value, `"`)
		if _, bad := forbidden[name]; bad {
			t.Fatalf("forbidden import %s", name)
		}
	}
}

type fakeGateway struct{ vis map[string]string }

func (f fakeGateway) Fetch(string) (map[string]string, bool, error) {
	return f.vis, true, nil
}

func hasPrefixIn(errs []string, prefix string) bool {
	for _, err := range errs {
		if strings.Contains(err, prefix) {
			return true
		}
	}
	return false
}
