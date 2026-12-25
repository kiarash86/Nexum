package testkit_test

import (
	"testing"

	"github.com/kiarash86/Nexum/internal/testkit"
)

func TestClockAndAuthor(t *testing.T) {
	r := testkit.New(t)
	getenv := r.Env(nil, nil).Getenv
	check := func(key, want string) {
		t.Helper()
		if got := getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	check("MINIGIT_TIMESTAMP", "1700000000")
	check("MINIGIT_AUTHOR", "tester")
	r.Tick()
	r.SetAuthor("Ali")
	check("MINIGIT_TIMESTAMP", "1700000060")
	check("MINIGIT_AUTHOR", "Ali")
}
