package portfolio

import (
	"fmt"
	"regexp"
	"sort"
)

var (
	slugRE       = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	suiteIDRE    = regexp.MustCompile(`^suite-(?:0[1-9]|10)-[a-z0-9-]+$`)
	gitHubNameRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

var allowedDomains = []string{
	"D1_AGENTIC_AI",
	"D2_OPEN_FINANCE_CORE",
	"D3_EV_MOBILITY",
	"D4_SERVERLESS_INTELLIGENCE",
}

var expectedDomainSuites = []struct {
	ID   string
	Nums []int
}{
	{"D1_AGENTIC_AI", []int{1, 2}},
	{"D2_OPEN_FINANCE_CORE", []int{3, 4, 5, 6}},
	{"D3_EV_MOBILITY", []int{7, 8, 9}},
	{"D4_SERVERLESS_INTELLIGENCE", []int{10}},
}

var allowedMaturity = setOf(
	"RUNNABLE_K8S_CLI_DEMO",
	"PUBLIC_REFERENCE_BASELINE",
	"CONTRACT_FIRST_ECOSYSTEM",
	"GOVERNED_PRIVATE_ENTERPRISE_BASELINE",
)

var allowedVisibility = setOf("PUBLIC", "PRIVATE", "IN_DESIGN", "PENDING_REPO_VERIFICATION")
var allowedKinds = setOf("GITHUB_REPO", "SUB_PRODUCT", "CONCEPT_PRODUCT")
var allowedEvidence = setOf(
	"QUICKSTART_DEEP_LINK",
	"CONTRACT_SPEC",
	"TESTKIT_OR_SIMULATOR",
	"C4_ARCHITECTURE_BRIEF",
	"ADR_OR_BENCHMARK",
)
var allowedSponsors = setOf(
	"ENTERPRISE_PLATFORM_GOVERNANCE",
	"OPEN_FINANCE_CORE_BANKING",
	"CENTRALIZED_REGULATOR",
	"ECOSYSTEM_STAKEHOLDERS_FINTECH_CPO",
	"AUTOMOTIVE_RD_DRIVER_EXPERIENCE",
	"SERVERLESS_SAAS_RD",
)
var allowedStandardNames = setOf(
	"Deterministic Sandwich",
	"Contract-First Governance",
	"Zero-Trust & Residency",
	"Air-Gapped / On-Prem AI",
)

func setOf(items ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[item] = struct{}{}
	}
	return out
}

func has(set map[string]struct{}, key string) bool {
	_, ok := set[key]
	return ok
}

// ValidateInvariants enforces VAL-01..VAL-09.
func ValidateInvariants(catalog *Catalog, strict bool) []string {
	var errors []string
	if len(catalog.Domains) != 4 {
		errors = append(errors, fmt.Sprintf("VAL-01: Expected 4 domains, got %d", len(catalog.Domains)))
	}
	if len(catalog.Suites) != 10 {
		errors = append(errors, fmt.Sprintf("VAL-01: Expected 10 suites, got %d", len(catalog.Suites)))
	}
	if len(catalog.Standards) != 4 {
		errors = append(errors, fmt.Sprintf("VAL-01: Expected 4 engineeringStandards, got %d", len(catalog.Standards)))
	}
	domainIDs := make([]string, 0, len(catalog.Domains))
	domainNums := make([]int, 0, len(catalog.Domains))
	for _, domain := range catalog.Domains {
		domainIDs = append(domainIDs, domain.ID)
		domainNums = append(domainNums, domain.Number)
	}
	if !sameSet(domainIDs, allowedDomains) {
		errors = append(errors, fmt.Sprintf("VAL-02: Domain IDs mismatch allowed set: %s", pyList(domainIDs)))
	}
	sortedNums := append([]int(nil), domainNums...)
	sort.Ints(sortedNums)
	if !intsEqual(sortedNums, []int{1, 2, 3, 4}) {
		errors = append(errors, fmt.Sprintf("VAL-02: Domain numbers must be 1..4, got %s", pyInts(domainNums)))
	}
	stdIDs := map[string]struct{}{}
	orders := make([]int, 0, len(catalog.Standards))
	for _, standard := range catalog.Standards {
		stdIDs[standard.ID] = struct{}{}
		orders = append(orders, standard.Order)
		if !has(allowedStandardNames, standard.Name) {
			errors = append(errors, fmt.Sprintf("VAL-02: Unknown standard name '%s'", standard.Name))
		}
	}
	if len(stdIDs) != len(catalog.Standards) {
		errors = append(errors, "VAL-02: Duplicate standardId in engineeringStandards")
	}
	sortedOrders := append([]int(nil), orders...)
	sort.Ints(sortedOrders)
	if !intsEqual(sortedOrders, []int{1, 2, 3, 4}) {
		errors = append(errors, "VAL-02: engineeringStandards order must be 1..4")
	}

	suiteIDs := []string{}
	suiteNums := []int{}
	domainSuites := map[string]map[int]struct{}{}
	domainOrders := map[string][]int{}
	for _, id := range allowedDomains {
		domainSuites[id] = map[int]struct{}{}
		domainOrders[id] = nil
	}
	for _, suite := range catalog.Suites {
		if !suiteIDRE.MatchString(suite.ID) {
			errors = append(errors, fmt.Sprintf("VAL-01: Invalid suiteId pattern '%s'", suite.ID))
		}
		suiteIDs = append(suiteIDs, suite.ID)
		suiteNums = append(suiteNums, suite.Number)
		if _, ok := domainSuites[suite.DomainID]; !ok {
			errors = append(errors, fmt.Sprintf("VAL-03: Suite %s references unknown domain %s", suite.ID, suite.DomainID))
		} else {
			domainSuites[suite.DomainID][suite.Number] = struct{}{}
			domainOrders[suite.DomainID] = append(domainOrders[suite.DomainID], suite.RenderOrder)
		}
		if !has(allowedMaturity, suite.Maturity) {
			errors = append(errors, fmt.Sprintf("VAL-08: Invalid maturityTier on %s: %s", suite.ID, suite.Maturity))
		}
		if !has(allowedSponsors, suite.SponsorType) {
			errors = append(errors, fmt.Sprintf("VAL-01: Invalid sponsorType on %s: %s", suite.ID, suite.SponsorType))
		}
		if len(suite.StandardIDs) == 0 {
			errors = append(errors, fmt.Sprintf("VAL-08: Suite %s must reference at least one standard", suite.ID))
		}
		for _, sid := range suite.StandardIDs {
			if !has(stdIDs, sid) {
				errors = append(errors, fmt.Sprintf("VAL-03: Suite %s references unknown standardId '%s'", suite.ID, sid))
			}
		}
	}
	if len(uniqueStrings(suiteIDs)) != len(suiteIDs) {
		errors = append(errors, "VAL-02: Duplicate suiteId detected")
	}
	sortedSuiteNums := append([]int(nil), suiteNums...)
	sort.Ints(sortedSuiteNums)
	wantNums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if !intsEqual(sortedSuiteNums, wantNums) {
		errors = append(errors, fmt.Sprintf("VAL-02: Suite numbers must be 1..10 without duplicates, got %s", pyInts(suiteNums)))
	}
	for _, expected := range expectedDomainSuites {
		got := keysOf(domainSuites[expected.ID])
		sort.Ints(got)
		if !intsEqual(got, expected.Nums) {
			errors = append(errors, fmt.Sprintf("VAL-02: Domain %s expected suites %s, got %s", expected.ID, pyInts(expected.Nums), pyInts(got)))
		}
		orders := append([]int(nil), domainOrders[expected.ID]...)
		sort.Ints(orders)
		want := make([]int, len(expected.Nums))
		for i := range want {
			want[i] = i + 1
		}
		if !intsEqual(orders, want) {
			errors = append(errors, fmt.Sprintf("VAL-02: Domain %s renderOrderInDomain not contiguous 1..k: %s", expected.ID, pyInts(orders)))
		}
	}

	suiteByID := map[string]Suite{}
	for _, suite := range catalog.Suites {
		suiteByID[suite.ID] = suite
	}
	seenRepo := map[string]struct{}{}
	seenGitHub := map[string]struct{}{}
	canonicalCounts := map[string]int{}
	for _, suite := range catalog.Suites {
		canonicalCounts[suite.ID] = 0
	}
	for _, repo := range catalog.Repos {
		if !slugRE.MatchString(repo.ID) {
			errors = append(errors, fmt.Sprintf("VAL-01: Invalid repoId '%s'", repo.ID))
		}
		if _, ok := seenRepo[repo.ID]; ok {
			errors = append(errors, fmt.Sprintf("VAL-04: Duplicate repoId '%s'", repo.ID))
		}
		seenRepo[repo.ID] = struct{}{}
		if !has(allowedKinds, repo.Kind) {
			errors = append(errors, fmt.Sprintf("VAL-01: Invalid entryKind '%s' on %s", repo.Kind, repo.ID))
		}
		if !has(allowedVisibility, repo.Visibility) {
			errors = append(errors, fmt.Sprintf("VAL-01: Invalid visibility '%s' on %s", repo.Visibility, repo.ID))
		}
		if !has(allowedMaturity, repo.Maturity) {
			errors = append(errors, fmt.Sprintf("VAL-08: Invalid maturityTier on repo %s", repo.ID))
		}
		if repo.Visibility == "PUBLIC" || repo.Visibility == "PRIVATE" {
			if repo.Kind != "GITHUB_REPO" || repo.GitHubName == nil || *repo.GitHubName == "" {
				errors = append(errors, fmt.Sprintf("VAL-04: %s (%s) must have GITHUB_REPO + githubRepoName", repo.ID, repo.Visibility))
			}
		}
		if repo.Visibility == "IN_DESIGN" && repo.GitHubName != nil {
			errors = append(errors, fmt.Sprintf("VAL-04: IN_DESIGN item %s must have githubRepoName=null", repo.ID))
		}
		if strict && repo.Visibility == "PENDING_REPO_VERIFICATION" {
			errors = append(errors, fmt.Sprintf("VAL-05: Strict verification rejects PENDING_REPO_VERIFICATION on %s", repo.ID))
		}
		if repo.GitHubName != nil {
			name := *repo.GitHubName
			if !gitHubNameRE.MatchString(name) {
				errors = append(errors, fmt.Sprintf("VAL-01: Invalid githubRepoName '%s'", name))
			}
			lower := lowerASCII(name)
			if _, ok := seenGitHub[lower]; ok {
				errors = append(errors, fmt.Sprintf("VAL-04: Duplicate githubRepoName across catalog: '%s'", name))
			}
			seenGitHub[lower] = struct{}{}
		}
		if _, ok := suiteByID[repo.CanonicalSuite]; !ok {
			errors = append(errors, fmt.Sprintf("VAL-03: Repo %s unknown canonicalSuiteId '%s'", repo.ID, repo.CanonicalSuite))
		} else {
			canonicalCounts[repo.CanonicalSuite]++
		}
		for _, ref := range repo.ReferencedBy {
			if ref == repo.CanonicalSuite {
				errors = append(errors, fmt.Sprintf("VAL-04: Repo %s has canonicalSuiteId inside referencedBySuites", repo.ID))
				break
			}
		}
		for _, ref := range repo.ReferencedBy {
			if _, ok := suiteByID[ref]; !ok {
				errors = append(errors, fmt.Sprintf("VAL-03: Repo %s references unknown suite '%s'", repo.ID, ref))
			}
			if repo.Visibility != "PUBLIC" {
				errors = append(errors, fmt.Sprintf("VAL-04: Non-PUBLIC repo %s cannot be cross-referenced by %s", repo.ID, ref))
			}
		}
	}
	for _, suite := range catalog.Suites {
		if canonicalCounts[suite.ID] < 1 {
			errors = append(errors, fmt.Sprintf("VAL-04: Suite %s must own at least 1 canonical repository entry", suite.ID))
		}
	}
	s7, ok7 := suiteByID["suite-07-consent-ev-pnc"]
	s8, ok8 := suiteByID["suite-08-wallet-pnc-ev"]
	_, ok9 := suiteByID["suite-09-ev-telemetry-can"]
	if ok7 && ok8 && ok9 {
		if s7.SponsorType != "CENTRALIZED_REGULATOR" || s8.SponsorType != "ECOSYSTEM_STAKEHOLDERS_FINTECH_CPO" {
			errors = append(errors, "VAL-06: Suite 7 must be CENTRALIZED_REGULATOR and Suite 8 ECOSYSTEM_STAKEHOLDERS_FINTECH_CPO")
		}
		if s7.BoundaryNote == nil || *s7.BoundaryNote == "" || s8.BoundaryNote == nil || *s8.BoundaryNote == "" {
			errors = append(errors, "VAL-06: Suite 7 and Suite 8 require explicit sponsorBoundaryNote")
		}
	}
	for _, repo := range catalog.Repos {
		if repo.GitHubName != nil {
			name := *repo.GitHubName
			if hasPrefix(name, "EV_PnC_Consent_") && repo.CanonicalSuite != "suite-07-consent-ev-pnc" {
				errors = append(errors, fmt.Sprintf("VAL-06: %s must belong canonically to suite-07-consent-ev-pnc", name))
			}
			if hasPrefix(name, "EV_PNC_") && repo.CanonicalSuite != "suite-08-wallet-pnc-ev" {
				errors = append(errors, fmt.Sprintf("VAL-06: %s must belong canonically to suite-08-wallet-pnc-ev", name))
			}
		}
		if repo.CanonicalSuite == "suite-07-consent-ev-pnc" && containsString(repo.ReferencedBy, "suite-08-wallet-pnc-ev") {
			errors = append(errors, "VAL-06: Suite 7 and Suite 8 must remain isolated without direct cross-reference")
		}
		if repo.CanonicalSuite == "suite-08-wallet-pnc-ev" && containsString(repo.ReferencedBy, "suite-07-consent-ev-pnc") {
			errors = append(errors, "VAL-06: Suite 8 and Suite 7 must remain isolated without direct cross-reference")
		}
	}

	repoByID := map[string]Repo{}
	for _, repo := range catalog.Repos {
		repoByID[repo.ID] = repo
	}
	briefByID := map[string]Brief{}
	seenSlugs := map[string]struct{}{}
	for _, brief := range catalog.Briefs {
		if _, ok := briefByID[brief.AssetID]; ok {
			errors = append(errors, fmt.Sprintf("VAL-02: Duplicate brief assetId '%s'", brief.AssetID))
		}
		if _, ok := seenSlugs[brief.Slug]; ok {
			errors = append(errors, fmt.Sprintf("VAL-02: Duplicate brief slug '%s'", brief.Slug))
		}
		seenSlugs[brief.Slug] = struct{}{}
		if _, ok := suiteByID[brief.SuiteID]; !ok {
			errors = append(errors, fmt.Sprintf("VAL-03: Brief %s references unknown suite '%s'", brief.AssetID, brief.SuiteID))
		}
		briefByID[brief.AssetID] = brief
	}
	proofCounts := map[string]int{}
	for _, suite := range catalog.Suites {
		proofCounts[suite.ID] = 0
	}
	seenProof := map[string]struct{}{}
	for _, proof := range catalog.Proofs {
		if _, ok := seenProof[proof.ID]; ok {
			errors = append(errors, fmt.Sprintf("VAL-02: Duplicate proofId '%s'", proof.ID))
		}
		seenProof[proof.ID] = struct{}{}
		if !has(allowedEvidence, proof.Evidence) {
			errors = append(errors, fmt.Sprintf("VAL-07: Invalid evidenceType '%s'", proof.Evidence))
		}
		if _, ok := suiteByID[proof.SuiteID]; !ok {
			errors = append(errors, fmt.Sprintf("VAL-03: Proof %s references unknown suite '%s'", proof.ID, proof.SuiteID))
		} else {
			proofCounts[proof.SuiteID]++
		}
		switch proof.TargetKind {
		case "PUBLIC_GITHUB_REPO":
			if proof.RepoID == nil || *proof.RepoID == "" {
				errors = append(errors, fmt.Sprintf("VAL-07: Proof %s references unknown repoId %s", proof.ID, pyNone(proof.RepoID)))
				continue
			}
			target, ok := repoByID[*proof.RepoID]
			if !ok {
				errors = append(errors, fmt.Sprintf("VAL-07: Proof %s references unknown repoId '%s'", proof.ID, *proof.RepoID))
				continue
			}
			if target.Visibility != "PUBLIC" {
				errors = append(errors, fmt.Sprintf("VAL-04/VAL-07: Proof %s cannot link to non-PUBLIC repo %s", proof.ID, target.ID))
			}
			if proof.SuiteID != target.CanonicalSuite && !containsString(target.ReferencedBy, proof.SuiteID) {
				errors = append(errors, fmt.Sprintf("VAL-07: Proof %s repo %s not associated with %s", proof.ID, target.ID, proof.SuiteID))
			}
		case "PORTFOLIO_ASSET":
			if proof.AssetID == nil || *proof.AssetID == "" {
				errors = append(errors, fmt.Sprintf("VAL-07: Proof %s references unknown brief assetId %s", proof.ID, pyNone(proof.AssetID)))
				continue
			}
			if _, ok := briefByID[*proof.AssetID]; !ok {
				errors = append(errors, fmt.Sprintf("VAL-07: Proof %s references unknown brief assetId '%s'", proof.ID, *proof.AssetID))
			}
		default:
			errors = append(errors, fmt.Sprintf("VAL-07: Invalid targetKind '%s'", proof.TargetKind))
		}
	}
	for _, suite := range catalog.Suites {
		if proofCounts[suite.ID] < 1 {
			errors = append(errors, fmt.Sprintf("VAL-07: Suite %s must have at least 1 proofLink entry", suite.ID))
		}
	}
	return errors
}

func pyInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = fmt.Sprintf("%d", n)
	}
	return "[" + joinComma(parts) + "]"
}

func pyNone(value *string) string {
	if value == nil {
		return "None"
	}
	return "'" + *value + "'"
}

func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		// duplicates still fail the set comparison the way Python set() does
	}
	g := map[string]struct{}{}
	for _, item := range got {
		g[item] = struct{}{}
	}
	w := map[string]struct{}{}
	for _, item := range want {
		w[item] = struct{}{}
	}
	if len(g) != len(w) {
		return false
	}
	for key := range g {
		if _, ok := w[key]; !ok {
			return false
		}
	}
	return true
}

func intsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func uniqueStrings(items []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func keysOf(m map[int]struct{}) []int {
	out := make([]int, 0, len(m))
	for key := range m {
		out = append(out, key)
	}
	return out
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func hasPrefix(value, prefix string) bool {
	return len(value) >= len(prefix) && value[:len(prefix)] == prefix
}

func lowerASCII(value string) string {
	b := []byte(value)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}
