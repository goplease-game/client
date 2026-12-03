package asset

import (
	"io/fs"
	"log"
	"path"
	"slices"
	"strings"
	"sync"
)

// portraitDir holds the unit portraits: units/<key>.png.
const portraitDir = "units"

// portraitExt is the file extension of a portrait.
const portraitExt = ".png"

var portraits = sync.OnceValue(func() []string {
	entries, err := fs.ReadDir(dataFS, path.Join(dataDir, portraitDir))
	if err != nil {
		log.Printf("failed to list portraits: %s\n", err)
		return nil
	}

	keys := make([]string, 0, len(entries))
	for _, e := range entries {
		if name := e.Name(); !e.IsDir() && strings.HasSuffix(name, portraitExt) {
			keys = append(keys, strings.TrimSuffix(name, portraitExt))
		}
	}
	slices.Sort(keys)

	return keys
})

// Portraits returns the key of every unit portrait in the assets, sorted:
// each file units/<key>.png is one. Adding a file adds a portrait.
func Portraits() []string {
	return slices.Clone(portraits())
}

// HasPortrait reports whether the assets have the portrait key.
func HasPortrait(key string) bool {
	_, ok := slices.BinarySearch(portraits(), key)
	return ok
}

// PortraitPath returns the asset path of portrait key.
func PortraitPath(key string) string {
	return path.Join(portraitDir, key+portraitExt)
}
