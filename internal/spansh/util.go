package spansh

import "fmt"

// findInMap finds a key in a map from a value, and panics if it cannot be found
func findInMap[K, V comparable](valueToFind V, sMap map[K]V) (key K, err error) {
	for k, v := range sMap {
		if v == valueToFind {
			return k, nil
		}
	}

	return key, fmt.Errorf("string `%v` cannot be parsed into type `%T`", valueToFind, key)
}
