package board

import (
	"reflect"
	"strings"
	"testing"
)

// Every setting must be described, or clients cannot offer it.
func TestSettingSpecs(t *testing.T) {
	described := map[string]string{}
	for _, spec := range DefaultSettings().Specs() {
		described[spec.Key] = spec.Type
		if spec.Default == nil {
			t.Errorf("%s: no default", spec.Key)
		}
	}
	fields := reflect.TypeFor[Settings]()
	count := 0
	for i := range fields.NumField() {
		key, _, _ := strings.Cut(fields.Field(i).Tag.Get("json"), ",")
		if key == "rules" {
			continue
		}
		count++
		want := map[reflect.Kind]string{reflect.Int: "integer", reflect.Bool: "boolean"}[fields.Field(i).Type.Kind()]
		if described[key] != want {
			t.Errorf("%s: described as %q, want %q", key, described[key], want)
		}
	}
	if count != len(described) {
		t.Errorf("%d settings, %d specs", count, len(described))
	}
	if p := DefaultSettings().problems(); len(p) > 0 {
		t.Errorf("defaults are invalid: %v", p)
	}
}
