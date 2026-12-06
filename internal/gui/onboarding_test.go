package gui

import "testing"

// TestOnboardingDismissedValue — парсинг флага «онбординг закрыт» (RD-ONB-01).
func TestOnboardingDismissedValue(t *testing.T) {
	cases := map[string]bool{
		"true":      true,
		"TRUE":      true,
		"  true  ":  true,
		"false":     false,
		"":          false,
		"1":         false,
		"неверно":   false,
	}
	for in, want := range cases {
		if got := onboardingDismissedValue(in); got != want {
			t.Errorf("onboardingDismissedValue(%q)=%v, want %v", in, got, want)
		}
	}
}