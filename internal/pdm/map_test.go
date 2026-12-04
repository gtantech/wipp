package pdm

import (
	"maps"
	"slices"
	"testing"
)

func TestKeysNotInMap(t *testing.T) {
	keysToCheck := []int{1, 2, 3, 4, 5}
	keysToCheckMap := make(map[int]struct{})
	for _, v := range keysToCheck {
		keysToCheckMap[v] = struct{}{}
	}

	keysStored := []int{1, 3, 4}
	keysStoredMap := make(map[int]struct{})
	for _, v := range keysStored {
		keysStoredMap[v] = struct{}{}
	}

	keysDiff := keysNotInMap(keysStoredMap, keysToCheckMap)

	if got, want := len(keysDiff), 2; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := slices.Contains(slices.Collect(maps.Keys(keysDiff)), 2), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	if got, want := slices.Contains(slices.Collect(maps.Keys(keysDiff)), 5), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
