package api

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	memory "k8s.io/client-go/discovery/cached"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
)

type APIRequest struct {
	RequestedKind schema.GroupVersionKind
	ElementPath string
	Client          *discovery.DiscoveryClient
	Expander          meta.RESTMapper
}

func NewAPIRequest(searchString string) APIRequest {
	dotIdx := strings.Index(searchString, ".")
	resource := searchString
	elementPath := ""

	if dotIdx > 0 {
		splittedResource := strings.SplitN(searchString, ".", 2)
		resource = splittedResource[0]
		elementPath = splittedResource[1]
	}

	configPath, err := getKubeConfigPath()
	if err != nil {
		panic(err)
	}

	config, err := clientcmd.BuildConfigFromFlags("", configPath)
	if err != nil {
		panic(err)
	}

	client, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		panic(err)
	}

	mapper := restmapper.NewDeferredDiscoveryRESTMapper(memory.NewMemCacheClient(client))

	expander := restmapper.NewShortcutExpander(mapper, client, nil)

	foundKind, err := expander.KindFor(schema.GroupVersionResource{
		Resource: resource,
	})

	if err != nil {
		panic(err)
	}

	return APIRequest{
		RequestedKind: foundKind,
		ElementPath: elementPath,
		Client: client,
		Expander: expander,
	}
}

func (req *APIRequest) getResourcePath() (string, bool) {
	resourcePath := fmt.Sprintf("api/%s", req.RequestedKind.Version)
	if req.RequestedKind.Group != "" {
		resourcePath = fmt.Sprintf("apis/%s", req.RequestedKind.GroupVersion().String())
	}

	return resourcePath, true
}
