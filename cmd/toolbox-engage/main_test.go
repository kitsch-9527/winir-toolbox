package main

import (
	"os"
	"testing"
)

// TestExecuteEngageSmoke verifies that the engage entry point runs without
// panicking. With no arguments the cobra root prints help and returns nil, so
// the test only checks that the entry does not panic. Help output is redirected
// to DevNull to keep the test log readable.
func TestExecuteEngageSmoke(t *testing.T) {
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	old := os.Stdout
	os.Stdout = devNull
	defer func() { os.Stdout = old }()

	executeEngage()
}
