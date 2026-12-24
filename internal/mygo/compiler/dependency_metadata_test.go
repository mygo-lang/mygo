package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func writeDependencyTestFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeDynamicBoxingTestModule(t *testing.T, dir string) {
	t.Helper()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "internal/backends/backends.mygo", `package backends

interface Backend[A]
  func Send(self: A, from: String) -> String
end

struct MemoryBackend
  Label: String
end

struct SendPulseBackend
  Label: String
end

struct DispatchBackend
  Label: String
end

impl MemoryBackend
  func New(label: String) -> MemoryBackend
    MemoryBackend { Label: label }
  end
end

impl SendPulseBackend
  func New(label: String) -> SendPulseBackend
    SendPulseBackend { Label: label }
  end
end

impl DispatchBackend
  func New(label: String) -> DispatchBackend
    DispatchBackend { Label: label }
  end
end

impl Backend[MemoryBackend]
  func Send(self: MemoryBackend, from: String) -> String
    self.Label + from
  end
end

impl Backend[SendPulseBackend]
  func Send(self: SendPulseBackend, from: String) -> String
    self.Label + from
  end
end

impl Backend[DispatchBackend]
  func Send(self: DispatchBackend, from: String) -> String
    self.Label + from
  end
end
`)
	writeDependencyTestFile(t, dir, "internal/listener/listener.mygo", `package listener

import backends "example.com/bootstrap-test/internal/backends"

func Run() -> String
  let memoryFwd = backends.MemoryBackend.New("a")
  let sendPulseFwd = backends.SendPulseBackend.New("c")
  let dispatchFwd = backends.DispatchBackend.New("e")
  let memory = if false then
    memoryFwd as backends.Backend
  else
    memoryFwd as backends.Backend
  end
  let sendPulse = if false then
    sendPulseFwd as backends.Backend
  else
    sendPulseFwd as backends.Backend
  end
  let dispatch = if false then
    dispatchFwd as backends.Backend
  else
    dispatchFwd as backends.Backend
  end
  memory.Send("b") + "|" + sendPulse.Send("d") + "|" + dispatch.Send("f")
end
`)
	writeDependencyTestFile(t, dir, "cmd/app/main.mygo", `package main

import listener "example.com/bootstrap-test/internal/listener"

func main() -> ()
  if listener.Run() != "ab|cd|ef" then
    Panic("unexpected dynamic dispatch")
  end
end
`)
}

func TestSyncBootstrapGeneratesWorkspaceDependenciesBeforeImporter(t *testing.T) {
	dir := t.TempDir()
	writeDynamicBoxingTestModule(t, dir)
	written, err := SyncBootstrap(dir)
	if err != nil {
		t.Fatalf("SyncBootstrap() error = %v", err)
	}
	if !sort.StringsAreSorted(written) {
		t.Fatalf("SyncBootstrap() written files are not sorted: %v", written)
	}
	seen := map[string]bool{}
	for _, path := range written {
		if seen[path] {
			t.Fatalf("SyncBootstrap() reported duplicate path %q", path)
		}
		seen[path] = true
	}
	for _, rel := range []string{
		"internal/backends/zz_backends.gen.go",
		"internal/listener/zz_listener.gen.go",
		"cmd/app/zz_main.gen.go",
	} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("dependency output %s was not generated: %v", rel, err)
		}
	}
	bin := filepath.Join(dir, "app-bin")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, "./cmd/app")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/app: %v\n%s", err, out)
	}
	run := exec.Command(bin)
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("generated app failed at runtime: %v\n%s", err, out)
	}
}

func TestSyncBootstrapSubdirectoryGeneratesWorkspaceDependencies(t *testing.T) {
	dir := t.TempDir()
	writeDynamicBoxingTestModule(t, dir)
	if _, err := SyncBootstrap(filepath.Join(dir, "cmd", "app")); err != nil {
		t.Fatalf("SyncBootstrap(cmd/app) error = %v", err)
	}
	for _, rel := range []string{
		"internal/backends/zz_backends.gen.go",
		"internal/listener/zz_listener.gen.go",
		"cmd/app/zz_main.gen.go",
	} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("dependency output %s was not generated: %v", rel, err)
		}
	}
	build := exec.Command("go", "build", "-buildvcs=false", "./cmd/app")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/app after subdirectory sync: %v\n%s", err, out)
	}
}

func TestSyncBootstrapCodegen3PackagesCrossPackageDynamicBoxing(t *testing.T) {
	dir := t.TempDir()
	writeDynamicBoxingTestModule(t, dir)
	t.Setenv("MYGO_CACHE", t.TempDir())
	files, err := SyncBootstrapWithOptions(dir, PipelineOptions{Codegen3: true, OptimizationLevel: 0})
	if err != nil {
		t.Fatalf("codegen3 sync error = %v", err)
	}
	listenerGo := readSyncedFile(t, files, "zz_listener.gen.go")
	backendsGo := readSyncedFile(t, files, "zz_backends.gen.go")
	synced := readSyncedFiles(t, files)
	if listenerGo == "" || backendsGo == "" {
		t.Fatal("codegen3 sync produced no listener or backends generated Go")
	}
	for _, want := range []string{
		"MygoDynamicBackendFromBackendsMemoryBackend(",
		"MygoDynamicBackendFromBackendsSendPulseBackend(",
		"MygoDynamicBackendFromBackendsDispatchBackend(",
		"MygoDynamicBackendCallSend(",
	} {
		if !strings.Contains(listenerGo, want) {
			t.Fatalf("codegen3 listener output missing %q:\n%s", want, listenerGo)
		}
	}
	for _, want := range []string{
		"func MygoIT7BackendFN13MemoryBackendGN13MemoryBackendEM4Send(",
		"func MygoIT7BackendFN16SendPulseBackendGN16SendPulseBackendEM4Send(",
		"func MygoIT7BackendFN15DispatchBackendGN15DispatchBackendEM4Send(",
		"func MygoDynamicAdapterMygoIT7BackendFN13MemoryBackendGN13MemoryBackendEIBackendMSend(",
		"func MygoDynamicAdapterMygoIT7BackendFN16SendPulseBackendGN16SendPulseBackendEIBackendMSend(",
		"func MygoDynamicAdapterMygoIT7BackendFN15DispatchBackendGN15DispatchBackendEIBackendMSend(",
	} {
		if !strings.Contains(backendsGo, want) {
			t.Fatalf("codegen3 backends output missing %q:\n%s", want, backendsGo)
		}
	}
	for _, want := range []string{
		"backends.MygoDynamicAdapterMygoIT7BackendFN13MemoryBackendGN13MemoryBackendEIBackendMSend",
		"backends.MygoDynamicAdapterMygoIT7BackendFN16SendPulseBackendGN16SendPulseBackendEIBackendMSend",
		"backends.MygoDynamicAdapterMygoIT7BackendFN15DispatchBackendGN15DispatchBackendEIBackendMSend",
	} {
		if !strings.Contains(synced, want) {
			t.Fatalf("codegen3 consumer output does not reference producer adapter %q", want)
		}
	}
	buildBin := filepath.Join(dir, "codegen3-app-bin")
	if err := BuildCodegen3(
		dir,
		PipelineOptions{Codegen3: true, OptimizationLevel: 0},
		false,
		[]string{"-o", buildBin, "./cmd/app"},
	); err != nil {
		t.Fatalf("codegen3 go build error = %v", err)
	}
	if out, err := exec.Command(buildBin).CombinedOutput(); err != nil {
		t.Fatalf("codegen3 generated app failed at runtime: %v\n%s", err, out)
	}
	// A changed importer re-infers against the cached provider package.
	mainPath := filepath.Join(dir, "cmd", "app", "main.mygo")
	mainSource, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainPath, append(mainSource, []byte("\nfunc extra() -> String\n  listener.Run()\nend\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncBootstrapWithOptions(dir, PipelineOptions{Codegen3: true, OptimizationLevel: 0}); err != nil {
		t.Fatalf("warm codegen3 sync error = %v", err)
	}
	warmBin := filepath.Join(dir, "codegen3-app-warm-bin")
	if err := BuildCodegen3(
		dir,
		PipelineOptions{Codegen3: true, OptimizationLevel: 0},
		false,
		[]string{"-o", warmBin, "./cmd/app"},
	); err != nil {
		t.Fatalf("warm codegen3 go build error = %v", err)
	}
	if out, err := exec.Command(warmBin).CombinedOutput(); err != nil {
		t.Fatalf("warm codegen3 generated app failed at runtime: %v\n%s", err, out)
	}
	if err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "zz_mygo_metadata.gen.go" {
			t.Fatalf("codegen3 sync wrote metadata beside sources: %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func readSyncedFile(t *testing.T, files []string, base string) string {
	t.Helper()
	for _, path := range files {
		if filepath.Base(path) == base {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
	}
	return ""
}

func readSyncedFiles(t *testing.T, files []string) string {
	t.Helper()
	var builder strings.Builder
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		builder.Write(data)
		builder.WriteString("\n")
	}
	return builder.String()
}

func TestSyncBootstrapMetadataOnlyDependencyKeepsImplMethods(t *testing.T) {
	dir := t.TempDir()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "dep/dep.mygo", `package dep

struct Widget
  Label: String
end

impl Widget
  func Make(label: String) -> Widget
    Widget { Label: label }
  end
end

interface Show[A]
  func Show(value: A) -> String
end

impl WidgetShow: Show[Widget]
  func Show(value: Widget) -> String
    value.Label
  end
end

func Find(flag: Bool) -> Option[Int]
  if flag then
    Some(1)
  else
    None
  end
end
`)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package app

import dep "example.com/bootstrap-test/dep"

func Run() -> Option[Int]
  let widget = dep.Widget.Make("ok")
  if widget.Show() != "ok" then
    Panic("unexpected impl dispatch")
  end
  dep.Find(true)
end
`)
	if _, err := SyncBootstrap(dir); err != nil {
		t.Fatalf("initial SyncBootstrap() error = %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "dep", "dep.mygo")); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncBootstrap(dir); err != nil {
		t.Fatalf("metadata-only SyncBootstrap() error = %v", err)
	}
	build := exec.Command("go", "build", "-buildvcs=false", "./...")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build with metadata-only dependency: %v\n%s", err, out)
	}
}

func readEmittedFile(t *testing.T, root, name string) string {
	t.Helper()
	var found string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == name {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			found = string(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestCodegen3WarmBuildPreservesCachedDependencyImpls(t *testing.T) {
	dir := t.TempDir()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "lib/lib.mygo", `package lib

struct Box
  Value: Int
end

func MakeBox(value: Int) -> Box
  Box { Value: value }
end
`)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package app

import lib "example.com/bootstrap-test/lib"

func Run() -> Int
  let parts = [1, 2]
  lib.MakeBox(7).Value + parts.Len()
end
`)
	options := PipelineOptions{Codegen3: true, OptimizationLevel: 0}
	t.Setenv("MYGO_CACHE", t.TempDir())
	if err := BuildCodegen3(dir, options, false, []string{"./app"}); err != nil {
		t.Fatalf("cold codegen3 build error = %v", err)
	}
	appendPath := filepath.Join(dir, "app", "app.mygo")
	data, err := os.ReadFile(appendPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := string(data) + "\nfunc Extra() -> Int\n  Run()\nend\n"
	if err := os.WriteFile(appendPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	// The importer changed while the lib and prelude cache entries stay warm.
	warmEmit := t.TempDir()
	warmOptions := options
	warmOptions.EmitDir = warmEmit
	if err := BuildCodegen3(dir, warmOptions, false, []string{"./app"}); err != nil {
		t.Fatalf("warm codegen3 build error = %v", err)
	}
	warmApp := readEmittedFile(t, warmEmit, "zz_app.gen.go")
	if warmApp == "" {
		t.Fatal("warm codegen3 build emitted no app file")
	}
	if !strings.Contains(warmApp, "MygoIT11IEnumerableFN16SliceIEnumerable") ||
		strings.Contains(warmApp, "SetIEnumerable") {
		t.Fatalf("warm codegen3 build resolved the wrong prelude impl:\n%s", warmApp)
	}
	// Compare against a fresh cache with the same final sources.
	t.Setenv("MYGO_CACHE", t.TempDir())
	coldEmit := t.TempDir()
	coldOptions := options
	coldOptions.EmitDir = coldEmit
	if err := BuildCodegen3(dir, coldOptions, false, []string{"./app"}); err != nil {
		t.Fatalf("cold parity codegen3 build error = %v", err)
	}
	coldApp := readEmittedFile(t, coldEmit, "zz_app.gen.go")
	if coldApp != warmApp {
		t.Fatalf("warm codegen3 output differs from cold output:\nwarm:\n%s\ncold:\n%s", warmApp, coldApp)
	}
	if err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "zz_mygo_metadata.gen.go" {
			t.Fatalf("codegen3 build wrote metadata beside sources: %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSyncBootstrapRejectsIncompatibleDependencyMetadata(t *testing.T) {
	dir := t.TempDir()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "dep/zz_mygo_metadata.gen.go", `// Code generated by MyGO; DO NOT EDIT.
// mygo:metadata-begin
// {"format":"mygo-package","schemaVersion":1,"compilerABI":"1","adapterABI":1,"package":{"name":"dep","importPath":"example.com/bootstrap-test/dep"},"generatedSources":[],"exports":{"types":[],"aliases":[],"functions":[],"interfaces":[]},"implementations":[]}
// mygo:metadata-end
package dep
`)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package app

import dep "example.com/bootstrap-test/dep"

func Run() -> Int
  let _ = dep
  1
end
`)
	_, err := SyncBootstrap(dir)
	if err == nil {
		t.Fatal("SyncBootstrap() accepted incompatible dependency metadata")
	}
	message := err.Error()
	if !strings.Contains(message, "example.com/bootstrap-test/dep") ||
		!strings.Contains(message, "schema version") {
		t.Fatalf("incompatible metadata diagnostic = %q", message)
	}
}

// A warm codegen3 build rebuilds a changed package against dependencies whose
// declarations come from cached package metadata. Those reconstructed sources
// must carry their package import path, otherwise prelude enum tag layouts are
// registered under an empty package and `switch` over Option/Result fails.
func TestCodegen3WarmBuildKeepsPreludeEnumTagLayoutsFromMetadata(t *testing.T) {
	dir := t.TempDir()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package app

func Describe(value: Option[Int]) -> String
  switch value
    case None => "none"
    case Some(_) => "some"
  end
end
`)
	t.Setenv("MYGO_CACHE", t.TempDir())
	options := PipelineOptions{Codegen3: true, OptimizationLevel: 0}
	if _, err := SyncBootstrapWithOptions(dir, options); err != nil {
		t.Fatalf("cold codegen3 sync error = %v", err)
	}
	appPath := filepath.Join(dir, "app", "app.mygo")
	data, err := os.ReadFile(appPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := string(data) + "\nfunc Extra() -> String\n  Describe(None)\nend\n"
	if err := os.WriteFile(appPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	// The importer changed while the prelude cache entry stays warm, so the
	// prelude declarations are rebuilt from metadata.
	if _, err := SyncBootstrapWithOptions(dir, options); err != nil {
		t.Fatalf("warm codegen3 sync error = %v", err)
	}
}
