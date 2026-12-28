package tree_sitter_gstlaunch_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_gstlaunch "github.com/tree-sitter-grammars/tree-sitter-gstlaunch/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_gstlaunch.Language())
	if language == nil {
		t.Errorf("Error loading GstParse grammar")
	}
}
