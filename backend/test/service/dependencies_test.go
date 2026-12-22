package service_test

import (
    "go/ast"
    "go/parser"
    "go/token"
    "io/fs"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"
    "testing"
)

const servicePath = "github.com/hafidluqman50/keplerai-backend/src/service/"

type sourceFile struct {
    path string
    imports []string
    types []string
}

func parseSources(t *testing.T) []sourceFile {
    t.Helper()
    root := filepath.Join("..", "..", "src")
    var files []sourceFile
    err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
        if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
            return err
        }

        parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
        if err != nil {
            return err
        }

        relative, _ := filepath.Rel(root, path)
        file := sourceFile{path: filepath.ToSlash(relative)}
        for _, spec := range parsed.Imports {
            imported, _ := strconv.Unquote(spec.Path.Value)
            file.imports = append(file.imports, imported)
        }

        for _, declaration := range parsed.Decls {
            if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.TYPE {
                for _, spec := range general.Specs {
                    file.types = append(file.types, spec.(*ast.TypeSpec).Name.Name)
                }
            }
        }

        files = append(files, file)
        return nil
    })
    if err != nil || len(files) == 0 {
        t.Fatalf("expected the source files, got %d (%v)", len(files), err)
    }

    return files
}

func TestServices_DependOnlyInOneDirection(t *testing.T) {
    for _, file := range parseSources(t) {
        inside := func(folder string) bool { return strings.HasPrefix(file.path, folder+"/") }
        for _, imported := range file.imports {
            vendor := strings.Contains(imported, "eino-ext/") || strings.Contains(imported, "/go-openai")
            service, isService := strings.CutPrefix(imported, servicePath)
            switch {
            case vendor && !inside("service/external"):
                t.Errorf("%s: vendor SDK %s belongs in service/external", file.path, imported)
            case isService && inside("service/external"):
                t.Errorf("%s: external must not know service/%s", file.path, service)
            case isService && inside("service/agent") && service != "external":
                t.Errorf("%s: agent must not know service/%s", file.path, service)
            case service == "chat" && inside("service") && file.path != "service/index.go":
                t.Errorf("%s: only service/index.go may import chat", file.path)
            case service == "external" && inside("http"):
                t.Errorf("%s: handlers must not know service/external", file.path)
            }
        }
    }
}

func TestServices_FilesAreNamedAfterTheirService(t *testing.T) {
    snakeCase := regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*\.go$`)
    for _, file := range parseSources(t) {
        folder, name := filepath.Split(file.path)
        if !strings.HasPrefix(folder, "service/") {
            continue
        }

        if !snakeCase.MatchString(name) {
            t.Errorf("%s: expected lower snake case", file.path)
        }

        var services []string
        for _, typeName := range file.types {
            if strings.HasSuffix(typeName, "Service") {
                services = append(services, strings.ToLower(typeName))
            }
        }

        stem, isServiceFile := strings.CutSuffix(name, "_service.go")
        want := strings.ReplaceAll(stem, "_", "") + "service"
        if isServiceFile && (len(services) != 1 || services[0] != want) {
            t.Errorf("%s: expected exactly one type named like the file, got %v", file.path, services)
        }

        if !isServiceFile && len(services) > 0 {
            t.Errorf("%s: %v belongs in its own _service.go file", file.path, services)
        }
    }
}
