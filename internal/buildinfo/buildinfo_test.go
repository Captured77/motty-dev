package buildinfo

import (
	"strings"
	"testing"
)

func TestStringHasNamePrefix(t *testing.T) {
	got := String()
	if !strings.HasPrefix(got, Name+" ") {
		t.Fatalf("String() = %q, want prefix %q", got, Name+" ")
	}
}

func TestStringUsersVersion(t *testing.T) {
	old := Version
	Version = "v0.1.0-test"

	t.Cleanup(func() { Version = old })

	want := Name + " v0.1.0-test"
	if got := String(); got != want {
		t.Fatalf("String() = %q, want = %q", got, want)
	}
}
