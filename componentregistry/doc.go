// Package componentregistry registers all SemMem components with the
// SemStreams component system.
//
// # Registration Pattern
//
// SemMem follows SemStreams' explicit registration pattern (NOT init() based).
//
// Each component package provides a Register() function:
//
//	func Register(registry *component.Registry) error {
//	    return registry.RegisterInput("file_watcher", CreateInput, schema, ...)
//	}
//
// The componentregistry.Register() function calls each component's Register():
//
//	func Register(registry *component.Registry) error {
//	    if err := filewatcher.Register(registry); err != nil {
//	        return err
//	    }
//	    if err := spec.Register(registry); err != nil {
//	        return err
//	    }
//	    // ... other components
//	    return nil
//	}
//
// The SemStreams engine calls componentregistry.Register() at startup,
// making all SemMem components available for configuration-based instantiation.
//
// # Component Factory Pattern
//
// Each component provides a factory function:
//
//	func CreateInput(rawConfig json.RawMessage, deps component.ComponentDependencies) (component.Discoverable, error) {
//	    cfg := DefaultConfig()
//	    if len(rawConfig) > 0 {
//	        if err := component.SafeUnmarshal(rawConfig, &cfg); err != nil {
//	            return nil, err
//	        }
//	    }
//	    return NewComponent(cfg, deps)
//	}
package componentregistry
