package feature_test

import (
	"testing"

	translations "app/lang"
)

func TestCatalogsHaveSameKeys(t *testing.T) {
	he, err := translations.Messages("he")
	if err != nil {
		t.Fatal(err)
	}
	en, err := translations.Messages("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]map[string]any{{he, en}, {en, he}} {
		for key := range pair[0] {
			if pair[1][key] == nil {
				t.Errorf("%q is missing from one language", key)
			}
		}
	}
}
