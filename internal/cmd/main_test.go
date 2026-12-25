package cmd

import (
	"os"
	"testing"

	"github.com/zalando/go-keyring"
)

// TestMain keeps the whole package away from the real ~/.arara and OS keyring.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "arara-cmd-test")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("HOME", home)
	_ = os.Setenv("USERPROFILE", home)
	keyring.MockInit()

	code := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(code)
}
