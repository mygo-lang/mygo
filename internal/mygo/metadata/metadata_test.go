package metadata

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mygo-lang/mygo/internal/mygo/abi"
	"github.com/mygo-lang/mygo/internal/mygo/ast2"
)

func TestRenderAndExtractSource(t *testing.T) {
	input := PackageMetadata{
		Package: PackageIdentity{ImportPath: "example.test/project/backend"},
		Exports: Exports{Functions: []FunctionExport{{Name: "Run"}}},
	}
	source, err := RenderSource("backend", input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), MetadataFileName, source, parser.AllErrors); err != nil {
		t.Fatalf("rendered metadata source is not valid Go: %v\n%s", err, source)
	}
	got, err := ExtractSource(MetadataFileName, source)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("ExtractSource() returned no metadata")
	}
	if got.Package.ImportPath != input.Package.ImportPath || got.Package.Name != "backend" {
		t.Fatalf("package identity = %+v", got.Package)
	}
	if got.SchemaVersion != SchemaVersion || got.AdapterABI != AdapterABI {
		t.Fatalf("version fields = schema %d, adapter %d", got.SchemaVersion, got.AdapterABI)
	}
	second, err := RenderSource("backend", input)
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != string(second) {
		t.Fatal("metadata serialization is not deterministic")
	}
}

func TestExportedDeclsReconstructsImplicitPreludeType(t *testing.T) {
	value := &PackageMetadata{
		Package: PackageIdentity{Name: "api", ImportPath: "example.com/api"},
		Exports: Exports{Types: []TypeExport{{Name: "Record", Kind: "struct", Fields: []Field{{
			Name: "Value", Type: Type{Kind: "named", Package: "github.com/mygo-lang/mygo/prelude", Name: "Option", Arguments: []Type{{Kind: "builtin", Name: "int"}}},
		}}}}},
	}
	decls, err := value.ExportedDecls()
	if err != nil {
		t.Fatal(err)
	}
	fields := ast2.DeclStructFields(decls[0])
	if len(fields) != 1 || !ast2.TypeIsNamed(fields[0].Type) || ast2.TypeNamedName(fields[0].Type) != "Option" || len(ast2.TypeNamedArgs(fields[0].Type)) != 1 {
		t.Fatalf("implicit prelude type = %#v", fields)
	}
}

func TestExportedDeclsReconstructsSignaturesAndPackageAliases(t *testing.T) {
	value := &PackageMetadata{
		Package: PackageIdentity{Name: "api", ImportPath: "example.com/project/api"},
		Imports: []PackageImport{{Alias: "clock", Path: "time", Go: true}},
		Exports: Exports{
			Types:   []TypeExport{{Name: "Record", Kind: "struct", Fields: []Field{{Name: "At", Type: Type{Kind: "named", Package: "time", Name: "Time"}}}}},
			Aliases: []AliasExport{{Name: "RecordAlias", Target: Type{Kind: "named", Package: "example.com/project/api", Name: "Record"}}},
			Functions: []FunctionExport{{
				Name: "Wrap", TypeParams: []TypeParam{{Name: "A", Scope: "func:Wrap", Index: 0}},
				Parameters: []Field{{Name: "value", Type: Type{Kind: "typeParam", Name: "A", Scope: "func:Wrap", Index: 0}}},
				Results:    []Type{{Kind: "named", Package: "example.com/project/api", Name: "Record"}},
			}},
			Interfaces: []InterfaceExport{
				{Name: "Show", TypeParams: []TypeParam{{Name: "A", Scope: "interface:Show", Index: 0}}, Methods: []Method{{Name: "Text", Parameters: []Field{{Name: "value", Type: Type{Kind: "typeParam", Name: "A", Scope: "interface:Show", Index: 0}}}, Results: []Type{{Kind: "builtin", Name: "string"}}}}},
				{Name: "Foldable", TypeParams: []TypeParam{{Name: "C[A]", Scope: "interface:Foldable", Index: 0}, {Name: "A", Scope: "interface:Foldable", Index: 1}}, Methods: []Method{{Name: "Fold", Parameters: []Field{{Name: "value", Type: Type{Kind: "applied", Name: "C", Scope: "interface:Foldable", Index: 0, Arguments: []Type{{Kind: "typeParam", Name: "A", Scope: "interface:Foldable", Index: 1}}}}}, Results: []Type{{Kind: "typeParam", Name: "A", Scope: "interface:Foldable", Index: 1}}}}},
			},
		},
	}
	decls, err := value.ExportedDecls()
	if err != nil {
		t.Fatal(err)
	}
	if len(decls) != 6 {
		t.Fatalf("reconstructed %d declarations, want import and five exports: %#v", len(decls), decls)
	}
	if !ast2.DeclIsImport(decls[0]) || ast2.DeclImportAlias(decls[0]) != "clock" || ast2.DeclImportPath(decls[0]) != "go:time" {
		t.Fatalf("reconstructed import = %#v", decls[0])
	}
	var record ast2.Decl
	for _, decl := range decls {
		if ast2.DeclIsStruct(decl) {
			record = decl
		}
	}
	fields := ast2.DeclStructFields(record)
	if ast2.DeclStructName(record) != "Record" || len(fields) != 1 {
		t.Fatalf("reconstructed record = %#v", record)
	}
	if typ := fields[0].Type; !ast2.TypeIsNamed(typ) || ast2.TypeNamedName(typ) != "clock.Time" {
		t.Fatalf("qualified field type = %#v", fields[0].Type)
	}
	for _, decl := range decls {
		if ast2.DeclIsInterface(decl) && ast2.DeclInterfaceName(decl) == "Foldable" {
			typeParams := ast2.DeclInterfaceParams(decl)
			if len(typeParams) != 2 || typeParams[0] != "C[A]" {
				t.Fatalf("higher-kinded type parameters = %v", typeParams)
			}
			applied := ast2.DeclInterfaceMethods(decl)[0].Params[0].Type
			if !ast2.TypeIsNamed(applied) || ast2.TypeNamedName(applied) != "C" || len(ast2.TypeNamedArgs(applied)) != 1 {
				t.Fatalf("higher-kinded application = %#v", applied)
			}
			return
		}
	}
	t.Fatal("reconstructed declarations omit Foldable interface")
}

func TestStableImplementationID(t *testing.T) {
	identity := ImplementationIdentity{
		Package:   "example.com/app/backend",
		Interface: TypeclassID{Package: "example.com/app/contracts", Name: "Show", Arguments: []Type{{Kind: "typeParam", Name: "A", Scope: "interface", Index: 0}}},
		Target:    Type{Kind: "named", Package: "example.com/app/backend", Name: "Widget"},
	}
	first, err := StableImplementationID(identity)
	if err != nil {
		t.Fatal(err)
	}
	second, err := StableImplementationID(identity)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || !strings.HasPrefix(first, "sha256:") {
		t.Fatalf("IDs = %q and %q, want equal sha256 identities", first, second)
	}
	identity.Name = "custom"
	third, err := StableImplementationID(identity)
	if err != nil {
		t.Fatal(err)
	}
	if third == first {
		t.Fatalf("named implementation ID = %q, want identity to include implementation name", third)
	}
}

func TestLookupDynamicImplementationIDRequiresExactSelectedRecord(t *testing.T) {
	implementation := Implementation{
		ID: "sha256:chosen", Interface: TypeclassID{Package: "example.com/contracts", Name: "Show"},
		Target: Type{Kind: "named", Package: "example.com/domain", Name: "Widget"},
	}
	data, err := json.Marshal(PackageMetadata{
		Format: FormatName, SchemaVersion: SchemaVersion, CompilerABI: CompilerABI, AdapterABI: AdapterABI,
		Package:         PackageIdentity{Name: "backend", ImportPath: "example.com/backend"},
		Implementations: []Implementation{implementation},
	})
	if err != nil {
		t.Fatal(err)
	}
	id, err := LookupDynamicImplementationID(string(data), "example.com/backend", "example.com/domain", "example.com/contracts", "Show", "Widget")
	if err != nil || id != implementation.ID {
		t.Fatalf("lookup = %q, %v; want %q", id, err, implementation.ID)
	}
	if id, err := LookupDynamicImplementationID(string(data), "example.com/backend", "example.com/domain", "", "Show", "Widget"); err != nil || id != implementation.ID {
		t.Fatalf("lookup with inferred interface package = %q, %v; want %q", id, err, implementation.ID)
	}
	if _, err := LookupDynamicImplementationID(string(data), "example.com/backend", "example.com/domain", "example.com/contracts", "Fold", "Widget"); err == nil {
		t.Fatal("lookup for a different interface unexpectedly succeeded")
	}
	var incompatible PackageMetadata
	if err := json.Unmarshal(data, &incompatible); err != nil {
		t.Fatal(err)
	}
	incompatible.AdapterABI++
	data, err = json.Marshal(incompatible)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LookupDynamicImplementationID(string(data), "example.com/backend", "example.com/domain", "example.com/contracts", "Show", "Widget"); err == nil || !strings.Contains(err.Error(), "adapter ABI") {
		t.Fatalf("lookup with incompatible adapter ABI error = %v", err)
	}
}

func TestCanonicalTypeJSONRoundTripsAndRejectsAbsolutePackagePaths(t *testing.T) {
	typ := Type{
		Kind: "named", Package: "example.com/app/model", Name: "Box",
		Arguments: []Type{{Kind: "typeParam", Name: "A", Scope: "type", Index: 0}},
	}
	encoded, err := CanonicalTypeJSON(typ)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Type
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	second, err := CanonicalTypeJSON(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != string(second) {
		t.Fatalf("canonical type JSON changed after round trip: %s != %s", encoded, second)
	}
	if strings.Contains(string(encoded), "/mnt/") || strings.Contains(string(encoded), `C:\\`) {
		t.Fatalf("canonical type JSON contains a machine-local path: %s", encoded)
	}
	typ.Package = "/workspace/model"
	if _, err := CanonicalTypeJSON(typ); err == nil {
		t.Fatal("CanonicalTypeJSON accepted an absolute package path")
	}
}

func TestWriteSourceAtomic(t *testing.T) {
	dir := t.TempDir()
	want := []byte("package sample\n")
	path, err := WriteSourceAtomic(dir, want)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != MetadataFileName {
		t.Fatalf("WriteSourceAtomic() path = %q", path)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("file content = %q, want %q", got, want)
	}
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteSourceAtomic(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("replaced file content = %q, want %q", got, want)
	}
}

func TestExtractSourceRejectsMalformedAndDuplicateBlocks(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "missing end marker",
			src:  "// mygo:metadata-begin\n// {}\npackage sample\n",
		},
		{
			name: "malformed json",
			src:  "// mygo:metadata-begin\n// {\n// mygo:metadata-end\npackage sample\n",
		},
		{
			name: "multiple blocks",
			src: "// mygo:metadata-begin\n// {}\n// mygo:metadata-end\n" +
				"// mygo:metadata-begin\n// {}\n// mygo:metadata-end\npackage sample\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ExtractSource("sample.gen.go", []byte(tc.src)); err == nil {
				t.Fatal("ExtractSource() succeeded, want error")
			}
		})
	}
}

func TestExtractSourceRejectsIncompatibleMetadata(t *testing.T) {
	value := PackageMetadata{Package: PackageIdentity{ImportPath: "example.test/sample"}}
	source, err := RenderSource("sample", value)
	if err != nil {
		t.Fatal(err)
	}
	wrongABI := strings.Replace(string(source), `"adapterABI":1`, `"adapterABI":9`, 1)
	if _, err := ExtractSource("sample.gen.go", []byte(wrongABI)); err == nil || !strings.Contains(err.Error(), "adapter ABI") {
		t.Fatalf("ExtractSource() error = %v, want adapter ABI error", err)
	}
}

func TestReadDirAndVerifyGeneratedSources(t *testing.T) {
	dir := t.TempDir()
	generated := []byte("package sample\n\nvar Value = 42\n")
	if err := os.WriteFile(filepath.Join(dir, "sample.gen.go"), generated, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(generated)
	value := PackageMetadata{
		Package:         PackageIdentity{ImportPath: "example.test/sample"},
		GeneratedSource: []GeneratedSource{{Path: "sample.gen.go", SHA256: hex.EncodeToString(sum[:])}},
	}
	metadataSource, err := RenderSource("sample", value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, MetadataFileName), metadataSource, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("ReadDir() returned no metadata")
	}
	if err := got.VerifyGeneratedSources(dir); err != nil {
		t.Fatalf("VerifyGeneratedSources() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sample.gen.go"), []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := got.VerifyGeneratedSources(dir); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("VerifyGeneratedSources() error = %v, want digest mismatch", err)
	}
	if _, err := ReadDir(dir); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("ReadDir() error = %v, want stale generated source error", err)
	}
}

func TestReadDirRejectsMultipleMetadataFiles(t *testing.T) {
	dir := t.TempDir()
	for _, filename := range []string{"a.gen.go", "b.gen.go"} {
		source, err := RenderSource("sample", PackageMetadata{Package: PackageIdentity{ImportPath: "example.test/sample"}})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filename), source, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ReadDir(dir); err == nil || !strings.Contains(err.Error(), "multiple package metadata") {
		t.Fatalf("ReadDir() error = %v, want duplicate package metadata error", err)
	}
}

func TestVerifyGeneratedSourcesRejectsEscapingPath(t *testing.T) {
	value := PackageMetadata{GeneratedSource: []GeneratedSource{{Path: "../outside.go", SHA256: "unused"}}}
	if err := value.VerifyGeneratedSources(t.TempDir()); err == nil {
		t.Fatal("VerifyGeneratedSources() succeeded with escaping path")
	}
}

func TestTypeExprReconstructsReservedChannelTypes(t *testing.T) {
	ctx := astContext{packagePath: "example.com/project", aliases: map[string]string{"example.com/concurrency": "concurrency"}}
	for _, name := range []string{"Chan", "SendChan", "RecvChan"} {
		expr, err := ctx.typeExpr(Type{Kind: "named", Name: name, Package: "example.com/concurrency", Arguments: []Type{{Kind: "builtin", Name: "string"}}})
		if err != nil {
			t.Fatalf("typeExpr(%s) failed: %v", name, err)
		}
		if !ast2.TypeIsNamed(expr) {
			t.Fatalf("typeExpr(%s) = %T, want named type", name, expr)
		}
		if ast2.TypeNamedName(expr) != name {
			t.Fatalf("typeExpr(%s) = %q, want an unqualified channel name", name, ast2.TypeNamedName(expr))
		}
		if len(ast2.TypeNamedArgs(expr)) != 1 {
			t.Fatalf("typeExpr(%s) carries %d arguments, want 1", name, len(ast2.TypeNamedArgs(expr)))
		}
	}
}

func TestExportedDeclsReconstructsImplsAndPreludeTypes(t *testing.T) {
	configTypeParam := TypeParam{Name: "T", Scope: "impl:example.com/project/dep:1", Index: 0}
	tParam := Type{Kind: "typeParam", Name: "T", Scope: configTypeParam.Scope, Index: 0}
	value := &PackageMetadata{
		Package: PackageIdentity{Name: "dep", ImportPath: "example.com/project/dep"},
		Impls: []ImplExport{
			{
				Target: Type{Kind: "named", Package: "example.com/project/dep", Name: "Widget"},
				Methods: []Method{{
					Name:       "Make",
					Parameters: []Field{{Name: "label", Type: Type{Kind: "builtin", Name: "string"}}},
					Results:    []Type{{Kind: "named", Package: "example.com/project/dep", Name: "Widget"}},
				}},
			},
			{
				TypeParams: []TypeParam{configTypeParam},
				Target:     Type{Kind: "named", Package: "example.com/project/dep", Name: "Bag", Arguments: []Type{tParam}},
				Interface: &Type{
					Kind:      "named",
					Package:   "example.com/project/dep",
					Name:      "Show",
					Arguments: []Type{{Kind: "set", Element: &tParam}},
				},
				Methods: []Method{{
					Name: "Show",
					Parameters: []Field{{
						Name: "value",
						Type: Type{Kind: "named", Package: "example.com/project/dep", Name: "Bag", Arguments: []Type{tParam}},
					}},
					Results: []Type{{
						Kind:      "named",
						Package:   preludeImportPath,
						Name:      "Result",
						Arguments: []Type{{Kind: "builtin", Name: "string"}, {Kind: "builtin", Name: "error"}},
					}},
				}},
			},
			{
				Target: Type{Kind: "named", Package: "example.com/project/dep", Name: "Other"},
				Interface: &Type{
					Kind:      "named",
					Package:   "example.com/project/dep",
					Name:      "Show",
					Arguments: []Type{{Kind: "named", Package: "example.com/project/dep", Name: "Other"}},
				},
				Methods: []Method{{
					Name:       "Show",
					Parameters: []Field{{Name: "value", Type: Type{Kind: "named", Package: "example.com/project/dep", Name: "Other"}}},
					Results:    []Type{{Kind: "builtin", Name: "string"}},
				}},
			},
		},
	}
	decls, err := value.ExportedDecls()
	if err != nil {
		t.Fatal(err)
	}
	if len(decls) != 3 {
		t.Fatalf("reconstructed %d declarations, want 3 impls", len(decls))
	}
	for _, decl := range decls {
		if !ast2.DeclIsImpl(decl) {
			t.Fatalf("reconstructed declaration is not an impl: %#v", decl)
		}
	}
	// Inherent impl keeps its bare target and method signature.
	if target := ast2.DeclImplTarget(decls[0]); !ast2.TypeIsNamed(target) || ast2.TypeNamedName(target) != "Widget" {
		t.Fatalf("inherent impl target = %#v", target)
	}
	if abi.HasSome[ast2.TypeExpr](ast2.DeclImplInterfaceOption(decls[0])) {
		t.Fatal("inherent impl unexpectedly rebuilt an interface")
	}
	methods := ast2.DeclImplMethods(decls[0])
	if len(methods) != 1 || methods[0].Sig.Name != "Make" {
		t.Fatalf("inherent impl methods = %#v", methods)
	}
	// Generic anonymous-style impl keeps type parameters, interface args, and
	// prelude result types without requiring an explicit prelude import.
	if params := ast2.DeclImplParams(decls[1]); len(params) != 1 || params[0] != "T" {
		t.Fatalf("generic impl type parameters = %v", params)
	}
	ifaceOpt := ast2.DeclImplInterfaceOption(decls[1])
	if !abi.HasSome[ast2.TypeExpr](ifaceOpt) {
		t.Fatal("typeclass impl is missing its interface")
	}
	iface := abi.ValueOr[ast2.TypeExpr](ifaceOpt, ast2.UnitTypeExpr())
	if !ast2.TypeIsNamed(iface) || ast2.TypeNamedName(iface) != "Show" {
		t.Fatalf("typeclass impl interface = %#v", iface)
	}
	ifaceArgs := ast2.TypeNamedArgs(iface)
	if len(ifaceArgs) != 1 || !ast2.TypeIsNamed(ifaceArgs[0]) || ast2.TypeNamedName(ifaceArgs[0]) != "Set" {
		t.Fatalf("typeclass impl interface args = %#v", ifaceArgs)
	}
	setArgs := ast2.TypeNamedArgs(ifaceArgs[0])
	if len(setArgs) != 1 || !ast2.TypeIsNamed(setArgs[0]) || ast2.TypeNamedName(setArgs[0]) != "T" {
		t.Fatalf("Set type argument = %#v", setArgs)
	}
	genericMethods := ast2.DeclImplMethods(decls[1])
	if len(genericMethods) != 1 || !abi.HasSome[ast2.TypeExpr](genericMethods[0].Sig.Ret) {
		t.Fatalf("generic impl methods = %#v", genericMethods)
	}
	ret := abi.ValueOr[ast2.TypeExpr](genericMethods[0].Sig.Ret, ast2.UnitTypeExpr())
	if !ast2.TypeIsNamed(ret) || ast2.TypeNamedName(ret) != "Result" {
		t.Fatalf("prelude result type = %#v", ret)
	}
	if len(ast2.TypeNamedArgs(ret)) != 2 || ast2.TypeNamedName(ast2.TypeNamedArgs(ret)[0]) != "String" {
		t.Fatalf("prelude result args = %#v", ast2.TypeNamedArgs(ret))
	}
	// Explicit interface impl keeps both written target and interface.
	if target := ast2.DeclImplTarget(decls[2]); ast2.TypeNamedName(target) != "Other" {
		t.Fatalf("explicit impl target = %#v", target)
	}
}

func TestRenderSourceSortsImplsDeterministically(t *testing.T) {
	first := ImplExport{
		Target:  Type{Kind: "named", Package: "example.com/dep", Name: "First"},
		Methods: []Method{{Name: "Zed"}, {Name: "Alpha"}},
	}
	second := ImplExport{
		Target:  Type{Kind: "named", Package: "example.com/dep", Name: "Second"},
		Methods: []Method{{Name: "Beta"}},
	}
	left, err := RenderSource("dep", PackageMetadata{
		Package: PackageIdentity{Name: "dep", ImportPath: "example.com/dep"},
		Impls:   []ImplExport{second, first},
	})
	if err != nil {
		t.Fatal(err)
	}
	right, err := RenderSource("dep", PackageMetadata{
		Package: PackageIdentity{Name: "dep", ImportPath: "example.com/dep"},
		Impls:   []ImplExport{first, second},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(left) != string(right) {
		t.Fatal("metadata serialization with impls is not deterministic")
	}
	parsed, err := ExtractSource(MetadataFileName, left)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Impls) != 2 || len(parsed.Impls[0].Methods) != 2 {
		t.Fatalf("extracted impls = %#v", parsed.Impls)
	}
}

func TestValidateRejectsPreviousSchemaVersion(t *testing.T) {
	value := PackageMetadata{
		Format:        FormatName,
		SchemaVersion: SchemaVersion - 1,
		CompilerABI:   CompilerABI,
		AdapterABI:    AdapterABI,
		Package:       PackageIdentity{Name: "dep", ImportPath: "example.com/dep"},
	}
	if err := value.Validate("dep"); err == nil || !strings.Contains(err.Error(), "schema version") {
		t.Fatalf("Validate() error = %v, want schema version diagnostic", err)
	}
}
