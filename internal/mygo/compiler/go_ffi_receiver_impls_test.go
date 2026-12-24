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

type SendFunc = func(string) error
type SendNamedFunc func(string) error
type SendPairFunc func(string) (struct{}, error)

var registeredSend SendFunc
var registeredNamed SendNamedFunc
var registeredPair SendPairFunc

func DefaultCallback() func(string) error {
	return func(string) error { return nil }
}

func Register(send SendFunc) { registeredSend = send }
func Registered() SendFunc { return registeredSend }
func RegisterNamed(send SendNamedFunc) { registeredNamed = send }
func RegisteredNamed() SendNamedFunc { return registeredNamed }
func RegisterPair(send SendPairFunc) { registeredPair = send }
func RegisteredPair() SendPairFunc { return registeredPair }
func RegisterResult(send SendFunc) error { registeredSend = send; return nil }
func (h Hooks) RegisterMethod(send SendFunc) { registeredSend = send }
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

func RegisterHooks(good: Bool) -> ()
  if good then
    hooks.Register(hookOK)
    hooks.RegisterNamed(hookOK)
    hooks.RegisterPair(hookOK)
  else
    hooks.Register(hookErr)
    hooks.RegisterNamed(hookErr)
    hooks.RegisterPair(hookErr)
  end
end

func RegisterClosure(fail: Bool) -> ()
  if fail then
    hooks.Register(func(value: String) -> Result[(), Error]
      errors.New("closure failed")
    end)
  else
    hooks.Register(func(value: String) -> Result[(), Error]
      Ok(())
    end)
  end
end

func RegisterNativeHooks() -> ()
  hooks.Register(hooks.DefaultCallback())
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

	hooks "example.com/bootstrap-test/hooks"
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
	hooksValue := MakeHooks(true)
	if hooksValue.OnError("x") != nil || hooksValue.OnNative("x") != nil {
		t.Fatal("success hooks failed")
	}
	if pair, err := hooksValue.OnPair("x"); pair != struct{}{} || err != nil {
		t.Fatalf("struct-and-error hook = %#v, %v", pair, err)
	}
	badHooks := MakeHooks(false)
	if badHooks.OnError("x") == nil {
		t.Fatal("lone-error hook did not fail")
	}
	if _, err := badHooks.OnPair("x"); err == nil || err.Error() != "hook failed" {
		t.Fatalf("struct-and-error hook failure = %v", err)
	}

	RegisterHooks(true)
	if cb := hooks.Registered(); cb == nil || cb("x") != nil {
		t.Fatal("function argument success callback failed")
	}
	if cb := hooks.RegisteredNamed(); cb == nil || cb("x") != nil {
		t.Fatal("named function argument success callback failed")
	}
	if cb := hooks.RegisteredPair(); cb == nil {
		t.Fatal("pair function argument callback was not registered")
	} else if pair, err := cb("x"); pair != struct{}{} || err != nil {
		t.Fatalf("function argument pair success callback = %#v, %v", pair, err)
	}
	RegisterHooks(false)
	if cb := hooks.Registered(); cb == nil {
		t.Fatal("function argument failure callback was not registered")
	} else if err := cb("x"); err == nil || err.Error() != "hook failed" {
		t.Fatalf("function argument failure callback = %v, want hook failed", err)
	}
	if cb := hooks.RegisteredNamed(); cb == nil {
		t.Fatal("named function argument failure callback was not registered")
	} else if err := cb("x"); err == nil || err.Error() != "hook failed" {
		t.Fatalf("named function argument failure callback = %v, want hook failed", err)
	}
	if cb := hooks.RegisteredPair(); cb == nil {
		t.Fatal("pair function argument failure callback was not registered")
	} else if _, err := cb("x"); err == nil || err.Error() != "hook failed" {
		t.Fatalf("function argument pair failure callback = %v, want hook failed", err)
	}
	RegisterClosure(true)
	if cb := hooks.Registered(); cb == nil {
		t.Fatal("closure callback was not registered")
	} else if err := cb("x"); err == nil || err.Error() != "closure failed" {
		t.Fatalf("closure callback = %v, want closure failed", err)
	}
	RegisterClosure(false)
	if cb := hooks.Registered(); cb == nil || cb("x") != nil {
		t.Fatal("closure success callback failed")
	}
	RegisterNativeHooks()
	if cb := hooks.Registered(); cb == nil || cb("x") != nil {
		t.Fatal("native callback passthrough failed")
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
		"hooks.Register(func(__mygo_callback",
		"hooks.RegisterNamed(func(__mygo_callback",
		"hooks.RegisterPair(func(__mygo_callback",
		"hooks.Register(hooks.DefaultCallback())",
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

// codegen2 adapts callback arguments in ordinary Go FFI calls, while the
// Result-returning FFI boundary currently only reaches codegen3 with callback
// adaptation. Keep this codegen3-only check focused on that boundary.
func TestCodegen3AdaptsGoCallbackArgumentsInFFIResultCalls(t *testing.T) {
	dir := t.TempDir()
	writeGoFFIReceiverFixture(t, dir)
	writeDependencyTestFile(t, dir, "sample.mygo", `package sample

import hooks "go:example.com/bootstrap-test/hooks"
import errors "go:errors"

func resultHookOK(value: String) -> Result[(), Error]
  Ok(())
end

func resultHookErr(value: String) -> Result[(), Error]
  errors.New("result hook failed")
end

func methodHookErr(value: String) -> Result[(), Error]
  errors.New("method hook failed")
end

func RegisterResultHooks(good: Bool) -> Bool
  if good then
    switch hooks.RegisterResult(resultHookOK)
      case Ok(_) => true
      case Err(_) => false
    end
  else
    switch hooks.RegisterResult(resultHookErr)
      case Ok(_) => true
      case Err(_) => false
    end
  end
end

func RegisterMethodHook() -> ()
  let h = hooks.Hooks { OnError: methodHookErr, OnPair: methodHookErr, OnNative: methodHookErr }
  h.RegisterMethod(methodHookErr)
end
`)
	writeDependencyTestFile(t, dir, "sample_test.go", `package sample

import (
	"testing"

	hooks "example.com/bootstrap-test/hooks"
)

func TestFFIResultCallbacks(t *testing.T) {
	if !RegisterResultHooks(true) {
		t.Fatal("FFI Result function argument success call failed")
	}
	if cb := hooks.Registered(); cb == nil || cb("x") != nil {
		t.Fatal("FFI Result function argument success callback failed")
	}
	if !RegisterResultHooks(false) {
		t.Fatal("FFI Result function argument error call failed")
	}
	if cb := hooks.Registered(); cb == nil || cb("x") == nil {
		t.Fatal("FFI Result function argument error callback failed")
	}
	RegisterMethodHook()
	if cb := hooks.Registered(); cb == nil {
		t.Fatal("FFI method callback argument was not registered")
	} else if err := cb("x"); err == nil || err.Error() != "method hook failed" {
		t.Fatalf("FFI method callback argument = %v, want method hook failed", err)
	}
}
`)
	t.Setenv("MYGO_CACHE", t.TempDir())
	emit := t.TempDir()
	buildErr := BuildCodegen3(
		dir,
		PipelineOptions{Codegen3: true, EmitDir: emit},
		true,
		[]string{"./..."},
	)
	source := readEmittedFile(t, emit, "zz_sample.gen.go")
	if buildErr != nil {
		t.Fatalf("codegen3 build/test error = %v\n%s", buildErr, source)
	}
	for _, want := range []string{
		"hooks.RegisterResult(func(__mygo_callback",
		"h.RegisterMethod(func(__mygo_callback",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("codegen3 FFI Result callback argument adapter missing %q:\n%s", want, source)
		}
	}
}
