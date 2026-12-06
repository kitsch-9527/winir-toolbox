package fs

import "testing"

type testMeta struct {
	name string
}

func (m testMeta) Format() string { return m.name }

func TestNewNode(t *testing.T) {
	n := NewNode(testMeta{name: "root"})
	if n == nil {
		t.Fatal("NewNode returned nil")
	}
	if n.Metadata.Format() != "root" {
		t.Errorf("Metadata = %q, want %q", n.Metadata.Format(), "root")
	}
	if n.Children == nil {
		t.Error("Children should not be nil")
	}
	if len(n.Children) != 0 {
		t.Errorf("Children = %d, want 0", len(n.Children))
	}
}

func TestAddChild(t *testing.T) {
	root := NewNode(testMeta{name: "root"})
	child := NewNode(testMeta{name: "child"})

	err := root.AddChild(child)
	if err != nil {
		t.Fatalf("AddChild failed: %v", err)
	}
	if len(root.Children) != 1 {
		t.Fatalf("Children = %d, want 1", len(root.Children))
	}
	if root.Children[0].Metadata.Format() != "child" {
		t.Errorf("Child metadata = %q, want %q", root.Children[0].Metadata.Format(), "child")
	}
}

func TestAddMultipleChildren(t *testing.T) {
	root := NewNode(testMeta{name: "root"})
	expected := 5
	for i := 0; i < expected; i++ {
		root.AddChild(NewNode(testMeta{name: "child"}))
	}
	if len(root.Children) != expected {
		t.Errorf("Children = %d, want %d", len(root.Children), expected)
	}
}

func TestNestedChildren(t *testing.T) {
	root := NewNode(testMeta{name: "root"})
	child := NewNode(testMeta{name: "child"})
	grandchild := NewNode(testMeta{name: "grandchild"})

	root.AddChild(child)
	child.AddChild(grandchild)

	if len(root.Children) != 1 {
		t.Fatalf("root.Children = %d, want 1", len(root.Children))
	}
	if len(root.Children[0].Children) != 1 {
		t.Fatalf("child.Children = %d, want 1", len(root.Children[0].Children))
	}
	if root.Children[0].Children[0].Metadata.Format() != "grandchild" {
		t.Errorf("grandchild metadata = %q, want %q",
			root.Children[0].Children[0].Metadata.Format(), "grandchild")
	}
}
