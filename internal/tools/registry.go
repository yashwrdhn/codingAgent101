package tools 

import(
	"fmt"

	"harness/internal/types"
)

type Registry struct {
	tools map[string]Tool
}


func NewRegistry() *Registry {
	return &Registry{
		tools : make(map[string]Tool),
	}
}

func (r *Registry) Register(tool Tool) error {

	if tool == nil{
		return fmt.Errorf("invalide tool registration")
	}

	definition := tool.Definition()
	if definition.Name == "" {
		return fmt.Errorf("invalid tool registration")
	}
	if _, exists := r.tools[definition.Name]; exists {
		return fmt.Errorf("tool already registered")
	}

	r.tools[definition.Name] = tool
	return nil
}

func (r *Registry) Get(name string ) (Tool, error){

	if name == "" {
		return nil, fmt.Errorf("tool name is required ")
	}

	tool, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool with name %s not found in registry", name)
	}
	return tool, nil 
}

func (r *Registry) GetDefinitions() ([]types.ToolDefinition){

	toolDefinitions := make([]types.ToolDefinition,0, len(r.tools))
	for _, tool := range r.tools {
		toolDefinitions = append(toolDefinitions, tool.Definition())
	}
	return toolDefinitions
}
