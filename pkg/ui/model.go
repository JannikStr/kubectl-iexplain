package ui

import (
	"slices"

	"charm.land/lipgloss/v2"
	lgTree "charm.land/lipgloss/v2/tree"
)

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

func (tree *uiTree) buildUITree() *lgTree.Tree {
	return lgTree.
		Root(tree.Resource).
		Child(tree.buildNode()).
		RootStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("35")))

}
func (node *uiNode) PropKeys(sort bool) []string {
	result := make([]string, 0, len(node.Properties))
	for k := range node.Properties {
		result = append(result, k)
	}
	if sort {
		slices.Sort(result)
	}
	return result
}

func (node *uiNode) buildNode() *lgTree.Tree {
	root := lgTree.New()

	for _, key := range node.PropKeys(true) {
		root = root.Child(key)
	}

	return root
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
