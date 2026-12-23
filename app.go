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

// App defines a command-line application: its flags, its subcommands and the
// hooks around them. Set its fields and call Run or RunContext.
type App struct {
	// Name is the program name shown in help and version output. It defaults
	// to the base name of os.Args[0].
	Name string
	// HelpName is the program name printed in help text. It defaults to Name.
	HelpName string
	// Usage is the one-line summary shown next to Name in help output. It
	// defaults to "A new cli application".
	Usage string
	// UsageText replaces the generated USAGE section in help output.
	UsageText string
	// Args appends "[arguments...]" to the default USAGE line in help output
	// when ArgsUsage is empty. It does not affect argument parsing.
	Args bool
	// ArgsUsage describes positional arguments in the USAGE line of help
	// output.
	ArgsUsage string
	// Version is the program version printed by --version and in help output.
	// Leaving it empty disables the built-in version flag.
	Version string
	// Description is a detailed explanation of the program printed in the
	// DESCRIPTION section of help output.
	Description string
	// DefaultCommand is the command to run when the user does not specify a
	// subcommand.
	DefaultCommand string
	// Commands lists the top-level subcommands of the application.
	Commands []*Command
	// Flags lists the global flags parsed for the application.
	Flags []Flag
	// EnableBashCompletion enables dynamic shell completion when the program
	// is invoked with --generate-bash-completion as the final argument.
	EnableBashCompletion bool
	// HideHelp disables both the built-in help command and the --help/-h flag.
	HideHelp bool
	// HideHelpCommand removes the built-in help command while keeping the help
	// flag. It is ignored when HideHelp is true.
	HideHelpCommand bool
	// HideVersion disables the built-in --version/-v flag and omits the
	// VERSION section from help output.
	HideVersion bool
	// categories contains the categorized commands and is populated on app startup
	categories CommandCategories
	// flagCategories contains the categorized flags and is populated on app startup
	flagCategories FlagCategories
	// BashComplete prints custom shell completion candidates when
	// EnableBashCompletion is true. It defaults to DefaultAppComplete.
	BashComplete BashCompleteFunc
	// Before runs after every flag on the path to the selected command is
	// parsed, and before any subcommand Before hook. Returning a non-nil error
	// skips deeper hooks and the Action.
	Before BeforeFunc
	// After runs after the selected command's Action and every subcommand
	// After hook finish. It runs even if a hook returns an error or the Action
	// panics.
	After AfterFunc
	// Action runs when no subcommand is selected. If nil, the application
	// prints help output.
	Action ActionFunc
	// CommandNotFound runs when help is requested for an unknown command,
	// including when an unrecognized argument reaches the default Action.
	CommandNotFound CommandNotFoundFunc
	// OnUsageError handles flag parsing errors before the default usage
	// message and help output are printed.
	OnUsageError OnUsageErrorFunc
	// InvalidFlagAccessHandler runs when a Context getter looks up a flag name
	// that is not defined on the command or its ancestors.
	InvalidFlagAccessHandler InvalidFlagAccessFunc
	// Compiled is the binary's build timestamp, available to custom help
	// templates. It defaults to the modification time of the executable.
	Compiled time.Time
	// Authors lists the program's authors for the AUTHOR section of help
	// output.
	Authors []*Author
	// Copyright is the copyright notice printed in the COPYRIGHT section of
	// help output.
	Copyright string
	// Reader is the input stream available to commands through c.App.Reader.
	// It defaults to os.Stdin.
	Reader io.Reader
	// Writer receives help, version, completion, and usage-error output. It
	// defaults to os.Stdout.
	Writer io.Writer
	// ErrWriter is the error stream available to commands through
	// c.App.ErrWriter. It defaults to os.Stderr. HandleExitCoder writes to the
	// package-level ErrWriter variable instead.
	ErrWriter io.Writer
	// ExitErrHandler handles errors returned by OnUsageError, Before, and
	// Action before Run returns, and receives nil after a successful Action.
	// It defaults to HandleExitCoder.
	ExitErrHandler ExitErrHandlerFunc
	// Metadata stores arbitrary key-value pairs for the application. Setup
	// initializes it to an empty map if nil.
	Metadata map[string]any
	// ExtraInfo returns key-value pairs passed as the ExtraInfo template
	// function when rendering App help through HelpPrinterCustom.
	ExtraInfo func() map[string]string
	// CustomAppHelpTemplate overrides AppHelpTemplate for this application.
	CustomAppHelpTemplate string
	// SliceFlagSeparator splits each slice flag value into multiple entries.
	// It defaults to a comma.
	SliceFlagSeparator string
	// DisableSliceFlagSeparator stops slice flags from splitting values on
	// SliceFlagSeparator.
	DisableSliceFlagSeparator bool
	// UseShortOptionHandling splits combined single-letter flags such as -ov
	// into -o -v, and propagates to subcommands. Only the last flag in a group
	// can take a value.
	UseShortOptionHandling bool
	// Suggest includes the closest matching flag or command in error messages
	// for unknown flags and commands.
	Suggest bool
	// AllowExtFlags imports global flags registered with the standard
	// library's flag package, skipping flags whose names start with "test.".
	AllowExtFlags bool
	// SkipFlagParsing disables command-line flag parsing on the root command
	// and treats every argument as positional.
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
