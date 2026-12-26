package api

import "testing"

func TestValidateLearningLayout(t *testing.T) {
	x := defaultLearningLayout()
	if msg := validateLearningLayout(x); msg != "" {
		t.Fatal(msg)
	}
	x.Sections[0], x.Sections[3] = x.Sections[3], x.Sections[0]
	x.Sections[1].Enabled = false
	if msg := validateLearningLayout(x); msg != "" {
		t.Fatal(msg)
	}
	x.Sections[1].Key = "unknown"
	if msg := validateLearningLayout(x); msg == "" {
		t.Fatal("accepted invalid key")
	}
	x = defaultLearningLayout()
	x.DailyTip = " "
	if msg := validateLearningLayout(x); msg == "" {
		t.Fatal("accepted blank daily tip")
	}
}
