package spec

import (
	"bufio"
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/c360/semmem/entity"

	"github.com/c360/semstreams/errors"
)

// ParsedSpec contains the extracted spec data
type ParsedSpec struct {
	Entity         *entity.SpecEntity
	CrossRefs      []string // References to other specs
	IssueRefs      []string // References to issues
	DiscussionRefs []string // References to discussions
}

// ParseSpec parses a specification markdown file
func ParseSpec(content []byte, filePath string, modTime time.Time) (*ParsedSpec, error) {
	// Initialize result
	result := &ParsedSpec{
		Entity: &entity.SpecEntity{
			FilePath:     filePath,
			LastModified: modTime.UnixMilli(),
		},
		CrossRefs:      []string{},
		IssueRefs:      []string{},
		DiscussionRefs: []string{},
	}

	// Parse frontmatter if present
	frontmatter, body, err := extractFrontmatter(content)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Parser", "ParseSpec", "extract frontmatter")
	}

	// Parse frontmatter metadata
	if frontmatter != nil {
		if err := parseFrontmatter(frontmatter, result.Entity); err != nil {
			return nil, errors.WrapInvalid(err, "Parser", "ParseSpec", "parse frontmatter YAML")
		}
	}

	// Extract title from content if not in frontmatter
	if result.Entity.Title == "" {
		result.Entity.Title = extractTitle(body)
	}

	// Generate entity ID if not provided
	if result.Entity.EntityID == "" {
		// Extract spec name from file path
		specName := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		result.Entity.EntityID = entity.NewEntityID("specs", "", specName)
	}

	// Set type
	result.Entity.Type = string(entity.TypeSpec)

	// Set default status if not provided
	if result.Entity.Status == "" {
		result.Entity.Status = "active"
	}

	// Detect references in body
	result.CrossRefs = detectCrossReferences(body)
	result.IssueRefs = detectIssueReferences(body)
	result.DiscussionRefs = detectDiscussionReferences(body)

	return result, nil
}

// extractFrontmatter extracts YAML frontmatter from markdown content
func extractFrontmatter(content []byte) (map[string]interface{}, []byte, error) {
	scanner := bufio.NewScanner(bytes.NewReader(content))

	// Check for frontmatter delimiter
	if !scanner.Scan() {
		return nil, content, nil
	}

	firstLine := scanner.Text()
	if strings.TrimSpace(firstLine) != "---" {
		// No frontmatter
		return nil, content, nil
	}

	// Read frontmatter lines
	var frontmatterLines []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			// End of frontmatter
			break
		}
		frontmatterLines = append(frontmatterLines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, errors.WrapTransient(err, "Parser", "extractFrontmatter", "scanner error")
	}

	// Parse YAML frontmatter
	var frontmatter map[string]interface{}
	if len(frontmatterLines) > 0 {
		yamlContent := []byte(strings.Join(frontmatterLines, "\n"))
		if err := yaml.Unmarshal(yamlContent, &frontmatter); err != nil {
			return nil, nil, errors.WrapInvalid(err, "Parser", "extractFrontmatter", "parse YAML frontmatter")
		}
	}

	// Get remaining body content
	var bodyLines []string
	for scanner.Scan() {
		bodyLines = append(bodyLines, scanner.Text())
	}
	body := []byte(strings.Join(bodyLines, "\n"))

	return frontmatter, body, nil
}

// parseFrontmatter extracts entity fields from frontmatter
func parseFrontmatter(fm map[string]interface{}, entity *entity.SpecEntity) error {
	// Extract title
	if title, ok := fm["title"].(string); ok {
		entity.Title = title
	}

	// Extract status
	if status, ok := fm["status"].(string); ok {
		entity.Status = status
	}

	// Extract version
	if version, ok := fm["version"].(string); ok {
		entity.Version = version
	}

	// Extract author
	if author, ok := fm["author"].(string); ok {
		entity.Author = author
	}

	// Extract category
	if category, ok := fm["category"].(string); ok {
		entity.Category = category
	}

	// Extract dependencies
	if deps, ok := fm["dependencies"].([]interface{}); ok {
		for _, dep := range deps {
			if depStr, ok := dep.(string); ok {
				entity.Dependencies = append(entity.Dependencies, depStr)
			}
		}
	}

	return nil
}

// extractTitle extracts the first heading from markdown content
func extractTitle(content []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}

	return "Untitled Specification"
}

// detectCrossReferences finds references to other specs
func detectCrossReferences(content []byte) []string {
	var refs []string
	seen := make(map[string]bool)

	// Pattern: [text](../path/to/spec.md) or [text](./spec.md)
	pattern := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+\.md)\)`)
	matches := pattern.FindAllSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			ref := string(match[2])
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}

	return refs
}

// detectIssueReferences finds issue references like #42, GH-42
func detectIssueReferences(content []byte) []string {
	var refs []string
	seen := make(map[string]bool)

	// Pattern 1: #123
	pattern1 := regexp.MustCompile(`#(\d+)`)
	matches1 := pattern1.FindAllSubmatch(content, -1)
	for _, match := range matches1 {
		if len(match) >= 2 {
			ref := string(match[0])
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}

	// Pattern 2: GH-123
	pattern2 := regexp.MustCompile(`GH-(\d+)`)
	matches2 := pattern2.FindAllSubmatch(content, -1)
	for _, match := range matches2 {
		if len(match) >= 2 {
			ref := string(match[0])
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}

	return refs
}

// detectDiscussionReferences finds discussion references
func detectDiscussionReferences(content []byte) []string {
	var refs []string
	seen := make(map[string]bool)

	// Pattern: /discussions/123
	pattern := regexp.MustCompile(`/discussions/(\d+)`)
	matches := pattern.FindAllSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 2 {
			ref := string(match[0])
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}

	return refs
}
