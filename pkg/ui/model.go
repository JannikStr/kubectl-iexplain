package ui

type UITree struct {
	Resource string
	Group    string
	Version  string
	UINode
}

type UINode struct {
	Description string
	SchemaType  string
	SchemaURL   string
	Properties  map[string]UINode
}

func CreateExampleUITree() *UITree {
	var result UITree

	props := make(map[string]UINode)
	props["kind"] = UINode{Description: "Kind of the resource"}
	props["apiVersion"] = UINode{Description: "API Version and group of the resource"}

	result = UITree{
		Resource: "Pod",
		Group:    "apps",
		Version:  "v1",
		UINode: UINode{
			Description: "A pod is a kubernetes resource",
			SchemaType:  "schema type",
			SchemaURL:   "https://path-to-schema.kubernetes.io",
			Properties:  props,
		},
	}

	return &result
}
