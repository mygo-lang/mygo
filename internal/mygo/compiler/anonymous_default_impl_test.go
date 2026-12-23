package compiler

import (
	"path/filepath"
	"strings"
	"testing"
)

const anonymousDefaultImplExpectation = "smtp:s:x|sendpulse:p:y|dispatch:d:z"

func writeAnonymousDefaultImplFixture(t *testing.T, dir string) {
	t.Helper()
	bootstrapTestModule(t, dir)
	writeDependencyTestFile(t, dir, "backends/backends.mygo", `package backends

interface Backend[A]
  func Send(self: A, from: String) -> String
end

struct SMTPBackend
  Label: String
end

struct SendPulseBackend
  Label: String
end

struct DispatchBackend
  Label: String
end

impl Backend[SMTPBackend]
  func Send(self: SMTPBackend, from: String) -> String
    "smtp:" + self.Label + ":" + from
  end
end

impl Backend[SendPulseBackend]
  func Send(self: SendPulseBackend, from: String) -> String
    "sendpulse:" + self.Label + ":" + from
  end
end

impl Backend[DispatchBackend]
  func Send(self: DispatchBackend, from: String) -> String
    "dispatch:" + self.Label + ":" + from
  end
end
`)
	writeDependencyTestFile(t, dir, "app/app.mygo", `package main

import backends "example.com/bootstrap-test/backends"

func Run() -> String
  let smtp = backends.SMTPBackend { Label: "s" }
  let sendpulse = backends.SendPulseBackend { Label: "p" }
  let dispatch = backends.DispatchBackend { Label: "d" }
  let one = if true then smtp as backends.Backend else smtp as backends.Backend end
  let two = if true then sendpulse as backends.Backend else sendpulse as backends.Backend end
  let three = if true then dispatch as backends.Backend else dispatch as backends.Backend end
  one.Send("x") + "|" + two.Send("y") + "|" + three.Send("z")
end

func main() -> ()
  if Run() != "smtp:s:x|sendpulse:p:y|dispatch:d:z" then
    Panic("unexpected dispatch result")
  end
end
`)
	writeDependencyTestFile(t, dir, "app/app_test.go", `package main

import "testing"

func TestRun(t *testing.T) {
	if got := Run(); got != "smtp:s:x|sendpulse:p:y|dispatch:d:z" {
		t.Fatalf("Run() = %q", got)
	}
}
`)
}

func TestAnonymousDefaultImplsParityAcrossBackends(t *testing.T) {
	t.Helper()
	codegen2Dir := t.TempDir()
	writeAnonymousDefaultImplFixture(t, codegen2Dir)
	if _, err := SyncBootstrap(codegen2Dir); err != nil {
		t.Fatalf("codegen2 SyncBootstrap() error = %v", err)
	}
	runGoTestFixture(t, codegen2Dir, "./...")
	codegen2Backends := readFileForTest(t, filepath.Join(codegen2Dir, "backends", "zz_backends.gen.go"))
	codegen2App := readFileForTest(t, filepath.Join(codegen2Dir, "app", "zz_app.gen.go"))
	codegen2Dynamic := readFileForTest(t, filepath.Join(codegen2Dir, "app", "zz_mygo_dynamic.gen.go"))

	codegen3Dir := t.TempDir()
	writeAnonymousDefaultImplFixture(t, codegen3Dir)
	t.Setenv("MYGO_CACHE", t.TempDir())
	emit := t.TempDir()
	if err := BuildCodegen3(
		codegen3Dir,
		PipelineOptions{Codegen3: true, EmitDir: emit},
		true,
		[]string{"./..."},
	); err != nil {
		t.Fatalf("codegen3 build/test error = %v", err)
	}
	codegen3Backends := readFileForTest(t, filepath.Join(emit, "backends", "zz_backends.gen.go"))
	codegen3App := readFileForTest(t, filepath.Join(emit, "app", "zz_app.gen.go"))
	codegen3Dynamic := readFileForTest(t, filepath.Join(emit, "app", "zz_mygo_dynamic.gen.go"))

	helperNames := []string{
		"func MygoIT7BackendFN11SMTPBackendGN11SMTPBackendEM4Send(",
		"func MygoIT7BackendFN16SendPulseBackendGN16SendPulseBackendEM4Send(",
		"func MygoIT7BackendFN15DispatchBackendGN15DispatchBackendEM4Send(",
		"func MygoDynamicAdapterMygoIT7BackendFN11SMTPBackendGN11SMTPBackendEIBackendMSend(",
		"func MygoDynamicAdapterMygoIT7BackendFN16SendPulseBackendGN16SendPulseBackendEIBackendMSend(",
		"func MygoDynamicAdapterMygoIT7BackendFN15DispatchBackendGN15DispatchBackendEIBackendMSend(",
	}
	dispatchNames := []string{
		"MygoDynamicBackendFromBackendsSMTPBackend(",
		"MygoDynamicBackendFromBackendsSendPulseBackend(",
		"MygoDynamicBackendFromBackendsDispatchBackend(",
		"MygoDynamicBackendCallSend(",
	}
	for _, want := range helperNames {
		if !strings.Contains(codegen2Backends, want) {
			t.Fatalf("codegen2 backend output missing %q:\n%s", want, codegen2Backends)
		}
		if !strings.Contains(codegen3Backends, want) {
			t.Fatalf("codegen3 backend output missing %q:\n%s", want, codegen3Backends)
		}
	}
	for _, want := range dispatchNames {
		if !strings.Contains(codegen2Dynamic, want) {
			t.Fatalf("codegen2 dynamic API missing %q:\n%s", want, codegen2Dynamic)
		}
		if !strings.Contains(codegen3Dynamic, want) {
			t.Fatalf("codegen3 dynamic API missing %q:\n%s", want, codegen3Dynamic)
		}
		if !strings.Contains(codegen2App, want) && strings.HasPrefix(want, "MygoDynamicBackendFrom") {
			t.Fatalf("codegen2 app output missing %q:\n%s", want, codegen2App)
		}
		if !strings.Contains(codegen3App, want) && strings.HasPrefix(want, "MygoDynamicBackendFrom") {
			t.Fatalf("codegen3 app output missing %q:\n%s", want, codegen3App)
		}
	}
	if strings.Contains(codegen3Backends, "MygoIN7BackendM4Send") {
		t.Fatalf("codegen3 backend output kept the colliding inherent-style helper name:\n%s", codegen3Backends)
	}
}
