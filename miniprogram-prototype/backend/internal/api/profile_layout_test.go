package api

import "testing"

func TestValidateProfileLayout(t *testing.T) {
	x := defaultProfileLayout()
	if msg := validateProfileLayout(x); msg != "" {
		t.Fatal(msg)
	}
	x.Sections[0], x.Sections[2] = x.Sections[2], x.Sections[0]
	x.QuickActions[0].Enabled = false
	x.MenuItems[1].Title = "偏好设置"
	x.MenuItems[1].LinkURL = "/pages/settings/settings"
	if msg := validateProfileLayout(x); msg != "" {
		t.Fatal(msg)
	}
	x.MenuItems[1].LinkURL = "https://example.com/help"
	if msg := validateProfileLayout(x); msg != "" {
		t.Fatal(msg)
	}
	for _, invalid := range []string{"javascript:alert(1)", "http://example.com", "https://name:pass@example.com", "/pages/unknown/unknown", " https://example.com"} {
		x.MenuItems[1].LinkURL = invalid
		if msg := validateProfileLayout(x); msg == "" {
			t.Fatalf("accepted invalid link %q", invalid)
		}
	}
	x.MenuItems[1].LinkURL = ""
	x.MenuItems[1].Key = "unknown"
	if msg := validateProfileLayout(x); msg == "" {
		t.Fatal("accepted unknown menu action")
	}
	x = defaultProfileLayout()
	x.Sections[0].Key = x.Sections[1].Key
	if msg := validateProfileLayout(x); msg == "" {
		t.Fatal("accepted duplicate section")
	}
}
