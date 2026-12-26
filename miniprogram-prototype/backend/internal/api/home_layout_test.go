package api

import "testing"

func TestValidateHomeLayout(t *testing.T) {
	x := defaultHomeLayout()
	if msg := validateHomeLayout(x); msg != "" {
		t.Fatalf("default layout invalid: %s", msg)
	}
	x.Sections[0].Key = "unknown"
	if msg := validateHomeLayout(x); msg == "" {
		t.Fatal("unknown module accepted")
	}
	x = defaultHomeLayout()
	for i := range x.Sections {
		x.Sections[i].Enabled = false
	}
	if msg := validateHomeLayout(x); msg == "" {
		t.Fatal("empty homepage accepted")
	}
	x = defaultHomeLayout()
	x.Sections[1].Key = x.Sections[0].Key
	if msg := validateHomeLayout(x); msg == "" {
		t.Fatal("duplicate module accepted")
	}
}
