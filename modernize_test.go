package main

import (
	"bytes"
	"os"
	"testing"
)

func TestModernizeChecks(t *testing.T) {
	t.Chdir(t.TempDir())

	err := os.WriteFile("go.mod", []byte("module example.com/modernize\n\ngo 1.24\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	source := `package example

import "fmt"

func Render(files map[string][]byte, version string) {
	files["dist"] = []byte(fmt.Sprintf(` + "`<installer>\n%s\n</installer>`" + `, version))

	files["name"] = []byte(fmt.Sprint("version ", version))
	files["line"] = []byte(fmt.Sprintln(version))
}

func Remove(values []int, index int) []int {
	return append(values[:index], values[index+1:]...)
}
`

	err = os.WriteFile("example.go", []byte(source), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	output, code, err := executeLint(lintOptions{}, "json")
	if err != nil || code != 1 {
		t.Fatalf("default checks: exit %d, error %v, output: %s", code, err, output)
	}

	diagnostics, err := decodeDiagnostics(output)
	if err != nil {
		t.Fatal(err)
	}

	if len(diagnostics) != 3 {
		t.Fatalf("want three fmtappendf diagnostics, got %s", output)
	}

	for _, diagnostic := range diagnostics {
		if diagnostic.Code != "fmtappendf" {
			t.Errorf("unexpected default diagnostic: %+v", diagnostic)
		}
	}

	output, code, err = executeLint(lintOptions{Checks: "inherit,slicesdelete"}, "json")
	if err != nil || code != 1 {
		t.Fatalf("opt-in checks: exit %d, error %v, output: %s", code, err, output)
	}

	diagnostics, err = decodeDiagnostics(output)
	if err != nil {
		t.Fatal(err)
	}

	if len(diagnostics) != 4 || diagnostics[3].Code != "slicesdelete" {
		t.Fatalf("want slicesdelete alongside fmtappendf, got %s", output)
	}

	output, _, err = executeLint(lintOptions{}, "sarif")
	if err != nil {
		t.Fatal(err)
	}

	fixed, err := applySuggestedFixes(output)
	if err != nil || fixed != 3 {
		t.Fatalf("fixed %d, want 3, error %v", fixed, err)
	}

	updated, err := os.ReadFile("example.go")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Contains(updated, []byte("fmt.Appendf(nil, `<installer>\n%s\n</installer>`, version)")) {
		t.Errorf("missing multiline fmt.Appendf fix:\n%s", updated)
	}

	output, code, err = executeLint(lintOptions{}, "json")
	if err != nil || code != 0 {
		t.Fatalf("after fixes: exit %d, error %v, output: %s", code, err, output)
	}
}
