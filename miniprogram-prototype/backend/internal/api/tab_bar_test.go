package api

import "testing"

func TestValidateTabBar(t *testing.T) {
	x := defaultTabBar()
	if msg := validateTabBar(x); msg != "" {
		t.Fatalf("default config invalid: %s", msg)
	}
	x.Items[1].Enabled = false
	x.Items[2].Enabled = false
	x.Items[3].Enabled = false
	if msg := validateTabBar(x); msg == "" {
		t.Fatal("single visible item accepted")
	}
	x = defaultTabBar()
	x.Items[1].PagePath = "pages/unpacked/unpacked"
	if msg := validateTabBar(x); msg == "" {
		t.Fatal("unpacked page accepted")
	}
	x = defaultTabBar()
	x.Items[0].Enabled = false
	if msg := validateTabBar(x); msg == "" {
		t.Fatal("disabled home accepted")
	}
	x = defaultTabBar()
	x.SelectedColor = "red"
	if msg := validateTabBar(x); msg == "" {
		t.Fatal("invalid color accepted")
	}
}
