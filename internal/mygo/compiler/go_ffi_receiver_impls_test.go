package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeGoFFIReceiverFixture(t *testing.T, dir string) {
	t.Helper()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "modes/modes.mygo", `package modes

enum Mode
  Fast
  Slow
end
`)
	writeDependencyTestFile(t, dir, "hooks/hooks.go", `package hooks

type Hooks struct {
	OnError  func(string) error
	OnPair   func(string) (struct{}, error)
	OnNative func(string) error
}

func DefaultCallback() func(string) error {
	return func(string) error { return nil }
}
`)
	writeDependencyTestFile(t, dir, "sample.mygo", `package sample

import http "go:net/http"
import hooks "go:example.com/bootstrap-test/hooks"
import modes "example.com/bootstrap-test/modes"
import errors "go:errors"
import time "go:time"

impl http.Client
  func New(timeout: time.Duration) -> http.Client
    http.Client {
      Timeout: timeout * time.Second,
      Jar: Zero(),
      CheckRedirect: Zero(),
      Transport: Zero(),
    }
  end
end

func MakeClient(seconds: Int) -> http.Client
  http.Client.New(seconds as time.Duration)
end

func allowRedirect(req: Ref[http.Request], via: Slice[Ref[http.Request]]) -> Result[(), Error]
  Ok(())
end

func denyRedirect(req: Ref[http.Request], via: Slice[Ref[http.Request]]) -> Result[(), Error]
  errors.New("redirect blocked")
end

func MakeClientWithRedirect(allowed: Bool) -> http.Client
  if allowed then
    http.Client { Timeout: Zero(), Jar: Zero(), CheckRedirect: allowRedirect, Transport: Zero() }
  else
    http.Client { Timeout: Zero(), Jar: Zero(), CheckRedirect: denyRedirect, Transport: Zero() }
  end
end

func hookOK(value: String) -> Result[(), Error]
  Ok(())
end

func hookErr(value: String) -> Result[(), Error]
  errors.New("hook failed")
end

func MakeHooks(good: Bool) -> hooks.Hooks
  if good then
    hooks.Hooks { OnError: hookOK, OnPair: hookOK, OnNative: hooks.DefaultCallback() }
  else
    hooks.Hooks { OnError: hookErr, OnPair: hookErr, OnNative: hooks.DefaultCallback() }
  end
end

func FastMode() -> modes.Mode
  modes.Mode.Fast
end
`)
	writeDependencyTestFile(t, dir, "sample_test.go", `package sample

import (
	"net/http"
	"testing"
	"time"
)

func TestGeneratedGoFFIReceiverAndCallbacks(t *testing.T) {
	client := MakeClient(2)
	if client.Timeout != 2*time.Second || client.CheckRedirect != nil {
		t.Fatalf("unexpected client: %+v", client)
	}
	good := MakeClientWithRedirect(true)
	if good.CheckRedirect == nil || good.CheckRedirect(&http.Request{}, nil) != nil {
		t.Fatal("success callback did not return nil")
	}
	bad := MakeClientWithRedirect(false)
	if err := bad.CheckRedirect(&http.Request{}, nil); err == nil || err.Error() != "redirect blocked" {
		t.Fatalf("error callback = %v, want redirect blocked", err)
	}
	hooks := MakeHooks(true)
	if hooks.OnError("x") != nil || hooks.OnNative("x") != nil {
		t.Fatal("success hooks failed")
	}
	if pair, err := hooks.OnPair("x"); pair != struct{}{} || err != nil {
		t.Fatalf("struct-and-error hook = %#v, %v", pair, err)
	}
	badHooks := MakeHooks(false)
	if badHooks.OnError("x") == nil {
		t.Fatal("lone-error hook did not fail")
	}
	if _, err := badHooks.OnPair("x"); err == nil || err.Error() != "hook failed" {
		t.Fatalf("struct-and-error hook failure = %v", err)
	}
	_ = FastMode()
}
`)
}

func removeGeneratedGoFiles(t *testing.T, root string) {
	t.Helper()
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if strings.HasPrefix(name, "zz_") && (strings.HasSuffix(name, ".gen.go") || strings.HasSuffix(name, ".gen_test.go")) {
			return os.Remove(path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func runGoTestFixture(t *testing.T, dir string, args ...string) {
	t.Helper()
	commandArgs := append([]string{"test", "-buildvcs=false"}, args...)
	cmd := exec.Command("go", commandArgs...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %v failed: %v\n%s", commandArgs, err, output)
	}
}

func assertFFIReceiverOutput(t *testing.T, source string, backend string) {
	t.Helper()
	for _, want := range []string{
		"MygoIN11http_ClientM3New(",
		"CheckRedirect: nil",
		"OnNative: hooks.DefaultCallback()",
		"modes.Mode__Fast",
		"func(__mygo_callback func(string) Result[struct{}, error]) func(string) error",
		"func(__mygo_callback func(string) Result[struct{}, error]) func(string) (struct{}, error)",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("%s generated Go missing %q:\n%s", backend, want, source)
		}
	}
	if strings.Contains(source, "http.Client__New__Ctor") {
		t.Fatalf("%s generated Go kept the enum-constructor rewrite for http.Client.New:\n%s", backend, source)
	}
}

func TestGoFFIReceiverImplAndCallbackFieldsBothBackends(t *testing.T) {
	dir := t.TempDir()
	writeGoFFIReceiverFixture(t, dir)
	if _, err := SyncBootstrap(dir); err != nil {
		t.Fatalf("codegen2 SyncBootstrap() error = %v", err)
	}
	codegen2Source, err := os.ReadFile(filepath.Join(dir, "zz_sample.gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	assertFFIReceiverOutput(t, string(codegen2Source), "codegen2")
	runGoTestFixture(t, dir, "./...")

	removeGeneratedGoFiles(t, dir)
	t.Setenv("MYGO_CACHE", t.TempDir())
	emit := t.TempDir()
	if err := BuildCodegen3(
		dir,
		PipelineOptions{Codegen3: true, EmitDir: emit},
		true,
		[]string{"./..."},
	); err != nil {
		t.Fatalf("codegen3 build/test error = %v", err)
	}
	codegen3Source := readEmittedFile(t, emit, "zz_sample.gen.go")
	if codegen3Source == "" {
		t.Fatal("codegen3 emitted no sample generated Go")
	}
	assertFFIReceiverOutput(t, codegen3Source, "codegen3")
}
