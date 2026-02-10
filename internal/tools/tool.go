package tools

import (
	"io"
)

// Tool represents a conversion tool with a name and processing capability
type Tool interface {
	// Name returns the tool's identifier
	Name() string
	// Description returns a human-readable description
	Description() string
	// Process performs the tool's operation on input files and writes to output
	Process(files []io.Reader, output io.Writer) error
	// SupportedInputTypes returns the MIME types this tool accepts
	SupportedInputTypes() []string
	// OutputType returns the MIME type this tool produces
	OutputType() string
}

// ToolRegistry manages available tools
type ToolRegistry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry
func (r *ToolRegistry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get retrieves a tool by name
func (r *ToolRegistry) Get(name string) (Tool, bool) {
	tool, exists := r.tools[name]
	return tool, exists
}

// List returns all registered tools
func (r *ToolRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}
