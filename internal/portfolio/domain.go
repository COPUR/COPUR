// Package portfolio is the Go port of the profile SSOT compiler.
// Types in this file stay free of I/O so the domain model cannot reach the network or the disk.
package portfolio

// Owner is the public profile identity carried in the catalog.
type Owner struct {
	Name             string
	GitHubHandle     string
	RoleTitle        string
	PortfolioURL     string
	GitHubProfileURL string
	DiscussionsURL   string
	CatalogURL       string
}

// Metadata is the catalog header.
type Metadata struct {
	SchemaVersion   string
	CatalogRevision string
	LastVerifiedAt  string
	Owner           Owner
}

// Standard is one of the four engineering standards.
type Standard struct {
	ID             string
	Order          int
	Name           string
	Implementation string
}

// Domain is one of the four executive domains.
type Domain struct {
	ID           string
	Number       int
	Title        string
	ShortTitle   string
	Audience     string
	Summary      string
	BoundaryNote *string
}

// Control is a suite enterprise control.
type Control struct {
	Title       string
	Description string
}

// Suite is one of the ten product suites.
type Suite struct {
	ID           string
	Number       int
	DomainID     string
	RenderOrder  int
	Title        string
	ShortTitle   string
	Audience     string
	SponsorType  string
	SponsorLabel string
	BoundaryNote *string
	Maturity     string
	Value        string
	Problem      string
	Controls     []Control
	TechStack    []string
	Tags         []string
	StandardIDs  []string
}

// Repo is a catalog repository or in-design concept.
type Repo struct {
	ID             string
	Kind           string
	GitHubName     *string
	DisplayName    string
	ShortLabel     *string
	CanonicalSuite string
	ReferencedBy   []string
	Visibility     string
	Maturity       string
	Role           string
	Summary        string
	Note           *string
	DisplayOrder   int
}

// Brief is a redacted architecture brief.
type Brief struct {
	AssetID    string
	Slug       string
	SuiteID    string
	Title      string
	Subtitle   string
	Context    string
	Highlights []string
	Guardrails []string
	Diagram    string
}

// Proof is a verifiable evidence link.
type Proof struct {
	ID         string
	SuiteID    string
	Evidence   string
	TargetKind string
	RepoID     *string
	Fragment   *string
	AssetID    *string
	Title      string
	Summary    string
	Order      int
}

// Catalog is the in-memory SSOT.
type Catalog struct {
	Metadata  Metadata
	Standards []Standard
	Domains   []Domain
	Suites    []Suite
	Repos     []Repo
	Briefs    []Brief
	Proofs    []Proof
}

// Finding is one hygiene-scanner result.
type Finding struct {
	Severity string
	RuleID   string
	Location string
	Detail   string
}

// VerifyResult is the live visibility check outcome.
type VerifyResult struct {
	OK       bool
	Warnings []string
	Errors   []string
	Checked  int
}

// VisibilityGateway loads repository visibility from an external source.
type VisibilityGateway interface {
	Fetch(owner string) (map[string]string, bool, error)
}
