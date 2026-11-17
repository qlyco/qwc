package main

import "fmt"

type HelloPlugin struct{}

func (*HelloPlugin) PluginAuthor() string {
	return "example"
}

func (*HelloPlugin) PluginName() string {
	return "hello"
}

func (*HelloPlugin) Hello(names ...string) string {
	name := "World"

	if len(names) > 0 && names[0] != "" {
		name = names[0]
	}

	return fmt.Sprintf("Hello, %s!", name)
}
