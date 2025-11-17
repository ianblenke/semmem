package mcp

import "encoding/json"

// JSON-RPC 2.0 protocol types
// See: https://www.jsonrpc.org/specification

// Request represents a JSON-RPC 2.0 request
type Request struct {
	JSONRPC string          `json:"jsonrpc"` // Must be "2.0"
	ID      interface{}     `json:"id"`      // String, number, or null
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response represents a JSON-RPC 2.0 response
type Response struct {
	JSONRPC string      `json:"jsonrpc"` // Must be "2.0"
	ID      interface{} `json:"id"`      // Must match request ID
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC 2.0 error
type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Standard JSON-RPC 2.0 error codes
const (
	ParseError     = -32700 // Invalid JSON
	InvalidRequest = -32600 // Invalid Request object
	MethodNotFound = -32601 // Method does not exist
	InvalidParams  = -32602 // Invalid method parameters
	InternalError  = -32603 // Internal JSON-RPC error
	ServerError    = -32000 // Server error (generic)
)

// Notification represents a JSON-RPC 2.0 notification (no response expected)
type Notification struct {
	JSONRPC string          `json:"jsonrpc"` // Must be "2.0"
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// MCP Protocol methods
const (
	MethodInitialize = "initialize"
	MethodToolsList  = "tools/list"
	MethodToolsCall  = "tools/call"
	MethodPing       = "ping"
)

// InitializeRequest represents an MCP initialize request
type InitializeRequest struct {
	ProtocolVersion string                 `json:"protocolVersion"`
	ClientInfo      ClientInfo             `json:"clientInfo"`
	Capabilities    map[string]interface{} `json:"capabilities,omitempty"`
}

// ClientInfo contains information about the MCP client
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResponse represents an MCP initialize response
type InitializeResponse struct {
	ProtocolVersion string                 `json:"protocolVersion"`
	ServerInfo      ServerInfo             `json:"serverInfo"`
	Capabilities    map[string]interface{} `json:"capabilities"`
}

// ServerInfo contains information about the MCP server
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ToolsListResponse represents a tools/list response
type ToolsListResponse struct {
	Tools []ToolDefinition `json:"tools"`
}

// ToolDefinition defines an available MCP tool
type ToolDefinition struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	InputSchema *ToolInputSchema        `json:"inputSchema"`
	Examples    []map[string]interface{} `json:"examples,omitempty"`
}

// ToolInputSchema defines the JSON schema for tool input parameters
type ToolInputSchema struct {
	Type       string                          `json:"type"`
	Properties map[string]PropertySchema       `json:"properties"`
	Required   []string                        `json:"required,omitempty"`
}

// PropertySchema defines a property in the tool input schema
type PropertySchema struct {
	Type        string        `json:"type"`
	Description string        `json:"description"`
	Enum        []interface{} `json:"enum,omitempty"`
}

// ToolsCallRequest represents a tools/call request
type ToolsCallRequest struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// ToolsCallResponse represents a tools/call response
type ToolsCallResponse struct {
	Content []ContentItem `json:"content"`
}

// ContentItem represents a piece of content returned by a tool
type ContentItem struct {
	Type string      `json:"type"` // "text", "resource", etc.
	Text string      `json:"text,omitempty"`
	Data interface{} `json:"data,omitempty"`
}
