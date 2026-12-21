package theme

import "testing"

func TestFamiliesIntegrity(t *testing.T) {
	all := Families()
	if len(all) < 6 {
		t.Fatalf("expected at least 6 theme families, got %d", len(all))
	}
	seen := map[string]bool{}
	for _, f := range all {
		if f.ID == "" || f.Name == "" || f.NameEN == "" {
			t.Fatalf("family missing identity fields: %+v", f)
		}
		if seen[f.ID] {
			t.Fatalf("duplicate family ID: %s", f.ID)
		}
		seen[f.ID] = true
		if f.Light == nil || f.Dark == nil {
			t.Fatalf("family %s must provide both Light and Dark variants", f.ID)
		}
		if f.Light.Dark || f.Light.UI.Dark {
			t.Fatalf("family %s Light variant marked dark", f.ID)
		}
		if !f.Dark.Dark || !f.Dark.UI.Dark {
			t.Fatalf("family %s Dark variant not marked dark", f.ID)
		}
		if got := Resolve(f.ID, false); got.ID != f.ID || got.Dark {
			t.Fatalf("Resolve(%s, false) mismatch", f.ID)
		}
		if got := Resolve(f.ID, true); got.ID != f.ID || !got.Dark {
			t.Fatalf("Resolve(%s, true) mismatch", f.ID)
		}
	}
	// Legacy ID migration check.
	if FamilyByID("midnight-ink").ID != "graphite-ink" {
		t.Fatal("legacy midnight-ink migration failed")
	}
	if FamilyByID("nonexistent").ID != "kapok-paper" {
		t.Fatal("fallback family should be kapok-paper")
	}
}
