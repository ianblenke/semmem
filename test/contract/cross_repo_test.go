package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/xeipuuv/gojsonschema"
)

// TestSchemasValidateAgainstSemStreamsMeta validates semmem schemas against semstreams meta-schema
// This ensures cross-repo compatibility - semmem schemas can be used in semstreams and vice versa
func TestSchemasValidateAgainstSemStreamsMeta(t *testing.T) {
	// Find semmem repo root
	semmemRoot, err := findRepoRoot()
	if err != nil {
		t.Fatalf("Failed to find semmem repository root: %v", err)
	}

	// Find semstreams repo root (sibling directory)
	semstreamsRoot := filepath.Join(filepath.Dir(semmemRoot), "semstreams")
	semstreamsMetaPath := filepath.Join(semstreamsRoot, "specs", "component-schema-meta.json")

	// Check if semstreams meta-schema exists
	if _, err := os.Stat(semstreamsMetaPath); err != nil {
		t.Skipf("Semstreams meta-schema not found at %s (cross-repo test requires both repos)", semstreamsMetaPath)
	}

	// Load semstreams meta-schema
	metaSchemaData, err := os.ReadFile(semstreamsMetaPath)
	if err != nil {
		t.Fatalf("Failed to read semstreams meta-schema: %v", err)
	}

	// Validate meta-schema is valid JSON
	var metaSchema map[string]interface{}
	if err := json.Unmarshal(metaSchemaData, &metaSchema); err != nil {
		t.Fatalf("Semstreams meta-schema is not valid JSON: %v", err)
	}

	// Load all semmem schemas
	semmemSchemasDir := filepath.Join(semmemRoot, "schemas")
	schemaFiles, err := filepath.Glob(filepath.Join(semmemSchemasDir, "*.v1.json"))
	if err != nil {
		t.Fatalf("Failed to glob schema files: %v", err)
	}

	if len(schemaFiles) == 0 {
		t.Fatal("No semmem schema files found")
	}

	// Validate each semmem schema against semstreams meta-schema
	metaSchemaLoader := gojsonschema.NewBytesLoader(metaSchemaData)

	for _, schemaPath := range schemaFiles {
		filename := filepath.Base(schemaPath)
		t.Run(filename, func(t *testing.T) {
			// Load schema
			schemaData, err := os.ReadFile(schemaPath)
			if err != nil {
				t.Fatalf("Failed to read schema %s: %v", filename, err)
			}

			// Validate against semstreams meta-schema
			documentLoader := gojsonschema.NewBytesLoader(schemaData)
			result, err := gojsonschema.Validate(metaSchemaLoader, documentLoader)
			if err != nil {
				t.Fatalf("Failed to validate %s: %v", filename, err)
			}

			if !result.Valid() {
				t.Errorf("Schema %s failed validation against semstreams meta-schema:", filename)
				for _, desc := range result.Errors() {
					t.Errorf("  - %s: %s", desc.Field(), desc.Description())
				}
				t.Error("This indicates semmem schemas are not compatible with semstreams meta-schema")
			}
		})
	}
}

// TestMetaSchemasAreCompatible validates that semmem and semstreams meta-schemas are compatible
func TestMetaSchemasAreCompatible(t *testing.T) {
	// Find semmem repo root
	semmemRoot, err := findRepoRoot()
	if err != nil {
		t.Fatalf("Failed to find semmem repository root: %v", err)
	}

	// Find semstreams repo root
	semstreamsRoot := filepath.Join(filepath.Dir(semmemRoot), "semstreams")

	semmemMetaPath := filepath.Join(semmemRoot, "specs", "component-schema-meta.json")
	semstreamsMetaPath := filepath.Join(semstreamsRoot, "specs", "component-schema-meta.json")

	// Check if semstreams meta-schema exists
	if _, err := os.Stat(semstreamsMetaPath); err != nil {
		t.Skipf("Semstreams meta-schema not found (cross-repo test requires both repos)")
	}

	// Load both meta-schemas
	semmemMeta, err := loadJSON(semmemMetaPath)
	if err != nil {
		t.Fatalf("Failed to load semmem meta-schema: %v", err)
	}

	semstreamsMeta, err := loadJSON(semstreamsMetaPath)
	if err != nil {
		t.Fatalf("Failed to load semstreams meta-schema: %v", err)
	}

	// Check critical fields match
	checkField := func(field string) {
		semmemVal, ok1 := semmemMeta[field]
		semstreamsVal, ok2 := semstreamsMeta[field]

		if ok1 != ok2 {
			t.Errorf("Field %s exists in one meta-schema but not the other", field)
			return
		}

		if !ok1 {
			return // Field doesn't exist in either, that's fine
		}

		// Convert to JSON for comparison
		semmemJSON, _ := json.Marshal(semmemVal)
		semstreamsJSON, _ := json.Marshal(semstreamsVal)

		if string(semmemJSON) != string(semstreamsJSON) {
			t.Errorf("Meta-schema field %s differs between repos", field)
			t.Errorf("  semmem:     %s", string(semmemJSON))
			t.Errorf("  semstreams: %s", string(semstreamsJSON))
		}
	}

	// Check critical structural fields
	criticalFields := []string{
		"$schema",
		"$id",
		"type",
		"required",
	}

	for _, field := range criticalFields {
		checkField(field)
	}

	// Verify both are JSON Schema draft-07
	if semmemMeta["$schema"] != "http://json-schema.org/draft-07/schema#" {
		t.Error("Semmem meta-schema is not JSON Schema draft-07")
	}
	if semstreamsMeta["$schema"] != "http://json-schema.org/draft-07/schema#" {
		t.Error("Semstreams meta-schema is not JSON Schema draft-07")
	}
}

// Helper functions

func findRepoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Walk up until we find schemas/ directory or reach root
	dir := cwd
	for {
		schemasPath := filepath.Join(dir, "schemas")
		if info, err := os.Stat(schemasPath); err == nil && info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	// If not found, assume we're in test/contract and go up two levels
	return filepath.Abs(filepath.Join(cwd, "..", ".."))
}

func loadJSON(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}
