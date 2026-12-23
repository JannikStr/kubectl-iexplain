package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/kube-openapi/pkg/spec3"
	"k8s.io/kube-openapi/pkg/validation/spec"
)

func getKubeConfigPath() (string, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		home := os.Getenv("HOME")
		if home == "" {
			return "", fmt.Errorf("No HOME variable set")
		}
		kubeconfig = filepath.Join(home, ".kube", "config")
	}
	return kubeconfig, nil
}

func (req *APIRequest) GetResourceSchema() (*spec.Schema, error) {
	paths, err := req.Client.OpenAPIV3().Paths()
	if err != nil {
		return nil, err
	}

	resourcePath, ok := req.getResourcePath()
	if !ok {
		return nil, fmt.Errorf("Failed to create resource path")
	}

	groupVersion, ok := paths[resourcePath]
	if !ok {
		return nil, fmt.Errorf("Resource path not found")
	}

	raw, err := groupVersion.Schema(runtime.ContentTypeJSON)
	if err != nil {
		return nil, err
	}

	var result spec3.OpenAPI
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}

	for _, s := range result.Components.Schemas {
		raw, ok := s.Extensions["x-kubernetes-group-version-kind"]
		if !ok {
			continue
		}

		list, _ := raw.([]interface{})
		for _, item := range list {
			m, _ := item.(map[string]interface{})
			if m["group"] == req.RequestedKind.Group && m["version"] == req.RequestedKind.Version && m["kind"] == req.RequestedKind.Kind {
				return s, nil
			}
		}
	}

	return nil, fmt.Errorf("Resource Schema not found for kind %s.\n", req.RequestedKind.Kind)
}
