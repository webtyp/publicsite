package tests

import (
	"os"
	"testing"

	"webtyp.com/crud"
	filesmem "webtyp.com/files/mem"
)

// TestMain gives the photo entity a file store, as the app sets one from FILES_LOCATION.
func TestMain(m *testing.M) {
	crud.SetDefaultFiles(filesmem.New())
	os.Exit(m.Run())
}
