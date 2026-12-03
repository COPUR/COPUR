package portfolio

import (
	"fmt"
	"sort"
	"strings"
)

var maturityLabels = []struct{ Key, Label string }{
	{"RUNNABLE_K8S_CLI_DEMO", "Runnable K8s / CLI Demo"},
	{"PUBLIC_REFERENCE_BASELINE", "Public Reference Baseline"},
	{"CONTRACT_FIRST_ECOSYSTEM", "Contract-First Ecosystem"},
	{"GOVERNED_PRIVATE_ENTERPRISE_BASELINE", "Governed Private Enterprise Baseline"},
}

var evidenceLabels = map[string]string{
	"QUICKSTART_DEEP_LINK":  "Quickstart",
	"CONTRACT_SPEC":         "Contracts & Spec",
	"TESTKIT_OR_SIMULATOR":  "Testkit / Simulator",
	"C4_ARCHITECTURE_BRIEF": "C4 Architecture Brief",
	"ADR_OR_BENCHMARK":      "ADR / Benchmark",
}

func maturityLabel(key string) string {
	for _, item := range maturityLabels {
		if item.Key == key {
			return item.Label
		}
	}
	return key
}

type resolvedProof struct {
	Evidence string
	Title    string
	Summary  string
	Href     string
	External bool
}

type suiteView struct {
	Suite    Suite
	Domain   Domain
	Maturity string
	Public   []Repo
	Cross    []crossRef
	Private  []Repo
	Design   []Repo
	Proofs   []resolvedProof
}

type crossRef struct {
	Repo   Repo
	Origin int
}

func buildViews(catalog *Catalog, surface string) []suiteView {
	domainByID := map[string]Domain{}
	suiteNum := map[string]int{}
	for _, domain := range catalog.Domains {
		domainByID[domain.ID] = domain
	}
	suites := append([]Suite(nil), catalog.Suites...)
	sort.SliceStable(suites, func(i, j int) bool { return suites[i].Number < suites[j].Number })
	for _, suite := range catalog.Suites {
		suiteNum[suite.ID] = suite.Number
	}
	var views []suiteView
	for _, suite := range suites {
		view := suiteView{Suite: suite, Domain: domainByID[suite.DomainID], Maturity: maturityLabel(suite.Maturity)}
		for _, repo := range catalog.Repos {
			if repo.CanonicalSuite == suite.ID && repo.Visibility == "PUBLIC" {
				view.Public = append(view.Public, repo)
			}
			if containsString(repo.ReferencedBy, suite.ID) && repo.Visibility == "PUBLIC" {
				view.Cross = append(view.Cross, crossRef{Repo: repo, Origin: suiteNum[repo.CanonicalSuite]})
			}
			if repo.CanonicalSuite == suite.ID && repo.Visibility == "PRIVATE" {
				view.Private = append(view.Private, repo)
			}
			if repo.CanonicalSuite == suite.ID && (repo.Visibility == "IN_DESIGN" || repo.Visibility == "PENDING_REPO_VERIFICATION") {
				view.Design = append(view.Design, repo)
			}
		}
		sort.SliceStable(view.Public, func(i, j int) bool {
			if view.Public[i].DisplayOrder != view.Public[j].DisplayOrder {
				return view.Public[i].DisplayOrder < view.Public[j].DisplayOrder
			}
			return view.Public[i].ID < view.Public[j].ID
		})
		sort.SliceStable(view.Cross, func(i, j int) bool { return view.Cross[i].Repo.ID < view.Cross[j].Repo.ID })
		sort.SliceStable(view.Private, func(i, j int) bool {
			if view.Private[i].DisplayOrder != view.Private[j].DisplayOrder {
				return view.Private[i].DisplayOrder < view.Private[j].DisplayOrder
			}
			return view.Private[i].ID < view.Private[j].ID
		})
		sort.SliceStable(view.Design, func(i, j int) bool {
			if view.Design[i].DisplayOrder != view.Design[j].DisplayOrder {
				return view.Design[i].DisplayOrder < view.Design[j].DisplayOrder
			}
			return view.Design[i].ID < view.Design[j].ID
		})
		proofs := []Proof{}
		for _, proof := range catalog.Proofs {
			if proof.SuiteID == suite.ID {
				proofs = append(proofs, proof)
			}
		}
		sort.SliceStable(proofs, func(i, j int) bool {
			if proofs[i].Order != proofs[j].Order {
				return proofs[i].Order < proofs[j].Order
			}
			return proofs[i].ID < proofs[j].ID
		})
		for _, proof := range proofs {
			view.Proofs = append(view.Proofs, resolveProof(catalog, proof, surface))
		}
		views = append(views, view)
	}
	return views
}

func repoURL(catalog *Catalog, repo Repo) string {
	return "https://github.com/" + catalog.Metadata.Owner.GitHubHandle + "/" + deref(repo.GitHubName)
}

func resolveProof(catalog *Catalog, proof Proof, surface string) resolvedProof {
	label := evidenceLabels[proof.Evidence]
	if proof.TargetKind == "PUBLIC_GITHUB_REPO" {
		var repo Repo
		for _, item := range catalog.Repos {
			if proof.RepoID != nil && item.ID == *proof.RepoID {
				repo = item
				break
			}
		}
		frag := ""
		if proof.Fragment != nil {
			frag = *proof.Fragment
		}
		return resolvedProof{Evidence: label, Title: proof.Title, Summary: proof.Summary, Href: repoURL(catalog, repo) + frag, External: true}
	}
	var brief Brief
	for _, item := range catalog.Briefs {
		if proof.AssetID != nil && item.AssetID == *proof.AssetID {
			brief = item
			break
		}
	}
	href := ""
	switch surface {
	case "HTML_SHOWCASE":
		href = "briefs/" + brief.Slug + ".html"
	case "MARKDOWN":
		href = "./briefs/" + brief.Slug + ".md"
	}
	return resolvedProof{Evidence: label, Title: proof.Title, Summary: proof.Summary, Href: href, External: false}
}

func publicMD(catalog *Catalog, repos []Repo) string {
	parts := make([]string, len(repos))
	for i, repo := range repos {
		parts[i] = fmt.Sprintf("[`%s`](%s)", repo.DisplayName, repoURL(catalog, repo))
	}
	return strings.Join(parts, " · ")
}

func renderReadme(catalog *Catalog) string {
	views := buildViews(catalog, "MARKDOWN")
	byDomain := map[string][]suiteView{}
	for _, domain := range catalog.Domains {
		byDomain[domain.ID] = nil
	}
	for _, view := range views {
		byDomain[view.Domain.ID] = append(byDomain[view.Domain.ID], view)
	}
	owner := catalog.Metadata.Owner
	lines := []string{
		fmt.Sprintf("# %s (`@%s`)", owner.Name, owner.GitHubHandle),
		"",
		fmt.Sprintf("**%s**", owner.RoleTitle),
		"",
		"Building **enterprise-grade software products and platforms** across **Agentic AI-Driven Enterprise Architecture**, **Agentic Open Finance (BaaS)**, **Regulated Core Banking & Process Orchestration**, **EV Roaming & Mobility**, and **Multi-Tenant Serverless Intelligence**. Every suite is governed by a Single Source of Truth (SSOT), deterministic harnesses, contract-first interfaces, and zero-trust security boundaries.",
		"",
		fmt.Sprintf("- **Interactive Showcase:** [%s](%s)\n- **Full Product & Architecture Catalog:** [PROJECTS.md](./PROJECTS.md)\n- **TOGAF ADM BDAT Specification & Backlog:** [TOGAF_ADM_PLAN.md](./TOGAF_ADM_PLAN.md) · [BACKLOG.md](./BACKLOG.md)\n- **Discussions & Contact:** [GitHub Discussions](%s)", owner.PortfolioURL, owner.PortfolioURL, owner.DiscussionsURL),
		"",
		"---",
		"",
		"## Enterprise Product Suites (4 Executive Domains · 10 Canonical Suites)",
		"",
	}
	domains := append([]Domain(nil), catalog.Domains...)
	sort.SliceStable(domains, func(i, j int) bool { return domains[i].Number < domains[j].Number })
	for _, domain := range domains {
		lines = append(lines, fmt.Sprintf("### %d. %s", domain.Number, domain.Title))
		lines = append(lines, fmt.Sprintf("*Target: %s*", domain.Audience))
		if domain.BoundaryNote != nil && *domain.BoundaryNote != "" {
			lines = append(lines, "> "+*domain.BoundaryNote)
		}
		lines = append(lines, "")
		group := append([]suiteView(nil), byDomain[domain.ID]...)
		sort.SliceStable(group, func(i, j int) bool { return group[i].Suite.RenderOrder < group[j].Suite.RenderOrder })
		for _, view := range group {
			suite := view.Suite
			lines = append(lines, fmt.Sprintf("#### Suite %d: %s", suite.Number, suite.Title))
			lines = append(lines, fmt.Sprintf("- **Maturity Tier:** `%s` · **Sponsor / Scope:** %s", view.Maturity, suite.SponsorLabel))
			lines = append(lines, fmt.Sprintf("- **Product Value:** %s", suite.Value))
			for _, control := range suite.Controls {
				lines = append(lines, fmt.Sprintf("- **%s:** %s", control.Title, control.Description))
			}
			if len(view.Public) > 0 {
				lines = append(lines, "- **Public Repositories:** "+publicMD(catalog, view.Public))
			}
			if len(view.Cross) > 0 {
				parts := make([]string, len(view.Cross))
				for i, item := range view.Cross {
					parts[i] = fmt.Sprintf("[`%s`](%s) *(Cross-Ref: Suite %d)*", item.Repo.DisplayName, repoURL(catalog, item.Repo), item.Origin)
				}
				lines = append(lines, "- **Cross-Referenced Public Modules:** "+strings.Join(parts, " · "))
			}
			if len(view.Private) > 0 {
				parts := make([]string, len(view.Private))
				for i, repo := range view.Private {
					parts[i] = "`" + repo.DisplayName + "`"
				}
				lines = append(lines, "- **Private Enterprise Repositories (No Public Link):** "+strings.Join(parts, ", "))
			}
			if len(view.Design) > 0 {
				parts := make([]string, len(view.Design))
				for i, repo := range view.Design {
					parts[i] = fmt.Sprintf("`%s` (%s)", repo.DisplayName, repo.Visibility)
				}
				lines = append(lines, "- **In Design / Roadmap:** "+strings.Join(parts, ", "))
			}
			proofs := make([]string, len(view.Proofs))
			for i, proof := range view.Proofs {
				proofs[i] = fmt.Sprintf("[%s: %s](%s)", proof.Evidence, proof.Title, proof.Href)
			}
			lines = append(lines, "- **Verifiable Proof & Briefs:** "+strings.Join(proofs, " · "))
			lines = append(lines, "")
		}
		lines = append(lines, "---", "")
	}
	lines = append(lines, "## Enterprise Engineering Standards Across All Products", "", "| Pillar | Implementation Standard |", "|---|---|")
	standards := append([]Standard(nil), catalog.Standards...)
	sort.SliceStable(standards, func(i, j int) bool { return standards[i].Order < standards[j].Order })
	for _, standard := range standards {
		lines = append(lines, fmt.Sprintf("| **%s** | %s |", standard.Name, standard.Implementation))
	}
	lines = append(lines, "", "---", "", fmt.Sprintf("Generated deterministically from [`catalog/portfolio-catalog.json`](./catalog/portfolio-catalog.json). See [PROJECTS.md](./PROJECTS.md) or visit [%s](%s).", owner.PortfolioURL, owner.PortfolioURL), "")
	return strings.Join(lines, "\n")
}

func renderProjects(catalog *Catalog) string {
	views := buildViews(catalog, "MARKDOWN")
	stdName := map[string]string{}
	for _, standard := range catalog.Standards {
		stdName[standard.ID] = standard.Name
	}
	owner := catalog.Metadata.Owner
	lines := []string{
		"# Enterprise Product & Architecture Catalog",
		"",
		fmt.Sprintf("Canonical breakdown of `%s`'s **4 Executive Domains and 10 Product Suites**, generated deterministically from [`catalog/portfolio-catalog.json`](./catalog/portfolio-catalog.json).", owner.GitHubHandle),
		"",
		"---",
		"",
	}
	current := ""
	for _, view := range views {
		suite := view.Suite
		if current != view.Domain.ID {
			current = view.Domain.ID
			lines = append(lines, fmt.Sprintf("## Domain %d: %s", view.Domain.Number, view.Domain.Title), "")
			lines = append(lines, "> "+view.Domain.Summary)
			if view.Domain.BoundaryNote != nil && *view.Domain.BoundaryNote != "" {
				lines = append(lines, "> **Boundary Rule:** "+*view.Domain.BoundaryNote)
			}
			lines = append(lines, "")
		}
		lines = append(lines, fmt.Sprintf("### Suite %d: %s", suite.Number, suite.Title))
		lines = append(lines, fmt.Sprintf("- **Maturity Tier:** `%s`", view.Maturity))
		lines = append(lines, "- **Sponsor / Governance Scope:** "+suite.SponsorLabel)
		if suite.BoundaryNote != nil && *suite.BoundaryNote != "" {
			lines = append(lines, "- **Governance Boundary:** "+*suite.BoundaryNote)
		}
		lines = append(lines, "- **Target Market:** "+suite.Audience)
		lines = append(lines, "- **Business Problem Solved:** "+suite.Problem)
		lines = append(lines, "- **Value Proposition:** "+suite.Value)
		lines = append(lines, "- **Enterprise Capabilities:**")
		for _, control := range suite.Controls {
			lines = append(lines, fmt.Sprintf("  - **%s:** %s", control.Title, control.Description))
		}
		lines = append(lines, "- **Tech Stack:** "+strings.Join(suite.TechStack, ", "))
		names := make([]string, len(suite.StandardIDs))
		for i, id := range suite.StandardIDs {
			names[i] = stdName[id]
		}
		lines = append(lines, "- **Applied Standards:** "+strings.Join(names, ", "))
		if len(view.Public) > 0 {
			lines = append(lines, "- **Canonical Public Repositories:** "+publicMD(catalog, view.Public))
		}
		if len(view.Cross) > 0 {
			parts := make([]string, len(view.Cross))
			for i, item := range view.Cross {
				parts[i] = fmt.Sprintf("[`%s`](%s) *(via Suite %d)*", item.Repo.DisplayName, repoURL(catalog, item.Repo), item.Origin)
			}
			lines = append(lines, "- **Cross-Referenced Public Repositories:** "+strings.Join(parts, " · "))
		}
		if len(view.Private) > 0 {
			parts := make([]string, len(view.Private))
			for i, repo := range view.Private {
				parts[i] = fmt.Sprintf("`%s` *(Private)*", repo.DisplayName)
			}
			lines = append(lines, "- **Private Enterprise Components:** "+strings.Join(parts, ", "))
		}
		if len(view.Design) > 0 {
			parts := make([]string, len(view.Design))
			for i, repo := range view.Design {
				parts[i] = fmt.Sprintf("`%s` *(%s)*", repo.DisplayName, repo.Visibility)
			}
			lines = append(lines, "- **In-Design / Roadmap Concepts:** "+strings.Join(parts, ", "))
		}
		lines = append(lines, "- **Proof & Verification:**")
		for _, proof := range view.Proofs {
			lines = append(lines, fmt.Sprintf("  - [%s — %s](%s): %s", proof.Evidence, proof.Title, proof.Href, proof.Summary))
		}
		lines = append(lines, "")
	}
	lines = append(lines, "---", "", "## Enterprise Engineering Standards Matrix", "", "| Order | Pillar | Implementation Standard |", "|---|---|---|")
	standards := append([]Standard(nil), catalog.Standards...)
	sort.SliceStable(standards, func(i, j int) bool { return standards[i].Order < standards[j].Order })
	for _, standard := range standards {
		lines = append(lines, fmt.Sprintf("| %d | **%s** | %s |", standard.Order, standard.Name, standard.Implementation))
	}
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
