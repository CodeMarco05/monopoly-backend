package server

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// TestEndpointsDocumented keeps ENDPOINTS.md in step with the routes.
func TestEndpointsDocumented(t *testing.T) {
	find := func(file, pattern string) []string {
		t.Helper()
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var found []string
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(string(raw), -1) {
			found = append(found, m[1])
		}
		slices.Sort(found)
		return found
	}
	const route = `"((?:GET|POST|PUT|PATCH|DELETE) /[^"]*)"`
	routes := find("routes.go", route)
	// The bots bring their own, as long as they are installed.
	if _, err := os.Stat("../bot/http.go"); err == nil {
		routes = append(routes, find("../bot/http.go", route)...)
		slices.Sort(routes)
	}
	documented := find("../../ENDPOINTS.md", "(?m)^### `([A-Z]+ /[^`?]*)")

	if !slices.Equal(routes, documented) {
		t.Errorf("ENDPOINTS.md differs from routes.go\nroutes:     %q\ndocumented: %q", routes, documented)
	}
}
