package graphql

// Helper functions for GraphQL resolvers

// getStringProp safely extracts a string property from a map
func getStringProp(props map[string]any, key string) string {
	if val, ok := props[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// getStringPropPtr safely extracts a string property from a map as a pointer
func getStringPropPtr(props map[string]any, key string) *string {
	if val, ok := props[key]; ok {
		if str, ok := val.(string); ok && str != "" {
			return &str
		}
	}
	return nil
}

// getIntProp safely extracts an integer property from a map
func getIntProp(props map[string]any, key string) int {
	if val, ok := props[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		}
	}
	return 0
}

// getInt64Prop safely extracts an int64 property from a map
func getInt64Prop(props map[string]any, key string) int64 {
	if val, ok := props[key]; ok {
		switch v := val.(type) {
		case int64:
			return v
		case int:
			return int64(v)
		case float64:
			return int64(v)
		}
	}
	return 0
}

// getBoolProp safely extracts a boolean property from a map
func getBoolProp(props map[string]any, key string) bool {
	if val, ok := props[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

// getStringArrayProp safely extracts a string array property from a map
func getStringArrayProp(props map[string]any, key string) []string {
	if val, ok := props[key]; ok {
		if arr, ok := val.([]any); ok {
			result := make([]string, 0, len(arr))
			for _, item := range arr {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
		// Handle case where it's already []string
		if arr, ok := val.([]string); ok {
			return arr
		}
	}
	return nil
}

// interfaceSliceToStringSlice converts []interface{} to []string
func interfaceSliceToStringSlice(items []interface{}) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if str, ok := item.(string); ok {
			result = append(result, str)
		}
	}
	return result
}

// docPathToID converts a document path to an entity ID
// This should match the ID generation in DocsProcessor
func docPathToID(path string) string {
	return "org.semmem.doc." + path
}

// matchesFilters checks if an entity matches the provided filters
func matchesFilters(props map[string]any, filters map[string]string) bool {
	for key, value := range filters {
		propValue := getStringProp(props, key)
		if propValue != value {
			return false
		}
	}
	return true
}

// matchesArrayFilter checks if an entity's array property contains the specified value
func matchesArrayFilter(props map[string]any, key string, value string) bool {
	arr := getStringArrayProp(props, key)
	if arr == nil {
		return false
	}
	for _, item := range arr {
		if item == value {
			return true
		}
	}
	return false
}
