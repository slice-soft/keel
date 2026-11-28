package generate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

// assertRegisterUsesEveryLocal fails when Module.Register declares a local
// variable that nothing reads. Go rejects that with "declared and not used",
// so a generated module in that state does not compile.
func assertRegisterUsesEveryLocal(t *testing.T, path string) {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("generated module does not parse: %v", err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Register" {
			continue
		}
		declared := map[string]bool{}
		used := map[string]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				if node.Tok == token.DEFINE {
					for _, lhs := range node.Lhs {
						if id, ok := lhs.(*ast.Ident); ok {
							declared[id.Name] = true
						}
					}
					for _, rhs := range node.Rhs {
						ast.Inspect(rhs, markIdents(used))
					}
					return false
				}
			case *ast.Ident:
				used[node.Name] = true
			}
			return true
		})
		for name := range declared {
			if !used[name] {
				content, _ := os.ReadFile(path)
				t.Fatalf("%s is declared but never used in Register, so the module does not compile:\n%s", name, content)
			}
		}
		return
	}
	t.Fatalf("no Register method in %s", path)
}

func markIdents(used map[string]bool) func(ast.Node) bool {
	return func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			used[id.Name] = true
		}
		return true
	}
}

func TestGeneratedModuleRegistryCompilesWithoutConsumers(t *testing.T) {
	cases := []struct {
		name  string
		steps func(t *testing.T)
	}{
		{"transactional module", func(t *testing.T) {
			mustExecute(t, "module", "jobs", Options{TransactionalModule: true})
		}},
		{"transactional module with gorm", func(t *testing.T) {
			ensurePersistenceAddonInstalledFn = func(repositoryBackend) error { return nil }
			mustExecute(t, "module", "jobs", Options{TransactionalModule: true, UseGormPersistence: true})
		}},
		{"extra service in a module", func(t *testing.T) {
			mustExecute(t, "module", "jobs", Options{})
			mustExecute(t, "service", "jobs/billing", Options{})
		}},
		{"extra gorm repository in a module", func(t *testing.T) {
			ensurePersistenceAddonInstalledFn = func(repositoryBackend) error { return nil }
			mustExecute(t, "module", "jobs", Options{})
			mustExecute(t, "repository", "jobs/ledger", Options{UseGormPersistence: true})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			oldWD, _ := os.Getwd()
			defer func() { _ = os.Chdir(oldWD) }()
			resetGenerateDeps(t)
			seedProject(t, root)
			if err := os.Chdir(root); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			tc.steps(t)

			assertRegisterUsesEveryLocal(t, filepath.Join(root, "internal", "modules", "jobs", "jobs_module.go"))
		})
	}
}

func mustExecute(t *testing.T, kind, name string, opts Options) {
	t.Helper()
	if err := execute(kind, name, opts); err != nil {
		t.Fatalf("generate %s %s failed: %v", kind, name, err)
	}
}
