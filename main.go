package main

import (
	"context"
	"encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	ctx := context.Background()

	config, err := clientcmd.BuildConfigFromFlags(
		"",
		clientcmd.RecommendedHomeFile,
	)
	if err != nil {
		panic(err)
	}

	discoveryClient, err := discovery.NewDiscoveryClientForConfig(config)

	if err != nil {
		panic(err)
	}

	openAPIV3 := discoveryClient.OpenAPIV3WithContext(ctx)

	paths, err := openAPIV3.PathsWithContext(ctx)

	if err != nil {
		panic(err)
	}

	for groupVersion := range paths {
		fmt.Println(groupVersion)
	}

	podSchema, ok := paths["api/v1"]
	if !ok {
		panic("core/v1 schema not found")
	}

	raw, err := podSchema.SchemaWithContext(
		ctx,
		runtime.ContentTypeJSON,
	)

	if nil != err {
		panic(err)
	}

	var document map[string]any

	if err := json.Unmarshal(raw, &document); err != nil {
		panic(err)
	}

	fmt.Printf("%#v", document)

}
