package portfolio

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed assets/style.fragment
var styleFragment string

//go:embed assets/script.fragment
var scriptFragment string

func htmlEscape(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#x27;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func renderHTML(catalog *Catalog) string {
	views := buildViews(catalog, "HTML_SHOWCASE")
	owner := catalog.Metadata.Owner
	counts := map[string]int{}
	for _, domain := range catalog.Domains {
		counts[domain.ID] = 0
	}
	for _, view := range views {
		counts[view.Domain.ID]++
	}
	buttons := []string{fmt.Sprintf(`<button type="button" class="filter-btn is-active" data-domain-filter="ALL" aria-pressed="true">All (%d)</button>`, len(views))}
	domains := append([]Domain(nil), catalog.Domains...)
	sort.SliceStable(domains, func(i, j int) bool { return domains[i].Number < domains[j].Number })
	for _, domain := range domains {
		buttons = append(buttons, fmt.Sprintf(`<button type="button" class="filter-btn" data-domain-filter="%s" aria-pressed="false">%s (%d)</button>`, htmlEscape(domain.ID), htmlEscape(domain.ShortTitle), counts[domain.ID]))
	}
	options := []string{`<option value="ALL">All Maturity Tiers</option>`}
	for _, item := range maturityLabels {
		options = append(options, fmt.Sprintf(`<option value="%s">%s</option>`, htmlEscape(item.Key), htmlEscape(item.Label)))
	}
	var cards []string
	for _, view := range views {
		suite := view.Suite
		names := []string{}
		for _, repo := range view.Public {
			names = append(names, repo.DisplayName)
		}
		for _, item := range view.Cross {
			names = append(names, item.Repo.DisplayName)
		}
		for _, repo := range view.Private {
			names = append(names, repo.DisplayName)
		}
		for _, repo := range view.Design {
			names = append(names, repo.DisplayName)
		}
		blob := pythonLower(strings.Join([]string{
			suite.Title,
			suite.Audience,
			suite.SponsorLabel,
			suite.Value,
			strings.Join(suite.TechStack, " "),
			strings.Join(suite.Tags, " "),
			strings.Join(names, " "),
		}, " "))
		sponsorClass := "sponsor-badge"
		if suite.SponsorType == "CENTRALIZED_REGULATOR" {
			sponsorClass = "sponsor-badge sponsor-regulator"
		} else if suite.SponsorType == "ECOSYSTEM_STAKEHOLDERS_FINTECH_CPO" {
			sponsorClass = "sponsor-badge sponsor-stakeholder"
		}
		var tags strings.Builder
		for _, tag := range suite.Tags {
			tags.WriteString(`<span class="tag">` + htmlEscape(tag) + `</span>`)
		}
		var proofs strings.Builder
		for _, proof := range view.Proofs {
			ext := ""
			if proof.External {
				ext = ` target="_blank" rel="noopener noreferrer"`
			}
			proofs.WriteString(fmt.Sprintf(`<a class="proof-link" href="%s"%s><span class="proof-type">%s</span> %s</a>`, htmlEscape(proof.Href), ext, htmlEscape(proof.Evidence), htmlEscape(proof.Title)))
		}
		var buckets []string
		if len(view.Public) > 0 {
			var pills strings.Builder
			for _, repo := range view.Public {
				label := repo.DisplayName
				if repo.ShortLabel != nil && *repo.ShortLabel != "" {
					label = *repo.ShortLabel
				}
				pills.WriteString(fmt.Sprintf(`<a class="pill pill-public" href="%s" target="_blank" rel="noopener noreferrer">%s</a>`, htmlEscape(repoURL(catalog, repo)), htmlEscape(label)))
			}
			buckets = append(buckets, `<div class="bucket">`+pills.String()+`</div>`)
		}
		if len(view.Cross) > 0 {
			var pills strings.Builder
			for _, item := range view.Cross {
				label := item.Repo.DisplayName
				if item.Repo.ShortLabel != nil && *item.Repo.ShortLabel != "" {
					label = *item.Repo.ShortLabel
				}
				pills.WriteString(fmt.Sprintf(`<a class="pill pill-crossref" href="%s" target="_blank" rel="noopener noreferrer">%s <span class="xref">via Suite %d</span></a>`, htmlEscape(repoURL(catalog, item.Repo)), htmlEscape(label), item.Origin))
			}
			buckets = append(buckets, `<div class="bucket">`+pills.String()+`</div>`)
		}
		if len(view.Private) > 0 {
			var pills strings.Builder
			for _, repo := range view.Private {
				pills.WriteString(fmt.Sprintf(`<span class="pill pill-private">%s · Private</span>`, htmlEscape(repo.DisplayName)))
			}
			buckets = append(buckets, `<div class="bucket">`+pills.String()+`</div>`)
		}
		if len(view.Design) > 0 {
			var pills strings.Builder
			for _, repo := range view.Design {
				pills.WriteString(fmt.Sprintf(`<span class="pill pill-design">%s · %s</span>`, htmlEscape(repo.DisplayName), htmlEscape(repo.Visibility)))
			}
			buckets = append(buckets, `<div class="bucket">`+pills.String()+`</div>`)
		}
		boundary := ""
		if suite.BoundaryNote != nil && *suite.BoundaryNote != "" {
			boundary = `<p class="boundary-note">` + htmlEscape(*suite.BoundaryNote) + `</p>`
		}
		cards = append(cards, fmt.Sprintf(`      <article class="card"
        data-suite="suite-%02d"
        data-domain="%s"
        data-maturity="%s"
        data-sponsor="%s"
        data-standards="%s"
        data-search-index="%s">
        <div>
          <div class="card-meta">
            <span class="domain-chip">D%d · %s</span>
            <span class="maturity-badge">%s</span>
          </div>
          <h3>%d. %s</h3>
          <div class="%s">%s</div>
          %s
          <p class="summary">%s</p>
          <div class="tags">%s</div>
          <div class="proof-box">
            <div class="proof-heading">Verifiable Proof &amp; Briefs</div>
            <div class="proof-links">%s</div>
          </div>
        </div>
        <div class="repos">
          %s
        </div>
      </article>`,
			suite.Number,
			htmlEscape(view.Domain.ID),
			htmlEscape(suite.Maturity),
			htmlEscape(suite.SponsorType),
			htmlEscape(strings.Join(suite.StandardIDs, ",")),
			htmlEscape(blob),
			view.Domain.Number,
			htmlEscape(view.Domain.ShortTitle),
			htmlEscape(view.Maturity),
			suite.Number,
			htmlEscape(suite.Title),
			sponsorClass,
			htmlEscape(suite.SponsorLabel),
			boundary,
			htmlEscape(suite.Value),
			tags.String(),
			proofs.String(),
			strings.Join(buckets, ""),
		))
	}
	applied := map[string][]int{}
	for _, standard := range catalog.Standards {
		applied[standard.ID] = nil
	}
	for _, view := range views {
		for _, id := range view.Suite.StandardIDs {
			applied[id] = append(applied[id], view.Suite.Number)
		}
	}
	standards := append([]Standard(nil), catalog.Standards...)
	sort.SliceStable(standards, func(i, j int) bool { return standards[i].Order < standards[j].Order })
	var rows strings.Builder
	for _, standard := range standards {
		names := make([]string, len(applied[standard.ID]))
		for i, n := range applied[standard.ID] {
			names[i] = fmt.Sprintf("Suite %d", n)
		}
		rows.WriteString("<tr><td><strong>" + htmlEscape(standard.Name) + "</strong></td><td>" + htmlEscape(standard.Implementation) + "</td><td><code>" + strings.Join(names, ", ") + "</code></td></tr>")
	}
	seo := "Enterprise software architecture and product portfolio across Agentic AI Governance, Agentic Open Finance (BaaS), Core Banking & Camunda BPO, EV Plug & Charge Roaming, and Serverless SaaS."
	title := fmt.Sprintf("%s (@%s) — Enterprise Product Suites", owner.Name, owner.GitHubHandle)
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>` + htmlEscape(title) + `</title>
  <link rel="canonical" href="` + htmlEscape(owner.PortfolioURL) + `" />
  <meta name="description" content="` + htmlEscape(seo) + `" />
  <meta property="og:type" content="website" />
  <meta property="og:url" content="` + htmlEscape(owner.PortfolioURL) + `" />
  <meta property="og:site_name" content="COPUR Enterprise Portfolio" />
  <meta property="og:title" content="` + htmlEscape(title) + `" />
  <meta property="og:description" content="` + htmlEscape(seo) + `" />
  <meta name="twitter:card" content="summary" />
  <meta name="twitter:title" content="` + htmlEscape(title) + `" />
  <meta name="twitter:description" content="` + htmlEscape(seo) + `" />
` + styleFragment + `
</head>
<body>
  <div class="container">
    <header>
      <span class="badge">` + htmlEscape(owner.RoleTitle) + `</span>
      <h1>` + htmlEscape(owner.Name) + ` (@` + htmlEscape(owner.GitHubHandle) + `)</h1>
      <p class="subtitle">
        Enterprise-grade product suites across Agentic AI-Driven Enterprise Architecture,
        Agentic Open Finance (BaaS), Core Banking &amp; Process Orchestration (Camunda 8.10),
        Separately Sponsored EV PnC Consents &amp; Wallets, and Multi-Tenant Serverless SaaS.
      </p>
      <div class="links">
        <a href="` + htmlEscape(owner.GitHubProfileURL) + `">GitHub Profile</a>
        <a href="` + htmlEscape(owner.CatalogURL) + `">Full Product Catalog</a>
        <a href="` + htmlEscape(owner.DiscussionsURL) + `">Contact / Discussions</a>
      </div>
    </header>

    <section class="controls" aria-label="Filter product suites">
      <div class="filter-bar">
        ` + strings.Join(buttons, "") + `
      </div>
      <div class="secondary-controls">
        <div class="inputs">
          <select id="maturity-filter" aria-label="Filter by maturity tier">
            ` + strings.Join(options, "") + `
          </select>
          <input id="suite-search" type="search" placeholder="Search suite, repo, technology, sponsor..." aria-label="Search product suites" />
        </div>
        <div id="filter-status" aria-live="polite">Showing ` + fmt.Sprintf("%d", len(views)) + ` of ` + fmt.Sprintf("%d", len(views)) + ` product suites</div>
      </div>
    </section>

    <h2>Enterprise Product Suites (10 Canonical Suites)</h2>
    <div class="grid" id="suites-grid">
` + strings.Join(cards, "\n") + `
    </div>
    <div id="empty-state" hidden>No product suites match the selected domain, maturity tier, or search filter.</div>

    <section id="standards-matrix" class="standards-section">
      <h2>Enterprise Engineering Standards Across All Products</h2>
      <table>
        <thead>
          <tr>
            <th>Pillar</th>
            <th>Implementation Standard</th>
            <th>Applied Suites</th>
          </tr>
        </thead>
        <tbody>
          ` + rows.String() + `
        </tbody>
      </table>
    </section>

    <footer>
      Generated deterministically from SSOT catalog · Revision ` + htmlEscape(catalog.Metadata.CatalogRevision) + ` · @` + htmlEscape(owner.GitHubHandle) + `
    </footer>
  </div>

` + scriptFragment + `
</body>
</html>
`
}

func renderBriefs(catalog *Catalog) map[string]string {
	suiteByID := map[string]Suite{}
	for _, suite := range catalog.Suites {
		suiteByID[suite.ID] = suite
	}
	out := map[string]string{"docs/.nojekyll": ""}
	briefs := append([]Brief(nil), catalog.Briefs...)
	sort.SliceStable(briefs, func(i, j int) bool { return briefs[i].Slug < briefs[j].Slug })
	for _, brief := range briefs {
		suite := suiteByID[brief.SuiteID]
		lines := []string{
			"# " + brief.Title,
			"",
			fmt.Sprintf("> **Suite %d:** %s  ", suite.Number, suite.Title),
			fmt.Sprintf("> **Maturity Tier:** `%s` · **Sponsor / Scope:** %s", maturityLabel(suite.Maturity), suite.SponsorLabel),
			"",
			"*" + brief.Subtitle + "*",
			"",
			"## Context & Architectural Intent",
			"",
			brief.Context,
			"",
			"## Architecture Highlights",
			"",
		}
		for _, item := range brief.Highlights {
			lines = append(lines, "- "+item)
		}
		lines = append(lines, "", "## Guardrails & Compliance", "")
		for _, item := range brief.Guardrails {
			lines = append(lines, "- "+item)
		}
		lines = append(lines, "", "## Architecture Diagram", "", "```mermaid", brief.Diagram, "```", "", "---", "[← Back to Full Catalog](../PROJECTS.md) · [← Back to Profile README](../README.md)", "")
		out["briefs/"+brief.Slug+".md"] = strings.Join(lines, "\n")
		var highlights, guardrails strings.Builder
		for _, item := range brief.Highlights {
			highlights.WriteString("<li>" + htmlEscape(item) + "</li>")
		}
		for _, item := range brief.Guardrails {
			guardrails.WriteString("<li>" + htmlEscape(item) + "</li>")
		}
		out["docs/briefs/"+brief.Slug+".html"] = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>` + htmlEscape(brief.Title) + `</title>
  <style>
    :root { --bg:#0b1020; --surface:#121933; --border:#232d54; --text:#e6ebf5; --muted:#9aa7c7; --accent:#5b8cff; --green:#3ddc97; }
    * { box-sizing:border-box; margin:0; padding:0; }
    body { font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Inter,sans-serif; background:var(--bg); color:var(--text); line-height:1.6; padding:2.25rem 1.25rem; }
    .wrap { max-width:900px; margin:0 auto; }
    .back { display:inline-block; color:var(--accent); text-decoration:none; margin-bottom:1.25rem; font-size:0.9rem; }
    .back:hover { text-decoration:underline; }
    .card { background:var(--surface); border:1px solid var(--border); border-radius:12px; padding:1.6rem; margin-bottom:1.25rem; }
    h1 { font-size:1.65rem; margin-bottom:0.4rem; }
    .sub { color:var(--green); font-size:0.9rem; margin-bottom:1rem; }
    h2 { font-size:1.1rem; margin:1.25rem 0 0.6rem; color:#fff; }
    p, li { color:var(--muted); font-size:0.95rem; }
    ul { padding-left:1.25rem; display:flex; flex-direction:column; gap:0.4rem; }
    pre { background:#090d1a; border:1px solid var(--border); border-radius:8px; padding:1rem; overflow-x:auto; color:#cfe0ff; font-size:0.84rem; }
  </style>
</head>
<body>
  <div class="wrap">
    <a class="back" href="../index.html">← Back to Enterprise Product Suites</a>
    <div class="card">
      <h1>` + htmlEscape(brief.Title) + `</h1>
      <div class="sub">Suite ` + fmt.Sprintf("%d", suite.Number) + ` · ` + htmlEscape(maturityLabel(suite.Maturity)) + ` · ` + htmlEscape(suite.SponsorLabel) + `</div>
      <p>` + htmlEscape(brief.Context) + `</p>
      <h2>Architecture Highlights</h2>
      <ul>` + highlights.String() + `</ul>
      <h2>Guardrails &amp; Compliance</h2>
      <ul>` + guardrails.String() + `</ul>
      <h2>Architecture Diagram (Mermaid Source)</h2>
      <pre>` + htmlEscape(brief.Diagram) + `</pre>
    </div>
  </div>
</body>
</html>
`
	}
	return out
}

// RenderAll returns the deterministic projection files.
func RenderAll(catalog *Catalog) map[string]string {
	out := map[string]string{
		"README.md":       renderReadme(catalog),
		"PROJECTS.md":     renderProjects(catalog),
		"docs/index.html": renderHTML(catalog),
	}
	for key, value := range renderBriefs(catalog) {
		out[key] = value
	}
	return out
}
