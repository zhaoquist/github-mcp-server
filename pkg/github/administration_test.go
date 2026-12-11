package github

import "testing"

func TestAdministrationPathSegments(t *testing.T) {
	for _, s := range []string{"jonoberg", "apple-notes-mcp", "nix-sync.yml", "123"} {
		if !adminPathSegment(s) {
			t.Errorf("rejected valid segment %q", s)
		}
	}
	for _, s := range []string{"", ".", "..", "a/b", "a?b", "a#b", "a%2fb", "https://example.com", "a\\b"} {
		if adminPathSegment(s) {
			t.Errorf("accepted unsafe segment %q", s)
		}
	}
}

func TestAdministrationInventory(t *testing.T) {
	names := map[string]bool{}
	for _, tool := range administrationTools() {
		if names[tool.Tool.Name] {
			t.Fatalf("duplicate tool %s", tool.Tool.Name)
		}
		names[tool.Tool.Name] = true
		if tool.Toolset.ID != "administration" || tool.Toolset.Default {
			t.Fatalf("administration must be opt-in")
		}
		if tool.Tool.Annotations == nil {
			t.Fatalf("missing annotations")
		}
	}
	if len(names) != 11 {
		t.Fatalf("expected 11 administration tools, got %d", len(names))
	}
}
