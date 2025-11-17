package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/c360/semstreams/errors"
)

// StdioHandler handles JSON-RPC 2.0 messages over stdio
type StdioHandler struct {
	server *Server
	reader *bufio.Reader
	writer io.Writer
	done   chan struct{}
}

// NewStdioHandler creates a new stdio handler for MCP communication
func NewStdioHandler(server *Server) *StdioHandler {
	return &StdioHandler{
		server: server,
		reader: bufio.NewReader(os.Stdin),
		writer: os.Stdout,
		done:   make(chan struct{}),
	}
}

// Start begins processing JSON-RPC messages from stdin
func (h *StdioHandler) Start(ctx context.Context) error {
	h.server.logger.Info("Starting stdio handler")

	for {
		select {
		case <-ctx.Done():
			h.server.logger.Info("Stdio handler context cancelled")
			return ctx.Err()
		case <-h.done:
			h.server.logger.Info("Stdio handler stopped")
			return nil
		default:
			// Read a line from stdin
			line, err := h.reader.ReadBytes('\n')
			if err != nil {
				if err == io.EOF {
					h.server.logger.Info("Stdio EOF, shutting down")
					return nil
				}
				h.server.logger.Error("Failed to read from stdin", "error", err)
				continue
			}

			// Process the JSON-RPC request
			if err := h.processRequest(ctx, line); err != nil {
				h.server.logger.Error("Failed to process request", "error", err)
				// Continue processing even on error
			}
		}
	}
}

// Stop signals the handler to stop
func (h *StdioHandler) Stop() {
	close(h.done)
}

// processRequest processes a single JSON-RPC request
func (h *StdioHandler) processRequest(ctx context.Context, data []byte) error {
	// Parse JSON-RPC request
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		return h.sendError(nil, ParseError, "Invalid JSON", err)
	}

	// Validate JSON-RPC version
	if req.JSONRPC != "2.0" {
		return h.sendError(req.ID, InvalidRequest, "Invalid JSON-RPC version", nil)
	}

	// Validate method
	if req.Method == "" {
		return h.sendError(req.ID, InvalidRequest, "Method is required", nil)
	}

	// Route to appropriate handler
	result, err := h.handleMethod(ctx, req.Method, req.Params)
	if err != nil {
		// Check if it's a method not found error
		if req.Method != MethodInitialize && req.Method != MethodToolsList && req.Method != MethodToolsCall && req.Method != MethodPing {
			return h.sendError(req.ID, MethodNotFound, fmt.Sprintf("Method not found: %s", req.Method), nil)
		}
		return h.sendError(req.ID, InternalError, "Internal error", err)
	}

	// Send success response
	return h.sendResponse(req.ID, result)
}

// handleMethod routes method calls to appropriate handlers
func (h *StdioHandler) handleMethod(ctx context.Context, method string, params json.RawMessage) (interface{}, error) {
	switch method {
	case MethodInitialize:
		return h.handleInitialize(params)
	case MethodToolsList:
		return h.handleToolsList()
	case MethodToolsCall:
		return h.handleToolsCall(ctx, params)
	case MethodPing:
		return map[string]interface{}{}, nil
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleInitialize handles the initialize request
func (h *StdioHandler) handleInitialize(params json.RawMessage) (interface{}, error) {
	var req InitializeRequest
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, errors.WrapInvalid(err, "StdioHandler", "handleInitialize", "unmarshal params")
	}

	h.server.logger.Info("Initialize request received",
		"protocol_version", req.ProtocolVersion,
		"client", req.ClientInfo.Name,
		"version", req.ClientInfo.Version)

	response := InitializeResponse{
		ProtocolVersion: "2024-11-05",
		ServerInfo: ServerInfo{
			Name:    "semmem",
			Version: "0.1.0",
		},
		Capabilities: map[string]interface{}{
			"tools": map[string]interface{}{
				"listChanged": false,
			},
		},
	}

	return response, nil
}

// handleToolsList returns the list of available tools
func (h *StdioHandler) handleToolsList() (interface{}, error) {
	tools := h.server.toolRegistry.GetTools()

	return ToolsListResponse{
		Tools: tools,
	}, nil
}

// handleToolsCall executes a tool
func (h *StdioHandler) handleToolsCall(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var req ToolsCallRequest
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, errors.WrapInvalid(err, "StdioHandler", "handleToolsCall", "unmarshal params")
	}

	h.server.logger.Info("Tool call request", "tool", req.Name)

	// Execute the tool via registry
	result, err := h.server.toolRegistry.Call(ctx, req.Name, req.Arguments)
	if err != nil {
		return nil, errors.WrapTransient(err, "StdioHandler", "handleToolsCall", "execute tool")
	}

	return result, nil
}

// sendResponse sends a successful JSON-RPC response
func (h *StdioHandler) sendResponse(id interface{}, result interface{}) error {
	response := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}

	data, err := json.Marshal(response)
	if err != nil {
		return errors.WrapFatal(err, "StdioHandler", "sendResponse", "marshal response")
	}

	// Write response followed by newline
	if _, err := h.writer.Write(append(data, '\n')); err != nil {
		return errors.WrapTransient(err, "StdioHandler", "sendResponse", "write to stdout")
	}

	return nil
}

// sendError sends a JSON-RPC error response
func (h *StdioHandler) sendError(id interface{}, code int, message string, err error) error {
	rpcError := &RPCError{
		Code:    code,
		Message: message,
	}

	if err != nil {
		rpcError.Data = err.Error()
	}

	response := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   rpcError,
	}

	data, err := json.Marshal(response)
	if err != nil {
		// Can't even marshal the error response, log and return
		h.server.logger.Error("Failed to marshal error response", "error", err)
		return err
	}

	// Write error response followed by newline
	if _, err := h.writer.Write(append(data, '\n')); err != nil {
		h.server.logger.Error("Failed to write error response", "error", err)
		return err
	}

	return nil
}
