package decision

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ParseDecision parses an architectural decision record markdown file
func ParseDecision(content []byte, filePath string, modTime time.Time) (*ParsedDecision, error) {
	result := &ParsedDecision{
		Entity: Entity{
			FilePath:     filePath,
			LastModified: modTime,
			Properties:   make(map[string]interface{}),
			Status:       DecisionProposed, // Default status
		},
	}

	// Parse frontmatter if present
	frontmatter, body, err := extractFrontmatter(content)
	if err != nil {
		return nil, fmt.Errorf("failed to extract frontmatter: %w", err)
	}

	// Parse frontmatter metadata
	if frontmatter != nil {
		if err := parseFrontmatter(frontmatter, &result.Entity); err != nil {
			return nil, fmt.Errorf("failed to parse frontmatter: %w", err)
		}
	}


	// Parse bold-field metadata (Michael Nygard style)
	parseBoldFields(body, &result.Entity)

	// Extract title from content if not in frontmatter
	if result.Entity.Title == "" {
		result.Entity.Title = extractTitle(body)
	}

	// Extract sections
	extractSections(body, &result.Entity)

	// Extract consequences
	extractConsequences(body, &result.Entity)

	// Detect references
	result.SpecRefs = detectSpecReferences(body)
	result.IssueRefs = detectIssueReferences(body)
	result.DiscussionRefs = detectDiscussionReferences(body)
	result.PRRefs = detectPRReferences(body)

	// Detect supersedes relationships
	result.Supersedes = detectSupersedes(body)
	result.SupersededBy = detectSupersededBy(body)

	// Generate ID from file path if not set
	if result.Entity.ID == "" {
		result.Entity.ID = generateIDFromPath(filePath)
	}

	return result, nil
}

// extractFrontmatter extracts YAML frontmatter from markdown content
func extractFrontmatter(content []byte) ([]byte, []byte, error) {
	if !bytes.HasPrefix(content, []byte("---\n")) && !bytes.HasPrefix(content, []byte("---\r\n")) {
		return nil, content, nil
	}

	// Find end of frontmatter
	lines := bytes.Split(content, []byte("\n"))
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		line := bytes.TrimSpace(lines[i])
		if bytes.Equal(line, []byte("---")) {
			endIdx = i
			break
		}
	}

	if endIdx == -1 {
		return nil, content, nil
	}

	frontmatter := bytes.Join(lines[1:endIdx], []byte("\n"))
	body := bytes.Join(lines[endIdx+1:], []byte("\n"))

	return frontmatter, body, nil
}

// parseFrontmatter parses YAML frontmatter into Entity
func parseFrontmatter(frontmatter []byte, entity *Entity) error {
	var raw map[string]interface{}
	if err := yaml.Unmarshal(frontmatter, &raw); err != nil {
		return err
	}

	// Extract known fields
	if id, ok := raw["id"].(string); ok {
		entity.ID = id
	}
	if title, ok := raw["title"].(string); ok {
		entity.Title = title
	}
	if status, ok := raw["status"].(string); ok {
		entity.Status = Status(status)
	}
	// Handle date - YAML might parse it as string or time.Time
	switch v := raw["date"].(type) {
	case string:
		if date, err := time.Parse("2006-01-02", v); err == nil {
			entity.Date = date
		}
	case time.Time:
		entity.Date = v
	}
	if context, ok := raw["context"].(string); ok {
		entity.Context = context
	}
	if problem, ok := raw["problem"].(string); ok {
		entity.Problem = problem
	}
	if decision, ok := raw["decision"].(string); ok {
		entity.Decision = decision
	}
	if rationale, ok := raw["rationale"].(string); ok {
		entity.Rationale = rationale
	}

	// Parse arrays
	if makers, ok := raw["decision_makers"].([]interface{}); ok {
		entity.DecisionMakers = interfaceSliceToStringSlice(makers)
	}
	if consulted, ok := raw["consulted"].([]interface{}); ok {
		entity.Consulted = interfaceSliceToStringSlice(consulted)
	}
	if informed, ok := raw["informed"].([]interface{}); ok {
		entity.Informed = interfaceSliceToStringSlice(informed)
	}

	// Store unknown fields in Properties
	knownFields := map[string]bool{
		"id": true, "title": true, "status": true, "date": true,
		"context": true, "problem": true, "decision": true, "rationale": true,
		"decision_makers": true, "consulted": true, "informed": true,
	}
	for k, v := range raw {
		if !knownFields[k] {
			entity.Properties[k] = v
		}
	}

	return nil
}

// parseBoldFields extracts metadata from bold markdown fields (**Field**: value)
func parseBoldFields(content []byte, entity *Entity) {
	// Pattern: **Status**: Accepted
	pattern := regexp.MustCompile(`\*\*([^*]+)\*\*:\s*(.+)`)
	matches := pattern.FindAllSubmatch(content, -1)

	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		field := strings.ToLower(strings.TrimSpace(string(match[1])))
		value := strings.TrimSpace(string(match[2]))

		switch field {
		case "status":
			entity.Status = Status(strings.ToLower(value))
		case "date":
			if date, err := time.Parse("2006-01-02", value); err == nil {
				entity.Date = date
			}
		case "context":
			entity.Context = value
		case "supersedes":
			// Handled by detectSupersedes
		case "superseded by":
			// Handled by detectSupersededBy
		}
	}
}

// extractTitle extracts the title from the first H1 heading
func extractTitle(content []byte) string {
	// Pattern: # Title or # ADR 001: Title
	pattern := regexp.MustCompile(`^#\s+(.+)$`)
	lines := bytes.Split(content, []byte("\n"))

	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if match := pattern.FindSubmatch(line); match != nil {
			return string(match[1])
		}
	}

	return ""
}

// extractSections extracts content from common ADR sections
func extractSections(content []byte, entity *Entity) {
	sectionPattern := regexp.MustCompile(`(?m)^##\s+(.+)$`)

	lines := bytes.Split(content, []byte("\n"))
	currentSection := ""
	var currentContent bytes.Buffer

	for _, line := range lines {
		if match := sectionPattern.FindSubmatch(line); match != nil {
			// Save previous section
			if currentSection != "" {
				saveSection(entity, currentSection, currentContent.String())
			}

			// Start new section
			currentSection = string(match[1])
			currentContent.Reset()
		} else if currentSection != "" {
			currentContent.Write(line)
			currentContent.WriteByte('\n')
		}
	}

	// Save last section
	if currentSection != "" {
		saveSection(entity, currentSection, currentContent.String())
	}
}

// saveSection saves extracted section content to appropriate field
func saveSection(entity *Entity, section, content string) {
	content = strings.TrimSpace(content)
	if content == "" {
		return
	}

	section = strings.ToLower(section)
	switch {
	case strings.Contains(section, "context"):
		if entity.Context == "" {
			entity.Context = content
		}
	case strings.Contains(section, "problem"):
		if entity.Problem == "" {
			entity.Problem = content
		}
	case strings.Contains(section, "decision"):
		if entity.Decision == "" {
			entity.Decision = content
		}
	case strings.Contains(section, "rationale"):
		if entity.Rationale == "" {
			entity.Rationale = content
		}
	}
}

// extractConsequences extracts positive/negative/neutral consequences
func extractConsequences(content []byte, entity *Entity) {
	// Find "## Consequences" section
	consequencesStart := bytes.Index(content, []byte("## Consequences"))
	if consequencesStart == -1 {
		return
	}

	// Find the next H2 section (## not followed by #)
	restOfContent := content[consequencesStart+len("## Consequences"):]
	h2Pattern := regexp.MustCompile(`(?m)^##\s+[^#]`)
	nextH2 := h2Pattern.FindIndex(restOfContent)

	var consequencesSection []byte
	if nextH2 != nil {
		// Extract from ## Consequences to next H2
		consequencesSection = restOfContent[:nextH2[0]]
	} else {
		// No next H2, take everything to end
		consequencesSection = restOfContent
	}

	// Extract subsections
	entity.Consequences.Positive = extractBulletPoints(consequencesSection, "Positive")
	entity.Consequences.Negative = extractBulletPoints(consequencesSection, "Negative")
	entity.Consequences.Neutral = extractBulletPoints(consequencesSection, "Neutral")
}

// extractBulletPoints extracts bullet points from a subsection
func extractBulletPoints(content []byte, subsection string) []string {
	// Find the subsection header
	headerPattern := regexp.MustCompile(`(?m)^###\s+` + subsection + `\s*$`)
	headerLoc := headerPattern.FindIndex(content)
	if headerLoc == nil {
		return nil
	}

	// Start after the header
	startPos := headerLoc[1]
	restOfContent := content[startPos:]

	// Find the end (next ### or end of content)
	nextHeaderPattern := regexp.MustCompile(`(?m)^###\s+`)
	nextHeader := nextHeaderPattern.FindIndex(restOfContent)

	var sectionContent []byte
	if nextHeader != nil {
		sectionContent = restOfContent[:nextHeader[0]]
	} else {
		sectionContent = restOfContent
	}

	// Extract bullet points
	bulletPattern := regexp.MustCompile(`(?m)^[-*]\s+(.+)$`)
	matches := bulletPattern.FindAllSubmatch(sectionContent, -1)

	var points []string
	for _, m := range matches {
		if len(m) > 1 {
			points = append(points, string(m[1]))
		}
	}

	return points
}

// detectSpecReferences finds references to specification files
func detectSpecReferences(content []byte) []string {
	// Pattern: [text](path/to/spec.md)
	pattern := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+\.md)\)`)
	matches := pattern.FindAllSubmatch(content, -1)

	var refs []string
	seen := make(map[string]bool)

	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		ref := string(match[2])
		if !seen[ref] && strings.Contains(ref, "spec") {
			refs = append(refs, ref)
			seen[ref] = true
		}
	}

	return refs
}

// detectIssueReferences finds GitHub issue references
func detectIssueReferences(content []byte) []string {
	refs := make(map[string]bool)

	// Pattern 1: #123
	pattern1 := regexp.MustCompile(`#(\d+)`)
	matches1 := pattern1.FindAllSubmatch(content, -1)
	for _, match := range matches1 {
		if len(match) > 1 {
			refs[string(match[1])] = true
		}
	}

	// Pattern 2: GH-123
	pattern2 := regexp.MustCompile(`GH-(\d+)`)
	matches2 := pattern2.FindAllSubmatch(content, -1)
	for _, match := range matches2 {
		if len(match) > 1 {
			refs[string(match[1])] = true
		}
	}

	result := make([]string, 0, len(refs))
	for ref := range refs {
		result = append(result, ref)
	}

	return result
}

// detectDiscussionReferences finds GitHub discussion references
func detectDiscussionReferences(content []byte) []string {
	// Pattern: /discussions/123
	pattern := regexp.MustCompile(`/discussions/(\d+)`)
	matches := pattern.FindAllSubmatch(content, -1)

	refs := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			refs[string(match[1])] = true
		}
	}

	result := make([]string, 0, len(refs))
	for ref := range refs {
		result = append(result, ref)
	}

	return result
}

// detectPRReferences finds GitHub pull request references
func detectPRReferences(content []byte) []string {
	// Pattern: /pull/123 or /pulls/123
	pattern := regexp.MustCompile(`/pulls?/(\d+)`)
	matches := pattern.FindAllSubmatch(content, -1)

	refs := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			refs[string(match[1])] = true
		}
	}

	result := make([]string, 0, len(refs))
	for ref := range refs {
		result = append(result, ref)
	}

	return result
}

// detectSupersedes finds decisions that this one supersedes
func detectSupersedes(content []byte) []string {
	// Find line(s) containing "supersedes" keyword
	supersedesPattern := regexp.MustCompile(`(?im)^.*(?:\*\*)?supersedes(?:\*\*)?:?.*$`)
	lines := supersedesPattern.FindAll(content, -1)

	if len(lines) == 0 {
		return []string{}
	}

	// Extract all ADR references from those lines
	refs := make(map[string]bool)
	adrPattern := regexp.MustCompile(`ADR-\d+|[\w-]+(?:-\d+)`)

	for _, line := range lines {
		matches := adrPattern.FindAll(line, -1)
		for _, match := range matches {
			// Filter out the word "supersedes" itself if it somehow matches
			matchStr := string(match)
			if !regexp.MustCompile(`(?i)supersedes`).MatchString(matchStr) {
				refs[matchStr] = true
			}
		}
	}

	result := make([]string, 0, len(refs))
	for ref := range refs {
		result = append(result, ref)
	}

	return result
}

// detectSupersededBy finds the decision that supersedes this one
func detectSupersededBy(content []byte) string {
	// Pattern: **Superseded by**: ADR-015
	pattern := regexp.MustCompile(`(?i)(?:\*\*)?superseded\s+by(?:\*\*)?:?\s+(ADR-\d+|[\w-]+)`)
	match := pattern.FindSubmatch(content)
	if match != nil && len(match) > 1 {
		return string(match[1])
	}
	return ""
}

// generateIDFromPath generates an entity ID from file path
func generateIDFromPath(filePath string) string {
	// Extract filename without extension
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// Clean up name (remove special characters, convert to lowercase)
	name = strings.ToLower(name)
	name = regexp.MustCompile(`[^a-z0-9-]`).ReplaceAllString(name, "-")
	name = regexp.MustCompile(`-+`).ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")

	return name
}

// interfaceSliceToStringSlice converts []interface{} to []string
func interfaceSliceToStringSlice(input []interface{}) []string {
	result := make([]string, 0, len(input))
	for _, v := range input {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
