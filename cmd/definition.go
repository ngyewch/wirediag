package main

type Definition struct {
	Components     map[string]Component     `json:"components"`
	ComponentTypes map[string]ComponentType `json:"componentTypes"`
	Cables         map[string]Cable         `json:"cables"`
	Connections    []Connection             `json:"connections"`
	Layout         *Layout                  `json:"layout"`
}

func (definition Definition) ComponentType(id string) *ComponentType {
	componentType, ok := definition.ComponentTypes[id]
	if !ok {
		return nil
	}
	return &componentType
}

func (definition Definition) Component(id string) *Component {
	component, ok := definition.Components[id]
	if !ok {
		return nil
	}
	return &component
}

func (definition Definition) Cable(id string) *Cable {
	cable, ok := definition.Cables[id]
	if !ok {
		return nil
	}
	return &cable
}

type ComponentType struct {
	Summary      string   `json:"summary"`
	PortLabels   []string `json:"portLabels"`
	Manufacturer string   `json:"manufacturer"`
	Model        string   `json:"model"`
	PartNumber   string   `json:"partNumber"`
	Description  string   `json:"description"`
}

type Component struct {
	Type  string `json:"type"`
	Label string `json:"label"`
}

type Cable struct {
	Type         string `json:"type"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	PartNumber   string `json:"partNumber"`
	Description  string `json:"description"`
}

type Connection struct {
	Source *PortSpec `json:"source"`
	Target *PortSpec `json:"target"`
	Type   string    `json:"type"`
}

type PortSpec struct {
	ComponentID string `json:"componentId"`
	PortLabel   string `json:"portLabel"`
}

type Layout struct {
	Direction string     `json:"direction"`
	Grid      [][]string `json:"grid"`
}
