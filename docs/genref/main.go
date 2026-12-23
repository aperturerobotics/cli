// Command genref writes the reference pages in content/reference from the doc
// comments of the cli package.
package main

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// source is the cli package, relative to the docs directory.
const source = ".."

// group is a section of a page and the names it lists.
type group struct {
	title string
	names string
}

var appGroups = []group{
	{"Description", "Name HelpName Usage UsageText Args ArgsUsage Description Version Compiled Authors Copyright"},
	{"Commands and flags", "Commands Flags DefaultCommand"},
	{"Hooks", "Before Action After CommandNotFound OnUsageError ExitErrHandler InvalidFlagAccessHandler"},
	{"Parsing", "UseShortOptionHandling SliceFlagSeparator DisableSliceFlagSeparator AllowExtFlags SkipFlagParsing"},
	{"Help and completion", "HideHelp HideHelpCommand HideVersion Suggest CustomAppHelpTemplate ExtraInfo EnableBashCompletion BashComplete"},
	{"Input and output", "Reader Writer ErrWriter Metadata"},
}

var commandGroups = []group{
	{"Description", "Name Aliases Usage UsageText Args ArgsUsage Description Category HelpName"},
	{"Subcommands and flags", "Subcommands Flags"},
	{"Hooks", "Before Action After OnUsageError"},
	{"Parsing", "UseShortOptionHandling SkipFlagParsing"},
	{"Help and completion", "Hidden HideHelp HideHelpCommand CustomHelpTemplate BashComplete"},
}

var contextGroups = []group{
	{"Arguments", "Args NArg"},
	{"Flags", "IsSet Count Value Set NumFlags FlagNames LocalFlagNames"},
	{"Parents", "Lineage"},
}

var packageGroups = []group{
	{"Errors", "Exit HandleExitCoder OsExiter ErrWriter"},
	{"Built-in flags", "HelpFlag VersionFlag"},
	{"Help templates", "AppHelpTemplate CommandHelpTemplate SubcommandHelpTemplate"},
	{"Printers", "HelpPrinter HelpPrinterCustom VersionPrinter FlagStringer FlagNamePrefixer FlagEnvHinter FlagFileHinter"},
	{"Show help", "ShowAppHelp ShowCommandHelp ShowSubcommandHelp ShowVersion"},
}

// commonFields describes the fields that flag types share. The generated flag
// structs carry no comments of their own.
var commonFields = [][2]string{
	{"Name", "Name is the primary flag name. Help displays it after `--`, or after `-` for a single letter, and the parser accepts either."},
	{"Aliases", "Aliases lists alternate names for the flag."},
	{"Usage", "Usage is the help description. Wrapping a word in backquotes sets the value placeholder in help."},
	{"Category", "Category groups the flag under a shared heading in help output."},
	{"Value", "Value sets the default value."},
	{"DefaultText", "DefaultText overrides the default value text shown in help."},
	{"Destination", "Destination points to a variable that receives the parsed value."},
	{"EnvVars", "EnvVars lists environment variables checked when the flag is not passed on the command line. The first set variable wins."},
	{"FilePath", "FilePath sets a file path, or comma-separated paths, read when neither the command line nor EnvVars sets the flag."},
	{"Required", "Required causes Run to print help and return an error when the flag is unset."},
	{"Hidden", "Hidden omits the flag from help output."},
	{"Action", "Action runs after the defining command's Before hook when the flag is set, and stops the run if it returns an error."},
	{"HasBeenSet", "HasBeenSet reports whether an environment variable or file set the flag. The package sets it during Apply."},
}

// extraFields describes the fields that only some flag types have.
var extraFields = [][2]string{
	{"Base", "Base sets the number base, such as 16, when parsing from EnvVars or FilePath. Zero infers the base from the string prefix. Command-line values always infer the base from the prefix."},
	{"Count", "Count points to an int that records how many times the flag was passed on the command line."},
	{"DisableDefaultText", "DisableDefaultText omits the default value from help output."},
	{"KeepSpace", "KeepSpace preserves leading and trailing whitespace around each value."},
	{"Layout", "Layout is the required `time.Parse` layout for parsing timestamp values."},
	{"TakesFile", "TakesFile allows fish completion to suggest file names for this flag."},
	{"Timezone", "Timezone sets the location used when a timestamp string omits a time zone. It defaults to UTC."},
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pkg, fset, err := load()
	if err != nil {
		return err
	}
	g := &generator{pkg: pkg, fset: fset}
	pages := []struct {
		name, title, description string
		body                     func(*strings.Builder) error
	}{
		{"app", "App", "Fields of cli.App, the root configuration of a program.", func(b *strings.Builder) error {
			return g.fields(b, "App", appGroups)
		}},
		{"command", "Command", "Fields of cli.Command, a node in the command tree.", func(b *strings.Builder) error {
			return g.fields(b, "Command", commandGroups)
		}},
		{"flags", "Flag", "Built-in flag types, their Context getters, and their fields.", g.flags},
		{"context", "Context", "Methods on cli.Context and Args for reading arguments, flags, and parent contexts.", g.context},
		{"package", "Package", "Package-level functions and global variables that affect every App in the process.", g.packageNames},
	}
	for _, page := range pages {
		var b strings.Builder
		fmt.Fprintf(&b, "---\ntitle: %s\ndescription: %s\n---\n\n{/* Generated by genref from the Go source. Run bun run gen. */}\n", page.title, page.description)
		if err := page.body(&b); err != nil {
			return fmt.Errorf("%s: %w", page.name, err)
		}
		path := filepath.Join("content", "reference", page.name+".mdx")
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// load parses the package files the default build selects.
func load() (*doc.Package, *token.FileSet, error) {
	info, err := build.ImportDir(source, 0)
	if err != nil {
		return nil, nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range info.GoFiles {
		file, err := parser.ParseFile(fset, filepath.Join(source, name), nil, parser.ParseComments)
		if err != nil {
			return nil, nil, err
		}
		files = append(files, file)
	}
	pkg, err := doc.NewFromFiles(fset, files, "github.com/aperturerobotics/cli")
	return pkg, fset, err
}

// generator renders tables from one parsed package.
type generator struct {
	pkg  *doc.Package
	fset *token.FileSet
}

// row is one table entry: a name, its type or signature, and its meaning.
type row struct{ name, kind, text string }

// fields writes the documented fields of a struct. It fails when groups and
// the struct disagree, so a new field cannot be left out.
func (g *generator) fields(b *strings.Builder, name string, groups []group) error {
	st, err := g.structType(name)
	if err != nil {
		return err
	}
	rows := make(map[string]row)
	for _, field := range st.Fields.List {
		for _, ident := range field.Names {
			if ident.IsExported() {
				rows[ident.Name] = row{ident.Name, g.source(field.Type), field.Doc.Text()}
			}
		}
	}
	return tables(b, "Field", "Type", groups, rows, true)
}

// flags writes the flag types, then the fields they share.
func (g *generator) flags(b *strings.Builder) error {
	getters := make(map[string]string)
	for _, fn := range g.typeNamed("Context").Methods {
		if results := fn.Decl.Type.Results; results != nil {
			getters[fn.Name] = g.source(results.List[0].Type)
		}
	}
	known := make(map[string]bool)
	for _, field := range slices.Concat(commonFields, extraFields) {
		known[field[0]] = true
	}

	// List each flag with its getter and the fields only it has.
	b.WriteString("\n## Types\n\nPass each flag type as a pointer, such as `&cli.StringFlag{Name: \"lang\"}`. Read its value in an `Action` or hook with the matching getter on `*cli.Context`.\n\n| Flag | Getter | Returns | Extra fields |\n| --- | --- | --- | --- |\n")
	for _, typ := range g.pkg.Types {
		getter, ok := strings.CutSuffix(typ.Name, "Flag")
		if !ok || getters[getter] == "" {
			continue
		}
		st, err := g.structType(typ.Name)
		if err != nil {
			return err
		}
		var own []string
		for _, field := range st.Fields.List {
			for _, ident := range field.Names {
				if !ident.IsExported() {
					continue
				}
				if !known[ident.Name] {
					return fmt.Errorf("field %s of %s has no description", ident.Name, typ.Name)
				}
				if slices.ContainsFunc(extraFields, func(f [2]string) bool { return f[0] == ident.Name }) {
					own = append(own, "`"+ident.Name+"`")
				}
			}
		}
		fmt.Fprintf(b, "| `%s` | `c.%s` | `%s` | %s |\n", typ.Name, getter, getters[getter], strings.Join(own, ", "))
	}

	b.WriteString("\n## Shared fields\n\n| Field | Meaning |\n| --- | --- |\n")
	for _, field := range commonFields {
		fmt.Fprintf(b, "| `%s` | %s |\n", field[0], strip(field[0], field[1]))
	}
	b.WriteString("\n## Type-specific fields\n\n| Field | Meaning |\n| --- | --- |\n")
	for _, field := range extraFields {
		fmt.Fprintf(b, "| `%s` | %s |\n", field[0], strip(field[0], field[1]))
	}
	return nil
}

// context writes the Context methods and the Args interface.
func (g *generator) context(b *strings.Builder) error {
	rows := make(map[string]row)
	for _, fn := range g.typeNamed("Context").Methods {
		rows[fn.Name] = row{fn.Name + g.signature(fn.Decl.Type), "", fn.Doc}
	}
	b.WriteString("\n`*cli.Context` embeds the `context.Context` passed to `RunContext`, so you can pass it to any function that accepts a standard context. Its `App` and `Command` fields point to the active application and command. See the [flag reference](/reference/flags) for flag getters.\n")
	if err := tables(b, "Method", "", contextGroups, rows, false); err != nil {
		return err
	}

	// Args is an interface, so its methods come from the type itself.
	spec := g.typeNamed("Args").Decl.Specs[0].(*ast.TypeSpec)
	rows = make(map[string]row)
	var names []string
	for _, method := range spec.Type.(*ast.InterfaceType).Methods.List {
		name := method.Names[0].Name
		names = append(names, name)
		rows[name] = row{name + g.signature(method.Type.(*ast.FuncType)), "", method.Doc.Text()}
	}
	return tables(b, "Method", "", []group{{"Args methods", strings.Join(names, " ")}}, rows, true)
}

// packageNames writes package functions and variables.
func (g *generator) packageNames(b *strings.Builder) error {
	rows := make(map[string]row)
	for _, value := range g.pkg.Vars {
		for _, name := range value.Names {
			rows[name] = row{name, "", value.Doc}
		}
	}
	funcs := slices.Clone(g.pkg.Funcs)
	for _, typ := range g.pkg.Types {
		for _, value := range typ.Vars {
			for _, name := range value.Names {
				rows[name] = row{name, "", value.Doc}
			}
		}
		funcs = append(funcs, typ.Funcs...)
	}
	for _, fn := range funcs {
		rows[fn.Name] = row{fn.Name + g.signature(fn.Decl.Type), "", fn.Doc}
	}
	b.WriteString("\nPackage-level variables apply to every `App` in the process, so set them before calling `Run`. See [pkg.go.dev](https://pkg.go.dev/github.com/aperturerobotics/cli) for the complete exported API.\n")
	return tables(b, "Name", "", packageGroups, rows, false)
}

// tables writes one section per group. With all set, every row must belong to a
// group. A group naming an unknown or undocumented row is an error.
func tables(b *strings.Builder, first, second string, groups []group, rows map[string]row, all bool) error {
	listed := make(map[string]bool)
	for _, group := range groups {
		fmt.Fprintf(b, "\n## %s\n\n", group.title)
		if second != "" {
			fmt.Fprintf(b, "| %s | %s | Meaning |\n| --- | --- | --- |\n", first, second)
		} else {
			fmt.Fprintf(b, "| %s | Meaning |\n| --- | --- |\n", first)
		}
		for name := range strings.FieldsSeq(group.names) {
			r, ok := rows[name]
			if !ok || r.text == "" {
				return fmt.Errorf("%s is missing or has no doc comment", name)
			}
			listed[name] = true
			text := escape(strip(name, r.text))
			if second == "" {
				fmt.Fprintf(b, "| `%s` | %s |\n", r.name, text)
			} else {
				fmt.Fprintf(b, "| `%s` | `%s` | %s |\n", r.name, r.kind, text)
			}
		}
	}
	if all {
		for name := range rows {
			if !listed[name] {
				return fmt.Errorf("%s belongs to no group", name)
			}
		}
	}
	return nil
}

// strip returns the first paragraph of a doc comment as one line of sentences,
// without the leading "Name is", since the name is already in the row.
func strip(name, text string) string {
	paragraph, _, _ := strings.Cut(strings.TrimSpace(text), "\n\n")
	paragraph = strings.TrimSuffix(strings.Join(strings.Fields(paragraph), " "), ".") + "."
	rest, ok := strings.CutPrefix(paragraph, name+" ")
	if !ok {
		return paragraph
	}
	for _, verb := range []string{"is ", "are ", "- "} {
		if after, ok := strings.CutPrefix(rest, verb); ok {
			rest = after
			break
		}
	}
	return strings.ToUpper(rest[:1]) + rest[1:]
}

// escape protects characters that MDX and tables give a meaning.
func escape(text string) string {
	return strings.NewReplacer("{", `\{`, "<", `\<`, "|", `\|`, "*", `\*`).Replace(text)
}

func (g *generator) typeNamed(name string) *doc.Type {
	i := slices.IndexFunc(g.pkg.Types, func(t *doc.Type) bool { return t.Name == name })
	if i < 0 {
		log.Fatalf("type %s not found", name)
	}
	return g.pkg.Types[i]
}

func (g *generator) structType(name string) (*ast.StructType, error) {
	for _, spec := range g.typeNamed(name).Decl.Specs {
		if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.Name == name {
			if st, ok := ts.Type.(*ast.StructType); ok {
				return st, nil
			}
		}
	}
	return nil, fmt.Errorf("%s is not a struct", name)
}

// signature returns the parameters and results of a function.
func (g *generator) signature(fn *ast.FuncType) string {
	return strings.TrimPrefix(g.source(fn), "func")
}

// source prints a node as Go source on one line.
func (g *generator) source(node ast.Node) string {
	var b strings.Builder
	// Printing to a strings.Builder fails only on a node that is not Go syntax.
	if err := printer.Fprint(&b, g.fset, node); err != nil {
		panic(err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
