package pdm

// returns the keys in m2 that do not exist in m1
func keysNotInMap[K comparable, V any](m1 map[K]V, m2 map[K]V) []K {
	k := []K{}
	for key := range m2 {
		if _, ok := m1[key]; !ok {
			k = append(k, key)
		}
	}
	return k
}
