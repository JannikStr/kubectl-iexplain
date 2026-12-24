package ui

type uiTree struct {
	Resource string
	Group    string
	Version  string
	uiNode
}

type uiNode struct {
	Description string
	SchemaType  string
	SchemaURL   string
	Properties  map[string]uiNode
}

func (tree *uiTree) Size() int {
	return 2
}

func (node *uiNode) PropKeys() []string {
	result := make([]string, 0)
	for k,_ := range node.Properties {
		result = append(result, k)
	}
	return result
}

func CreateExampleUITree() *uiTree {
	var result uiTree

	props := make(map[string]uiNode)
	props["kind"] = uiNode{Description: "Kind of the resource"}
	props["apiVersion"] = uiNode{Description: "API Version and group of the resource"}

	result = uiTree{
		Resource: "Pod",
		Group:    "apps",
		Version:  "v1",
		uiNode: uiNode{
			Description: "A pod is a kubernetes resource",
			SchemaType:  "schema type",
			SchemaURL:   "https://path-to-schema.kubernetes.io",
			Properties:  props,
		},
	}

	return &result
}
