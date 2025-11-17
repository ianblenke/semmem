// Package filewatcher provides a SemStreams input component that monitors
// filesystem directories for changes and emits events.
//
// The FileWatcher component detects file creation, modification, and deletion
// events in configured watch paths, then publishes events to NATS subjects
// for downstream processors to handle.
//
// # Configuration
//
//	{
//	  "component_type": "input",
//	  "name": "file_watcher_specs",
//	  "enabled": true,
//	  "config": {
//	    "watch_paths": ["./specs", "./docs"],
//	    "patterns": ["*.md"],
//	    "ignore_patterns": ["*.backup", ".git/*"],
//	    "poll_interval": "5s",
//	    "output_subject": "files.changed"
//	  }
//	}
//
// # Event Schema
//
// Emits events following org.semmem.input.file schema:
//
//	{
//	  "schema": "org.semmem.input.file",
//	  "timestamp": 1699564800000,
//	  "source": "file_watcher",
//	  "payload": {
//	    "path": "./specs/auth.md",
//	    "operation": "modified",
//	    "size": 12345,
//	    "mod_time": 1699564800000,
//	    "content_hash": "sha256:..."
//	  }
//	}
package filewatcher
