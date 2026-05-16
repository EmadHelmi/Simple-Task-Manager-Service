package cmd

import "testing"

func TestRootCommandIncludesServe(t *testing.T) {
	root := newRootCommand()
	if root.Use != "todo-api" {
		t.Fatalf("root Use = %q", root.Use)
	}

	for _, command := range root.Commands() {
		if command.Use == "serve" {
			return
		}
	}
	t.Fatal("serve command was not registered")
}
