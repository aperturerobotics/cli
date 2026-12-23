package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

const suggestDidYouMeanTemplate = "Did you mean %q?"

var (
	contactSysadmin      = "This is an error in the application.  Please contact the distributor of this application if this is not you."
	errInvalidActionType = NewExitError("ERROR invalid Action type. "+
		fmt.Sprintf("Must be `func(*Context`)` or `func(*Context) error).  %s", contactSysadmin), 1)
	ignoreFlagPrefix = "test." // this is to ignore test flags when adding flags from other packages

	SuggestFlag               SuggestFlagFunc    = nil // initialized in suggestions.go unless built with urfave_cli_no_suggest
	SuggestCommand            SuggestCommandFunc = nil // initialized in suggestions.go unless built with urfave_cli_no_suggest
	SuggestDidYouMeanTemplate string             = suggestDidYouMeanTemplate
)

// App is a command line application: its flags, its commands and the hooks that
// run around them. Set the fields and call Run.
type App struct {
	// Name is the name of the program. It defaults to the base name of
	// os.Args[0].
	Name string
	// HelpName is the full name of the program for help. It defaults to Name.
	HelpName string
	// Usage is a short description of the program.
	Usage string
	// UsageText is custom text for the USAGE section of help.
	UsageText string
	// Args reports whether the program supports arguments.
	Args bool
	// ArgsUsage is a short description of the arguments of the program.
	ArgsUsage string
	// Version is the version of the program. An empty version hides the
	// version flag.
	Version string
	// Description is a longer explanation of how the program works.
	Description string
	// DefaultCommand is the name of the command to run when the arguments
	// name none.
	DefaultCommand string
	// Commands are the top-level commands.
	Commands []*Command
	// Flags are the flags to parse.
	Flags []Flag
	// EnableBashCompletion answers the completion requests that the shell
	// scripts in the autocomplete directory make.
	EnableBashCompletion bool
	// HideHelp hides the built-in help command and help flag.
	HideHelp bool
	// HideHelpCommand hides the built-in help command but keeps the help
	// flag. It is ignored when HideHelp is set.
	HideHelpCommand bool
	// HideVersion hides the built-in version flag and the VERSION section of
	// help.
	HideVersion bool
	// categories contains the categorized commands and is populated on app startup
	categories CommandCategories
	// flagCategories contains the categorized flags and is populated on app startup
	flagCategories FlagCategories
	// BashComplete is called when checking for shell completions.
	BashComplete BashCompleteFunc
	// Before runs after every flag on the path to the selected command is
	// parsed, and before the Before of any command. A non-nil error stops the
	// run before any command hook or Action.
	Before BeforeFunc
	// After runs after the selected command and every command After hook
	// finish. It runs even when the Action panics.
	After AfterFunc
	// Action is called when the arguments select no command.
	Action ActionFunc
	// CommandNotFound is called when help is requested for a command that
	// does not exist, including when an unknown command reaches the default
	// Action.
	CommandNotFound CommandNotFoundFunc
	// OnUsageError is called when a usage error occurs.
	OnUsageError OnUsageErrorFunc
	// InvalidFlagAccessHandler is called when the context is asked for a flag
	// that is not defined.
	InvalidFlagAccessHandler InvalidFlagAccessFunc
	// Compiled is the compilation date. It defaults to the modification time
	// of the executable.
	Compiled time.Time
	// Authors are the people who contributed to the program.
	Authors []*Author
	// Copyright is the copyright of the program, if any.
	Copyright string
	// Reader is the program's input. It defaults to os.Stdin.
	Reader io.Reader
	// Writer is where help and other output is written. It defaults to
	// os.Stdout.
	Writer io.Writer
	// ErrWriter is where the program writes errors. It defaults to os.Stderr.
	ErrWriter io.Writer
	// ExitErrHandler processes an error returned by a hook or Action before
	// Run returns it to the caller. It defaults to HandleExitCoder.
	ExitErrHandler ExitErrHandlerFunc
	// Metadata holds the program's own values.
	Metadata map[string]any
	// ExtraInfo returns more values for the help template to print.
	ExtraInfo func() map[string]string
	// CustomAppHelpTemplate is the text/template for the app help topic. It
	// defaults to AppHelpTemplate.
	CustomAppHelpTemplate string
	// SliceFlagSeparator splits one slice flag argument into several values.
	// It defaults to a comma.
	SliceFlagSeparator string
	// DisableSliceFlagSeparator keeps each slice flag argument as one value.
	DisableSliceFlagSeparator bool
	// UseShortOptionHandling lets the user combine several single-character
	// bool flags into one, as in "foobar -ov" for "foobar -o -v".
	UseShortOptionHandling bool
	// Suggest adds the closest known name to the error for an unknown command
	// or flag.
	Suggest bool
	// AllowExtFlags also parses the global flags that libraries define through
	// the standard flag package.
	AllowExtFlags bool
	// SkipFlagParsing treats all flags as normal arguments.
	SkipFlagParsing bool

	didSetup  bool
	separator separatorSpec

	// helpCmd is this app's copy of the built-in help command. Setup writes the
	// help name and separator into every subcommand, so Apps must not share one.
	helpCmd *Command

	rootCommand *Command
}

type SuggestFlagFunc func(flags []Flag, provided string, hideHelp bool) string

type SuggestCommandFunc func(commands []*Command, provided string) string

// Tries to find out when this binary was compiled.
// Returns the current time if it fails to find it.
func compileTime() time.Time {
	info, err := os.Stat(os.Args[0]) //nolint:gosec // reads the metadata of our own executable.
	if err != nil {
		return time.Now()
	}
	return info.ModTime()
}

// NewApp creates a new cli Application with some reasonable defaults for Name,
// Usage, Version and Action.
func NewApp() *App {
	return &App{
		Name:         filepath.Base(os.Args[0]),
		Usage:        "A new cli application",
		UsageText:    "",
		BashComplete: DefaultAppComplete,
		Action:       helpCommand.Action,
		Compiled:     compileTime(),
		Reader:       os.Stdin,
		Writer:       os.Stdout,
		ErrWriter:    os.Stderr,
	}
}

// Setup runs initialization code to ensure all data structures are ready for
// `Run` or inspection prior to `Run`.  It is internally called by `Run`, but
// will return early if setup has already happened.
func (a *App) Setup() {
	if a.didSetup {
		return
	}

	a.didSetup = true
	helpCmd := *helpCommand
	a.helpCmd = &helpCmd

	if a.Name == "" {
		a.Name = filepath.Base(os.Args[0])
	}

	if a.HelpName == "" {
		a.HelpName = a.Name
	}

	if a.Usage == "" {
		a.Usage = "A new cli application"
	}

	if a.Version == "" {
		a.HideVersion = true
	}

	if a.BashComplete == nil {
		a.BashComplete = DefaultAppComplete
	}

	if a.Action == nil {
		a.Action = helpCommand.Action
	}

	if a.Compiled.Equal(time.Time{}) {
		a.Compiled = compileTime()
	}

	if a.Reader == nil {
		a.Reader = os.Stdin
	}

	if a.Writer == nil {
		a.Writer = os.Stdout
	}

	if a.ErrWriter == nil {
		a.ErrWriter = os.Stderr
	}

	if a.AllowExtFlags {
		// add global flags added by other packages
		flag.VisitAll(func(f *flag.Flag) {
			// skip test flags
			if !strings.HasPrefix(f.Name, ignoreFlagPrefix) {
				a.Flags = append(a.Flags, &extFlag{f})
			}
		})
	}

	if len(a.SliceFlagSeparator) != 0 {
		a.separator.customized = true
		a.separator.sep = a.SliceFlagSeparator
	}

	if a.DisableSliceFlagSeparator {
		a.separator.customized = true
		a.separator.disabled = true
	}

	for _, c := range a.Commands {
		cname := c.Name
		if c.HelpName != "" {
			cname = c.HelpName
		}
		c.separator = a.separator
		c.HelpName = fmt.Sprintf("%s %s", a.HelpName, cname)
		c.flagCategories = newFlagCategoriesFromFlags(c.Flags)
	}

	if a.Command(helpName) == nil && !a.HideHelp {
		if !a.HideHelpCommand {
			a.appendCommand(a.helpCmd)
		}

		if HelpFlag != nil {
			a.appendFlag(a.helpFlag())
		}
	}

	if !a.HideVersion {
		a.appendFlag(a.versionFlag())
	}

	a.categories = newCommandCategories()
	for _, command := range a.Commands {
		a.categories.AddCommand(command.Category, command)
	}
	sort.Sort(a.categories.(*commandCategories))

	a.flagCategories = newFlagCategoriesFromFlags(a.Flags)

	if a.Metadata == nil {
		a.Metadata = make(map[string]any)
	}
}

// helpFlag returns this app's copy of the built-in help flag. Apps share the
// package-level HelpFlag, and each parse mutates the flag it applies, so every
// app installs its own instance instead.
func (a *App) helpFlag() Flag {
	if h, ok := HelpFlag.(*BoolFlag); ok {
		cp := *h
		return &cp
	}
	return HelpFlag
}

// versionFlag returns this app's copy of the built-in version flag.
func (a *App) versionFlag() Flag {
	if h, ok := VersionFlag.(*BoolFlag); ok {
		cp := *h
		return &cp
	}
	return VersionFlag
}

func (a *App) newRootCommand() *Command {
	return &Command{
		Name:                   a.Name,
		Usage:                  a.Usage,
		UsageText:              a.UsageText,
		Description:            a.Description,
		ArgsUsage:              a.ArgsUsage,
		BashComplete:           a.BashComplete,
		Before:                 a.Before,
		After:                  a.After,
		Action:                 a.Action,
		OnUsageError:           a.OnUsageError,
		Subcommands:            a.Commands,
		Flags:                  a.Flags,
		flagCategories:         a.flagCategories,
		HideHelp:               a.HideHelp,
		HideHelpCommand:        a.HideHelpCommand,
		UseShortOptionHandling: a.UseShortOptionHandling,
		HelpName:               a.HelpName,
		CustomHelpTemplate:     a.CustomAppHelpTemplate,
		categories:             a.categories,
		SkipFlagParsing:        a.SkipFlagParsing,
		isRoot:                 true,
		separator:              a.separator,
	}
}

func (a *App) newFlagSet() (*flag.FlagSet, error) {
	return flagSet(a.Name, a.Flags, a.separator)
}

func (a *App) useShortOptionHandling() bool {
	return a.UseShortOptionHandling
}

// Run is the entry point to the cli app. Parses the arguments slice and routes
// to the proper flag/args combination
func (a *App) Run(arguments []string) (err error) {
	return a.RunContext(context.Background(), arguments)
}

// RunContext is like Run except it takes a Context that will be
// passed to its commands and sub-commands. Through this, you can
// propagate timeouts and cancellation requests
func (a *App) RunContext(ctx context.Context, arguments []string) (err error) {
	a.Setup()

	// handle the completion flag separately from the flagset since
	// completion could be attempted after a flag, but before its value was put
	// on the command line. this causes the flagset to interpret the completion
	// flag name as the value of the flag before it which is undesirable
	// note that we can only do this because the shell autocomplete function
	// always appends the completion flag at the end of the command
	shellComplete, arguments := checkShellCompleteFlag(a, arguments)

	cCtx := NewContext(a, nil, &Context{Context: ctx})
	cCtx.shellComplete = shellComplete

	a.rootCommand = a.newRootCommand()
	cCtx.Command = a.rootCommand

	if err := checkDuplicatedCmds(a.rootCommand); err != nil {
		return err
	}
	return a.rootCommand.Run(cCtx, arguments...)
}

// RunAsSubcommand is for legacy/compatibility purposes only. New code should only
// use App.RunContext. This function is slated to be removed in v3.
func (a *App) RunAsSubcommand(ctx *Context) (err error) {
	a.Setup()

	cCtx := NewContext(a, nil, ctx)
	cCtx.shellComplete = ctx.shellComplete

	a.rootCommand = a.newRootCommand()
	cCtx.Command = a.rootCommand

	return a.rootCommand.Run(cCtx, ctx.Args().Slice()...)
}

func (a *App) suggestFlagFromError(err error, command string) (string, error) {
	flag, parseErr := flagFromError(err)
	if parseErr != nil {
		return "", err
	}

	flags := a.Flags
	hideHelp := a.HideHelp
	if command != "" {
		cmd := a.Command(command)
		if cmd == nil {
			return "", err
		}
		flags = cmd.Flags
		hideHelp = hideHelp || cmd.HideHelp
	}

	if SuggestFlag == nil {
		return "", err
	}
	suggestion := SuggestFlag(flags, flag, hideHelp)
	if len(suggestion) == 0 {
		return "", err
	}

	return fmt.Sprintf(SuggestDidYouMeanTemplate+"\n\n", suggestion), nil
}

// RunAndExitOnError calls .Run() and exits non-zero if an error was returned
//
// Deprecated: instead you should return an error that fulfills cli.ExitCoder
// to cli.App.Run. This will cause the application to exit with the given error
// code in the cli.ExitCoder
func (a *App) RunAndExitOnError() {
	if err := a.Run(os.Args); err != nil {
		_, _ = fmt.Fprintln(a.ErrWriter, err)
		OsExiter(1)
	}
}

// Command returns the named command on App. Returns nil if the command does not exist
func (a *App) Command(name string) *Command {
	for _, c := range a.Commands {
		if c.HasName(name) {
			return c
		}
	}

	return nil
}

// VisibleCategories returns a slice of categories and commands that are
// Hidden=false
func (a *App) VisibleCategories() []CommandCategory {
	ret := []CommandCategory{}
	for _, category := range a.categories.Categories() {
		if visible := func() CommandCategory {
			if len(category.VisibleCommands()) > 0 {
				return category
			}
			return nil
		}(); visible != nil {
			ret = append(ret, visible)
		}
	}
	return ret
}

// VisibleCommands returns a slice of the Commands with Hidden=false
func (a *App) VisibleCommands() []*Command {
	var ret []*Command
	for _, command := range a.Commands {
		if !command.Hidden {
			ret = append(ret, command)
		}
	}
	return ret
}

// VisibleFlagCategories returns a slice containing all the categories with the flags they contain
func (a *App) VisibleFlagCategories() []VisibleFlagCategory {
	if a.flagCategories == nil {
		return []VisibleFlagCategory{}
	}
	return a.flagCategories.VisibleCategories()
}

// VisibleFlags returns a slice of the Flags with Hidden=false
func (a *App) VisibleFlags() []Flag {
	return visibleFlags(a.Flags)
}

func (a *App) appendFlag(fl Flag) {
	if !hasFlag(a.Flags, fl) && !hasFlagNamed(a.Flags, fl.Names()[0]) {
		a.Flags = append(a.Flags, fl)
	}
}

func (a *App) appendCommand(c *Command) {
	if !hasCommand(a.Commands, c) {
		a.Commands = append(a.Commands, c)
	}
}

func (a *App) handleExitCoder(cCtx *Context, err error) {
	if a.ExitErrHandler != nil {
		a.ExitErrHandler(cCtx, err)
	} else {
		HandleExitCoder(err)
	}
}

func (a *App) argsWithDefaultCommand(oldArgs Args) Args {
	if a.DefaultCommand != "" {
		rawArgs := append([]string{a.DefaultCommand}, oldArgs.Slice()...)
		newArgs := args(rawArgs)

		return &newArgs
	}

	return oldArgs
}

func runFlagActions(c *Context, fs []Flag) error {
	for _, f := range fs {
		isSet := slices.ContainsFunc(f.Names(), c.IsSet)
		if isSet {
			if af, ok := f.(ActionableFlag); ok {
				if err := af.RunAction(c); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// Author represents someone who has contributed to a cli project.
type Author struct {
	Name  string // The Authors name
	Email string // The Authors email
}

// String makes Author comply to the Stringer interface, to allow an easy print in the templating process
func (a *Author) String() string {
	e := ""
	if a.Email != "" {
		e = " <" + a.Email + ">"
	}

	return fmt.Sprintf("%v%v", a.Name, e)
}

// HandleAction attempts to figure out which Action signature was used.  If
// it's an ActionFunc or a func with the legacy signature for Action, the func
// is run!
func HandleAction(action any, cCtx *Context) (err error) {
	switch a := action.(type) {
	case ActionFunc:
		return a(cCtx)
	case func(*Context) error:
		return a(cCtx)
	case func(*Context): // deprecated function signature
		a(cCtx)
		return nil
	}

	return errInvalidActionType
}

func checkStringSliceIncludes(want string, sSlice []string) bool {
	found := slices.Contains(sSlice, want)

	return found
}
