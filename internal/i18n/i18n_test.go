package i18n

import "testing"

func TestCatalogsHaveSameKeys(t *testing.T) {
	for a, ca := range catalogs {
		for b, cb := range catalogs {
			for k := range ca {
				if cb[k] == "" {
					t.Errorf("%q is in %s but not %s", k, a, b)
				}
			}
		}
	}
}
