package portfolio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// LoadRaw reads a JSON object and rejects duplicate keys.
func LoadRaw(path string) (map[string]any, error) {
	return loadRaw(path)
}

// ValidateSchema checks top-level required and unexpected fields.
func ValidateSchema(raw map[string]any, schemaPath string) []string {
	return validateSchema(raw, schemaPath)
}

// Parse builds a catalog from a decoded JSON object.
func Parse(raw map[string]any) (*Catalog, []string) {
	return parseCatalog(raw)
}

func loadRaw(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	value, err := decodeJSON(data)
	if err != nil {
		return nil, err
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Catalog root must be a JSON object")
	}
	return obj, nil
}

func decodeJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing JSON value")
	}
	return value, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			obj := map[string]any{}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("JSON object key must be a string")
				}
				if _, exists := obj[key]; exists {
					return nil, fmt.Errorf("Duplicate JSON object key: '%s'", key)
				}
				child, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				obj[key] = child
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim('}') {
				return nil, fmt.Errorf("expected end of object")
			}
			return obj, nil
		case '[':
			var arr []any
			for dec.More() {
				child, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, child)
			}
			end, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if end != json.Delim(']') {
				return nil, fmt.Errorf("expected end of array")
			}
			if arr == nil {
				arr = []any{}
			}
			return arr, nil
		default:
			return nil, fmt.Errorf("unexpected delimiter")
		}
	default:
		return tok, nil
	}
}

func validateSchema(raw map[string]any, schemaPath string) []string {
	schema, err := loadRaw(schemaPath)
	if err != nil {
		return []string{fmt.Sprintf("VAL-01: Malformed schema: %v", err)}
	}
	var required []string
	if req, ok := schema["required"].([]any); ok {
		for _, item := range req {
			required = append(required, fmt.Sprint(item))
		}
	}
	props := map[string]struct{}{}
	if rawProps, ok := schema["properties"].(map[string]any); ok {
		for key := range rawProps {
			props[key] = struct{}{}
		}
	}
	var missing []string
	have := map[string]struct{}{}
	for key := range raw {
		have[key] = struct{}{}
	}
	for _, key := range required {
		if _, ok := have[key]; !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	var extra []string
	for key := range raw {
		if _, ok := props[key]; !ok {
			extra = append(extra, key)
		}
	}
	sort.Strings(extra)
	var errors []string
	if len(missing) > 0 {
		errors = append(errors, fmt.Sprintf("VAL-01: Missing required top-level fields: %s", pyList(missing)))
	}
	if len(extra) > 0 {
		errors = append(errors, fmt.Sprintf("VAL-01: Unexpected top-level fields: %s", pyList(extra)))
	}
	return errors
}

func pyList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = "'" + item + "'"
	}
	return "[" + joinComma(quoted) + "]"
}

func joinComma(items []string) string {
	out := ""
	for i, item := range items {
		if i > 0 {
			out += ", "
		}
		out += item
	}
	return out
}

func parseCatalog(raw map[string]any) (*Catalog, []string) {
	cat, err := buildCatalog(raw)
	if err != nil {
		return nil, []string{fmt.Sprintf("VAL-01: Malformed catalog structure: %v", err)}
	}
	return cat, nil
}

func buildCatalog(raw map[string]any) (*Catalog, error) {
	metaRaw, err := obj(raw, "metadata")
	if err != nil {
		return nil, err
	}
	ownerRaw, err := obj(metaRaw, "owner")
	if err != nil {
		return nil, err
	}
	owner := Owner{
		Name:             mustString(ownerRaw, "name"),
		GitHubHandle:     mustString(ownerRaw, "githubHandle"),
		RoleTitle:        mustString(ownerRaw, "roleTitle"),
		PortfolioURL:     mustString(ownerRaw, "portfolioUrl"),
		GitHubProfileURL: mustString(ownerRaw, "githubProfileUrl"),
		DiscussionsURL:   mustString(ownerRaw, "discussionsUrl"),
		CatalogURL:       mustString(ownerRaw, "catalogUrl"),
	}
	if err := firstErr(ownerRaw); err != nil {
		return nil, err
	}
	cat := &Catalog{Metadata: Metadata{
		SchemaVersion:   mustString(metaRaw, "schemaVersion"),
		CatalogRevision: mustString(metaRaw, "catalogRevision"),
		LastVerifiedAt:  mustString(metaRaw, "lastVerifiedAt"),
		Owner:           owner,
	}}
	if err := firstErr(metaRaw); err != nil {
		return nil, err
	}
	standards, err := arr(raw, "engineeringStandards")
	if err != nil {
		return nil, err
	}
	for _, item := range standards {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		order, err := mustInt(row, "order")
		if err != nil {
			return nil, err
		}
		cat.Standards = append(cat.Standards, Standard{
			ID:             mustString(row, "standardId"),
			Order:          order,
			Name:           mustString(row, "name"),
			Implementation: mustString(row, "implementationStandard"),
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	domains, err := arr(raw, "domains")
	if err != nil {
		return nil, err
	}
	for _, item := range domains {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		num, err := mustInt(row, "domainNumber")
		if err != nil {
			return nil, err
		}
		cat.Domains = append(cat.Domains, Domain{
			ID:           mustString(row, "domainId"),
			Number:       num,
			Title:        mustString(row, "title"),
			ShortTitle:   mustString(row, "shortTitle"),
			Audience:     mustString(row, "targetAudience"),
			Summary:      mustString(row, "executiveSummary"),
			BoundaryNote: optString(row, "domainBoundaryNote"),
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	suites, err := arr(raw, "suites")
	if err != nil {
		return nil, err
	}
	for _, item := range suites {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		num, err := mustInt(row, "suiteNumber")
		if err != nil {
			return nil, err
		}
		order, err := mustInt(row, "renderOrderInDomain")
		if err != nil {
			return nil, err
		}
		controlsRaw, err := arr(row, "enterpriseControls")
		if err != nil {
			return nil, err
		}
		var controls []Control
		for _, citem := range controlsRaw {
			cobj, err := asObj(citem)
			if err != nil {
				return nil, err
			}
			controls = append(controls, Control{Title: mustString(cobj, "title"), Description: mustString(cobj, "description")})
			if err := firstErr(cobj); err != nil {
				return nil, err
			}
		}
		cat.Suites = append(cat.Suites, Suite{
			ID:           mustString(row, "suiteId"),
			Number:       num,
			DomainID:     mustString(row, "domainId"),
			RenderOrder:  order,
			Title:        mustString(row, "title"),
			ShortTitle:   mustString(row, "shortTitle"),
			Audience:     mustString(row, "targetAudience"),
			SponsorType:  mustString(row, "sponsorType"),
			SponsorLabel: mustString(row, "sponsorLabel"),
			BoundaryNote: optString(row, "sponsorBoundaryNote"),
			Maturity:     mustString(row, "maturityTier"),
			Value:        mustString(row, "valueProposition"),
			Problem:      mustString(row, "businessProblem"),
			Controls:     controls,
			TechStack:    mustStrings(row, "techStack"),
			Tags:         mustStrings(row, "tags"),
			StandardIDs:  mustStrings(row, "standardIds"),
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	repos, err := arr(raw, "repositories")
	if err != nil {
		return nil, err
	}
	for _, item := range repos {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		displayOrder, err := mustInt(row, "displayOrder")
		if err != nil {
			return nil, err
		}
		cat.Repos = append(cat.Repos, Repo{
			ID:             mustString(row, "repoId"),
			Kind:           mustString(row, "entryKind"),
			GitHubName:     optString(row, "githubRepoName"),
			DisplayName:    mustString(row, "displayName"),
			ShortLabel:     optString(row, "shortLabel"),
			CanonicalSuite: mustString(row, "canonicalSuiteId"),
			ReferencedBy:   mustStrings(row, "referencedBySuites"),
			Visibility:     mustString(row, "visibility"),
			Maturity:       mustString(row, "maturityTier"),
			Role:           mustString(row, "roleInSuite"),
			Summary:        mustString(row, "summary"),
			Note:           optString(row, "verificationNote"),
			DisplayOrder:   displayOrder,
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	briefs, err := arr(raw, "briefs")
	if err != nil {
		return nil, err
	}
	for _, item := range briefs {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		cat.Briefs = append(cat.Briefs, Brief{
			AssetID:    mustString(row, "assetId"),
			Slug:       mustString(row, "slug"),
			SuiteID:    mustString(row, "suiteId"),
			Title:      mustString(row, "title"),
			Subtitle:   mustString(row, "subtitle"),
			Context:    mustString(row, "contextSummary"),
			Highlights: mustStrings(row, "architectureHighlights"),
			Guardrails: mustStrings(row, "guardrailsAndCompliance"),
			Diagram:    mustString(row, "diagramMermaid"),
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	proofs, err := arr(raw, "proofLinks")
	if err != nil {
		return nil, err
	}
	for _, item := range proofs {
		row, err := asObj(item)
		if err != nil {
			return nil, err
		}
		order, err := mustInt(row, "displayOrder")
		if err != nil {
			return nil, err
		}
		cat.Proofs = append(cat.Proofs, Proof{
			ID:         mustString(row, "proofId"),
			SuiteID:    mustString(row, "suiteId"),
			Evidence:   mustString(row, "evidenceType"),
			TargetKind: mustString(row, "targetKind"),
			RepoID:     optString(row, "repoId"),
			Fragment:   optString(row, "pathOrFragment"),
			AssetID:    optString(row, "assetId"),
			Title:      mustString(row, "title"),
			Summary:    mustString(row, "summary"),
			Order:      order,
		})
		if err := firstErr(row); err != nil {
			return nil, err
		}
	}
	return cat, nil
}

func noteErr(m map[string]any, err error) {
	if err == nil {
		return
	}
	if _, exists := m["__parse_error"]; !exists {
		m["__parse_error"] = err
	}
}

func firstErr(m map[string]any) error {
	if err, ok := m["__parse_error"].(error); ok {
		return err
	}
	return nil
}

func obj(m map[string]any, key string) (map[string]any, error) {
	value, ok := m[key]
	if !ok {
		return nil, fmt.Errorf("'%s'", key)
	}
	return asObj(value)
}

func asObj(value any) (map[string]any, error) {
	row, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected object")
	}
	return row, nil
}

func arr(m map[string]any, key string) ([]any, error) {
	value, ok := m[key]
	if !ok {
		return nil, fmt.Errorf("'%s'", key)
	}
	row, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected array")
	}
	return row, nil
}

func mustString(m map[string]any, key string) string {
	value, ok := m[key]
	if !ok {
		noteErr(m, fmt.Errorf("'%s'", key))
		return ""
	}
	text, ok := value.(string)
	if !ok {
		noteErr(m, fmt.Errorf("field %s is not a string", key))
		return ""
	}
	return text
}

func optString(m map[string]any, key string) *string {
	value, ok := m[key]
	if !ok || value == nil {
		return nil
	}
	text, ok := value.(string)
	if !ok {
		noteErr(m, fmt.Errorf("field %s is not a string", key))
		return nil
	}
	return &text
}

func mustInt(m map[string]any, key string) (int, error) {
	value, ok := m[key]
	if !ok {
		err := fmt.Errorf("'%s'", key)
		noteErr(m, err)
		return 0, err
	}
	switch n := value.(type) {
	case json.Number:
		parsed, err := n.Int64()
		if err != nil {
			noteErr(m, err)
			return 0, err
		}
		return int(parsed), nil
	default:
		err := fmt.Errorf("field %s is not an integer", key)
		noteErr(m, err)
		return 0, err
	}
}

func mustStrings(m map[string]any, key string) []string {
	value, ok := m[key]
	if !ok {
		noteErr(m, fmt.Errorf("'%s'", key))
		return nil
	}
	items, ok := value.([]any)
	if !ok {
		noteErr(m, fmt.Errorf("field %s is not an array", key))
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			noteErr(m, fmt.Errorf("field %s contains a non-string", key))
			return nil
		}
		out = append(out, text)
	}
	return out
}
