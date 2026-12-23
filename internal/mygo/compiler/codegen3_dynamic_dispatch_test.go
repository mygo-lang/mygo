package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDynamicDispatchFixture(t *testing.T, dir string, unsupported bool) {
	t.Helper()
	bootstrapTestModule(t, dir)
	interfaceMethod := ""
	backendMethod := ""
	appCall := ""
	if unsupported {
		interfaceMethod = "  func Combine(other: A, value: A) -> String\n"
		backendMethod = "  func Combine(other: Widget, value: Widget) -> String\n    other.Name + value.Name\n  end\n"
		appCall = "  let _ = boxed.Combine(w, w)\n"
	}
	writeDependencyTestFile(t, dir, "contracts/contracts.mygo", `package contracts

interface Show[A]
  func Show(value: A) -> String
  func Echo[B](value: A, item: B) -> B
`+interfaceMethod+`end
`)
	writeDependencyTestFile(t, dir, "backend/backend.mygo", `package backend

import contracts "example.com/bootstrap-test/contracts"

struct Widget
  Name: String
end

impl WidgetShow: contracts.Show[Widget]
  func Show(value: Widget) -> String
    value.Name
  end
  func Echo[B](value: Widget, item: B) -> B
    item
  end
`+backendMethod+`end
`)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package main

import contracts "example.com/bootstrap-test/contracts"
import backend "example.com/bootstrap-test/backend"

func Run() -> String
  let w = backend.Widget { Name: "w" }
  let boxed = if true then
    w as contracts.Show
  else
    w as contracts.Show
  end
`+appCall+`  let echoed = boxed.Echo[Int](42)
  if echoed != 42 then
    Panic("echo")
  end
  boxed.Show()
end

func main() -> ()
  if Run() != "w" then
    Panic("bad")
  end
end
`)
	if !unsupported {
		writeDependencyTestFile(t, dir, "app/app_test.go", `package main

import "testing"

func TestRun(t *testing.T) {
	if got := Run(); got != "w" {
		t.Fatalf("Run() = %q, want w", got)
	}
}
`)
	}
}

func TestCodegen3CrossPackageDynamicDispatchMatchesCodegen2(t *testing.T) {
	codegen2Dir := t.TempDir()
	writeDynamicDispatchFixture(t, codegen2Dir, false)
	if _, err := SyncBootstrap(codegen2Dir); err != nil {
		t.Fatalf("codegen2 SyncBootstrap() error = %v", err)
	}
	codegen2App := readFileForTest(t, filepath.Join(codegen2Dir, "app", "zz_app.gen.go"))
	codegen2Dynamic := readFileForTest(t, filepath.Join(codegen2Dir, "app", "zz_mygo_dynamic.gen.go"))
	for _, want := range []string{
		"MygoDynamicShowFromBackendWidgetShow(w)",
		"MygoDynamicShowCallEcho[int](boxed, 42)",
		"MygoDynamicShowCallShow(boxed)",
	} {
		if !strings.Contains(codegen2App, want) {
			t.Fatalf("codegen2 app output missing %q:\n%s", want, codegen2App)
		}
	}
	for _, want := range []string{
		"type MygoDynamicShow = contracts.MygoDynamicShow",
		"func MygoDynamicShowFromBackendWidgetShow(payload backend.Widget) MygoDynamicShow",
		"contracts.NewMygoDynamicShow(payload,",
		"func MygoDynamicShowCallShow(value MygoDynamicShow) string",
		"func MygoDynamicShowCallEcho[B any](value MygoDynamicShow, item B) B",
	} {
		if !strings.Contains(codegen2Dynamic, want) {
			t.Fatalf("codegen2 dynamic API missing %q:\n%s", want, codegen2Dynamic)
		}
	}
	runGoTestFixture(t, codegen2Dir, "./...")

	codegen3Dir := t.TempDir()
	writeDynamicDispatchFixture(t, codegen3Dir, false)
	cache := t.TempDir()
	t.Setenv("MYGO_CACHE", cache)
	coldEmit := t.TempDir()
	options := PipelineOptions{Codegen3: true, EmitDir: coldEmit}
	if err := BuildCodegen3(codegen3Dir, options, true, []string{"./..."}); err != nil {
		t.Fatalf("cold codegen3 build/test error = %v", err)
	}
	coldApp := readEmittedFile(t, coldEmit, "zz_app.gen.go")
	coldDynamic := readEmittedFile(t, coldEmit, "zz_mygo_dynamic.gen.go")
	coldBackend := readEmittedFile(t, coldEmit, "zz_backend.gen.go")
	if coldApp == "" || coldDynamic == "" || coldBackend == "" {
		t.Fatalf("cold codegen3 build emitted incomplete files: app=%d dynamic=%d backend=%d", len(coldApp), len(coldDynamic), len(coldBackend))
	}
	for _, want := range []string{
		"MygoDynamicShowFromBackendWidgetShow(w)",
		"MygoDynamicShowCallEcho[int](boxed, 42)",
		"MygoDynamicShowCallShow(boxed)",
	} {
		if !strings.Contains(coldApp, want) {
			t.Fatalf("codegen3 app output missing %q:\n%s", want, coldApp)
		}
	}
	for _, want := range []string{
		"type MygoDynamicShow = contracts.MygoDynamicShow",
		"func MygoDynamicShowFromBackendWidgetShow(payload backend.Widget) MygoDynamicShow",
		"contracts.NewMygoDynamicShow(payload,",
		"func MygoDynamicShowCallShow(value MygoDynamicShow) string",
		"func MygoDynamicShowCallEcho[B any](value MygoDynamicShow, item B) B",
	} {
		if !strings.Contains(coldDynamic, want) {
			t.Fatalf("codegen3 dynamic API missing %q:\n%s", want, coldDynamic)
		}
	}
	if !strings.Contains(coldDynamic, "MygoDynamicAdapterMygoIT") && !strings.Contains(coldDynamic, "MygoDynamicAdapter") {
		t.Fatalf("codegen3 dynamic API missing producer adapter reference:\n%s", coldDynamic)
	}
	if !strings.Contains(coldBackend, "func MygoDynamicAdapter") ||
		!strings.Contains(coldBackend, "payload any") ||
		!strings.Contains(coldBackend, "func MygoDynamicAdapter") ||
		!strings.Contains(coldBackend, "[B any]") {
		t.Fatalf("codegen3 producer adapter output is incomplete:\n%s", coldBackend)
	}
	if strings.Contains(coldApp, "NewMygoDynamicShow(") {
		t.Fatalf("codegen3 app output contains an unqualified dynamic constructor:\n%s", coldApp)
	}
	buildEmit := t.TempDir()
	if err := BuildCodegen3(
		codegen3Dir,
		PipelineOptions{Codegen3: true, EmitDir: buildEmit},
		false,
		[]string{"-o", filepath.Join(buildEmit, "app-bin"), "./app"},
	); err != nil {
		t.Fatalf("codegen3 build mode error = %v", err)
	}

	warmEmit := t.TempDir()
	options.EmitDir = warmEmit
	if err := BuildCodegen3(codegen3Dir, options, true, []string{"./..."}); err != nil {
		t.Fatalf("warm codegen3 build/test error = %v", err)
	}
	if warmApp := readEmittedFile(t, warmEmit, "zz_app.gen.go"); warmApp != coldApp {
		t.Fatalf("warm codegen3 app output differs from cold:\nwarm:\n%s\ncold:\n%s", warmApp, coldApp)
	}
	if warmDynamic := readEmittedFile(t, warmEmit, "zz_mygo_dynamic.gen.go"); warmDynamic != coldDynamic {
		t.Fatalf("warm codegen3 dynamic API differs from cold:\nwarm:\n%s\ncold:\n%s", warmDynamic, coldDynamic)
	}

	backendPath := filepath.Join(codegen3Dir, "backend", "backend.mygo")
	backendSource := readFileForTest(t, backendPath)
	if err := os.WriteFile(backendPath, []byte(strings.Replace(backendSource, "impl WidgetShow:", "impl WidgetShow2:", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	changedEmit := t.TempDir()
	options.EmitDir = changedEmit
	if err := BuildCodegen3(codegen3Dir, options, true, []string{"./..."}); err != nil {
		t.Fatalf("dependency-changed codegen3 build/test error = %v", err)
	}
	changedDynamic := readEmittedFile(t, changedEmit, "zz_mygo_dynamic.gen.go")
	if !strings.Contains(changedDynamic, "MygoDynamicShowFromBackendWidgetShow2(") ||
		changedDynamic == coldDynamic {
		t.Fatalf("dependency metadata change did not invalidate consumer dynamic API:\n%s", changedDynamic)
	}
	if err := filepath.WalkDir(codegen3Dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && (entry.Name() == "zz_mygo_metadata.gen.go" || entry.Name() == "zz_mygo_dynamic.gen.go") {
			t.Fatalf("codegen3 build wrote generated support beside sources: %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDynamicDispatchUnsupportedMethodDiagnosticParity(t *testing.T) {
	want := "dynamic interface method Show.Combine is unavailable"
	codegen2Dir := t.TempDir()
	writeDynamicDispatchFixture(t, codegen2Dir, true)
	if _, err := SyncBootstrap(codegen2Dir); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("codegen2 unsupported dynamic method error = %v, want %q", err, want)
	}
	codegen3Dir := t.TempDir()
	writeDynamicDispatchFixture(t, codegen3Dir, true)
	t.Setenv("MYGO_CACHE", t.TempDir())
	if _, err := SyncBootstrapWithOptions(codegen3Dir, PipelineOptions{Codegen3: true}); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("codegen3 unsupported dynamic method error = %v, want %q", err, want)
	}
}

func readFileForTest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
