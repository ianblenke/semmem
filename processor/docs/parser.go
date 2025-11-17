package docs

import (
	"bufio"
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/c360/semstreams/errors"
	"github.com/c360/semmem/entity"
)

// ParsedDoc contains the extracted doc data
type ParsedDoc struct {
	Entity     *entity.DocEntity
	SpecRefs   []string // References to specs
	IssueRefs  []string // References to issues
	CodeRefs   []string // References to code
}

// ParseDoc parses a documentation markdown file
func ParseDoc(content []byte, filePath string, modTime time.Time) (*ParsedDoc, error) {
	// Initialize result
	result := &ParsedDoc{
		Entity: &entity.DocEntity{
			FilePath:     filePath,
			LastModified: modTime.UnixMilli(),
		},
		SpecRefs:  []string{},
		IssueRefs: []string{},
		CodeRefs:  []string{},
	}

	// Parse frontmatter if present
	frontmatter, body, err := extractFrontmatter(content)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Parser", "ParseDocument", "extract frontmatter")
	}

	// Parse frontmatter metadata if present
	if frontmatter != nil {
		if err := parseFrontmatter(frontmatter, result.Entity); err != nil {
			return nil, errors.WrapInvalid(err, "Parser", "ParseDocument", "parse frontmatter YAML")
		}
	}

	// Extract title from content if not in frontmatter
	if result.Entity.Title == "" {
		result.Entity.Title = extractTitle(body, filePath)
	}

	// Generate entity ID if not provided
	if result.Entity.EntityID == "" {
		// Use relative path from docs/ as entity ID
		relPath := strings.TrimPrefix(filePath, "docs/")
		relPath = strings.TrimSuffix(relPath, filepath.Ext(relPath))
		result.Entity.EntityID = entity.NewEntityID("docs", "", strings.ReplaceAll(relPath, "/", "."))
	}

	// Set type
	result.Entity.Type = string(entity.TypeDoc)

	// Extract category from path
	if result.Entity.Category == "" {
		result.Entity.Category = extractCategory(filePath)
	}

	// Detect references in body
	result.SpecRefs = detectSpecReferences(body)
	result.IssueRefs = detectIssueReferences(body)
	result.CodeRefs = detectCodeReferences(body)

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
func parseFrontmatter(fm map[string]interface{}, entity *entity.DocEntity) error {
	// Extract title
	if title, ok := fm["title"].(string); ok {
		entity.Title = title
	}

	// Extract category
	if category, ok := fm["category"].(string); ok {
		entity.Category = category
	}

	return nil
}

// extractTitle extracts the first heading from markdown content or derives from filename
func extractTitle(content []byte, filePath string) string {
	scanner := bufio.NewScanner(bytes.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}

	// Fall back to filename
	filename := filepath.Base(filePath)
	filename = strings.TrimSuffix(filename, filepath.Ext(filename))
	// Convert underscores/hyphens to spaces and title case
	filename = strings.ReplaceAll(filename, "_", " ")
	filename = strings.ReplaceAll(filename, "-", " ")
	return strings.Title(filename)
}

// extractCategory extracts category from file path
func extractCategory(filePath string) string {
	// Remove leading paths until we hit docs/
	parts := strings.Split(filepath.ToSlash(filePath), "/")

	// Find "docs" in the path
	docsIdx := -1
	for i, part := range parts {
		if part == "docs" {
			docsIdx = i
			break
		}
	}

	// If we found "docs" and there's a subdirectory, use it as category
	if docsIdx >= 0 && docsIdx+1 < len(parts)-1 {
		return parts[docsIdx+1]
	}

	return "general"
}

// detectSpecReferences finds references to spec files
func detectSpecReferences(content []byte) []string {
	var refs []string
	seen := make(map[string]bool)

	// Pattern 1: [text](specs/something.md) or [text](../specs/something.md)
	pattern1 := regexp.MustCompile(`\[([^\]]+)\]\(([^)]*specs/[^)]+\.md)\)`)
	matches1 := pattern1.FindAllSubmatch(content, -1)
	for _, match := range matches1 {
		if len(match) >= 3 {
			ref := string(match[2])
			if !seen[ref] {
				refs = append(refs, ref)
				seen[ref] = true
			}
		}
	}

	// Pattern 2: specs/something.md (plain text)
	pattern2 := regexp.MustCompile(`specs/[\w\-/]+\.md`)
	matches2 := pattern2.FindAll(content, -1)
	for _, match := range matches2 {
		ref := string(match)
		if !seen[ref] {
			refs = append(refs, ref)
			seen[ref] = true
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

// detectCodeReferences finds references to code files/packages
func detectCodeReferences(content []byte) []string {
	var refs []string
	seen := make(map[string]bool)

	// Pattern: [text](../path/to/file.go) or path/to/package
	pattern := regexp.MustCompile(`[\w\-/]+\.go`)
	matches := pattern.FindAll(content, -1)

	for _, match := range matches {
		ref := string(match)
		if !seen[ref] {
			refs = append(refs, ref)
			seen[ref] = true
		}
	}

	return refs
}
