//go:build !js

package savefile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveIsKeptReplacedAndRemoved(t *testing.T) {
	was, tmp := dir, filepath.Join(t.TempDir(), "not", "there")
	dir = func() (string, error) { return tmp, nil }
	defer func() { dir = was }()

	want := func(text string) {
		t.Helper()
		data, err := Load()
		if err != nil || string(data) != text || (data == nil) != (text == "") {
			t.Fatalf("the save is %q, %v, want %q", data, err, text)
		}
	}
	want("")
	err := Remove()
	if err != nil {
		t.Fatalf("no save cannot be removed: %v", err)
	}
	for _, text := range []string{"one", "two"} {
		err = Store([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		want(text)
	}
	// The history is apart from the save, and stays without it.
	err = StoreHistory([]byte("past"))
	if err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(tmp)
	if err != nil || len(left) != 2 {
		t.Errorf("%d files are left, %v", len(left), err)
	}
	err = Remove()
	if err != nil {
		t.Fatal(err)
	}
	want("")
	past, err := LoadHistory()
	if err != nil || string(past) != "past" {
		t.Errorf("the history is %q, %v", past, err)
	}
}
