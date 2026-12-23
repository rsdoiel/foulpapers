// Package cli is the foulpapers command line: option parsing, verb dispatch
// and exit codes. It is kept apart from cmd/foulpapers so that all of it can
// be tested with the standard testing package.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rsdoiel/foulpapers"
	"github.com/rsdoiel/foulpapers/annotate"
	"github.com/rsdoiel/knowledge"
)

const appName = "foulpapers"

// verbHelp maps each verb to its help page.
var verbHelp = map[string]string{
	"init":       InitHelpText,
	"new":        NewHelpText,
	"ingest":     IngestHelpText,
	"scenes":     ScenesHelpText,
	"timeline":   TimelineHelpText,
	"check":      CheckHelpText,
	"review":     ReviewHelpText,
	"clarity":    ClarityHelpText,
	"complexity": checkHelpText("complexity", "complex sentences", "a sentence with three or more places where a clause is joined on: words\nsuch as \"if\", \"because\", \"which\" and \"but\", semicolons, and \"and\", \"or\"\nor \"so\" before a pronoun. It goes by word lists, not grammar, so it misses a\nclause joined by \"that\""),
	"doubled":    checkHelpText("doubled", "doubled words", "a word written twice in a row, as \"the the\", also across a line wrap;\ninline code is not read"),
	"filler":     checkHelpText("filler", "filler words", "very, really, just, actually, quite and basically"),
	"latin":      checkHelpText("latin", "Latin abbreviations", "e.g., i.e., etc., cf. and viz., each to be cut or moved to a note"),
	"length":     checkHelpText("length", "long sentences", "a sentence of more than 35 words, not counting inline code"),
	"links":      checkHelpText("links", "empty links", "a link or picture with no target, as \"[Free Pascal]()\"; inline code is\nnot read"),
	"passive":    checkHelpText("passive", "passive voice", "a form of \"be\" followed by a past participle, as in \"was written\". It goes by\nword forms, not grammar, so it flags some adjectives and misses a passive\nformed with \"get\""),
	"spelling":   SpellingHelpText,
	"voice":      VoiceHelpText,
	"repeated":   checkHelpText("repeated", "repeated words", "a word of four letters or more used three or more times in one sentence;\ncommon words such as \"that\" and \"with\" do not count"),
	"decide":     DecideHelpText,
}

// checkGroups are the verbs that list several checks at once.
var checkGroups = map[string][]string{
	"clarity": {"complexity", "doubled", "latin", "length", "passive", "repeated"},
}

// standardOptions are the options every program of the workspace accepts.
type standardOptions struct {
	help, license, version bool
}

// register adds -h/-help, and for the top level -l/-license and -v/-version,
// to fs, each long and short name sharing one variable.
func (o *standardOptions) register(fs *flag.FlagSet, topLevel bool) {
	fs.BoolVar(&o.help, "h", false, "display help")
	fs.BoolVar(&o.help, "help", false, "display help")
	if topLevel {
		fs.BoolVar(&o.license, "l", false, "display license")
		fs.BoolVar(&o.license, "license", false, "display license")
		fs.BoolVar(&o.version, "v", false, "display version")
		fs.BoolVar(&o.version, "version", false, "display version")
	}
}

// helpPage writes text to out with the version markup filled in.
func helpPage(out io.Writer, text string) {
	io.WriteString(out, foulpapers.FmtHelp(text, appName, foulpapers.Version, foulpapers.ReleaseDate, foulpapers.ReleaseHash))
}

/** Run is the testable body of main.
 *
 * Parameters:
 *   args   ([]string)  — the command line without the program name
 *   stdout (io.Writer) — normal output
 *   stderr (io.Writer) — errors and warnings
 *
 * Returns:
 *   int — the process exit code
 *
 * Example:
 *   os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
 */
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	var std standardOptions
	std.register(fs, true)

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "Run '%s -help' for usage.\n", appName)
		return ExitUsage
	}
	switch {
	case std.help:
		helpPage(stdout, HelpText)
		return ExitOK
	case std.license:
		fmt.Fprint(stdout, foulpapers.LicenseText)
		return ExitOK
	case std.version:
		fmt.Fprintf(stdout, "%s %s %s\n", appName, foulpapers.Version, foulpapers.ReleaseHash)
		return ExitOK
	case fs.NArg() == 0:
		helpPage(stdout, HelpText)
		return ExitOK
	}

	verb, rest := fs.Arg(0), fs.Args()[1:]
	switch verb {
	case "help":
		return runHelp(rest, stdout, stderr)
	case "version", "license":
		return runStandardVerb(verb, rest, stdout, stderr)
	}
	if _, ok := verbHelp[verb]; !ok {
		fmt.Fprintf(stderr, "%s: unknown verb %q. Run '%s -help' for usage.\n", appName, verb, appName)
		return ExitUsage
	}
	return runVerb(verb, rest, stdout, stderr)
}

// runHelp implements `foulpapers help [VERB]`.
func runHelp(args []string, stdout, stderr io.Writer) int {
	switch len(args) {
	case 0:
		helpPage(stdout, HelpText)
		return ExitOK
	case 1:
		if slices.Contains(standardVerbs, args[0]) {
			helpPage(stdout, HelpText)
			return ExitOK
		}
		// index is a topic and not a verb
		if args[0] == "index" {
			helpPage(stdout, IndexHelpText)
			return ExitOK
		}
		if text, ok := verbHelp[args[0]]; ok {
			helpPage(stdout, text)
			return ExitOK
		}
		fmt.Fprintf(stderr, "%s help: no help for %q\n", appName, args[0])
		return ExitUsage
	}
	fmt.Fprintf(stderr, "%s help: takes at most one verb\n", appName)
	return ExitUsage
}

// standardVerbs mirror the standard options. They are described in
// foulpapers(1) and have no page of their own.
var standardVerbs = []string{"help", "version", "license"}

// runStandardVerb implements `foulpapers version` and `foulpapers license`,
// which do what -version and -license do.
func runStandardVerb(verb string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(appName+" "+verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	var std standardOptions
	std.register(fs, false)
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "Run '%s -help' for usage.\n", appName)
		return ExitUsage
	}
	switch {
	case std.help:
		helpPage(stdout, HelpText)
		return ExitOK
	case fs.NArg() > 0:
		fmt.Fprintf(stderr, "%s %s: unexpected argument %q\n", appName, verb, fs.Arg(0))
		return ExitUsage
	}
	return Run([]string{"-" + verb}, stdout, stderr)
}

// runVerb parses the verb's own options, of which there are none beyond
// -h/-help, and runs it.
func runVerb(verb string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(appName+" "+verb, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	var std standardOptions
	std.register(fs, false)
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "Run '%s help %s' for usage.\n", appName, verb)
		return ExitUsage
	}
	if std.help {
		helpPage(stdout, verbHelp[verb])
		return ExitOK
	}
	rest := fs.Args()
	switch {
	case verb == "ingest" && len(rest) == 0:
		fmt.Fprintf(stderr, "%s ingest: needs at least one file\n", appName)
		return ExitUsage
	case verb == "decide" && len(rest) < 2:
		fmt.Fprintf(stderr, "%s decide: needs a finding id and accepted or dismissed\n", appName)
		return ExitUsage
	case verb == "voice" && len(rest) != 1:
		fmt.Fprintf(stderr, "%s voice: needs one file\n", appName)
		return ExitUsage
	case verb == "init" && len(rest) > 0, verb != "ingest" && verb != "init" && verb != "decide" && len(rest) > 1:
		fmt.Fprintf(stderr, "%s %s: unexpected argument %q\n", appName, verb, rest[len(rest)-1])
		return ExitUsage
	}

	if verb == "init" {
		return runInit(stdout, stderr)
	}
	root, err := foulpapers.FindWorkspace(".")
	if err != nil {
		return fail(stderr, err)
	}
	ws, err := foulpapers.OpenWorkspace(root)
	if err != nil {
		return fail(stderr, err)
	}
	defer ws.Close()

	if verb == "ingest" {
		res, err := ws.Ingest(rest...)
		for _, r := range res {
			fmt.Fprintf(stdout, "%-8s %s (%d scenes)\n", r.Action, r.Path, r.EventsWritten)
			for _, warn := range r.StoryWarnings {
				fmt.Fprintf(stderr, "warning: %s: %s\n", r.Path, warn)
			}
		}
		if err != nil {
			return failIngest(stderr, err, len(rest))
		}
		return ExitOK
	}

	if verb == "new" {
		return runNew(ws, rest, stdout, stderr)
	}

	if verb == "decide" {
		return runDecide(ws, rest, stdout, stderr)
	}

	if verb == "voice" {
		return runVoice(ws, rest[0], stdout, stderr)
	}
	if verb == "review" {
		return runReview(ws, nil, rest, stdout, stderr)
	}
	if group, ok := checkGroups[verb]; ok {
		return runReview(ws, group, rest, stdout, stderr)
	}
	if slices.Contains(annotate.Names(), verb) {
		return runReview(ws, []string{verb}, rest, stdout, stderr)
	}

	project := ""
	if len(rest) == 1 {
		project = rest[0]
	} else if project, err = ws.ProjectAt("."); err != nil {
		return fail(stderr, err)
	}
	switch verb {
	case "scenes", "timeline":
		var entries []knowledge.TimelineEntry
		if verb == "scenes" {
			entries, err = ws.Scenes(project)
		} else {
			entries, err = ws.Timeline(project)
		}
		if err != nil {
			return fail(stderr, err)
		}
		for _, e := range entries {
			fmt.Fprintln(stdout, sceneLine(e))
		}
	case "check":
		findings, err := ws.Check(project)
		if err != nil {
			return fail(stderr, err)
		}
		for _, f := range findings {
			fmt.Fprintf(stdout, "%-20s %s: %s\n", f.Kind, f.Document, f.Message)
		}
		orphans, err := ws.Orphans(project)
		if err != nil {
			return fail(stderr, err)
		}
		// listed for the writer to see, and no failure: a fix that was made
		// leaves its decision behind
		for _, o := range orphans {
			note := ""
			if o.Note != "" {
				note = ": " + o.Note
			}
			fmt.Fprintf(stdout, "%-20s %s: %s %s %s from %s%s\n", "orphan-decision", o.Sidecar,
				o.Decision.Decision, o.Check, o.ID, o.At.Format("2006-01-02"), note)
		}
		if len(findings) > 0 {
			return ExitNegative
		}
	}
	return ExitOK
}

// failIngest reports each file that failed on a line of its own. The first, in
// command line order, decides the exit status.
func failIngest(stderr io.Writer, err error, files int) int {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return fail(stderr, err)
	}
	failed := joined.Unwrap()
	for _, e := range failed {
		fail(stderr, e)
	}
	fmt.Fprintf(stderr, "%s ingest: %d of %d files failed\n", appName, len(failed), files)
	return exitCode(failed[0])
}

// runReview lists the open findings of the named checks, or of all of them when
// there are none, and exits 1 when there are any. args holds at most a PATH: a
// project, or a directory or file of one. Without it the project is the one
// the current directory is in.
func runReview(ws *foulpapers.Workspace, checks []string, args []string, stdout, stderr io.Writer) int {
	at := "."
	var under []string
	if len(args) == 1 {
		at, under = args[0], args
		if _, err := os.Stat(at); err != nil {
			return fail(stderr, err)
		}
	}
	project, err := ws.ProjectAt(at)
	if err != nil {
		return fail(stderr, err)
	}
	r, err := ws.Findings(project, under...)
	if err != nil {
		return fail(stderr, err)
	}
	code := ExitOK
	for _, it := range r.Items {
		if !it.Open() || (len(checks) > 0 && !slices.Contains(checks, it.Check)) {
			continue
		}
		code = ExitNegative
		state := ""
		if it.State != "" {
			state = " [" + it.State + "]"
		}
		fmt.Fprintf(stdout, "%s %s:%d %s %s%s\n", it.ID, it.Path, it.Line, it.Check, it.Message, state)
		fmt.Fprintf(stdout, "    %s\n", it.Text)
	}
	missed := r.NoSpelling && (len(checks) == 0 || slices.Contains(checks, annotate.SpellingCheck))
	if missed {
		fmt.Fprintf(stderr, "spelling not checked: %v\n", annotate.ErrNoHunspell)
		// asked for spelling alone, nothing was checked: that is not a pass
		if len(checks) == 1 {
			code = ExitNoInput
		}
	}
	if r.Skipped > 0 {
		fmt.Fprintf(stderr, "not reviewed for their status: %d Markdown file(s)\n", r.Skipped)
	}
	if r.Fountain > 0 {
		fmt.Fprintf(stderr, "not checked yet: %d Fountain file(s)\n", r.Fountain)
	}
	return code
}

// runVoice sets a file's measures beside its project's published writing. It
// is a report, so a measure outside the usual range does not change the exit.
func runVoice(ws *foulpapers.Workspace, file string, stdout, stderr io.Writer) int {
	r, err := ws.Voice(file)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%d words; %d published pieces of %d words or more in the project\n", r.Words, r.Pieces, r.Shortest)
	if r.Words < r.Shortest {
		fmt.Fprintln(stdout, "this file is short, so its figures swing widely")
	}
	if !r.HasRange() {
		fmt.Fprintf(stdout, "too little to compare with: %d are needed\n", r.Needed)
	}
	for _, l := range r.Lines {
		if !r.HasRange() {
			fmt.Fprintf(stdout, "%-28s %7.1f\n", l.Measure, l.Value)
			continue
		}
		mark := ""
		switch {
		case l.Value < l.Low:
			mark = "  below"
		case l.Value > l.High:
			mark = "  above"
		}
		fmt.Fprintf(stdout, "%-28s %7.1f   usual %.1f to %.1f%s\n", l.Measure, l.Value, l.Low, l.High, mark)
	}
	return ExitOK
}

// runDecide records a decision about a finding of the current project.
func runDecide(ws *foulpapers.Workspace, args []string, stdout, stderr io.Writer) int {
	project, err := ws.ProjectAt(".")
	if err != nil {
		return fail(stderr, err)
	}
	d, err := ws.Decide(project, args[0], args[1], strings.Join(args[2:], " "))
	if err != nil {
		return fail(stderr, err)
	}
	for _, sidecar := range d.Sidecars {
		fmt.Fprintf(stdout, "%s %s in %s\n", args[1], args[0], sidecar)
	}
	if d.AddedAttribute {
		fmt.Fprintf(stdout, "added \"*.fp merge=union\" to %s/.gitattributes\n", project)
	}
	return ExitOK
}

// runInit makes the current directory a workspace.
func runInit(stdout, stderr io.Writer) int {
	dir, err := os.Getwd()
	if err != nil {
		return fail(stderr, err)
	}
	if err := foulpapers.InitWorkspace(dir); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "created workspace %s\n", dir)
	return ExitOK
}

// runNew makes a directory, by default the current one, a project.
func runNew(ws *foulpapers.Workspace, args []string, stdout, stderr io.Writer) int {
	dir := "."
	if len(args) == 1 {
		dir = args[0]
	}
	name, err := ws.NewProject(dir)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "created project %s\n", name)
	return ExitOK
}

// sceneLine formats one timeline entry as a single line.
func sceneLine(e knowledge.TimelineEntry) string {
	ev := e.Event
	label := ev.Label
	if label == "" {
		label = "-"
	}
	when := ev.StoryTimeText
	switch {
	case e.InCycle:
		when += " (in a cycle)"
	case e.Unordered:
		when += " (unordered)"
	case e.Undated:
		when = "(undated)"
	}
	return fmt.Sprintf("%-6s %-16s %-24s %s", ev.SceneID, label, when, filepath.Base(e.DocumentPath))
}

// fail reports err on stderr and returns the exit code for its class.
