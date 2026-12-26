// Package orchestrator runs the review->fix loop described in
// fixpoint.yaml: assign lenses to agents, run reviewers in parallel, hand
// findings to the coder, commit each fix round, and stop on convergence.
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/dsaiko/fixpoint/internal/agent"
	"github.com/dsaiko/fixpoint/internal/config"
	"github.com/dsaiko/fixpoint/internal/forge"
	"github.com/dsaiko/fixpoint/internal/gitenv"
	"github.com/dsaiko/fixpoint/internal/issue"
	"github.com/dsaiko/fixpoint/internal/logstore"
	"github.com/dsaiko/fixpoint/internal/model"
	"github.com/dsaiko/fixpoint/internal/prompt"
	"github.com/dsaiko/fixpoint/internal/replay"
	"github.com/dsaiko/fixpoint/internal/review"
	"github.com/dsaiko/fixpoint/internal/target"
	"github.com/dsaiko/fixpoint/internal/verify"
)

// Orchestrator drives one run: it owns the collector, the log store, and the
// parsed prompt templates, and executes rounds until a termination condition.
type Orchestrator struct {
	cfg       *config.Config
	source    config.Source
	collector *target.Collector
	logs      *logstore.Store
	// templates is keyed by prompt NAME, the same identity carried on assignments
	// and written into log filenames -- not by resolved path, so there is one
	// notion of "which lens is this" everywhere.
	templates map[string]*template.Template
	logf      func(format string, args ...any)
	// progress declares the run's STRUCTURE -- which phase a line belongs to -- so
	// the sink can render it. Optional: nil means every call degrades to an ordinary
	// logf line, which is what the tests (and anything embedding the orchestrator)
	// get without arranging for a renderer.
	progress Phaser
	// ci is what the forge reported about the reviewed head, when a provider could
	// be asked. Zero value means "not known", which never blocks a verdict but is
	// recorded in its reasons -- see internal/review.CI.
	ci review.CI
	// material is the round's collected diff, kept so the poster can tell which
	// lines a forge will accept a comment on.
	material string
	// commissioned are findings triage accepted from the pull request's comments,
	// waiting to join round 1. They are kept here rather than injected on the spot
	// because triage runs before the first round exists.
	commissioned []model.Finding
	// triageStep is that pass's I/O record, held until there is a round to bill it
	// to. Triage runs before round 1 and still costs tokens; a step that vanished
	// from the summary would make the run's reported cost wrong.
	triageStep model.StepStat
	// threads are the pull request's OPEN UNANSWERED review conversations, read
	// once at start. Empty for every target that is not a pull request, and for a
	// forge that cannot be asked.
	//
	// A thread leaves this list the moment it has been answered -- declined by
	// triage, or replied to by the session that fixed it. That is what makes a
	// conversation answerable at most once per run: conversations() renders this
	// list into every coder prompt and postReplies refuses an id that is not in it,
	// so a thread still here after N sessions is one no session has answered.
	threads []forge.Thread
	// threadsLogin is the account this run posts under, as read when threads were.
	// Empty when no conversations were read, and then nothing in them is ours --
	// the same answer forge gives for an unknown account.
	threadsLogin string
	// commissionedThreads are the threads triage turned into issues, so a reply can
	// be matched against the session that owes it. Each such thread is answered by
	// the ONE session fixing its issue; another session naming it is answering a
	// question that was not asked of it.
	commissionedThreads map[string]bool
	// task is the text of target.task, read once by loadTask before any agent runs.
	task string
	// gitExclude holds the logs dir as a repo-relative path when it lives
	// inside target.path, so round commits and clean checks never touch the
	// run's own logs.
	gitExclude []string
	// verifyBaseline is how the project's checks behaved before any fix round, so
	// a pre-existing failure is not blamed on this run. Captured once at startup.
	verifyBaseline verify.Report
	// verifyEverPassed names every check that passed on at least one gate run in
	// the round loop. Read against the baseline at the end of the run: a check red
	// there that never once went green was never verified by this run at all, and
	// under no_regressions nothing else in the loop would have said so.
	verifyEverPassed map[string]bool
	// forkProbeAdvisory downgrades an UNANSWERABLE fork probe to a warning. Set
	// only by ResolvePR (the --check path), where nothing from the target executes
	// and no agent starts; a definite fork answer refuses on every path.
	forkProbeAdvisory bool
	// verifyEnv is the environment the gate's commands run with: fixpoint's, minus
	// the agents' credentials. Verify commands are argv the TARGET can supply, so
	// running them with everything the agents deliberately do not see is the one
	// place the env filtering could be walked around. Computed once at startup.
	verifyEnv []string
	// infraBackoff overrides the implement pipeline's retry waits; empty means
	// the shipped schedule. Set only by tests, which must not sleep for real
	// minutes to exercise the breaker.
	infraBackoff []time.Duration
	// diskFree reports free bytes at a path; nil means implement.DiskFree. Set
	// only by tests: the BETWEEN-TASK disk guard cannot otherwise be reached,
	// because a threshold high enough to trip it also trips the preflight check
	// that runs first -- which is how the guard came to be dead in the whole
	// suite (review run 20260814-012440).
	diskFree func(string) (int64, bool)
	// ledger groups raw observations into issues and carries their state across
	// rounds, so a problem two agents both reported costs one slot, not two.
	ledger *issue.Ledger
	// overrides names the CLI assertions that shaped this run, for the journal:
	// fix rounds are authorized by flag, never by config, so the bundle files alone
	// do not explain why editing was permitted.
	overrides []string
	// journalWarn keeps a broken journal to ONE warning. A full disk would
	// otherwise emit a line per transition and bury the run's real output.
	journalWarn sync.Once
	// preflight* memoize the guards. Both run() and Ping call them -- Ping because
	// -check-live reaches it WITHOUT going through run() -- and on the run path
	// that would otherwise repeat the git probes and, worse, print the
	// repo-supplied-git-config WARNING twice for one target. The guards are pure
	// reads of a target that does not change mid-run, so one answer holds.
	//
	// preflightAgents records the STRENGTH of the memoized answer: --check runs the
	// weaker no-agent variant (see PreflightGuardsNoAgent), and that answer must not
	// satisfy a later agent-invoking caller, which inspects strictly more.
	//
	// The memo is deliberately INVALIDATED once, by recheckPreflightGuards, at the
	// `gh pr checkout` inside Prepare: "the target does not change mid-run" does not
	// hold across a branch switch, because git config is branch-conditional.
	preflightMu     sync.Mutex
	preflightDone   bool
	preflightAgents bool
	preflightErr    error
	// warnedGuard keeps each guard warning to one line per run. The guards run a
	// second time after a pr checkout (recheckPreflightGuards), and a target whose
	// trust the operator asserted would otherwise print the identical warning
	// twice; a checkout that ACTIVATES further settings produces a different
	// message, which still gets printed.
	warnedGuard map[string]bool
	// heartbeatEvery is how often runAgent's progress line fires. It is a field
	// defaulting to heartbeatDefault rather than a bare const so a test can shorten
	// it: the tick body is the only thing that makes the heartbeat goroutine touch
	// logf, so without a seam the join below it (hb.Wait) is unobservable and could
	// be deleted with the whole suite still green.
	heartbeatEvery time.Duration
	// journalWrite is how a transition reaches the journal. It is a field holding
	// o.logs.Journal rather than a direct call, so a test can inject a failing
	// writer: "a journal failure never fails the run" is a load-bearing property
	// (its whole point is that losing an audit artifact must not discard fixes that
	// already passed verification), and a filesystem cannot be relied on to fail on
	// demand -- a read-only path still succeeds for root, which CI often is.
	journalWrite func(typ string, round int, data any) error
	// replay serves agent replies from a finished run's recording instead of from
	// an agent, when -replay named one. nil is the ordinary live run.
	//
	// It sits here rather than behind agent.Run because the recording is keyed by
	// the invocation's IDENTITY -- round, role, agent, lens -- and agent.Run is
	// handed none of that: it takes a command and a prompt. runAgentIn is the one
	// place that knows both, which is also why it is the one place that records.
	replay *replay.Source
}

// openJournal writes the run's first record and reports where the journal lives.
//
// It is called from the middle of run(), not the top, because this is the first
// point at which writing a TRANSITION record is safe. The symlink check that
// immediately precedes it is what establishes that an artifact write lands inside
// the lexical logs exclusion rather than somewhere a later `git add -A` would sweep
// into a commit -- and every record from here on is followed by rounds that commit.
// Journaling the gates above would mean writing through exactly the redirected path
// that check exists to refuse.
//
// Run's closing EvRunFinished is deliberately NOT gated this way, so a run refused
// by a gate still leaves a one-record journal naming the refusal. That write carries
// no commit-sweep exposure, because nothing commits after it. The one refusal it is
// NOT safe after is the symlink check's own: writing outside the target is the other
// half of what that check prevents, so Run skips both closing writes on that path.
func (o *Orchestrator) openJournal() {
	o.journal(model.EvRunStarted, 0, model.JournalRunStarted{
		Config:        o.source.Config,
		Gate:          o.source.Gate,
		Mode:          string(o.cfg.Target.Mode),
		Path:          o.cfg.Target.Path,
		Strategy:      string(o.cfg.Roles.Review.Strategy),
		ReviewOnly:    o.cfg.Loop.ReviewOnly,
		MaxIterations: o.cfg.Loop.MaxIterations,
		Overrides:     o.overrides,
	})
	if p := o.logs.JournalPath(); p != "" {
		o.logf("journal: %s", p)
	}
}

// journal records one state transition, best-effort.
//
// A journal failure never fails the run. The journal is an audit artifact; losing
// it must not discard fixes that already passed verification and were committed.
// The inverse -- failing the run to protect the audit trail -- would make the
// observability feature the most likely cause of a lost round.
func (o *Orchestrator) journal(typ string, round int, data any) {
	if err := o.journalWrite(typ, round, data); err != nil {
		o.journalWarn.Do(func() {
			o.logf("WARNING: run journal unavailable (%v); the run continues without it", err)
		})
	}
}

// New sets up the log store, parses every referenced prompt and renders it once
// with the zero value of its role's data type (so a placeholder belonging to the
// wrong role fails now rather than mid-run), and wires the collector and its
// log-directory exclusion. It returns an orchestrator ready to Run.
//
// New does NOT perform the config-level startup validation (agents defined and
// on PATH, strategy satisfiable): that lives in config.Validate, which the
// caller must run beforehand.
//
// It takes the whole *config.Loaded rather than a Config and a Source, because a
// run is defined by all three of its parts: the effective configuration, the files
// it was built from, and the flag assertions that authorized it. Splitting them at
// this boundary is how the last one went unrecorded.
func New(l *config.Loaded, logf func(string, ...any)) (*Orchestrator, error) {
	cfg, source := l.Config, l.Source
	logs, err := logstore.New(cfg.Logs)
	if err != nil {
		return nil, err
	}
	// Parse every referenced prompt up front (part of startup validation) and
	// render it once with the zero value of its role's data type, so a
	// placeholder belonging to the other role fails now instead of mid-run.
	templates := map[string]*template.Template{}
	load := func(name, path string, data any) error {
		// Parsing is cached per name, but the render check runs for every
		// (name, role) pairing: the same file may serve both roles, and
		// skipping the second role would let its placeholders fail mid-run.
		t, ok := templates[name]
		if !ok {
			var err error
			t, err = prompt.Load(path)
			if err != nil {
				return err
			}
		}
		if _, err := prompt.Render(t, data); err != nil {
			return err
		}
		templates[name] = t
		return nil
	}
	if err := loadImplementTemplates(cfg, load); err != nil {
		return nil, err
	}
	if cfg.Review.Refute != "" {
		if err := load(cfg.Review.Refute, cfg.Review.RefutePath, prompt.RefuteData{}); err != nil {
			return nil, err
		}
	}
	if t := cfg.Roles.Triage; t.Prompt != "" {
		if err := load(t.Prompt, t.PromptPath, prompt.TriageData{}); err != nil {
			return nil, err
		}
	}
	if err := loadCreateTemplates(cfg, load); err != nil {
		return nil, err
	}
	if j := cfg.Roles.Judge; j.Prompt != "" {
		if err := load(j.Prompt, j.PromptPath, prompt.JudgeData{}); err != nil {
			return nil, err
		}
	}
	for _, l := range cfg.Roles.Review.Prompts {
		if err := load(l.Prompt, l.PromptFile(), prompt.ReviewData{}); err != nil {
			return nil, err
		}
	}
	if err := checkTaskIsUsed(l, templates, logf); err != nil {
		return nil, err
	}
	if err := warnTaskUnseen(cfg, templates, logf); err != nil {
		return nil, err
	}
	o := &Orchestrator{
		cfg:          cfg,
		source:       source,
		collector:    target.New(cfg.Target),
		logs:         logs,
		templates:    templates,
		logf:         logf,
		ledger:       issue.NewLedger(),
		overrides:    l.Overrides.Applied(),
		journalWrite: logs.Journal,
		verifyEnv:    agent.EnvWithoutCredentials(cfg.Agents),

		heartbeatEvery: heartbeatDefault,
	}
	// A `gh pr checkout` invalidates the preflight's verdict on the target, so the
	// gates run again the moment it lands -- before Prepare's own next git command.
	o.collector.OnCheckout(o.recheckPreflightGuards)
	// fixpoint's own git commands get the credential-stripped environment, the
	// same one the verify gate gets: `git add` can execute a clean filter the
	// tree names and the operator's global config defines, and that child
	// process must not inherit the model and forge secrets withheld from every
	// agent (review run 20260813-161029).
	o.collector.UseGitEnv(o.verifyEnv)
	// Exclude the template's literal prefix, not the rendered path: the rendered
	// path changes every run (and every round), so only the static base is a
	// stable pathspec for commits, clean checks, and collection.
	if rel, err := logsDirWithin(cfg.Logs.StaticBase(), cfg.Target.Path); err == nil && rel != "" {
		// "." would mean "exclude the whole repository": GitClean and Commit
		// would then see every tree as clean and silently skip all changes.
		if rel == "." {
			return nil, fmt.Errorf("logs.dir %s: its literal prefix resolves to target.path itself; put the logs under a subdirectory so round commits and clean checks can exclude them", cfg.Logs.Dir)
		}
		o.gitExclude = []string{rel}
		// Also keep the logs out of the material the collector gathers, so later
		// rounds never review the run's own prompts and outputs (directory walks
		// and untracked-file listings), not just the git commits/clean checks.
		o.collector.ExcludeLogs(rel)
	}
	return o, nil
}

// warnTaskUnseen says when the refuters or the judge will weigh findings about a task
// their own prompt does not show them. Only a warning: the lens still checks the task,
// and a project's own prompt may predate the placeholder.
func warnTaskUnseen(cfg *config.Config, templates map[string]*template.Template, logf func(string, ...any)) error {
	if cfg.Target.Task == "" {
		return nil
	}
	const probe = "fixpoint-task-probe"
	for _, p := range []struct {
		name string
		data any
	}{
		{cfg.Review.Refute, prompt.RefuteData{Task: probe}},
		{cfg.Roles.Judge.Prompt, prompt.JudgeData{Task: probe}},
	} {
		if p.name == "" {
			continue
		}
		text, err := prompt.Render(templates[p.name], p.data)
		if err != nil {
			return err
		}
		if !strings.Contains(text, probe) {
			logf("WARNING: target.task is set, but the prompt %s does not use {{.Task}}: it can throw out an unmet point because a comment in the code calls it deliberate", config.LensName(p.name))
		}
	}
	return nil
}

// checkTaskIsUsed refuses a config where target.task and the {{.Task}} placeholder
// do not come together. A lens that asks for a task the config never names would
// review against an empty one, find nothing unmet, and let the run approve; a task
// no lens reads is a check that looks configured and never happens.
//
// In a fix run the coder has to read it too, and that is enough on its own: the task
// is then what keeps fixes inside its scope, whichever lenses found the defects. A
// coder prompt without it is refused even when a lens has it, because the contract
// would offer a verdict about a task the coder was never shown.
//
// -review-only over such a fix config leaves the coder out, and with it the only
// reader of the task. The config is still a valid one, so the run only says so.
//
// It renders rather than searching the template source, so a mention inside a
// comment does not count as use.
func checkTaskIsUsed(l *config.Loaded, templates map[string]*template.Template, logf func(string, ...any)) error {
	const probe = "fixpoint-task-probe"
	cfg := l.Config
	used := false
	for _, l := range cfg.Roles.Review.Prompts {
		reads, err := lensReadsTask(templates[l.Prompt])
		if err != nil {
			return err
		}
		if !reads {
			continue
		}
		used = true
		if cfg.Target.Task == "" {
			return fmt.Errorf("roles.review.prompts: %s checks the change against a task, and this config names none -- set target.task, or drop the lens", config.LensName(l.Prompt))
		}
	}
	coder := cfg.Roles.Coder.Prompt
	// Without the flag, a review-only config has no fix run its coder could belong to.
	fixes := coder != "" && (!cfg.Loop.ReviewOnly || l.Overrides.ReviewOnly)
	if cfg.Target.Task != "" && fixes && !cfg.IsImplement() {
		shown, err := coderIsShown(templates[coder], probe)
		if err != nil {
			return err
		}
		switch {
		case cfg.Loop.ReviewOnly:
			if shown && !used {
				logf("WARNING: nothing in this review checks target.task: only the coder of this config reads it, and -review-only leaves the coder out -- add review-acceptance to roles.review.prompts to check the change against it")
				used = true
			}
		case !shown:
			return fmt.Errorf("target.task is set but roles.coder.prompt (%s) does not use {{.Task}}, so the coder would not know what the change was asked to do -- add the placeholder, or drop the key", config.LensName(coder))
		default:
			used = true
		}
	}
	if cfg.Target.Task != "" && !used {
		return errors.New("target.task is set but no lens in roles.review.prompts uses {{.Task}}, so nothing would check it -- add review-acceptance, or drop the key")
	}
	return nil
}

// lensReadsTask reports whether a review lens shows its reviewer the task.
func lensReadsTask(tmpl *template.Template) (bool, error) {
	const probe = "fixpoint-task-probe"
	text, err := prompt.Render(tmpl, prompt.ReviewData{Task: probe})
	return strings.Contains(text, probe), err
}

// coderIsShown reports whether a coder prompt shows the task in both sessions it is
// rendered for: a fix, and the correction after a failed check.
func coderIsShown(tmpl *template.Template, task string) (bool, error) {
	for _, d := range []prompt.FixData{
		{Round: 1, Findings: "a finding", Task: task},
		{Round: 1, Findings: "a finding", Task: task, Verification: "a failed check"},
	} {
		text, err := prompt.Render(tmpl, d)
		if err != nil {
			return false, err
		}
		if !strings.Contains(text, task) {
			return false, nil
		}
	}
	return true, nil
}

// loadCreateTemplates parses the editor and create-phase prompts, eagerly like
// every other template New loads: a missing one must fail before any agent
// process starts, not mid-pipeline after the propose sessions were paid for.
// Split out of New only for the complexity budget.
// loadImplementTemplates parses the coder and planner prompts. The coder's
// data type follows the pipeline: an implement coder builds tasks, a loop
// coder fixes findings, and rendering with the wrong zero value would refuse
// the right template at startup.
func loadImplementTemplates(cfg *config.Config, load func(name, path string, data any) error) error {
	if cfg.Roles.Coder.Prompt != "" {
		var coderData any = prompt.FixData{}
		if cfg.IsImplement() {
			coderData = prompt.TaskData{}
		}
		if err := load(cfg.Roles.Coder.Prompt, cfg.Roles.Coder.PromptFile(), coderData); err != nil {
			return err
		}
	}
	if p := cfg.Roles.Planner; p.Prompt != "" {
		if err := load(p.Prompt, p.PromptPath, prompt.PlanData{}); err != nil {
			return err
		}
	}
	return nil
}

func loadCreateTemplates(cfg *config.Config, load func(name, path string, data any) error) error {
	if e := cfg.Roles.Editor; e.Prompt != "" {
		if err := load(e.Prompt, e.PromptPath, prompt.EditorData{}); err != nil {
			return err
		}
	}
	for _, cp := range []struct {
		name, path string
		data       any
	}{
		{cfg.Create.Propose, cfg.Create.ProposePath, prompt.ProposeData{}},
		{cfg.Create.Critique, cfg.Create.CritiquePath, prompt.CritiqueData{}},
		{cfg.Create.Object, cfg.Create.ObjectPath, prompt.ObjectData{}},
	} {
		if cp.name == "" {
			continue
		}
		if err := load(cp.name, cp.path, cp.data); err != nil {
			return err
		}
	}
	return nil
}

// Phaser receives the run's structure: which block is open, and what closed it.
// internal/runlog implements it; anything that only wants the text can ignore it
// and read logf, which every phase call also has a plain equivalent for.
type Phaser interface {
	Rulef(format string, args ...any)
	Phasef(format string, args ...any)
	EndPhasef(format string, args ...any)
	Progressf(format string, args ...any)
}

// WithProgress installs the structure sink and returns o, so a caller can build
// and configure in one expression. Safe to call with nil.
func (o *Orchestrator) WithProgress(p Phaser) *Orchestrator {
	o.progress = p
	return o
}

// WithReplay serves this run's agent invocations from src rather than invoking
// anything. See internal/replay for what a replay is and is not faithful to.
func (o *Orchestrator) WithReplay(src *replay.Source) *Orchestrator {
	o.replay = src
	return o
}

// Replaying reports whether agents are being served from a recording, so the
// caller can report the divergence afterwards.
func (o *Orchestrator) Replaying() *replay.Source { return o.replay }

// replayDir is the recording this run is being served from, or "" for a live run.
// It goes into the summary so a replayed run can never be mistaken for one that
// spent what it reports -- see model.RunSummary.ReplayedFrom.
func (o *Orchestrator) replayDir() string {
	if o.replay == nil {
		return ""
	}
	return o.replay.Dir()
}

// rule, phase, endPhase and progress are the four structural log calls. Each
// falls back to an ordinary line when no sink is installed, so the orchestrator
// never has to ask whether one is -- and a test reading the log still sees every
// word, just without the shape.
func (o *Orchestrator) rulef(format string, args ...any) {
	if o.progress != nil {
		o.progress.Rulef(format, args...)
		return
	}
	o.logf("=== "+format+" ===", args...)
}

func (o *Orchestrator) phasef(format string, args ...any) {
	if o.progress != nil {
		o.progress.Phasef(format, args...)
		return
	}
	o.logf(format, args...)
}

func (o *Orchestrator) endPhasef(format string, args ...any) {
	if o.progress != nil {
		o.progress.EndPhasef(format, args...)
		return
	}
	o.logf(format, args...)
}

func (o *Orchestrator) progressf(format string, args ...any) {
	if o.progress != nil {
		o.progress.Progressf(format, args...)
		return
	}
	o.logf(format, args...)
}

// logsDirWithin returns the logs dir as a path relative to the target root if
// it lives inside it, "" otherwise.
//
// It measures twice. The LEXICAL form comes first and wins whenever it says
// "inside", because it is the form checkLogsNotSymlinked walks: a logs path that
// is lexically inside the target but reached through a symlink must still set the
// exclusion, so that check can see it and refuse the run.
//
// Only when the lexical form says "outside" is the CANONICAL form tried, because
// the two operands are not normalized the same way: config.ProjectRoot returns a
// symlink-resolved root (which a relative logs.dir is anchored to), while
// Config.anchor leaves an absolute target.path exactly as written. So
// `target.path: /tmp/checkout` with the default logs.dir compares
// /private/tmp/checkout/.fixpoint against /tmp/checkout -- one physical directory
// under two spellings, which Rel reads as two separate trees. Dropping the
// exclusion there is not benign: git runs with cmd.Dir = target.path, i.e. the
// same physical repository, so the run's own prompts and raw outputs would be
// staged into a round commit, collected as material for later rounds, and read as
// dirt by the clean checks. internal/target resolves both sides for exactly this
// case (fileScope, WorktreeOutOfScope).
//
// Retrying canonically can only ADD an exclusion, never remove one, so it cannot
// weaken either check that consumes the result.
func logsDirWithin(logsDir, root string) (string, error) {
	absLogs, err := filepath.Abs(logsDir)
	if err != nil {
		return "", err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if rel, ok := relWithin(absRoot, absLogs); ok {
		return rel, nil
	}
	rel, _ := relWithin(resolveExisting(absRoot), resolveExisting(absLogs))
	return rel, nil
}

// relWithin returns child as a slash-separated path relative to parent, and
// whether it lies inside parent at all. "." (child IS parent) counts as inside;
// the caller refuses that shape with its own message.
func relWithin(parent, child string) (string, bool) {
	rel, err := filepath.Rel(parent, child)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// resolveExisting returns path with the symlinks in it resolved, resolving the
// deepest leading part that exists on disk and re-appending the rest.
// filepath.EvalSymlinks refuses a path with a missing component, and the logs
// directory usually does not exist yet -- the first round creates it -- while the
// symlinked component that makes two spellings of one directory disagree
// (/tmp -> /private/tmp) is always one that does exist. A path where nothing
// resolves keeps its lexical form: there is nothing better to compare.
func resolveExisting(path string) string {
	rest := ""
	for cur := path; ; {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return path
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// errLogsRedirected marks the symlinked-logs refusal so Run can recognize it and
// suppress its own closing writes. Those writes go through the very path the check
// refused, so they would create a directory and drop artifacts wherever the
// checkout pointed the logs dir -- the second half of what the check exists to
// prevent (see checkLogsNotSymlinked and Run).
var errLogsRedirected = errors.New("logs directory is redirected by a symlink")

// checkLogsNotSymlinked verifies that no path component of the in-target logs
// directory is a symlink, so artifacts cannot be redirected outside the lexical
// logs exclusion (o.gitExclude) and swept into a round commit, nor written outside
// the target at all. It is a no-op when the logs dir lives outside the target
// (o.gitExclude unset) or when the logs path does not exist yet (it will then be
// created as a real directory). Called after Prepare because a PR checkout can
// change the path from a plain directory into a symlink -- and again from Run
// before the closing writes, which happen even when the run ended before that
// first call (see Run).
func (o *Orchestrator) checkLogsNotSymlinked() error {
	if len(o.gitExclude) == 0 {
		return nil
	}
	root, err := filepath.Abs(o.cfg.Target.Path)
	if err != nil {
		return err
	}
	cur := root
	for _, comp := range strings.Split(filepath.ToSlash(o.gitExclude[0]), "/") {
		cur = filepath.Join(cur, comp)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil // not yet created; ensureDir will make it a real directory
			}
			return fmt.Errorf("inspect logs path %s: %w", cur, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: logs path component %s is a symlink; the prepared target (e.g. a PR) may have redirected the logs directory to bypass the artifact exclusion and leak prompts/outputs into a commit. Point logs.dir outside the target, or remove the symlink", errLogsRedirected, cur)
		}
	}
	return nil
}

// Run executes the full loop and always writes a run summary before
// returning. The returned summary's Termination field says how it ended.
func (o *Orchestrator) Run(ctx context.Context) (*model.RunSummary, error) {
	sum := &model.RunSummary{
		StartedAt:  time.Now(),
		ConfigPath: o.source.Config,
		Sources: model.RunSources{
			Config:  o.source.Config,
			Extends: o.source.Extends,
			Gate:    o.source.Gate,
			Agents:  o.source.Agents,
			Prompts: o.source.Prompts,
		},
		Mode:                string(o.cfg.Target.Mode),
		PR:                  o.cfg.Target.PR,
		Path:                o.cfg.Target.Path,
		Strategy:            string(o.cfg.Roles.Review.Strategy),
		ReviewOnly:          o.cfg.Loop.ReviewOnly,
		MaxIterations:       o.cfg.Loop.MaxIterations,
		MaxFindingsPerRound: o.cfg.Loop.MaxFindingsPerRound,
		FixAt:               model.NormalizeSeverity(o.cfg.Loop.FixAt),
		Overrides:           o.overrides,
		CommitPolicy:        o.cfg.Loop.CommitPolicy,
		Coder:               o.cfg.Roles.Coder.Agent,
		Create:              o.cfg.IsCreate(),
		ReplayedFrom:        o.replayDir(),
	}
	err := o.run(ctx, sum)
	sum.FinishedAt = time.Now()
	// Recognize the refusal BEFORE recordRunError, which returns nil for a
	// cancellation and would erase both the marker and the text.
	redirected, refusal := errors.Is(err, errLogsRedirected), err
	if err != nil {
		err = recordRunError(ctx, sum, err)
	}
	// run() only reaches checkLogsNotSymlinked when Prepare SUCCEEDED, but the
	// checkout Prepare performs is itself what can plant the symlink: a pr run whose
	// `gh pr checkout` turned the in-target logs dir into a link and then failed (or
	// was canceled) on a later Prepare step returns an error that is not
	// errLogsRedirected, and used to write both closing artifacts straight through
	// the planted link. The closing writes are the thing being protected, so decide
	// here -- where they happen -- rather than trusting how the run ended. The check
	// is a no-op unless the logs dir lives inside the target.
	if !redirected {
		if cerr := o.checkLogsNotSymlinked(); errors.Is(cerr, errLogsRedirected) {
			redirected, refusal = true, cerr
			// A run that otherwise SUCCEEDED has no other way to report this: the
			// refusal suppresses both closing writes, so leaving err nil would exit 0
			// and print a converged outcome for a run whose journal and summary do not
			// exist. recordRunError demotes that outcome to LoopTermination and marks
			// the run itself failed. An error already recorded stands -- it came first,
			// and this one is reported to the log either way.
			if err == nil {
				err = recordRunError(ctx, sum, cerr)
			}
		}
	}
	// A run refused because the logs path is symlinked writes NOTHING: both closing
	// writes reach Store.ensureDir, which resolves the link at syscall time and would
	// create the run directory -- plus the journal and summary in it -- at whatever
	// path the checkout pointed the logs dir to. Keeping artifacts out of such a path
	// is half of what the check is for, so the refusal is reported to the log instead.
	if redirected {
		o.logf("WARNING: no journal or summary written: %v", refusal)
		return sum, err
	}
	// Journal the outcome BEFORE writing the summary, so the ordering on disk
	// matches reality: the summary is a whole-run rewrite that can itself fail,
	// and its failure is exactly when the journal has to already hold the verdict.
	o.journal(model.EvRunFinished, 0, model.JournalRunFinished{
		Termination:     sum.Termination,
		LoopTermination: sum.LoopTermination,
		Rounds:          len(sum.Rounds),
		Error:           sum.Error,
	})
	if mdPath, werr := o.logs.Summary(sum); werr != nil {
		o.logf("WARNING: failed to write summary: %v", werr)
	} else {
		o.logf("summary written: %s", mdPath)
	}
	return sum, err
}

// recordRunError records a failed run in the summary and returns what Run should
// hand back to the CLI: nil for a clean interruption, the error otherwise.
//
// It applies to EVERY non-nil error, including one raised after the loop already
// set a termination. The closing round runs after that point, so a failed final
// reviewer, coder, collection, or commit used to reach the CLI while the summary
// and the journal still recorded converged / all-rejected / max-iterations with no
// error -- durable artifacts claiming success for work that failed.
//
// Cancellation mid-step (e.g. Ctrl-C while the coder runs) surfaces as that step's
// error -- typically a kill message from agent.Run. It is recorded as an
// interruption, like the loop's own ctx checks do, so the summary distinguishes
// "user stopped it" from "it failed". A dirty tree left behind because the
// interrupt-time stash failed is a hard failure, not a clean interruption: it is
// surfaced and recorded even though ctx was canceled, so the user is never told
// the run stopped cleanly while unreconciled edits sit in the tree.
func recordRunError(ctx context.Context, sum *model.RunSummary, err error) error {
	if ctx.Err() != nil && !errors.Is(err, errInterruptedTreeDirty) {
		// A cancellation during the closing round is still an interruption of the
		// RUN, so markInterrupted demotes the loop's own outcome to LoopTermination
		// rather than letting "converged" stand and exit 0 over closing work the
		// operator stopped part-way.
		markInterrupted(sum)
		return nil
	}
	// Keep the loop's own outcome visible: "the loop converged but the closing
	// round failed" is a different fact from "the run failed", and the exit status
	// has to report the failure either way.
	if sum.Termination != "" && sum.Termination != model.TermError {
		sum.LoopTermination = sum.Termination
	}
	sum.Termination = model.TermError
	sum.Error = err.Error()
	return err
}

// markInterrupted records that the operator stopped the run, keeping whatever the
// LOOP had already decided visible in LoopTermination.
//
// The closing phase runs after the loop has set its termination, so a Ctrl-C there
// used to leave "converged" standing: the run reported a clean finish and exited 0
// (model.ExitCode) while configured closing work was left undone -- against the
// CLI's contract that an interruption exits 1. "The loop converged but the operator
// stopped the closing phase" is the same shape as "the loop converged but the
// closing round failed", so it is recorded the same way.
//
// An outcome that is already interrupted or error is left alone: it is not the
// loop's own verdict to preserve, and copying it into LoopTermination would make
// the summary print the same word twice.
func markInterrupted(sum *model.RunSummary) {
	if sum.Termination != "" && sum.Termination != model.TermInterrupted && sum.Termination != model.TermError {
		sum.LoopTermination = sum.Termination
	}
	sum.Termination = model.TermInterrupted
}

func (o *Orchestrator) run(ctx context.Context, sum *model.RunSummary) error {
	o.warnArgModePrompts()
	o.warnInheritedEnv()
	o.warnTargetSuppliedCommand()

	// A create run is its own pipeline: no coder, no verify gate, no forge, no
	// git requirement -- its agents run inside a snapshot COPY of the assignment
	// (which carries no .git, so the branch-conditional git hardening below has
	// nothing to act on), and its only write to the world is the deliverable,
	// published atomically at the end. Everything from here down is loop
	// machinery a create run does not have.
	// The create and implement pipelines dispatch here, before the loop
	// machinery: neither has a pre-existing tree for it to act on. Implement's
	// trust gate runs inside runImplement -- the coder edits files steered by
	// an untrusted document, exactly the assertion -trusted-target exists for
	// (DESIGN.md §7.3).
	//
	// runPipeline runs the logs-symlink guard itself, before either pipeline
	// writes its first artifact.
	if handled, err := o.runPipeline(ctx, sum); handled {
		return err
	}

	// Enforce the fix-round trust gate; see checkFixTrust for the rationale.
	if err := o.checkFixTrust(); err != nil {
		return err
	}

	if err := o.PreflightGuards(ctx); err != nil {
		return err
	}

	// Cheap read-only git checks first. Fix rounds commit; require a clean
	// git tree so every round commit contains exactly the coder's changes and
	// nothing of yours. PR review requires a clean tree too, even review-only:
	// gh pr checkout can preserve unrelated tracked edits and untracked files,
	// which Collect would otherwise fold into the PR diff and misattribute the
	// resulting findings to the PR.
	requireCleanTree := !o.cfg.Loop.ReviewOnly || o.cfg.Target.Mode == config.ModePR
	if err := o.requireGitRepoForFix(ctx); err != nil {
		return err
	}
	// A run that writes claims the repository: root check, whole-repository lock,
	// clean tree. Review-only directory runs read and never write, so they skip all
	// three -- they neither take the lock nor are blocked by one.
	if requireCleanTree {
		release, err := o.claimRepo(ctx)
		if err != nil {
			return err
		}
		defer release()
	}

	// Which pull request, when nobody said. Behind the guards and the lock above,
	// and ahead of everything that reads the number -- the summary here, and later
	// the checkout, the posting and the triage.
	if err := o.resolvePR(ctx, sum); err != nil {
		return err
	}

	// Then ping (spends a little on each agent), then Prepare (may mutate
	// state -- pr checkout): each stage fails before the next spends more.
	if o.cfg.Ping() {
		o.phasef("PREFLIGHT  pinging %d agent(s)", len(o.activeAgentNames()))
		if err := o.Ping(ctx); err != nil {
			o.endPhasef("PREFLIGHT  failed")
			return err
		}
		o.endPhasef("PREFLIGHT  every agent responded")
	}

	// Prepare can switch branches (pr mode runs gh pr checkout), which invalidates
	// what the preflight above learned: git config is branch-conditional, so an
	// includeIf "onbranch:..." can activate an execution-capable setting that was
	// inert on the branch the preflight inspected. The gates therefore run again
	// from inside Prepare, the instant the checkout lands and before Prepare's own
	// next git command -- see recheckPreflightGuards, wired in New.
	if err := o.collector.Prepare(ctx); err != nil {
		return err
	}

	// The logs exclusion (o.gitExclude) is a LEXICAL path fixed before Prepare,
	// but Prepare can check out a PR that turns the in-target logs directory into
	// a symlink pointing back into the repository. Artifacts written through such
	// a symlink land under a different physical path that the lexical exclusion
	// misses, so `git add -A` would stage them and a fix commit push prompts and
	// raw agent output (which can carry secrets past the redactor). Recheck here,
	// after the checkout that could have introduced the symlink and before any
	// artifact is written.
	if err := o.checkLogsNotSymlinked(); err != nil {
		return err
	}

	o.openJournal()

	// The pre-Prepare clean check above protects the checkout itself, but
	// Prepare then switches branches (pr mode runs gh pr checkout) without
	// rechecking. A checkout can leave the new branch dirty -- previously
	// ignored files surface, checkout hooks run -- and those pre-existing
	// changes would then be attributed to the coder and swept into a round
	// commit by git add -A. Re-check for fix runs so a dirty checked-out tree
	// aborts before any coder edits. PR review-only re-checks too, so the
	// checkout's leftovers never reach the collected diff (see requireCleanTree).
	if requireCleanTree {
		if err := o.ensureCleanTree(ctx, "working tree is dirty after preparing the target (e.g. gh pr checkout); commit, stash, or clean the checked-out branch so the review sees only the PR's changes (and round commits contain only the coder's fixes)"); err != nil {
			return err
		}
	}

	// Capture the verification baseline on the pristine tree: after the clean-tree
	// checks (so nothing of the operator's is in it) and before any coder edits (so
	// a pre-existing failure is attributable to the project, not to this run).
	o.captureVerifyBaseline(ctx)

	// WHICH commit all of the above is about, pinned before any of it is read, and
	// which repository that commit is in -- a commit alone does not name a destination.
	o.recordReviewedHead(ctx, sum)
	o.recordReviewedRepo(ctx, sum)

	// What the forge already knows about this head, read once before the panel
	// runs so the reviewers' own context and the verdict see the same answer.
	o.readForgeChecks(ctx, sum)
	o.readForgeThreads(ctx)
	// Decide what those conversations commission, before any of them has been read
	// three times by three coder sessions and answered by none. Optional: without
	// roles.triage the threads stay context, which is what every run before this did.
	o.triageConversations(ctx)

	// Where the run's commits begin, for a per_run squash at the end. Captured on the
	// same pristine tree as the verification baseline: everything after this point is
	// the run's own work and nothing of the operator's.
	runBase, err := o.resolveRunBase(ctx)
	if err != nil {
		return err
	}

	cleanStreak := 0
	for round := 1; round <= o.cfg.Loop.MaxIterations; round++ {
		done, err := o.runRound(ctx, round, sum, &cleanStreak)
		if err != nil {
			return err
		}
		if done {
			return o.finishRun(ctx, sum, runBase)
		}
	}
	sum.Termination = model.TermMaxIterations
	return o.finishRun(ctx, sum, runBase)
}

// resolveRunBase reports the commit the run starts from, for the per_run squash
// in squashRun -- or "" for a run that cannot commit at all.
//
// Only a run that commits has a base worth resolving. A review-only run never
// does, so squashRun skips itself for one rather than reading the unresolved "" as
// an unborn branch -- and asking for HEAD would break the
// one target that has no HEAD to give: a directory that is not a repository. That
// target is supported on purpose (Collect falls back to a filesystem walk), which
// is why every git probe run() makes before this point -- IsGitRepo,
// WorktreeOutOfScope, guardUntrustedGitConfig -- fails soft on "not a repository"
// rather than aborting. HeadSHA rightly does not: outside a repository git exits
// 128, and reading that as an unborn branch would hand SquashSince an empty base
// and rewrite history as a root commit. So the call is skipped instead. Fix runs
// still resolve it, and run() has already refused them unless the target is a
// repository.
func (o *Orchestrator) resolveRunBase(ctx context.Context) (string, error) {
	if o.cfg.Loop.ReviewOnly {
		return "", nil
	}
	return o.collector.HeadSHA(ctx)
}

// recordReviewedHead pins the commit this run reviews, for the posting paths.
//
// In pr mode the checked-out HEAD is the pull request's head: `gh pr checkout` put
// it there, and the clean-tree check just proved nothing else has touched the tree.
// Recording it is what lets a post -- now, or later through -post-run -- refuse when
// the pull request has moved, so a review of one commit can never become an approval
// of another. Only pr mode has a head to bind to; a directory run posts nothing.
//
// A failure is a warning, not a run failure: the review is still worth producing,
// and the posting path fails closed on the missing SHA rather than publishing an
// unbound verdict.
func (o *Orchestrator) recordReviewedHead(ctx context.Context, sum *model.RunSummary) {
	if o.cfg.Target.Mode != config.ModePR {
		return
	}
	head, err := o.collector.HeadSHA(ctx)
	if err != nil {
		o.logf("WARNING: could not record which commit is under review (%v); publishing this review will refuse rather than post it against a commit that may have moved", err)
		return
	}
	sum.ReviewedHead = head
}

// recordReviewedRepo pins WHICH repository this run reviews, alongside the commit.
//
// The head says what the review is about; it does not say where it belongs. All a
// later -post-run has to go on otherwise is sum.Path and sum.PR, and a path is not
// an identity: the checkout there can be repointed at another repository on the same
// forge, or the directory reused for one, and the replay would then submit to pull
// request PR of THAT repository -- with the head check satisfied by anyone who opens
// a request proposing the reviewed commit, which is public. Recording the repository
// gh resolved for this checkout is what lets the replay refuse a destination the
// panel never read. See forge.RepoID.
//
// A failure is a warning rather than a run failure, exactly like the head's: the
// review is still worth producing, and the posting path fails closed on the missing
// identity rather than publishing to a repository it cannot vouch for.
func (o *Orchestrator) recordReviewedRepo(ctx context.Context, sum *model.RunSummary) {
	if o.cfg.Target.Mode != config.ModePR {
		return
	}
	repo := forge.RepoID(ctx, o.cfg.Target.Path)
	if repo == "" {
		o.logf("WARNING: could not record which repository is under review; publishing this review later with -post-run will refuse rather than submit it to whatever repository that checkout points at by then")
		return
	}
	sum.ReviewedRepo = repo
}

// finishRun runs the closing phase and then applies a per_run squash over
// everything the run committed, loop rounds and closing passes together.
//
// The squash goes last for the same reason the closing phase runs at all: it is the
// point where the run is finally done editing. Squashing earlier would collapse
// commits the closing passes then build on.
//
// A closing-phase interruption is the one way an unvouched-for tree reaches this far:
// a failure returns the error above, but runFinalPhase deliberately reports a
// cancellation as nil (an interruption is a termination, not a run failure), so the
// skip has to be made here. It is checked explicitly rather than left to the first
// git call in squashRun failing on the canceled context: that is an incidental guard
// in another package, and a squashRun that resolved the head some other way -- from a
// cache, or on a fresh context as the reconcile paths do -- would silently start
// rewriting history over exactly the tree squashRun says must not be rewritten.
//
// settleDecisions runs on both sides of the closing phase. Before it, so that a phase
// that fails or is interrupted keeps the loop's true outcome in LoopTermination;
// after it, because a closing pass can leave a decision of its own.
func (o *Orchestrator) finishRun(ctx context.Context, sum *model.RunSummary, runBase string) error {
	settleDecisions(sum)
	if err := o.runFinalPhase(ctx, sum, runBase); err != nil {
		return err
	}
	settleDecisions(sum)
	o.holdConverged(sum)
	o.reportLeftOpen(sum)
	if ctx.Err() != nil {
		// A stop that lands here skips the squash below, so "converged" must not stand. A
		// review-only run has nothing left to skip, and keeps the outcome it reached.
		if !o.cfg.Loop.ReviewOnly {
			markInterrupted(sum)
		}
		return nil // interruption is a normal termination, not a run failure
	}
	o.reportUnverifiedChecks()
	return o.squashRun(ctx, sum, runBase)
}

// settleDecisions replaces an outcome that says the loop had nothing left to do with
// needs-decision while a finding waits for a person. "converged" would exit 0 over an
// open defect, and "all-rejected" would say the coder thought it was wrong. The other
// outcomes stand: max-iterations is already not clean, and it says more.
func settleDecisions(sum *model.RunSummary) {
	if sum.Termination != model.TermConverged && sum.Termination != model.TermAllRejected {
		return
	}
	if sum.WaitsForDecision() {
		sum.Termination = model.TermNeedsDecision
	}
}

// holdConverged keeps a run from ending as converged over an issue nobody settled: one at
// or above loop.fix_at, or any issue without a floor. Such a run stopped with work left,
// which is what max-iterations says. It runs only after the closing phase, because a
// closing pass can still settle the issue.
func (o *Orchestrator) holdConverged(sum *model.RunSummary) {
	open := sum.NeverSettled()
	if sum.Termination != model.TermConverged || len(open) == 0 {
		return
	}
	ids := make([]string, 0, len(open))
	for _, it := range open {
		ids = append(ids, it.ID)
	}
	floor := ""
	if sum.FixAt != "" {
		floor = fmt.Sprintf(" at or above loop.fix_at (%s)", sum.FixAt)
	}
	o.logf("the last rounds were clean, but %d issue(s)%s were never settled: %s; the run ends as %s, not %s",
		len(open), floor, strings.Join(ids, ", "), model.TermMaxIterations, model.TermConverged)
	sum.Termination = model.TermMaxIterations
}

// reportLeftOpen logs what the run leaves to a person by design. The summary lists
// the same issues with their detail; a decision is named here too because the run is
// waiting for it.
func (o *Orchestrator) reportLeftOpen(sum *model.RunSummary) {
	for _, it := range sum.OpenDecisions() {
		o.logf("needs your decision: %s (%s) %s %s: %s", it.ID, sum.SeverityOf(it), it.Loc(), flattenField(it.Title), flattenField(it.VerdictDetail))
	}
	if left := sum.NotFixedBelowFloor(); len(left) > 0 {
		o.logf("%d issue(s) below loop.fix_at (%s) were not fixed; the summary lists them", len(left), sum.FixAt)
	}
}

// reportUnverifiedChecks says, once and at the end, which gate commands this run
// never saw pass. It exists for one measured failure mode: the shipped fix configs
// carried Go's gate, and on a non-Go tree under no_regressions every command was
// red at the baseline, every round tolerated it as pre-existing, and the run
// finished looking gated while having verified nothing. The baseline log did say
// "permitted to keep failing" -- once, at the top, in the voice of a policy being
// applied, not of a gate being pointed at the wrong language. This is the line that
// says the second thing, where an operator reads the outcome.
//
// must_pass needs no such line: there the same checks block every round and the
// run says so each time. And a run whose gate never ran at all (review-only, or a
// baseline interrupted before it finished) has nothing to report -- the nil map is
// that state, and it is nil ONLY then: captureVerifyBaseline allocates it the
// moment a baseline exists, so an all-red gate arrives here as an empty map and is
// reported in full even when no fix round followed -- the operator learns the gate
// is pointed at the wrong language from the clean run, not from the next one.
func (o *Orchestrator) reportUnverifiedChecks() {
	if !o.cfg.Verify.Enabled() || o.cfg.Loop.ReviewOnly || o.cfg.Verify.Policy != config.VerifyNoRegressions || o.verifyEverPassed == nil {
		return
	}
	never := o.verifyBaseline.NeverPassed(o.verifyEverPassed)
	if len(never) == 0 {
		return
	}
	o.logf("verify: %d check(s) were red at the baseline and never passed during this run, so the gate verified NOTHING about them: %s. "+
		"If that is a pre-existing failure, fine; if this gate does not match the project (a Go gate on a Node tree, say), name the right one with -gate <name> or verify.gate -- see config/gates/",
		len(never), strings.Join(never, ", "))
}

// squashRun collapses the whole run into one commit for commit_policy: per_run.
//
// It runs only on a normal termination, which is all that reaches it: a failure
// returns before it and finishRun skips it on an interruption, rightly so --
// rewriting history over a tree nobody vouched for would destroy the per-fix commits
// an operator needs in order to see how far the run actually got.
func (o *Orchestrator) squashRun(ctx context.Context, sum *model.RunSummary, runBase string) error {
	if o.cfg.Loop.CommitPolicy != config.CommitPerRun {
		return nil
	}
	// A review-only run has nothing to squash, and must not reach SquashSince: it is
	// the one case where runBase is "" for a reason other than an unborn branch, and
	// resolveRunBase skipped resolving it precisely because such a run never commits.
	// The head != runBase guard below cannot tell the two apart -- a run that STARTED
	// unborn and then committed legitimately squashes onto the empty base as a root
	// commit -- so an unguarded review-only run would rewrite the branch onto a root
	// commit built from the current index, leaving the repository's whole history
	// reachable only through the reflog. From a run the operator asked to be
	// read-only. `-review-only` over a config that sets per_run is enough to get
	// here, so the skip belongs on this side rather than in config.Validate.
	if o.cfg.Loop.ReviewOnly {
		return nil
	}
	head, err := o.collector.HeadSHA(ctx)
	if err != nil {
		return err
	}
	if head == runBase {
		return nil // nothing was committed
	}
	agg := &model.RoundRecord{Round: len(sum.Rounds)}
	var salvaged []*model.RoundRecord
	for i := range sum.Rounds {
		agg.Fixed += sum.Rounds[i].Fixed
		agg.Rejected += sum.Rounds[i].Rejected
		agg.Findings = append(agg.Findings, sum.Rounds[i].Findings...)
		// A round that salvaged put edits in this tree that no verdict covers, and the
		// Fixed/Rejected sections squashTo renders cannot say so.
		if sum.Rounds[i].CoderError != "" {
			salvaged = append(salvaged, &sum.Rounds[i])
		}
	}
	var sha string
	if len(salvaged) > 0 {
		sha, err = o.squashSalvagedRun(ctx, agg, salvaged, runBase)
	} else {
		sha, err = o.squashTo(ctx, agg, runBase, agg.Round)
	}
	if err != nil {
		return err
	}
	// The per-fix commits this replaced are gone, so point the round that produced the
	// run's last commit at what now holds every round's work -- otherwise the summary
	// cites SHAs no longer in the history. CommitSHA has to be cleared alongside
	// Commits on every other round: the scoreboard falls back to CommitSHA when
	// Commits is empty (logstore/runtable.go), so a leftover per-fix SHA there would
	// be counted as a commit of its own and printed under "Committed:", both of them
	// naming an object git can no longer resolve. Re-pointing the LAST round instead
	// would hand the squash to a clean round that committed nothing.
	last := -1
	for i := range sum.Rounds {
		if len(sum.Rounds[i].Commits) > 0 || sum.Rounds[i].CommitSHA != "" {
			last = i
		}
		sum.Rounds[i].Commits = nil
		sum.Rounds[i].CommitSHA = ""
	}
	// head != runBase with no round claiming a commit should not happen -- every
	// commit path records one -- but the squash exists either way, and dropping it
	// from the summary entirely would report a run that committed as one that did not.
	if last < 0 {
		last = len(sum.Rounds) - 1
	}
	if last >= 0 {
		sum.Rounds[last].CommitSHA = sha
		sum.Rounds[last].Commits = []string{sha}
	}
	if len(salvaged) > 0 {
		o.logf("run: squashed %d round(s) of fixes, including partial salvage work from %d round(s), into %s", agg.Round, len(salvaged), shortSHA(sha))
	} else {
		o.logf("run: squashed %d round(s) of fixes into %s", agg.Round, shortSHA(sha))
	}
	return nil
}

// runFixSessions hands each of the round's active issues to its OWN coder session,
// verifying and committing each one, and reports how many produced a commit.
//
// One issue per session is what makes a per-fix commit honest, and it is the shape
// under every commit policy: the policy only regroups the commits afterwards. A
// session handed eight issues edits files for all eight at once and reports verdicts
// with no file attribution (model.FixResult carries id, verdict, detail -- nothing
// else), so those edits cannot be split apart after the fact. Working one at a time
// also means the verify gate names the FIX that broke the build rather than the
// round, and each fix is revertable on its own.
//
// It is also why loop.max_findings_per_round now defaults to unlimited: that cap was
// sized to one session's 30m timeout, and no session receives more than one issue.
func (o *Orchestrator) runFixSessions(ctx context.Context, rec *model.RoundRecord, history []model.RoundRecord, allowSalvage bool) (salvaged bool, committed int, err error) {
	// Snapshot the working set: setIssueVerdict mutates rec.Issues as each session
	// reports, and activeIssues would then shrink under the loop.
	batch := activeIssues(rec)
	// Where the tree stood when this round's reviewers read it. Each session below
	// commits, so later sessions are handed findings written against a tree that has
	// since moved -- see staleFiles.
	reviewedAt, err := o.collector.HeadSHA(ctx)
	if err != nil {
		return false, committed, err
	}
	for _, it := range batch {
		if ctx.Err() != nil {
			// The operator asked to stop between sessions, so do not spend another one.
			// Nothing is half-done at this point -- every fix so far is verified and
			// committed and the tree is clean -- so there is nothing to stash, and Run
			// softens a bare cancellation into a clean interruption.
			return false, committed, ctx.Err()
		}
		fixedBefore := rec.Fixed
		salvaged, replies, err := o.fix(ctx, rec, history, allowSalvage, []model.Issue{it}, o.staleFiles(ctx, reviewedAt, it))
		if err != nil {
			return false, committed, o.withdrawUncommittedFix(rec, it.ID, err)
		}
		if salvaged {
			// The coder died and its partial work was committed as a salvage round;
			// verdicts for the rest are unknown, so stop and let the next round
			// re-review everything.
			return true, committed, nil
		}
		// A cancellation between the coder finishing and this commit must not leave a
		// committed fix (or a dirty tree) sitting on top of a stop request. Recheck
		// immediately before touching the tree and route the cancellation through the
		// same stash-and-interrupt reconciliation, on a fresh context.
		if ctx.Err() != nil {
			return false, committed, o.withdrawUncommittedFix(rec, it.ID, o.reconcileInterrupt(rec.Round, ctx.Err())) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
		}
		// Reconcile the verdict against the TREE before trusting it. The coder's
		// report is a model's claim about its work, and one issue per session makes
		// the claim checkable: whether these edits exist is not a question about the
		// round as a whole any more, it is a question about this fix.
		clean, err := o.collector.GitClean(ctx, o.gitExclude...)
		if err != nil {
			if ctx.Err() != nil {
				return false, committed, o.withdrawUncommittedFix(rec, it.ID, o.reconcileInterrupt(rec.Round, err)) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
			}
			return false, committed, o.withdrawUncommittedFix(rec, it.ID, err)
		}
		if rec.Fixed == fixedBefore {
			// Rejected, or left for a person. The verdict is recorded; edits, if any,
			// belong to no verdict and must not reach a commit -- but they are this
			// session's alone (the tree was clean when it started), so they are stashed
			// and the loop moves to the next issue rather than ending the run with the
			// remaining issues unheard. Only a stash failure aborts.
			//
			// The replies go through the same gate as a committed session's, which
			// drops them and logs the skip: this is the case the gate was written for,
			// and it is recorded before the stash so an abort there does not swallow it.
			o.answerConversations(ctx, it, false, replies)
			if !clean {
				if err := o.reconcileUnfixedSession(ctx, rec, it); err != nil {
					return false, committed, err
				}
			}
			o.closeFix(rec, it.ID, false)
			continue
		}
		if clean {
			return false, committed, o.withdrawUncommittedFix(rec, it.ID,
				fmt.Errorf("round %d: coder reported a fix for %s but left the working tree unchanged", rec.Round, it.ID))
		}
		did, err := o.verifyAndCommitFix(ctx, rec, it)
		if err != nil {
			o.endPhasef("FIX %s  failed: %v", it.ID, err)
			return false, committed, o.withdrawUncommittedFix(rec, it.ID, err)
		}
		if did {
			committed++
		}
		o.answerConversations(ctx, it, did, replies)
		o.closeFix(rec, it.ID, did)
	}
	return false, committed, nil
}

// closeFix ends a fix block with what became of the issue. Its own function so
// the outcome is stated in one place -- and so runFixSessions, which is already at
// the complexity limit, does not grow a branch for a log line.
func (o *Orchestrator) closeFix(rec *model.RoundRecord, issueID string, committed bool) {
	verdict := issueVerdict(rec, issueID)
	switch {
	case committed:
		o.endPhasef("FIX %s  committed", issueID)
	case verdict == model.VerdictNeedsDecision:
		o.endPhasef("FIX %s  not fixed: it needs your decision", issueID)
	case verdict == model.VerdictRejected:
		o.endPhasef("FIX %s  rejected by the coder", issueID)
	default:
		o.endPhasef("FIX %s  not committed; the finding stays open", issueID)
	}
}

// answerConversations posts this session's replies, but only once its fix is
// COMMITTED.
//
// Until that point the work can still be withdrawn: the gate can fail, the
// correction attempt can revert it, the edits can end up stashed. Posting on the
// coder's say-so alone put a claim on somebody's pull request, under the
// operator's identity, that nothing had verified.
//
// A rejected issue's replies are dropped rather than posted. An answer explaining
// why nothing was changed would often be welcome, but it cannot be told apart here
// from one claiming work that did not land, and over-posting is the failure being
// fixed. The skip is logged so it is a decision rather than a disappearance.
func (o *Orchestrator) answerConversations(ctx context.Context, it model.Issue, committed bool, replies []model.FixReply) {
	if len(replies) == 0 {
		return
	}
	if !committed {
		o.logf("%d conversation repl(y|ies) for %s were not posted: the fix did not commit", len(replies), it.ID)
		return
	}
	// Every conversation linked to this issue, not just the primary one: merging
	// records a second commissioning comment on Issue.Also and the coder is told to
	// answer all of them, so an issue's session legitimately owes replies to each.
	own := make(map[string]bool, len(it.Also)+1)
	for _, c := range it.Conversations() {
		own[c.Thread] = true
	}
	o.postReplies(ctx, own, replies)
}

// staleFiles reports which of the issue's files have been committed to since
// reviewedAt -- the tree the round's reviewers actually read. Every fix session
// commits, so the Nth session of a round opens a finding written against a tree
// that N-1 commits have since changed.
//
// Best-effort by design: it only adds a caution to the prompt, so a git failure
// here must not fail the round. On error the session simply runs without the
// warning, exactly as it did before this existed.
func (o *Orchestrator) staleFiles(ctx context.Context, reviewedAt string, it model.Issue) []string {
	if reviewedAt == "" {
		return nil
	}
	changed, err := o.collector.ChangedSince(ctx, reviewedAt)
	if err != nil || len(changed) == 0 {
		return nil
	}
	// Every file the issue names, not just the headline one: corroborating
	// observations from other reviewers routinely point at a different site of the
	// same problem, and any of them moving is worth the same caution.
	seen := map[string]bool{}
	out := make([]string, 0, len(it.Observations)+1)
	for _, f := range append([]model.Finding{{File: it.File}}, it.Observations...) {
		if f.File == "" || seen[f.File] || !changed[f.File] {
			continue
		}
		seen[f.File] = true
		out = append(out, f.File)
	}
	return out
}

// flattenField collapses agent-authored text onto a single line before it lands
// in a commit message. `git commit -m` takes its arguments literally, so a value
// carrying newlines forges extra message lines -- and a line shaped like
// `Signed-off-by: Someone <s@org>` becomes a real git trailer, attributing the
// commit to people who never made it. RedactSecrets does not stop that: a trailer
// carries no credential keyword. Reviewer-authored category/title/file and
// coder-authored verdict detail are all reachable by a prompt injection on a run
// over untrusted content, and the trust gate authorizes file edits, not commit
// metadata.
//
// Flattening alone is not enough for a value that ends up ALONE on its own line:
// one line is exactly the shape of a trailer, so the collapsed text can still
// read as `Signed-off-by: ...`. Every such line is written as a `- ` bullet (see
// writeVerdictSection and verifyAndCommitFix) -- git's trailer parser rejects a
// line whose token carries a space, so a bullet can never become a trailer.
//
// The bullet stops trailers and nothing else. A forge's closing keywords (`Closes
// #42`) are matched ANYWHERE in a message, at no particular line shape, so the
// commit -- the one artifact meant to be pushed -- would close third-party issues
// chosen by an injection. Line shape cannot answer that; the reference can, so
// `#` or `GH-` followed by a digit is rewritten with a space in it. That breaks
// the `KEYWORD #N` / `KEYWORD GH-N` grammar, and `owner/repo#42` with it, while
// still recording readably the number the agent named. The same grammar accepts a
// full issue/pull URL, and the repository slug that form needs is public -- the
// injected text lives in the very repository under review -- so that spelling is
// broken the same way. Only the `/issues/N`-shaped tail of a URL is touched, so a
// legitimate link in a commit body survives unless it is itself a closable
// reference.
//
// Nor does flattening defang the text: ESC and the bidi overrides are not
// unicode.IsSpace, so strings.Fields passes them straight through, and git stores
// a message verbatim. A commit is the most-read artifact fixpoint produces -- it
// is pushed, and every later `git log`/`git show` renders it in someone's terminal
// -- so it gets the same escaping the prompts, logs and scoreboard get: OSC 52
// must not reach a reader's clipboard, and a bidi override must not make the
// finding read as something the reviewer never wrote.
func flattenField(s string) string {
	// forge.BreakReferences is shared with the review body: a commit message and a
	// review comment are both read by a forge's closing-keyword grammar, so the rule
	// has one definition rather than two that can drift.
	//
	// Redacted before anything else, although every caller's text is redacted again on
	// its way out: BreakReferences puts a space into "#1", and a secret with a space in
	// it no longer matches the pattern that would have masked it.
	return forge.BreakReferences(agent.EscapeTerminal(strings.Join(strings.Fields(agent.RedactSecrets(s)), " ")))
}

// verifyAndCommitFix puts ONE fix through the gate and commits it. Same contract as
// a round commit -- nothing lands unverified -- with the granularity moved down to
// the fix, so a failing check names the change that caused it.
func (o *Orchestrator) verifyAndCommitFix(ctx context.Context, rec *model.RoundRecord, it model.Issue) (committed bool, err error) {
	if blocked, err := o.verifyRound(ctx, rec, it); err != nil {
		return false, err
	} else if blocked {
		return false, o.rejectUnverifiedRound(ctx, rec)
	}
	undecided := issueVerdict(rec, it.ID) == model.VerdictNeedsDecision
	// A correction attempt can revert the edits entirely, leaving a clean tree after
	// verification passed. The verdict is already recorded, so put the issue back
	// rather than let the summary claim a fix no commit contains.
	//
	// A failed check is not a clean tree: it means fixpoint does not KNOW whether the
	// correction reverted the fix, and committing on that ignorance is exactly what
	// this check exists to prevent. Surface it -- the caller withdraws the verdict.
	clean, cerr := o.collector.GitClean(ctx, o.gitExclude...)
	if cerr != nil {
		if ctx.Err() != nil {
			return false, o.reconcileInterrupt(rec.Round, cerr) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
		}
		return false, cerr
	}
	if undecided {
		// The correction found that passing the gate takes more than the task asks for.
		// The edits are the first attempt's and never passed it, so they are set aside.
		if clean {
			return false, nil
		}
		return false, o.reconcileUnfixedSession(ctx, rec, it)
	}
	if clean {
		o.reopenFixedIssue(rec, it.ID)
		o.logf("round %d: %s left nothing to commit -- the verification correction reverted it; the finding is reopened", rec.Round, it.ID)
		return false, nil
	}
	// The subject embeds the reviewer-authored title, so it gets the same two
	// treatments the body does: flattenField first (see there), then redaction.
	header := strings.NewReplacer(
		"{round}", strconv.Itoa(rec.Round),
		"{fixed}", "1",
		"{rejected}", "0",
		"{issue}", it.ID,
		"{title}", flattenField(it.Title),
	).Replace(o.fixCommitMessage())
	var body strings.Builder
	fmt.Fprintf(&body, "%s (%s, %s) %s\n", it.ID, flattenField(it.Category), flattenField(it.Severity), flattenField(it.Loc()))
	// Who asked for this change, when it was not the panel. A commissioned fix comes
	// from a comment somebody left on the pull request, and whoever reads this commit
	// later -- in a bisect, in a blame, in a release note -- should be able to see
	// that without reconstructing it from a conversation that may be resolved by then.
	// Stated as a bullet rather than a `token: value` line for the same reason the
	// detail below is: a trailing one of those IS a git trailer.
	//
	// Every linked conversation, not just the primary one -- two comments merging
	// onto one issue is the ordinary case (see Issue.Also). Recording only the first
	// dropped the second requester from the one artifact that gets pushed, and with
	// them the external label, which is exactly what a later reader of the history
	// needs to see.
	for i, c := range it.Conversations() {
		if i == 0 {
			body.WriteString("\n")
		}
		who := flattenField(c.Author)
		if who == "" {
			who = "an unnamed commenter"
		}
		if c.External {
			fmt.Fprintf(&body, "- requested in conversation %s by %s, who is not the account this run posts under\n",
				flattenField(c.Thread), who)
		} else {
			fmt.Fprintf(&body, "- requested in conversation %s by %s\n", flattenField(c.Thread), who)
		}
	}
	// The detail is the body's LAST line, and a lone `token: value` line at the end
	// of a message IS a git trailer -- so it goes out as a bullet, the same shape
	// writeVerdictSection uses, which git's trailer parser can never accept.
	if d := flattenField(issueVerdictDetail(rec, it.ID)); d != "" {
		body.WriteString("\n- " + d + "\n")
	}
	// Redact the subject as well as the body: it is agent-authored text bound for
	// a pushed commit, exactly what squashTo redacts for the same reason.
	sha, err := o.collector.Commit(ctx, agent.RedactSecrets(header), agent.RedactSecrets(body.String()), o.gitExclude...)
	if err != nil {
		if ctx.Err() != nil {
			return false, o.reconcileInterrupt(rec.Round, err) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
		}
		return false, o.reconcileFailedCommit(ctx, rec.Round, err)
	}
	rec.CommitSHA = sha // the round's last commit; a squash replaces it
	rec.Commits = append(rec.Commits, sha)
	o.logf("round %d: fixed %s, committed %s", rec.Round, it.ID, shortSHA(sha))
	o.journal(model.EvRoundCommitted, rec.Round, model.JournalRoundCommitted{SHA: sha, Fixed: 1})
	return true, nil
}

// fixCommitMessage is the header for a per-fix commit. The configured
// commit_message describes a ROUND, so under per_fix -- where each commit is one
// issue -- a message reading "3 fixed" on a single-fix commit would be wrong. A
// caller who wants their own wording puts {issue}/{title} in commit_message.
func (o *Orchestrator) fixCommitMessage() string {
	m := o.cfg.Loop.CommitMessage
	if strings.Contains(m, "{issue}") || strings.Contains(m, "{title}") {
		return m
	}
	return "fixpoint: {issue} — {title}"
}

// squashRound regroups the round's per-fix commits per loop.commit_policy. per_fix
// keeps them; per_round collapses the round into the single commit fixpoint has
// always produced; per_run leaves them for the end of the run.
//
// The squash is a pure regrouping -- it re-commits the index and leaves the
// worktree untouched -- so the content is byte-for-byte what the per-fix commits
// already put through the gate one at a time.
func (o *Orchestrator) squashRound(ctx context.Context, rec *model.RoundRecord, base string, committed int) error {
	if committed == 0 || o.cfg.Loop.CommitPolicy != config.CommitPerRound {
		return nil
	}
	sha, err := o.squashTo(ctx, rec, base, rec.Round)
	if err != nil {
		return err
	}
	rec.CommitSHA = sha
	rec.Commits = []string{sha} // the per-fix commits it replaced no longer exist
	o.logf("round %d: squashed %d fix commit(s) into %s", rec.Round, committed, shortSHA(sha))
	return nil
}

// squashSalvagedRound applies commit_policy: per_round to a round that ended in a
// salvage. runRound's salvaged branch returns before squashRound -- the remaining
// verdicts are unknown, so it skips finalize -- and a round whose earlier issues
// were each committed before a later coder session failed would otherwise leave
// those per-fix commits and the salvage commit standing side by side under a policy
// that asks for one commit per round.
//
// The squashed message keeps the salvage header and the coder's error alongside the
// verdicts that did land, because the resulting commit holds both: verified per-fix
// work AND partial work nobody reported a verdict for.
func (o *Orchestrator) squashSalvagedRound(ctx context.Context, rec *model.RoundRecord, base string) error {
	// One commit since base is the salvage commit alone -- it already carries exactly
	// this message, so there is nothing to regroup.
	if len(rec.Commits) < 2 || o.cfg.Loop.CommitPolicy != config.CommitPerRound {
		return nil
	}
	n := len(rec.Commits)
	var body strings.Builder
	writeVerdictSection(&body, "Fixed", rec.Findings, model.VerdictFixed)
	if rec.Rejected > 0 {
		body.WriteString("\n")
		writeVerdictSection(&body, "Rejected", rec.Findings, model.VerdictRejected)
	}
	// What is left undecided is what carries no verdict: the issue the coder died on,
	// plus any it never reached. Not activeIssues -- that still includes the issues
	// earlier sessions of this round fixed, which the Fixed section above already
	// names.
	body.WriteString("\n" + salvageBody(rec.CoderError, pendingIssues(rec)))
	sha, err := o.collector.SquashSince(ctx, base, salvageHeader(rec.Round), agent.RedactSecrets(body.String()), o.gitExclude...)
	if err != nil {
		return err
	}
	rec.CommitSHA = sha
	rec.Commits = []string{sha} // the commits it replaced no longer exist
	o.logf("round %d: squashed %d commit(s), including the partial salvage commit, into %s", rec.Round, n, shortSHA(sha))
	return nil
}

// squashSalvagedRun is squashTo for a per_run squash whose tree contains work a
// failed coder left behind, and it exists for the same reason squashSalvagedRound
// does: the resulting commit holds both verified per-fix work AND partial work no
// verdict accounts for, and the plain round header and body say only the first.
// per_run is the shape that collapses the salvage commit into the run's ONE commit,
// so it is the shape where losing that fact loses it for good.
//
// Each salvaged round gets its own section, named by round: a run can salvage more
// than once, and the coder error and the issues it left undecided differ per round.
// They are reported as of that round -- a later round may well have re-reviewed and
// fixed them, which the Fixed section above says.
func (o *Orchestrator) squashSalvagedRun(ctx context.Context, agg *model.RoundRecord, salvaged []*model.RoundRecord, base string) (string, error) {
	var body strings.Builder
	writeVerdictSection(&body, "Fixed", agg.Findings, model.VerdictFixed)
	if agg.Rejected > 0 {
		body.WriteString("\n")
		writeVerdictSection(&body, "Rejected", agg.Findings, model.VerdictRejected)
	}
	for _, rec := range salvaged {
		fmt.Fprintf(&body, "\nRound %d: %s", rec.Round, salvageBody(rec.CoderError, pendingIssues(rec)))
	}
	// Redacted for the same reason squashTo redacts: agent-authored text bound for a
	// commit that gets pushed.
	return o.collector.SquashSince(ctx, base, salvageHeader(agg.Round), agent.RedactSecrets(body.String()), o.gitExclude...)
}

// roundCommitMessage is the header for a squashed commit. commit_message defaults
// to a per-FIX template now that per_fix is the default policy, and rendering that
// over a squash would produce a header naming one issue for a commit holding many
// (or an empty one). A caller who squashes writes a round-shaped commit_message.
func (o *Orchestrator) roundCommitMessage() string {
	m := o.cfg.Loop.CommitMessage
	if strings.Contains(m, "{issue}") || strings.Contains(m, "{title}") {
		return "fixpoint: round {round} ({fixed} fixed, {rejected} rejected)"
	}
	return m
}

// squashTo collapses everything after base into one commit describing rec.
func (o *Orchestrator) squashTo(ctx context.Context, rec *model.RoundRecord, base string, round int) (string, error) {
	header := strings.NewReplacer(
		"{round}", strconv.Itoa(round),
		"{fixed}", strconv.Itoa(rec.Fixed),
		"{rejected}", strconv.Itoa(rec.Rejected),
	).Replace(o.roundCommitMessage())
	var body strings.Builder
	writeVerdictSection(&body, "Fixed", rec.Findings, model.VerdictFixed)
	if rec.Rejected > 0 {
		body.WriteString("\n")
		writeVerdictSection(&body, "Rejected", rec.Findings, model.VerdictRejected)
	}
	// The body embeds reviewer-authored titles and coder-authored verdict details,
	// which may quote the very secret under review. Unlike the logs, the commit is
	// meant to be pushed and shared, so redact it too (the logstore path does the
	// same for its on-disk artifacts).
	// The same exclusions the per-fix commits used: Commit restores the excluded
	// paths' staged entries into the index after each one, so the squash has to keep
	// them out of its tree just as those commits did.
	return o.collector.SquashSince(ctx, base, header, agent.RedactSecrets(body.String()), o.gitExclude...)
}

// runFinalPhase runs the closing round for `final: true` lenses, after the loop has
// stopped changing the code. See config.ReviewLens.Final for why such a lens waits
// for the finished tree.
//
// It has two parts, because the two kinds of final lens want opposite schedules.
//
// The ACTIONABLE lenses repeat until nothing is left to fix, because
// loop.max_findings_per_round is a limit on ONE CODER SESSION, not a budget for a
// phase: it exists because ~17 issues blew the coder's 30m timeout and ~8 fit.
// Inside the loop that distinction does not matter, since the next round picks up
// whatever was deferred. Here there IS no next round, so a single capped pass would
// report the excess and then drop it -- the closing round would fix 8 of 26 coverage
// gaps and the run would read as complete. Processing more than one session's worth
// means more sessions, not a bigger session. Re-reviewing between passes is not
// waste either: pass 2 sees the tree as pass 1 left it, so it reports what is
// genuinely still missing rather than working from a list computed before the code
// changed -- which is also what makes the phase terminate on its own. The one thing
// pass 2 is NOT shown is the paths loop.final_skip_run_edits hides, recomputed per
// pass so that a pass never reviews the files its predecessor just wrote; see
// runFinalFixPasses' hideRunEdits call.
//
// The ADVISORY lenses then run exactly ONCE, last. They are reports, and a report
// wants to describe the code that actually shipped -- which is only known once the
// actionable half has stopped changing it. Running them per pass would emit one
// maintainability and one design report for every pass, which is precisely the
// per-round waste `final` exists to remove.
//
// The phase runs after every normal termination -- converged, all-rejected, and
// max-iterations alike -- because in all three the loop is done editing. It does
// NOT run after an error or an interruption: the tree is then in a state nobody
// vouched for, and the honest move is to stop rather than start new work on it.
//
// The loop's termination is preserved throughout. The closing phase is extra work
// on an already-decided run, not a new verdict on it, and letting it rewrite
// "converged" into "all-rejected" would report the loop's outcome as something it
// was not. A cancellation is the one thing that does change the run's termination
// -- to interrupted, with the loop's outcome moved to LoopTermination -- because
// that is a statement about the RUN rather than a verdict on the code: see
// markInterrupted.
func (o *Orchestrator) runFinalPhase(ctx context.Context, sum *model.RunSummary, runBase string) error {
	actionable, advisory := o.finalAssignments()
	// Nothing configured for this phase: the run is over exactly as the loop left it.
	if len(actionable)+len(advisory) == 0 || o.cfg.Loop.ReviewOnly {
		return nil
	}
	// A canceled context means the operator asked to stop, so the closing phase is
	// simply not started. Returning nil rather than the cancellation is deliberate:
	// the LOOP already finished, and skipping this work is not a run FAILURE. It is
	// still an interruption, though -- configured closing work was left undone -- so
	// the run is reported as one, with the loop's own outcome kept in
	// LoopTermination. Reporting the loop's "converged" instead would exit 0 on a
	// run the operator cut short.
	if ctx.Err() != nil {
		markInterrupted(sum)
		// An interruption is a termination, not a run failure -- see above.
		return nil
	}
	// Narrow what this phase is shown -- recomputed before every pass, since each
	// pass commits its own fixes and the next one must not be handed them -- then
	// restore full scope: the collector outlives the phase (squashRun and any later
	// reconcile use it), and a hidden set left behind would silently narrow them too.
	defer func() { _, _ = o.collector.HideRunEdits(nil, nil) }()
	if err := o.runFinalFixPasses(ctx, sum, runBase, actionable); err != nil {
		return err
	}
	// The report goes last, over the tree as it finally stands. Skipped on a
	// cancellation: the operator asked to stop, and a report is not worth a session
	// -- but the run is then an interruption, for the reason above.
	if len(advisory) > 0 {
		if ctx.Err() != nil {
			markInterrupted(sum)
			// As above: not a run failure.
			return nil
		}
		// The report describes the tree as it finally stands, so its hidden set is
		// computed against that tree too: everything the actionable passes just
		// committed is this run's own work, and a set computed before those passes ran
		// does not know about it.
		o.hideRunEdits(ctx, runBase)
		if _, err := o.runFinalPass(ctx, sum, advisory, "report"); err != nil {
			return err
		}
	}
	return nil
}

// hideRunEdits applies loop.final_skip_run_edits: the files this run's own commits
// wrote, matching those globs, are kept out of the closing round's material. See
// target.Collector.HideRunEdits for the measurement behind it.
//
// Best-effort, like staleFiles: it narrows a review for economy, so a git failure
// here means the closing round sees the whole tree -- the behavior every earlier
// version had -- rather than the run failing at its last step. What it must not do
// is stay quiet: a reviewer that is not shown a file reports no findings about it,
// which is indistinguishable from a clean bill of health, so both the hidden count
// and a failure to compute it are logged.
func (o *Orchestrator) hideRunEdits(ctx context.Context, runBase string) {
	globs := o.cfg.Loop.FinalSkipRunEdits
	if len(globs) == 0 || runBase == "" {
		return
	}
	// Drop the previous call's set before recomputing. This runs once per closing
	// pass, so on every path that does not install a fresh set -- a cancellation, a
	// git failure -- an earlier pass's narrowing would otherwise stay installed:
	// stale, since it predates the files the intervening pass committed, and the
	// exact opposite of the warning below, which promises the whole tree. Clearing
	// cannot fail with nil arguments.
	_, _ = o.collector.HideRunEdits(nil, nil)
	// A canceled context makes ChangedSince fail instantly, and warning about a
	// phase that is being abandoned anyway tells the operator nothing.
	if ctx.Err() != nil {
		return
	}
	changed, err := o.collector.ChangedSince(ctx, runBase)
	if err != nil {
		// Cancellation can also land between the check above and this git call, which
		// fails it the same way. The set is already cleared, and the same reasoning
		// applies: warn only when git itself is the reason, or the operator is told
		// about the review breadth of a closing round that never runs.
		if ctx.Err() != nil {
			return
		}
		o.logf("WARNING: could not list this run's own edits (%v); the closing round reviews the whole tree, including files it wrote (loop.final_skip_run_edits)", err)
		return
	}
	hidden, err := o.collector.HideRunEdits(changed, globs)
	if err != nil {
		o.logf("WARNING: loop.final_skip_run_edits: %v; the closing round reviews the whole tree, including files it wrote", err)
		return
	}
	if len(hidden) == 0 {
		return
	}
	o.logf("closing round: hiding %d file(s) this run wrote (loop.final_skip_run_edits): %s",
		len(hidden), strings.Join(hidden, ", "))
}

// runFinalFixPasses repeats the actionable half of the closing round until it has
// nothing left to fix, bounded by loop.max_final_passes -- the phase stops on its
// own as soon as a pass finds nothing or fixes nothing, so the bound only catches a
// lens that never runs out of things to say. See config.Loop.MaxFinalPasses for why
// that bound is its own knob (default 1) rather than the loop's max_iterations.
func (o *Orchestrator) runFinalFixPasses(ctx context.Context, sum *model.RunSummary, runBase string, actionable []model.Assignment) error {
	if len(actionable) == 0 {
		return nil
	}
	// A Loop built in code (tests, embedders) never passes through config's
	// defaulting step, and a zero cap there would skip the phase entirely rather
	// than run it the default number of times.
	maxPasses := o.cfg.Loop.MaxFinalPasses
	if maxPasses <= 0 {
		maxPasses = config.DefaultMaxFinalPasses
	}
	for pass := 1; pass <= maxPasses; pass++ {
		// Per pass, not once per phase: every pass commits its own fixes, and those
		// files are as much "this run's own edits" as the loop's are. A set computed
		// before pass 1 would show pass 2 the tests pass 1 just wrote -- the
		// review-the-test-that-was-just-asked-for loop this setting exists to break,
		// and the opposite of what max_final_passes documents.
		o.hideRunEdits(ctx, runBase)
		done, err := o.runFinalPass(ctx, sum, actionable, fmt.Sprintf("pass %d", pass))
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
	o.warnFinalPhaseCapped(sum, maxPasses)
	return nil
}

// warnFinalPhaseCapped reports what the closing phase ran out of passes before
// finishing. Staying quiet about THAT is exactly the failure this phase exists to
// avoid: a run that fixed some of its coverage gaps and said nothing about the rest
// reads as complete.
//
// It is only reached when the LAST allowed pass returned done=false, so there is no
// clean exhaustion to keep quiet about -- a pass that found nothing, fixed nothing
// or hit a decided-only round ends the phase with done=true and never gets here.
// done=false leaves behind two INDEPENDENT kinds of loose end, and a pass can leave
// both at once (fix some issues, defer others), so each is detected and reported on
// its own:
//
//   - Issues the pass reported are still unresolved: open, or deferred by the cap
//     and never handed over. A REJECTED issue is neither -- it is decided, and
//     counting it as unfixed work would invent an obligation the run does not have.
//   - The pass committed fixes, which is a reason it asked for another pass: those
//     commits changed the tree, and the review that would have judged them is the
//     pass the cap refused. Silence here reads as a clean finish over a tree whose
//     final edits nobody looked at.
func (o *Orchestrator) warnFinalPhaseCapped(sum *model.RunSummary, passes int) {
	var last model.RoundRecord
	if n := len(sum.Rounds); n > 0 {
		last = sum.Rounds[n-1]
	}
	open, fixed := 0, 0
	for _, it := range last.Issues {
		switch it.StatusOrDefault() {
		case model.VerdictFixed:
			fixed++
		case model.VerdictRejected: // decided; not work left over
		case model.VerdictNeedsDecision, model.VerdictBelowFloor: // left on purpose; reportLeftOpen names them
		default:
			open++
		}
	}
	// A fix in this phase is only recorded once verifyAndCommitFix committed it, so
	// a fixed issue is itself evidence the tree moved -- checked alongside the round's
	// commits because per_round squashes them into one SHA.
	changed := fixed > 0 || len(last.Commits) > 0 || last.CommitSHA != ""
	var parts []string
	if open > 0 {
		parts = append(parts, fmt.Sprintf("%d issue(s) still open or deferred: they are recorded in the summary and were NOT fixed", open))
	}
	if changed {
		parts = append(parts, "its last pass committed fixes that changed the tree and were NOT re-reviewed")
	}
	// Neither is unreachable through runFinalFixPasses, since a pass with nothing
	// unresolved and nothing committed ends the phase with done=true. Still said out
	// loud rather than returning silently: the cap fired, and that is the one thing
	// this warning exists to never omit.
	if len(parts) == 0 {
		parts = append(parts, "its last pass asked for another look at the tree and did not get one")
	}
	o.logf("WARNING: the closing round stopped after %d pass(es) (loop.max_final_passes); %s",
		passes, strings.Join(parts, "; and "))
}

// runFinalPass is one closing round: review the finished tree, hand the coder up to
// one session's worth, verify, commit. done=true when nothing changed, so another
// pass would ask the same question of the same code.
//
// label names this pass in the log ("pass 2", "report"). An all-advisory pass has no
// findings to fix by construction, so it returns done after the review and never
// reaches the coder.
func (o *Orchestrator) runFinalPass(ctx context.Context, sum *model.RunSummary, asgs []model.Assignment, label string) (done bool, err error) {
	round := len(sum.Rounds) + 1
	o.phasef("CLOSING %s  round %d, %d reviewer(s) over the finished tree", label, round, len(asgs))

	material, err := o.collector.Collect(ctx)
	if err != nil {
		return false, err
	}
	rec := model.RoundRecord{Round: round, Assignments: asgs, Final: true}
	o.journal(model.EvRoundStarted, round, model.JournalRoundStarted{
		Assignments: journalAssignments(asgs),
		Final:       true,
	})
	o.review(ctx, &rec, material, sum.Rounds)
	sum.Rounds = append(sum.Rounds, rec)
	recP := &sum.Rounds[len(sum.Rounds)-1]
	recP.Issues = o.ledger.Absorb(round, recP.Findings)
	o.logLedgerConflicts()
	// Same reason as in runRound: an issue that arrives already rejected is never
	// touched by setIssueVerdict, so without this its observations keep an empty
	// verdict and the summary renders them UNRESOLVED while the issues block right
	// below says REJECTED.
	mirrorCarriedVerdicts(recP)
	o.journal(model.EvReviewFinished, round, model.JournalReviewFinished{
		Observations: len(recP.Findings),
		Advisory:     len(recP.Advisory),
		Errors:       recP.ReviewErrors,
	})
	o.journal(model.EvIssuesAggregated, round, model.JournalIssuesAggregated{
		Observations: len(recP.Findings),
		Issues:       len(recP.Issues),
		Corroborated: corroboratedCount(recP.Issues),
	})
	o.endPhasef("CLOSING %s  %d finding(s), %d advisory, %d reviewer error(s)",
		label, len(recP.Findings), len(recP.Advisory), len(recP.ReviewErrors))
	// A failed closing reviewer is a failed closing pass, checked BEFORE an empty
	// finding set is read as a completed final review. Nothing follows to catch what
	// a dead reviewer never looked at, so "no findings" from a review that did not
	// finish is not the same statement as "no findings", and proceeding to fix the
	// findings the survivors did report would act on a knowingly partial last look.
	// Repeating the phase does not soften this: a later pass re-reviews the same
	// tree, so it would inherit the same blind spot rather than close it.
	//
	// An ADVISORY-only pass is the exception, because the premise above does not
	// hold for it: it hands nothing to the coder by construction (its output lands
	// in rec.Advisory and rec.Findings stays empty), so there is no partial list to
	// act on and nothing to abort. Failing here would rewrite a run whose loop
	// converged, and whose every fix was verified and committed, into an error over
	// one transient report lens -- contradicting ReviewLens.Advisory's contract that
	// advisory findings are excluded from the termination condition. The failures
	// are recorded on the round either way; here they are only warned about, since
	// the report that ships is incomplete and silence would read as a full one.
	if len(recP.ReviewErrors) > 0 {
		if !allAdvisory(asgs) {
			return false, roundReviewErr(recP)
		}
		o.logf("WARNING: closing %s: %d advisory reviewer(s) failed: %s -- that report is incomplete, but advisory lenses hand nothing to the coder, so the run's outcome is unchanged",
			label, len(recP.ReviewErrors), strings.Join(recP.ReviewErrors, "; "))
	}
	// The operator stopped us between the review and the fix: the phase is over, and
	// the findings this pass just reported are left unfixed, so the RUN is an
	// interruption (the loop's own outcome stays visible in LoopTermination). Ending
	// on the loop's "converged" here would exit 0 over closing work that was cut off.
	if ctx.Err() != nil {
		markInterrupted(sum)
		return true, nil //nolint:nilerr // an interruption is a termination, not a pass failure
	}
	// Nothing to fix: the phase is over and the loop's outcome stands unchanged.
	if len(recP.Findings) == 0 {
		return true, nil
	}

	// The floor holds here as in every round after the first: a closing lens that can
	// always ask for one more medium is as endless as a loop that does.
	o.holdBelowFloor(recP)
	// The cap still bounds each PASS, because the coder's timeout still bounds each
	// session. What it defers is picked up by the next pass, which is the whole
	// reason this phase repeats -- and deferral aging means a skipped issue outranks
	// fresh ones on the way round, so the tail cannot be starved here either.
	o.deferOverCap(recP)
	// Same guard as runRound: everything the closing reviewers reported was already
	// decided in an earlier round, so there is no work to hand over. Invoking the
	// coder on an empty list would spend a session asking about nothing -- and here
	// it is worse than a wasted session: with allowSalvage=false, any verdict it
	// volunteers for an id it was not given fails applyVerdicts, which would rewrite
	// a run whose loop genuinely converged into an error. Nothing for a later pass
	// either: those verdicts stand, so the phase is done.
	if len(activeIssues(recP)) == 0 {
		o.logf("closing %s: none of the %d issue(s) is work for the coder; nothing left to fix", label, len(recP.Issues))
		return true, nil
	}
	// allowSalvage=false: a failed coder's partial edits must not be committed here.
	// Salvage is a promise that the round's commit gets re-reviewed, and the passes
	// here only re-review what the LENS reports -- a half-finished edit it does not
	// mention would ride along unexamined. See discardFailedFix.
	base, err := o.collector.HeadSHA(ctx)
	if err != nil {
		return false, err
	}
	_, committed, err := o.runFixSessions(ctx, recP, sum.Rounds[:len(sum.Rounds)-1], false)
	if err != nil {
		return false, err
	}
	o.logf("closing %s: %s", label, coderTally(recP))
	if committed == 0 {
		// Nothing was committed, so normally there is nothing for another pass to see:
		// it would re-review identical code and get an identical answer. Two exceptions,
		// the same two finalizeRound makes for the loop.
		//
		// First, nothing committed is not proof of a rejection: a verification
		// correction can revert a reported fix outright, and verifyAndCommitFix then
		// withdraws the verdict and reopens the issue without producing a commit. The
		// code did change under that issue -- the correction reverted the edits, so the
		// tree is back where it started but the defect is still there and undecided --
		// and ending the phase here would leave it unresolved with nobody having said
		// so.
		if open := unansweredIssues(recP); open > 0 {
			o.logf("closing %s: nothing committed, but %d issue(s) are still open (a reverted fix, not a rejection); continuing", label, open)
			return false, nil
		}
		// Second, a capped pass, where the coder was only ever handed the active issues:
		// if it rejected all of them, the deferred remainder still never reached it, and
		// stopping here would drop exactly the work this repeating phase exists to
		// pick up -- silently, since warnFinalPhaseCapped only fires on the pass cap.
		// The re-review is not wasted on them either: deferral aging promotes what was
		// skipped, so the next pass hands it over first.
		if deferred := deferredFindings(recP); deferred > 0 {
			o.logf("closing %s: coder rejected every active issue, but %d finding(s) held back by the cap never reached it; continuing", label, deferred)
			return false, nil
		}
		return true, nil
	}
	if err := o.squashRound(ctx, recP, base, committed); err != nil {
		return false, err
	}
	// Something changed, so ask again: the next pass judges what is left against the
	// code as it now stands.
	return false, nil
}

// requireGitRepoForFix refuses a fix run whose target is not a git repository:
// fix rounds commit each round, so git is not optional there. A review-only run
// is exempt -- it reads and never writes.
//
// A method rather than an inline block so run() stays a flat list of startup
// steps, each of which fails before the next spends anything.
func (o *Orchestrator) requireGitRepoForFix(ctx context.Context) error {
	if o.cfg.Loop.ReviewOnly {
		return nil
	}
	// A probe that could not answer is not an answer: surface it rather than
	// reporting a repository as missing because git was canceled or wedged.
	isRepo, err := o.collector.IsGitRepo(ctx)
	if err != nil {
		return err
	}
	if !isRepo {
		return fmt.Errorf("target.path %s is not a git repository; fix rounds commit each round and require git (use review_only for a report-only run)", o.cfg.Target.Path)
	}
	return nil
}

// hasTargetQuestions reports whether this run has anything to ask about the
// target before it starts: which pull request it is about, or whether the tree is
// a fork's checkout.
//
// Exported callers test it BEFORE taking the repository lock. Without that, a
// check with both an explicit number and an asserted-trusted target serialized
// against every other fixpoint run for a read it never performed -- so
// `review-pr -pr 170 -trusted-target --check` failed with "another fixpoint run
// is already working on ..." instead of printing the scope, which is the opposite
// of what --check is for (review run 20260910-122834).
func (o *Orchestrator) hasTargetQuestions() bool {
	if o.cfg.Target.Mode != config.ModePR {
		return false
	}
	// A trusted target answers the fork question by assertion, and an explicit
	// number answers the other one.
	return !o.cfg.Loop.TrustedTarget || o.cfg.Target.PR == 0
}

// refuseForkCheckout refuses a pr-mode run whose target already holds a FORK's
// pull request, unless -trusted-target says the checkout is the operator's.
//
// A pull request checked out locally is content from outside, and everything the
// operator does from that directory runs it: `make review-pr` has make parse the
// pull request's own Makefile and run its build/test/vet recipes before fixpoint
// exists at all, and a config/ bundle resolved from the target is the pull
// request's too -- searched ahead of the bundle beside the binary, and accepted
// because the make recipes pass -trusted-bundle, whose justification ("our
// files, read before the checkout replaced the tree") is exactly what a
// checked-out pull request invalidates. fixpoint cannot retroactively guard what
// make already ran, so it refuses to be the next step.
//
// It is asked for EVERY pr-mode run, not only a branch-resolved one. Gating it on
// "no number was found" made it skippable by supplying one, which the pull
// request's own config could do (review run 20260909-224407) -- and it also made
// the refusal's own advice wrong, since `-pr <n>` typed in the same directory
// short-circuited the check and reproduced every condition the refusal
// enumerated.
//
// Same-repository branches are allowed: pushing one already required write access
// to the repository being reviewed, which is not a boundary this can defend.
func (o *Orchestrator) refuseForkCheckout(ctx context.Context, tolerateUnanswerable bool) error {
	if o.cfg.Loop.TrustedTarget {
		return nil
	}
	fork, isFork, err := o.collector.CheckedOutFork(ctx)
	if err != nil {
		// --check executes nothing from the target beyond the git its preflight
		// already ran, and launches no agent, so a probe that cannot reach gh must
		// not turn offline config validation into a failure -- which it did, for
		// `review-pr -pr 170 --check` (review run 20260910-122834). A definite fork
		// answer still refuses here; only "could not ask" degrades, and it says so.
		if tolerateUnanswerable {
			o.logf("WARNING: target.pr: %v", agent.EscapeTerminal(err.Error()))
			return nil
		}
		return fmt.Errorf("target.pr: %w", err)
	}
	if !isFork {
		return nil
	}
	return fmt.Errorf("target.pr: branch %s in %s is the head of pull request #%d, which comes from ANOTHER repository (a fork) -- so that checkout holds the pull request author's content, and anything run from there, including the make target that started this and any config/ bundle resolved from it, is their code running as you. Review it with -pr %d from a checkout that is NOT on this branch (git switch to your trunk, or use a separate clone), where fixpoint does the checkout itself behind its guards; or pass -trusted-target to assert this tree is yours",
		fork.Branch, o.cfg.Target.Path, fork.Number, fork.Number)
}

// resolvePR settles which pull request a pr-mode run is about, and whether it may
// run at all. It sets o.cfg.Target.PR and, when sum is non-nil, sum.PR -- the
// number is recorded by side effect rather than returned, and a nil summary
// silently drops the value -post-run depends on, so the run path must pass one.
//
// Two questions, and only the first is about the number. Whether the target is a
// fork's checkout is asked for every pr-mode run (refuseForkCheckout); which pull
// request the branch is, only when no number was typed or configured.
//
// WHERE this is called is the security property. The resolution runs git and an
// authenticated gh inside the target, so it must sit behind the same
// target-integrity gates every other git command does -- guardPinnedHelpers
// first of all, whose own contract is that everything after it runs through a git
// this repository did not supply. That ordering matters more here than in the pr
// mode these guards were written for: there, nothing of the pull request's is in
// the tree until Prepare checks it out, while this feature's whole premise is
// that the branch is already checked out when fixpoint starts. review-pr asserts
// only -trusted-bundle, so the refusals are armed -- they just have to run first
// (review run 20260909-213147, findings i1 and i8).
//
// The run path additionally calls it behind claimRepo, so a concurrent fixpoint
// cannot switch branches between reading HEAD and resolving; the collector
// re-reads HEAD afterwards regardless, for the operator doing it by hand.
func (o *Orchestrator) resolvePR(ctx context.Context, sum *model.RunSummary) error {
	if !o.hasTargetQuestions() {
		return nil
	}
	// The gates are asked for HERE, not merely assumed to have run: a security
	// property that lives in the order of two statements stops holding the first
	// time somebody moves one of them, with the whole suite still green -- and this
	// ordering has already been wrong once (review run 20260909-213147). The probe
	// is memoized, so at both existing call sites this is a no-op that returns the
	// answer the caller already got, and it cannot weaken run()'s stronger,
	// agent-invoking variant: preflightGuards re-probes a weak answer when a strong
	// question follows, never the reverse (review run 20260909-220223).
	if err := o.PreflightGuardsNoAgent(ctx); err != nil {
		return err
	}
	if err := o.refuseForkCheckout(ctx, o.forkProbeAdvisory); err != nil {
		return err
	}
	// The number came from -pr or from the configuration; only the question about
	// the TREE had to be asked.
	if o.cfg.Target.PR != 0 {
		return nil
	}
	found, err := o.collector.ResolvePRFromBranch(ctx)
	if err != nil {
		return fmt.Errorf("target.pr: %w", err)
	}
	// The fork check above and this resolution are two live reads, so a branch
	// switch between them (an IDE, another process, a person) can hand back a
	// cross-repository pull request that the earlier check never saw -- the
	// resolution's own before/after branch check passes, because it sees the new
	// branch consistently. Its answer carries the verdict, so act on it rather than
	// discarding the field (review run 20260910-071016).
	if found.CrossRepository && !o.cfg.Loop.TrustedTarget {
		return fmt.Errorf("target.pr: branch %s resolved to pull request #%d, which comes from ANOTHER repository (a fork) -- the checkout changed under this run, or the earlier check could not see it. Review it with -pr %d from a checkout that is NOT on this branch, or pass -trusted-target to assert this tree is yours",
			found.Branch, found.Number, found.Number)
	}
	// The collector recorded the number itself (see ResolvePRFromBranch); this is
	// the other half, for everything that reads the configuration -- the summary,
	// the posting paths, the triage.
	o.cfg.Target.PR = found.Number
	// The summary is stamped before the run reaches here, so it carries a zero it
	// would otherwise keep -- and -post-run reads sum.PR to decide which pull
	// request a finished review belongs to.
	if sum != nil {
		sum.PR = found.Number
	}
	// Logged with the base and the URL, always, and escaped like every other name
	// that came from outside: nobody typed this number, so this line is the run's
	// only record of what it decided to review.
	o.logf("target.pr: resolved from the checked-out branch %s: pull request #%d into %s (%s)",
		agent.EscapeTerminal(found.Branch), found.Number,
		agent.EscapeTerminal(found.Base), agent.EscapeTerminal(found.URL))
	return nil
}

// ResolvePR is resolvePR for the --check paths: --check prints the scope, and in
// pr mode the scope IS the pull request number, so a check that skipped the
// resolution would report "pr #0" for a run that would have reviewed a real one.
//
// What differs from the run path is the strength of the preflight (the no-agent
// variant) and the LIFETIME of the repository lock: a run holds it from claimRepo
// until it ends, while a check takes it for the read alone. It does take it --
// the reason is spelled out below.
func (o *Orchestrator) ResolvePR(ctx context.Context) error {
	if !o.hasTargetQuestions() {
		return nil
	}
	// --check runs nothing from the target and starts no agent, so an unreachable
	// gh is a warning here rather than a refusal; see refuseForkCheckout.
	o.forkProbeAdvisory = true
	defer func() { o.forkProbeAdvisory = false }()
	// Gates first, as everywhere: LockRepo below runs git inside the target, so it
	// must not precede guardPinnedHelpers. Memoized, so resolvePR's own call is
	// then free.
	if err := o.PreflightGuardsNoAgent(ctx); err != nil {
		return err
	}
	// A check commits nothing, but the resolution READS something another run
	// mutates: a concurrent run's `gh pr checkout` switches the worktree, and this
	// would then print that run's pull request as this check's scope -- a number
	// the operator never named, from the command documented as the cheap thing to
	// run first -- or fail with a moved-branch refusal whose real cause is nowhere
	// in the message. So the lock is held for the READ, and released immediately:
	// the flock is non-blocking and names the competing run, which is the accurate
	// error (review run 20260909-224407).
	//
	// Taken here rather than inside resolvePR because the run path already holds
	// it, from claimRepo, for the whole run: flock conflicts with itself across two
	// descriptors in one process, so asking twice would deadlock the thing it
	// protects.
	release, err := o.collector.LockRepo(ctx)
	if err != nil {
		return err
	}
	defer release()
	// The guards above ran BEFORE the lock, so their memoized verdict describes a
	// checkout a competing run could still have switched -- the same TOCTOU
	// claimRepo re-probes for. Re-probe here too, or resolvePR's own (memoized)
	// call would read the pre-lock answer and run git and gh against a tree nobody
	// checked (review run 20260910-071016).
	if err := o.recheckPreflightGuardsNoAgent(ctx); err != nil {
		return err
	}
	return o.resolvePR(ctx, nil)
}

// ResolveAndPing is --check-live: it resolves the pull request, authorizes the
// checkout, and pings every agent WITHOUT letting go of the repository in
// between.
//
// One lock across both, because releasing it between them was a hole: a
// concurrent run could take the repository, `gh pr checkout` a fork's branch,
// and start rewriting the worktree, and the ping would then launch every
// configured agent into that tree -- past the fork refusal that had just passed
// (review run 20260910-071016).
func (o *Orchestrator) ResolveAndPing(ctx context.Context) error {
	if !o.hasTargetQuestions() {
		return o.Ping(ctx)
	}
	if err := o.PreflightGuardsNoAgent(ctx); err != nil {
		return err
	}
	release, err := o.collector.LockRepo(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := o.recheckPreflightGuardsNoAgent(ctx); err != nil {
		return err
	}
	if err := o.resolvePR(ctx, nil); err != nil {
		return err
	}
	return o.Ping(ctx)
}

// recheckPreflightGuardsNoAgent is recheckPreflightGuards for a caller that
// launches nothing inside the target: it discards the memoized verdict and asks
// again. Separate from its agent-invoking sibling so a check path cannot be
// refused by the wider gate a run needs -- and cannot silently satisfy it either,
// since preflightGuards re-probes when a strong question follows a weak answer.
func (o *Orchestrator) recheckPreflightGuardsNoAgent(ctx context.Context) error {
	o.preflightMu.Lock()
	o.preflightDone, o.preflightAgents, o.preflightErr = false, false, nil
	o.preflightMu.Unlock()
	return o.PreflightGuardsNoAgent(ctx)
}

// claimRepo takes the repository for a run that will write to it and returns the
// function that gives it back. Three preflight steps, in this order because each
// is cheaper than the next is meaningful without it:
//
//   - The repository ROOT is required. The clean check and staging are scoped to
//     target.path ("." pathspec), but a fix round's commit writes the whole
//     repository index and a PR review runs a repo-wide diff over a repo-wide
//     checkout. A subdirectory target would miss dirt elsewhere in the repo from
//     its target-relative clean check yet still fold those changes into the round
//     commit (fix) or the reviewed diff (pr).
//   - The whole repository is LOCKED for the run, before the clean check and held
//     past the last commit. Every mutating decision the loop makes is derived from
//     a snapshot of the worktree, and a second concurrent fixpoint invalidates all
//     of them silently -- see Collector.LockRepo.
//   - The tree must be CLEAN, so every round commit contains exactly the coder's
//     changes and nothing of the operator's. PR review needs it even review-only:
//     gh pr checkout can preserve unrelated tracked edits and untracked files,
//     which Collect would otherwise fold into the PR diff and misattribute the
//     resulting findings to the PR.
//
// A fourth step joined the three above: the preflight is re-probed once the lock
// is held, because its earlier answer described a checkout a competing run could
// still have switched. See the comment at that call.
func (o *Orchestrator) claimRepo(ctx context.Context) (func(), error) {
	if atRoot, err := o.collector.AtRepoRoot(ctx); err != nil {
		return nil, err
	} else if !atRoot {
		return nil, fmt.Errorf("target.path %s is a subdirectory of its git repository; fix rounds and PR reviews operate on the whole repository (staging the entire index / diffing the whole checkout), so point target.path at the repository root (or use review_only for a non-pr run)", o.cfg.Target.Path)
	}
	release, err := o.collector.LockRepo(ctx)
	if err != nil {
		return nil, err
	}
	// The preflight ran BEFORE the lock, so its answer describes a checkout a
	// competing run could still have switched: it can hold the lock on branch A
	// while this run probes A, move to B, and release before this run claims it.
	// Everything from here on -- the clean check just below, the pull-request
	// resolution, the ping, Prepare -- would then be working from A's answer on B's
	// tree, where branch-conditional git config or a worktree redirect may be
	// active. Re-probe now that the branch cannot move; same recheck the
	// post-checkout path does, for the same reason (review run 20260909-220223).
	if err := o.recheckPreflightGuards(ctx); err != nil {
		release()
		return nil, err
	}
	if err := o.ensureCleanTree(ctx, "working tree is dirty; commit or stash your changes first so the review sees only the intended target (and, in a fix run, round commits contain only the coder's fixes)"); err != nil {
		release() // never hold the repository past a failed preflight
		return nil, err
	}
	return release, nil
}

// PreflightGuards runs the two target-integrity gates that must hold before
// fixpoint points git at the target at all: the work-tree redirect check and the
// repo-supplied-git-config trust gate. It exists as its own entry point because
// -check and -check-live reach the target WITHOUT going through run() -- Scope
// runs the same
// commands collection does (`git diff` in git-diff mode, `git ls-files` in
// directory mode), so a repo-supplied filter.<name>.clean would run as a program,
// with fixpoint's inherited environment, from the one command documented as
// invoking no agent, and a core.worktree redirect would make the estimate
// describe a tree outside the target.
//
// Both guards are read-only (`git rev-parse --show-toplevel`, `git config
// --list`), take no lock and mutate nothing, so they are safe on that
// non-mutating path.
//
// It is idempotent (see preflightMu): Ping calls it too, so the run path, which
// guards before its first git command and then pings, probes and warns once.
//
// This is the variant for every entry point that will launch an agent with its
// working directory inside the target -- run() and Ping. That is what decides
// whether the repo-supplied-git-config gate applies at all, because the agents
// run their own `git status`/`git diff`/`git log` there, in every mode. Use
// PreflightGuardsNoAgent only where nothing but fixpoint's own git commands run.
func (o *Orchestrator) PreflightGuards(ctx context.Context) error {
	return o.preflightGuards(ctx, true)
}

// PreflightGuardsNoAgent is the --check variant of PreflightGuards: it applies
// the repo-supplied-git-config gate only to the modes whose OWN git commands
// touch the worktree, and downgrades the pr-mode activatable-filter refusal to a
// warning. --check runs Scope and exits without invoking an agent or a checkout,
// so a directory review-only estimate (`git ls-files`, no content normalized, no
// agent launched in the target) has no code-execution path to gate on, and pr
// mode reports its scope as unknown without running git at all -- and refusing
// either would refuse `fixpoint --check` on every git-lfs checkout the operator
// has not asserted trust in.
func (o *Orchestrator) PreflightGuardsNoAgent(ctx context.Context) error {
	return o.preflightGuards(ctx, false)
}

// recheckPreflightGuards discards the memoized preflight answer and runs the
// gates again. It is registered with the collector (Collector.OnCheckout) so it
// fires at the one point where the target changes under them: Prepare's
// `gh pr checkout`.
//
// The memo holds because the guards read a target that does not change mid-run --
// except across a branch switch. Git config is branch-conditional: an
// `includeIf "onbranch:<pattern>"` in .git/config (or in a file it includes)
// pulls in a whole config file only while that branch is checked out, so a
// crafted checkout can park a filter.<name>.clean, core.sshCommand, credential
// helper or core.worktree redirect in a file that is INERT on the branch the
// preflight inspects and ACTIVE on the PR branch `gh pr checkout` switches to.
// Every git command after the checkout -- the rest of Prepare (its base fetch runs
// a credential helper or ssh command), the post-Prepare `git status`, the
// `git diff` that collects the PR, and each agent's own git commands -- would then
// run that repo-controlled program with fixpoint's inherited environment, in a
// review-only run that passed no trust gate.
//
// It always asks the agent-invoking variant, whatever entry point led here: only
// run() prepares a target, and it goes on to launch agents with their working
// directory inside the checked-out tree.
func (o *Orchestrator) recheckPreflightGuards(ctx context.Context) error {
	o.preflightMu.Lock()
	o.preflightDone, o.preflightAgents, o.preflightErr = false, false, nil
	o.preflightMu.Unlock()
	return o.PreflightGuards(ctx)
}

func (o *Orchestrator) preflightGuards(ctx context.Context, agentsInTarget bool) error {
	o.preflightMu.Lock()
	defer o.preflightMu.Unlock()
	// A memoized no-agent answer does not satisfy an agent-invoking caller: it may
	// have skipped the config gate entirely. Re-probe in that direction only; the
	// reverse (strong answer, weak question) is already conclusive.
	if o.preflightDone && (o.preflightAgents || !agentsInTarget) {
		return o.preflightErr
	}
	o.preflightDone, o.preflightAgents = true, agentsInTarget
	if err := o.guardPinnedHelpers(); err != nil {
		o.preflightErr = err
		return o.preflightErr
	}
	if err := o.guardAgentOnWorktreePATH(); err != nil {
		o.preflightErr = err
		return o.preflightErr
	}
	if err := o.guardRedirectedWorktree(ctx); err != nil {
		o.preflightErr = err
		return o.preflightErr
	}
	if err := o.guardUntrustedGitConfig(ctx, agentsInTarget); err != nil {
		o.preflightErr = err
		return o.preflightErr
	}
	o.preflightErr = o.loadTask()
	return o.preflightErr
}

// loadTask reads target.task, once per run. It sits with the guards because they
// are what -check, -check-live and a real run have in common, and all of them come
// before the first agent: a missing task must cost nothing.
//
// Once, because a fix round could otherwise edit the criteria its own work is
// judged by.
func (o *Orchestrator) loadTask() error {
	if o.cfg.Target.Task == "" || o.task != "" {
		return nil
	}
	text, err := o.collector.ReadTask()
	if err != nil {
		return err
	}
	o.task = text
	// Named, because a file left over from an earlier task is as readable as the
	// right one and only the operator can tell them apart.
	o.logf("task: %s (%d bytes)", o.cfg.Target.Task, len(text))
	return nil
}

// guardPinnedHelpers refuses a run whose git/gh/glab resolved to a file inside
// the target. gitenv.PinTools fixes those paths before any target content is
// FETCHED, which is what stops a PR checkout swapping one mid-run -- but in
// directory mode the checkout is already there when the run starts, so a PATH
// entry inside it (the direnv and ./node_modules/.bin habits are ordinary) makes
// the reviewed repository's own `git` the pinned answer from the first
// invocation onward. Every later guard then runs through the program it exists
// to guard against, including the worktree and config checks immediately below,
// so this has to come first (review run 20260819-104919).
//
// Trust-gated, unlike the worktree redirect: -trusted-target says the checkout's
// content is the operator's own, and a project-local helper on PATH is a normal
// thing to have in a checkout you wrote.
func (o *Orchestrator) guardPinnedHelpers() error {
	if o.cfg.Loop.TrustedTarget || o.cfg.Target.Path == "" {
		return nil
	}
	// The work tree, not target.path: see agent.WorktreeRoot.
	root := agent.WorktreeRoot(o.cfg.Target.Path)
	name, path := gitenv.PinnedInside(root)
	if name == "" {
		return nil
	}
	return fmt.Errorf("%s resolves to %s, inside target %s (its git work tree %s): fixpoint runs %s itself to inspect and commit to this checkout, so the reviewed material would be supplying the tool that inspects it -- and every guard after this one would run through it. Drop that directory from PATH, or pass -trusted-target if this checkout is yours", name, path, o.cfg.Target.Path, root, name)
}

// guardAgentOnWorktreePATH extends config.Validate's refusal of an agent CLI
// resolved by bare name through a PATH entry inside target.path to the whole git
// work tree around it. A git-diff or directory run over /repo/src reviews a branch
// that also owns /repo/bin, so an operator PATH carrying /repo/bin lets that
// branch supply `claude`, which exec resolves against fixpoint's own PATH and runs
// with the credential the agent declares (review run 20260929-141502, i9).
// Validate cannot ask: it knows target.path but runs no filesystem walk for the
// work tree, so the wider question is asked here, where every agent-launching
// entry point already passes (run() and Ping). Gated exactly as Validate is.
func (o *Orchestrator) guardAgentOnWorktreePATH() error {
	if o.cfg.Loop.TrustedTarget || o.cfg.Loop.AllowUntrustedFix || o.cfg.Target.Path == "" {
		return nil
	}
	root := agent.WorktreeRoot(o.cfg.Target.Path)
	for _, n := range o.activeAgentNames() {
		for _, bin := range o.cfg.Agents[n].ExecHeads() {
			if dir := config.TargetSuppliedPATHDir(bin, root); dir != "" {
				return fmt.Errorf("agents.%s: command %q is a bare name resolved through PATH, and PATH entry %s lies inside the git work tree %s that holds target %s -- the reviewed branch owns that whole checkout, so it can supply that executable, or shadow one further down PATH, and fixpoint would run it as the agent process with the credentials this agent declares (env.pass/env.set). Give the command an absolute path outside the work tree, drop that entry from PATH, or pass -trusted-target if this checkout is yours", n, bin, dir, root, o.cfg.Target.Path)
			}
		}
	}
	return nil
}

// guardRedirectedWorktree refuses a target whose git work tree is not the target
// at all. A repo-local `core.worktree` (or GIT_WORK_TREE) points git's work tree
// somewhere else while .git stays put, so every git command fixpoint runs reads
// and writes that other directory: git-diff/pr collection lists the redirected
// tree's diff and files as the material under review, and a directory fix round's
// `git add`/`git commit` stage and commit from it. See Collector.WorktreeOutOfScope
// for why the effective root is what gets judged (a submodule checkout legitimately
// sets core.worktree) and why nothing else on the preflight catches this.
//
// This runs before EVERY mode, including a review-only directory run: that path
// still asks `git ls-files` for its scope whenever the target looks like a work
// tree, so a redirect at an ancestor of target.path would feed it paths from
// outside the target.
//
// It is NOT trust-gated. -trusted-target says "I trust what is in this checkout",
// which is a statement about content; it is not consent to review or commit to a
// different directory than the one named, and a redirect is never what the operator
// asked for.
func (o *Orchestrator) guardRedirectedWorktree(ctx context.Context) error {
	root, err := o.collector.WorktreeOutOfScope(ctx)
	if err != nil {
		return err
	}
	if root == "" {
		return nil
	}
	return fmt.Errorf("target %s is not the git work tree git would operate on: core.worktree (in .git/config, a file it includes, or .git/config.worktree) or GIT_WORK_TREE points the work tree at %s, so every git command fixpoint runs -- diff, ls-files, add, commit -- would read and write files outside the target. Remove the redirect, or set target.path to %s if that is the tree you meant to review", o.cfg.Target.Path, root, root)
}

// guardUntrustedGitConfig closes the code-execution path opened by the target's
// own repo-local .git/config: per-name content filters (filter.<n>.clean/
// smudge/process), diff drivers (diff.external, diff.<driver>.command/textconv),
// core.sshCommand, and credential helpers are programs git runs
// itself, and gitenv's -c overrides cannot neutralize them (their names
// are dynamic). They fire whenever a git command touches the worktree -- git-diff
// mode's `git diff` normalizes files through a clean filter even in a review_only
// run, and every fix round's `git add`/`git status` does the same -- so a target
// that ships its own .git/config (an extracted archive, a crafted checkout) can
// run a repo-controlled program with fixpoint's inherited secrets.
//
// The same key list also covers the settings that execute nothing but redirect
// git's network access -- the http.* section (curloptResolve, proxy, sslVerify, CA
// and pinned-key overrides, client certificates, cookie jars) and the transport
// rewrites next to it -- because the outcome is the same class of loss: a fetch
// that looks like github.com contacts an attacker's host, which the operator's own
// credential helper then authenticates to, and serves whatever objects it likes as
// the reviewed PR. See target.unsafeConfigKey.
//
// The gate applies wherever such a command runs against a target-controlled repo:
// git-diff mode always (its Collect runs `git diff`), directory fix rounds (their
// commits run `git add`/`git status`), and pr mode always -- Prepare's
// `gh pr checkout` writes the worktree, and git runs a configured smudge/process
// filter during checkout. A PR cannot edit .git/config, but it does not have to:
// it supplies the .gitattributes that SELECTS an already-configured filter or diff
// driver, the worktree script such a program may point at, and (for git-lfs) the
// .lfsconfig that redirects where the filter talks to. That half of the path is a
// program the repository ACTIVATES rather than defines, so it is invisible to a
// repo-scoped key list and is handled separately by guardActivatableConfig.
//
// agentsInTarget widens that set to EVERY mode, and is the common case: fixpoint's
// own git commands are not the only ones that run against the target. run() and
// Ping launch each CLI with its working directory inside target.path, and those
// CLIs run `git status`/`git diff`/`git log` while exploring -- which is enough to
// fire a repo-supplied filter.<name>.clean, core.sshCommand or credential helper,
// with fixpoint's inherited environment. Directory review-only is exactly the
// shipped review bundle (defaults.yaml sets mode: directory, review-code.yaml sets
// review_only: true), so without this it would be the one configuration that
// reaches an agent-in-target with no key inspected and no warning printed. Only
// --check, which invokes no agent, gets the narrower set.
//
// When the operator has asserted no trust we refuse; when trust IS asserted we
// still WARN, because trusted_target/allow_untrusted_fix is documented as
// accepting coder prompt-injection risk and an operator must also learn it accepts
// .git/config-driven code execution (a git-lfs repo they trust, or an enforced
// external sandbox, is the intended use).
func (o *Orchestrator) guardUntrustedGitConfig(ctx context.Context, agentsInTarget bool) error {
	touchesGit := agentsInTarget ||
		o.cfg.Target.Mode == config.ModeGitDiff ||
		o.cfg.Target.Mode == config.ModePR ||
		(!o.cfg.Loop.ReviewOnly && o.cfg.Target.Mode == config.ModeDirectory)
	if !touchesGit {
		return nil
	}
	// A failed probe must not silently skip this check: it decides whether a
	// checkout with execution-capable git config is refused.
	isRepo, err := o.collector.IsGitRepo(ctx)
	if err != nil {
		return err
	}
	if !isRepo {
		return nil
	}
	keys, err := o.collector.UnsafeConfig(ctx)
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		if !o.cfg.Loop.TrustedTarget && !o.cfg.Loop.AllowUntrustedFix {
			return fmt.Errorf("target %s has repo-supplied git config (.git/config, a file it includes, or .git/config.worktree) that would run repo-controlled programs, or redirect git's authenticated network access, in ways fixpoint cannot neutralize (%s); git normalizes worktree files through these during diff/add/status/checkout and honors them on every fetch, so this is a code-execution and credential-disclosure path with fixpoint's inherited environment. Review it under an external sandbox (container/VM), or pass -trusted-target if you trust this checkout", o.cfg.Target.Path, strings.Join(keys, ", "))
		}
		o.warnGuardOnce(fmt.Sprintf("WARNING: target %s has repo-supplied git config (.git/config, a file it includes, or .git/config.worktree) that runs repo-controlled programs during git diff/add/status/checkout, or redirects git's authenticated fetches (%s), which fixpoint cannot neutralize; -trusted-target/-allow-untrusted-fix accepts this code-execution and credential-disclosure path (with fixpoint's inherited environment) in addition to coder prompt-injection. Review untrusted checkouts (extracted archives, crafted .git) under an external sandbox.", o.cfg.Target.Path, strings.Join(keys, ", ")))
	}
	return o.guardActivatableConfig(ctx, agentsInTarget)
}

// guardActivatableConfig handles the content filters and diff drivers the target
// can ACTIVATE but does not DEFINE -- the second half of the .gitattributes path
// guardUntrustedGitConfig exists for. UnsafeConfig only sees definitions in the
// repository's own scopes, so on a host where the operator installed one globally
// (`git lfs install` writes filter.lfs.clean/smudge/process into ~/.gitconfig;
// `nbdime config-git --enable --global` writes a diff.<name>.command, and
// pdftotext/exiftool textconv drivers are a common habit) the gate above finds
// nothing while `gh pr checkout` goes on to apply the PR's `.gitattributes` and
// `.lfsconfig`, and git runs that program over PR-controlled content -- before any
// agent sandbox, in a review-only run that passes no trust gate. A textconv driver
// widens the trigger beyond fixpoint's own commands: it fires on the reviewer and
// coder CLIs' `git diff`/`git log -p`/`git show`/`git blame` inside the checkout,
// which the prompts explicitly invite, and Collect's --no-ext-diff --no-textconv
// only covers the command it is on.
//
// pr mode is where that is REFUSED rather than warned about, absent a trust
// assertion. It is the one mode whose content is untrusted by definition and, as
// of the checkout, not yet on disk: the PR supplies the .gitattributes that names
// the filter or driver, the worktree script such a program may run, and the
// .lfsconfig that redirects where a git-lfs filter talks -- all written by the
// `gh pr checkout` that would fire it, so there is nothing for the preflight to
// inspect and "warn and continue" amounts to running the operator's program over
// material nobody has seen yet, with fixpoint's inherited environment. review_only
// does not soften this; it is the default pr path and passes no other trust gate.
//
// The refusal is conditioned on agentsInTarget for the same reason the whole gate
// is: it is the checkout that fires the filter, and only the paths that launch an
// agent in the target perform one. --check (PreflightGuardsNoAgent) deliberately
// does NOT run Prepare -- Collector.Scope reports pr mode as "known only after
// `gh pr checkout`" and issues no git command against the worktree -- so refusing
// it would refuse the one command documented as the cheap, safe thing to run first
// over a checkout it never makes, on any host where the operator ran `git lfs
// install`. It warns instead, like every other non-checkout path.
//
// Everywhere else it stays a warning. There the checkout is one the operator
// pointed fixpoint at (its .gitattributes is already theirs to read), the filter
// or driver definition is their own configuration, and refusing would refuse every
// local run on a git-lfs host -- so the point is that the operator learns which of
// their programs the checkout can reach.
func (o *Orchestrator) guardActivatableConfig(ctx context.Context, agentsInTarget bool) error {
	keys, err := o.collector.ExternalActivatableConfig(ctx)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	if agentsInTarget && o.cfg.Target.Mode == config.ModePR && !o.cfg.Loop.TrustedTarget && !o.cfg.Loop.AllowUntrustedFix {
		return fmt.Errorf("mode pr: content filters and diff drivers configured outside target %s -- in your global or system git config (%s) -- are selected by REPOSITORY content, and in pr mode that content is the PR's: `gh pr checkout` writes the branch's .gitattributes (plus any worktree script the program runs, and the .lfsconfig that redirects where a git-lfs filter talks), so git would run your program over PR-authored file content with fixpoint's inherited environment, before any agent sandbox -- during the checkout itself, and on every later diff/add/status/log/blame, including the reviewer's own. fixpoint cannot neutralize them (their names are dynamic) and cannot inspect the attributes before the checkout that brings them. Review the PR under an external sandbox (container/VM), unset the filter or driver for this run, or pass -trusted-target/-allow-untrusted-fix to accept this path", o.cfg.Target.Path, strings.Join(keys, ", "))
	}
	o.warnGuardOnce(fmt.Sprintf("WARNING: content filters and diff drivers configured outside target %s -- in your global or system git config (%s) -- are selected by REPOSITORY content: a .gitattributes naming one (in the checkout, or in a PR branch `gh pr checkout` writes) makes git run it over repo-controlled file content during checkout/add/status/diff (a textconv driver also during log -p/show/blame, including the agents' own), and a repo-supplied .lfsconfig redirects where a git-lfs filter talks. fixpoint cannot neutralize them (their names are dynamic). Review untrusted checkouts under an external sandbox.", o.cfg.Target.Path, strings.Join(keys, ", ")))
	return nil
}

// warnGuardOnce logs msg unless the identical guard warning has already been
// logged this run; see warnedGuard for why the guards can produce one twice.
// Callers hold preflightMu (the guards' only entry point takes it), so the map
// needs no lock of its own.
func (o *Orchestrator) warnGuardOnce(msg string) {
	if o.warnedGuard[msg] {
		return
	}
	if o.warnedGuard == nil {
		o.warnedGuard = map[string]bool{}
	}
	o.warnedGuard[msg] = true
	o.logf("%s", msg)
}

// checkFixTrust enforces the fix-round trust gate. Fix rounds run the coder --
// an agent that edits files with permission checks disabled and is NOT confined
// to target.path -- and reviewer findings built from in-scope content are
// injected verbatim into its prompt. A prompt-injection payload hidden in any
// reviewed file can steer it into writing anywhere on the machine, so fix rounds
// require an explicit trust signal in EVERY mode (fail-closed by default), not
// just pr:
//   - pr: the PR author is untrusted by definition -> allow_untrusted_fix.
//   - directory/git-diff: the tree may still hold untrusted material (vendored
//     deps, a fetched base_ref, a cloned third-party project) -> trusted_target
//     (or allow_untrusted_fix).
func (o *Orchestrator) checkFixTrust() error {
	// A create run has no fix rounds and no coder: every agent it invokes is
	// read-only by validation, and its one write -- the deliverable -- is made by
	// fixpoint itself. There is nothing for this gate to guard, and firing it
	// demanded -trusted-target for a run that cannot edit anything. Caught on
	// create-design's first live run: Ping() enforces this gate for -check-live,
	// so the create pipeline's own preflight tripped it.
	if o.cfg.Loop.ReviewOnly || o.cfg.IsCreate() {
		return nil
	}
	// -plan-only invokes only the read-only planner and never the coder, so
	// there is no write to gate: demanding -trusted-target for it made the
	// documented `implement-go -target DESIGN.md -plan-only` refuse for a run
	// that cannot edit anything -- the same shape the create pipeline hit on its
	// first live run (review run 20260818-234734). Checked here rather than at
	// the call site so Ping's use of this gate inherits the exemption too.
	//
	// IsImplement is half the condition, not decoration: only the implement
	// pipeline reads PlanOnly, so on any other fix config the flag skipped this
	// gate and the coder ran anyway.
	if o.cfg.IsImplement() && o.cfg.Implement.PlanOnly {
		return nil
	}
	switch o.cfg.Target.Mode {
	case config.ModePR:
		if !o.cfg.Loop.AllowUntrustedFix {
			return errors.New("mode pr reviews untrusted code, and fix rounds hand its content to a coder that edits files without permission checks; use review_only, or pass -allow-untrusted-fix if you trust the PR author")
		}
	default:
		if !o.cfg.Loop.TrustedTarget && !o.cfg.Loop.AllowUntrustedFix {
			return fmt.Errorf("fix rounds run a coder that edits files with permission checks disabled and is not confined to target.path, so reviewed content could steer it via prompt injection; pass -trusted-target to assert %q holds only code you trust, or use review_only", o.cfg.Target.Path)
		}
	}
	return nil
}

// ensureCleanTree fails with dirtyMsg when the working tree has changes outside
// the git-exclude set. The pre- and post-Prepare gates share it so the single
// GitClean+error pattern lives in one place.
func (o *Orchestrator) ensureCleanTree(ctx context.Context, dirtyMsg string) error {
	clean, err := o.collector.GitClean(ctx, o.gitExclude...)
	if err != nil {
		return err
	}
	if !clean {
		return errors.New(dirtyMsg)
	}
	return nil
}

// runRound executes one review->fix->commit iteration, appending its record to
// sum and threading the consecutive-clean-round streak through cleanStreak. It
// reports done=true when the loop should stop (setting sum.Termination), and an
// error when the round failed. run() is then just preflight plus this loop.
func (o *Orchestrator) runRound(ctx context.Context, round int, sum *model.RunSummary, cleanStreak *int) (done bool, err error) {
	if ctx.Err() != nil {
		sum.Termination = model.TermInterrupted
		return true, nil //nolint:nilerr // interruption is a normal termination, not a round error
	}
	o.rulef("round %d/%d", round, o.maxRounds())

	material, err := o.collector.Collect(ctx)
	if err != nil {
		return false, err
	}

	rec := model.RoundRecord{Round: round, Assignments: o.assignments(round)}
	// A fix run with no reviewers this round cannot verify anything: an empty
	// review reports no findings and no errors, which would otherwise read as a
	// clean round and let the loop converge on an unverified fix. Config
	// validation already requires a recurring lens for fix runs, so this is a
	// backstop against any future path that leaves a fix round unassigned.
	if !o.cfg.Loop.ReviewOnly && len(rec.Assignments) == 0 {
		return false, fmt.Errorf("round %d has no reviewer assignments to verify the fix; configure at least one recurring (non-once) reviewer lens", round)
	}
	// Under strategy: rotate the assignment differs every round, and it decides who
	// confirmed a clean result -- which is the whole reason rotation exists.
	o.journal(model.EvRoundStarted, round, model.JournalRoundStarted{
		Assignments: journalAssignments(rec.Assignments),
	})
	o.phasef("REVIEW  %d reviewer(s), %d lens(es)", len(panelAgents(rec.Assignments)), len(rec.Assignments))
	o.review(ctx, &rec, material, sum.Rounds)
	// Billed for having RUN, not for what it decided. A pass that declined every
	// conversation, or that failed to parse, spent the same tokens as one that
	// commissioned work -- and the failed one is precisely the pass whose Failed
	// flag the summary must show. Role is set by stepStat, so a non-empty one means
	// the agent was invoked; cleared after so a later round does not bill it again.
	if o.triageStep.Role != "" {
		rec.Steps = append(rec.Steps, o.triageStep)
		o.triageStep = model.StepStat{}
	}
	// What the pull request's comments asked for joins the panel's own reports. From
	// here they are ordinary findings: the ledger groups them (so a comment and a
	// reviewer describing the same defect become one issue, still carrying the
	// conversation to answer), the cap orders them by severity, and each is fixed in
	// its own session behind the verify gate. Offered again every round until the
	// coder decides them -- see mergeCommissioned.
	o.mergeCommissioned(&rec)
	sum.Rounds = append(sum.Rounds, rec)
	recP := &sum.Rounds[len(sum.Rounds)-1]
	o.journal(model.EvReviewFinished, round, model.JournalReviewFinished{
		Observations: len(recP.Findings),
		Advisory:     len(recP.Advisory),
		Errors:       recP.ReviewErrors,
	})

	// Group observations into issues before anything counts them. Two reviewers
	// agreeing is corroboration, not two units of work: without this, agreement
	// consumed two slots against the per-round cap and so REDUCED how many
	// distinct problems a round could fix.
	recP.Issues = o.ledger.Absorb(round, recP.Findings)
	o.logLedgerConflicts()
	mirrorCarriedVerdicts(recP)
	if dup := len(recP.Findings) - len(recP.Issues); dup > 0 {
		o.logf("round %d: %d observation(s) grouped into %d issue(s) (%d corroborating report(s))",
			round, len(recP.Findings), len(recP.Issues), dup)
	}
	o.journal(model.EvIssuesAggregated, round, model.JournalIssuesAggregated{
		Observations: len(recP.Findings),
		Issues:       len(recP.Issues),
		Corroborated: corroboratedCount(recP.Issues),
	})

	o.endPhasef("REVIEW  %d finding(s), %d advisory, %d reviewer error(s)",
		len(recP.Findings), len(recP.Advisory), len(recP.ReviewErrors))

	if ctx.Err() != nil {
		sum.Termination = model.TermInterrupted
		return true, nil //nolint:nilerr // interruption is a normal termination, not a round error
	}

	// Review-only runs exactly one round, and ends with a VERDICT rather than a
	// bare success.
	//
	// A partial panel used to fail the run outright, on the argument that
	// reporting success over an incomplete review would let automation trust it.
	// The verdict is a better answer to the same worry and keeps the guarantee:
	// without quorum it cannot approve, so the process still exits non-zero -- but
	// it exits with a reason naming who was missing, instead of an error that
	// cannot tell an infrastructure failure from a reviewer that timed out on one
	// lens of four. See internal/review.
	if o.cfg.Loop.ReviewOnly {
		// Judge the merged set before concluding anything from it: the verdict, the
		// review body and the exit code all read what survives this.
		o.material = material
		o.runRefutation(ctx, recP, material)
		judged := o.runJudge(ctx, recP, material)
		// Mirrored AGAIN, after both filters have run. Both record a drop by writing
		// the rejection straight onto rec.Issues rather than through setIssueVerdict,
		// so the observations that reported a dropped finding still carry an empty
		// verdict at this point -- and the summary would render them UNRESOLVED
		// directly above an issues block saying REJECTED with the refuter's evidence
		// or the judge's reason. This is the same self-contradiction the call above
		// exists to prevent; the mirror is idempotent, so running it twice costs
		// nothing.
		mirrorCarriedVerdicts(recP)
		// The verdict is computed either way -- an interrupted review still owes the
		// operator whatever it managed to conclude, and decideVerdict's own callees
		// (postReview) decide for themselves what a canceled context permits.
		postErr := o.decideVerdict(ctx, recP, sum, judged)
		// Checked AFTER decideVerdict, not before it, and that ordering is the whole
		// point: refutation and judging take minutes, and decideVerdict then writes
		// the body and may spend up to the forge timeout posting it, so an interrupt
		// anywhere in that span leaves a review that was never filtered or never
		// published. Recording it as a completed review-only run would exit 0 over
		// exactly that -- a cancellation must never be overwritten with a clean
		// termination, because finishRun honors the canceled context by returning nil
		// and leaves whatever this set standing.
		if ctx.Err() != nil {
			sum.Termination = model.TermInterrupted
			return true, nil //nolint:nilerr // an interruption is a termination, not a round error
		}
		// The review itself finished, so that outcome is recorded BEFORE the posting
		// failure is returned: recordRunError then keeps "review-only" in
		// LoopTermination and marks the run itself failed, which is the honest pair --
		// the panel reached a verdict and the publish the operator asked for did not
		// happen. Nothing is lost by returning here instead of through finishRun: both
		// of its halves are no-ops for a review-only run, by their own design.
		sum.Termination = model.TermReviewOnly
		return true, postErr
	}

	// Termination on clean rounds (advisory findings do not count).
	if len(recP.Findings) == 0 {
		return o.checkCleanStreak(recP, round, sum, cleanStreak), nil
	}
	// Under a floor, "nothing left" means nothing at or above it. Asked of every issue
	// the round reported, decided ones included: a rejected high that comes up again
	// ends the run as all-rejected below, exactly as it does without a floor.
	if o.holdBelowFloor(recP); o.floorApplies(round) && !anyAtOrAbove(recP.Issues, o.cfg.Loop.FixAt) {
		return o.checkCleanStreak(recP, round, sum, cleanStreak), nil
	}
	*cleanStreak = 0

	o.deferOverCap(recP)

	// Nothing left to hand over: every issue the reviewers reported this round was
	// already rejected by the coder in an earlier round, or waits for a person, or is
	// below the floor (the cap only defers issues while work remains, so an empty
	// workload means exactly that). Invoking the
	// coder on an empty list would spend a session asking about nothing, and looping
	// would just re-report the same decided issues until max_iterations. It is the
	// same terminal state as a round the coder rejected outright -- reported as
	// all-rejected, which exits non-zero because nothing changed -- or, when one of
	// them waits for a person, as needs-decision (settleDecisions).
	if len(activeIssues(recP)) == 0 {
		if len(recP.ReviewErrors) > 0 {
			return false, roundReviewErr(recP)
		}
		o.logf("round %d: none of the %d issue(s) is work for the coder (already rejected, waiting for a decision, or below the floor); nothing left to fix", round, len(recP.Issues))
		sum.Termination = model.TermAllRejected
		return true, nil
	}

	// recP is the round just appended, so prior rounds are everything before it.
	prior := sum.Rounds[:len(sum.Rounds)-1]
	// Where the round's commits begin, so commit_policy can regroup them afterwards.
	base, err := o.collector.HeadSHA(ctx)
	if err != nil {
		return false, err
	}
	salvaged, committed, err := o.runFixSessions(ctx, recP, prior, true)
	if err != nil {
		return false, err
	}
	if salvaged {
		// The coder failed but its partial edits were committed; verdicts are
		// unknown, so skip finalize and let the next round re-review. The commits
		// are still regrouped: commit_policy describes how a round's work is laid
		// down, and a round that ended this way laid down commits like any other.
		if err := o.squashSalvagedRound(ctx, recP, base); err != nil {
			return false, err
		}
		return false, nil
	}
	o.logf("round %d: %s", round, coderTally(recP))
	if err := o.squashRound(ctx, recP, base, committed); err != nil {
		return false, err
	}
	return o.finalizeRound(recP, round, sum, committed)
}

// finalAssignments builds the closing round's work, SPLIT by whether the findings
// get fixed, because the two halves want opposite schedules.
//
// The actionable half drives the repeat: its findings go to the coder, the cap
// bounds each session, and the phase asks again until nothing is left. The advisory
// half is a report, and a report wants to run exactly once, describing the code that
// actually shipped -- which is only known once the actionable half has finished
// changing it. Running both on every pass would print one maintainability and one
// design report per pass, which is the per-round waste `final` exists to remove,
// reintroduced inside the closing round.
//
// Each lens is assigned to EVERY agent it may use, so an unpinned lens gets the
// whole panel: for the actionable half that is breadth on the last look, with no
// next round to catch what one model missed. Pin a lens whose findings are only
// reported -- four overlapping documents is not four times the insight.
func (o *Orchestrator) finalAssignments() (actionable, advisory []model.Assignment) {
	rv := o.cfg.Roles.Review
	for _, l := range rv.Prompts {
		if !l.Final {
			continue
		}
		// A pinned final lens stays pinned: LensAgents returns just that agent.
		for _, a := range rv.LensAgents(l) {
			asg := model.Assignment{Lens: l.Prompt, Agent: a, Advisory: l.Advisory, Pinned: l.Agent != ""}
			if l.Advisory {
				advisory = append(advisory, asg)
			} else {
				actionable = append(actionable, asg)
			}
		}
	}
	return actionable, advisory
}

// floorApplies reports whether loop.fix_at governs a round. Round 1 is exempt: it is
// the one look at the change as its author left it, so the coder gets all of it.
func (o *Orchestrator) floorApplies(round int) bool {
	return o.cfg.Loop.FixAt != "" && round > 1
}

// holdBelowFloor withholds from the coder every undecided issue less severe than
// loop.fix_at. It runs before the cap, so an issue nobody will be handed cannot take
// a slot, and it is not a deferral: aging would promote the issue a tier every round
// until it crossed the floor it was held back by.
func (o *Orchestrator) holdBelowFloor(rec *model.RoundRecord) {
	if !o.floorApplies(rec.Round) {
		return
	}
	floor := model.NormalizeSeverity(o.cfg.Loop.FixAt)
	detail := fmt.Sprintf("not fixed: below the severity floor (loop.fix_at: %s)", floor)
	var held []string
	for i := range rec.Issues {
		it := rec.Issues[i]
		if coderWork(it) && model.WorseSeverity(floor, it.SeverityNow()) {
			o.setIssueVerdict(rec, i, model.VerdictBelowFloor, detail)
			held = append(held, it.ID)
		}
	}
	if len(held) == 0 {
		return
	}
	o.logf("round %d: %d issue(s) below loop.fix_at (%s) are not handed to the coder: %s",
		rec.Round, len(held), floor, strings.Join(held, ", "))
	o.journal(model.EvIssuesBelowFloor, rec.Round, model.JournalIssuesBelowFloor{Floor: floor, IDs: held})
}

// anyAtOrAbove reports whether any issue is at least as severe as floor, whatever has
// been decided about it.
func anyAtOrAbove(issues []model.Issue, floor string) bool {
	for _, it := range issues {
		if !model.WorseSeverity(floor, it.SeverityNow()) {
			return true
		}
	}
	return false
}

// coderTally says what a round's coder sessions decided. Undecided is named only when
// there is one, since a run without a task can have none.
func coderTally(rec *model.RoundRecord) string {
	s := fmt.Sprintf("coder fixed %d, rejected %d", rec.Fixed, rec.Rejected)
	if rec.Undecided > 0 {
		s += fmt.Sprintf(", left %d for your decision", rec.Undecided)
	}
	return s
}

// deferOverCap enforces loop.max_findings_per_round over ISSUES, not raw
// observations: the worst maxN stay active for the coder and the rest are marked
// deferred. Deferred issues appear in history as still open, so reviewers
// re-report them and they reach the coder in a later round.
//
// Ordering is worst-severity-first with AGING: each round an issue has already
// been deferred promotes it one severity tier. Without that, an unbounded
// generator of medium-severity findings (a coverage lens can always want more
// coverage) starves everything below it forever -- in one five-round run a
// one-line README error was reported three times and never once scheduled. Aging
// bounds the wait: a "low" issue reaches top priority after three skips.
//
// The deferral count is now exact, read from the ledger. It used to be
// approximated from (file, category) because findings had no identity that
// survived a round.
func (o *Orchestrator) deferOverCap(rec *model.RoundRecord) {
	maxN := o.cfg.Loop.MaxFindingsPerRound
	if maxN <= 0 {
		return
	}
	// Only work counts against the cap. An issue the coder rejected in an earlier
	// round arrives already carrying that verdict (the ledger re-reports it so it
	// stays visible, without handing it back), so counting it would let decided
	// issues displace open ones from the round's limited slots -- and deferring one
	// would overwrite the rejection with "deferred", losing the decision.
	var idx []int
	for i := range rec.Issues {
		if coderWork(rec.Issues[i]) {
			idx = append(idx, i)
		}
	}
	if len(idx) <= maxN {
		return
	}
	rank := func(i int) int {
		it := rec.Issues[i]
		// model.SeverityRank sorts unknown severities last, so an invented one
		// cannot jump the queue ahead of a real critical.
		return max(model.SeverityRank(it.Severity)-o.ledger.Deferrals(it.ID), 0)
	}
	sort.SliceStable(idx, func(a, b int) bool {
		ra, rb := rank(idx[a]), rank(idx[b])
		if ra != rb {
			return ra < rb
		}
		// Equal effective rank: whichever has waited longer goes first. The tie
		// would otherwise fall to review order -- deterministic, but it lets a fresh
		// issue edge out one already skipped, which is the starvation aging exists
		// to stop.
		return o.ledger.Deferrals(rec.Issues[idx[a]].ID) > o.ledger.Deferrals(rec.Issues[idx[b]].ID)
	})
	detail := fmt.Sprintf("deferred: fix round capped at %d issue(s) by loop.max_findings_per_round (gains priority each round it is deferred)", maxN)
	deferred := make([]string, 0, len(idx)-maxN)
	for _, i := range idx[maxN:] {
		o.setIssueVerdict(rec, i, model.VerdictDeferred, detail)
		deferred = append(deferred, rec.Issues[i].ID)
	}
	o.logf("round %d: %d issue(s) exceed the per-round cap of %d; %d deferred to later rounds",
		rec.Round, len(idx), maxN, len(idx)-maxN)
	// Record WHICH issues waited, not just how many: aging is meant to bound the
	// wait, and the bug it fixed (a finding reported three times and never once
	// scheduled) is only visible by tracking an id across rounds.
	o.journal(model.EvIssuesDeferred, rec.Round, model.JournalIssuesDeferred{
		Cap:      maxN,
		Active:   maxN,
		Deferred: len(deferred),
		IDs:      deferred,
	})
}

// logLedgerConflicts reports every reviewer-declared issue id the ledger refused
// to honor. A refusal means a reviewer cited an id whose issue was already
// rejected while describing something else, and the observation was filed under
// its own issue instead of being buried under that rejection. Either the reviewer
// is confused about the history or something is steering it, and both are worth
// seeing in the log rather than inferring from an issue count.
func (o *Orchestrator) logLedgerConflicts() {
	for _, c := range o.ledger.TakeConflicts() {
		o.logf("%s", c)
	}
}

// mirrorCarriedVerdicts copies a verdict an issue ALREADY carries onto this
// round's observations of it -- the finding-level half of what setIssueVerdict
// writes, for the verdicts that never went through setIssueVerdict.
//
// Two kinds arrive that way. An issue Absorb returns already rejected: the cap and
// the coder both skip non-work issues, so setIssueVerdict never reaches it. And a
// finding dropped by refutation or the judge: applyRefutations and applyJudgment
// write the rejection onto rec.Issues directly.
//
// Either way the observations would keep an empty verdict, and FormatHistory would
// render them UNRESOLVED. The history preamble tells reviewers to re-report
// anything UNRESOLVED, so the run would solicit the re-report of a decided issue
// every round and the summary would show it as unresolved in every round after the
// one that decided it -- directly above an issues block saying REJECTED.
//
// Idempotent: it only ever overwrites an observation with its own issue's verdict,
// so callers may run it after each stage that can decide one.
func mirrorCarriedVerdicts(rec *model.RoundRecord) {
	for _, it := range rec.Issues {
		if it.Verdict == "" {
			continue
		}
		for j := range rec.Findings {
			if rec.Findings[j].IssueID == it.ID {
				rec.Findings[j].Verdict = it.Verdict
				rec.Findings[j].VerdictDetail = it.VerdictDetail
			}
		}
	}
}

// issueFindings returns the round's observations of one issue -- the
// finding-level view of it, for logs that speak in the terms reviewers used.
func issueFindings(rec *model.RoundRecord, issueID string) []model.Finding {
	var out []model.Finding
	for _, f := range rec.Findings {
		if f.IssueID == issueID {
			out = append(out, f)
		}
	}
	return out
}

// setIssueVerdict records a verdict on one of the round's issues, in the ledger,
// and on every observation that reported it -- so history and the run summary keep
// speaking in the terms reviewers used while the coder works from issues.
func (o *Orchestrator) setIssueVerdict(rec *model.RoundRecord, i int, verdict, detail string) {
	it := &rec.Issues[i]
	it.Verdict = verdict
	it.VerdictDetail = detail
	it.Status = verdict
	o.ledger.Record(it.ID, verdict, detail)
	for j := range rec.Findings {
		if rec.Findings[j].IssueID == it.ID {
			rec.Findings[j].Verdict = verdict
			rec.Findings[j].VerdictDetail = detail
		}
	}
}

// issueVerdictDetail reads back the coder's verdict detail for one of the round's
// issues, LIVE from the record.
//
// It cannot be taken from a model.Issue the caller is holding: runFixSessions
// iterates a snapshot taken before any session ran, so its copies still carry the
// empty detail they had then, and setIssueVerdict writes the coder's detail onto
// rec.Issues and rec.Findings -- never onto a copy someone else took. Reading it
// back here is what puts what the coder changed into the per-fix commit body.
func issueVerdictDetail(rec *model.RoundRecord, id string) string {
	for i := range rec.Issues {
		if rec.Issues[i].ID == id {
			return rec.Issues[i].VerdictDetail
		}
	}
	return ""
}

// issueVerdict reads one issue's current verdict from the record, for the reason given
// on issueVerdictDetail.
func issueVerdict(rec *model.RoundRecord, id string) string {
	for i := range rec.Issues {
		if rec.Issues[i].ID == id {
			return rec.Issues[i].Verdict
		}
	}
	return ""
}

// reopenFixedIssue withdraws ONE fixed verdict and reports whether it found one to
// withdraw, for the cases where a recorded fix did not land: the verification
// correction reverted the edits so there is nothing to commit, or the edits were
// discarded before a commit could be made (see withdrawUncommittedFix). The verdict is
// cleared everywhere setIssueVerdict wrote it -- the round's issue, the ledger, and
// every observation that reported it -- and rec.Fixed is decremented, so the
// summary, the commit-less fix, and the history the next reviewers read agree that
// the issue is still open. An empty verdict renders as UNRESOLVED, which is exactly
// the instruction reviewers need: report it again if it is still there.
//
// Only the issue whose fix was reverted is reopened. Fixes are committed one issue
// at a time, so earlier issues in the round are already in the history; withdrawing
// their verdicts too would mark them open in the ledger and the summary while their
// commits still stand.
//
// Rejections are left alone: a rejection is a judgement, not an edit, so reverting
// edits does not withdraw it.
func (o *Orchestrator) reopenFixedIssue(rec *model.RoundRecord, id string) bool {
	for i := range rec.Issues {
		it := &rec.Issues[i]
		if it.ID != id || it.Verdict != model.VerdictFixed {
			continue
		}
		it.Verdict = ""
		it.VerdictDetail = ""
		it.Status = model.StatusOpen
		o.ledger.Reopen(it.ID)
		for j := range rec.Findings {
			if rec.Findings[j].IssueID == it.ID {
				rec.Findings[j].Verdict = ""
				rec.Findings[j].VerdictDetail = ""
			}
		}
		if rec.Fixed > 0 {
			rec.Fixed--
		}
		return true
	}
	return false
}

// withdrawUncommittedFix rolls back the fixed verdict of the issue a fix session
// was working on when that session ends without a commit, and passes cause back
// through so callers can return it in one expression.
//
// Every abnormal exit between the coder's report and the commit -- the gate
// blocking after a correction attempt, a failed commit, an interruption, a coder
// that reported a fix it never made -- discards the edits (they are stashed, not
// committed). The verdict, the ledger status, the mirrored observation verdicts and
// rec.Fixed were all applied when the coder reported, so leaving them standing
// makes the run summary and the scoreboard claim a fix that no commit contains,
// and the summary is written on the error path too. The issue is still open, so it
// is recorded as open.
//
// It is called from runFixSessions, the loop that owns the issue, because that is
// the only place that knows WHICH issue the discarded edits belonged to: the discard paths
// themselves are shared with round-level exits (a failed reviewer, a salvage) that
// have no single issue to withdraw. Only the current issue is touched -- earlier
// fixes in the round are already committed (see reopenFixedIssue).
//
// A no-op when there is no fixed verdict to withdraw: a rejected issue keeps its
// rejection, since a rejection is a judgement rather than an edit.
func (o *Orchestrator) withdrawUncommittedFix(rec *model.RoundRecord, id string, cause error) error {
	if o.reopenFixedIssue(rec, id) {
		o.logf("round %d: %s was reported fixed but its edits were not committed; the finding is reopened", rec.Round, id)
	}
	return cause
}

// coderWork reports whether one of the round's issues is work for THIS round's
// coder. It is asked BEFORE the coder answers, so the only verdicts an issue can
// already carry are the ones that mean "not this round's work":
//
//   - deferred by the per-round cap, or below the severity floor, so it was never
//     handed over;
//   - left for a person in an EARLIER round, which no coder can answer;
//   - rejected in an EARLIER round. The ledger deliberately returns a re-reported
//     rejected issue carrying that verdict so the summary shows it came up again,
//     without resubmitting a decision already made. Handing it back would spend a
//     slot -- and a coder verdict -- on it every round for the rest of the run.
func coderWork(it model.Issue) bool {
	switch it.Verdict {
	case model.VerdictDeferred, model.VerdictBelowFloor, model.VerdictRejected, model.VerdictNeedsDecision:
		return false
	}
	return true
}

// activeIssues returns the issues actually handed to the coder this round: the
// round's work, minus what the cap deferred and what an earlier round already
// rejected. The rejected ones stay in the round record for reporting.
func activeIssues(rec *model.RoundRecord) []model.Issue {
	out := make([]model.Issue, 0, len(rec.Issues))
	for _, it := range rec.Issues {
		if coderWork(it) {
			out = append(out, it)
		}
	}
	return out
}

// pendingIssues returns the round's issues that carry NO verdict at all: what the
// coder died on, plus anything it never reached. Unlike activeIssues it is asked
// AFTER sessions have run, so it must also exclude the issues earlier sessions in
// the same round already fixed -- those have a verdict, and listing them as
// undecided would contradict the Fixed section of the same commit message.
func pendingIssues(rec *model.RoundRecord) []model.Issue {
	out := make([]model.Issue, 0, len(rec.Issues))
	for _, it := range rec.Issues {
		if it.Verdict == "" {
			out = append(out, it)
		}
	}
	return out
}

// allAdvisory reports whether every assignment in a pass is advisory, which makes
// the pass a report: nothing it produces reaches the coder, so it cannot leave a
// fix acting on a partial finding list. An empty list is not such a pass -- the
// callers never build one, and treating "no reviewers" as "all advisory" would
// widen the exemption by accident.
func allAdvisory(asgs []model.Assignment) bool {
	if len(asgs) == 0 {
		return false
	}
	for _, a := range asgs {
		if !a.Advisory {
			return false
		}
	}
	return true
}

// deferredFindings counts the round's observations whose issue the cap deferred.
// Those never reached the coder, which is why an all-rejected round with deferred
// work left is not a terminal state.
func deferredFindings(rec *model.RoundRecord) int {
	n := 0
	for _, f := range rec.Findings {
		if f.Verdict == model.VerdictDeferred {
			n++
		}
	}
	return n
}

// checkCleanStreak advances (or resets) the consecutive-clean-round streak for
// a round that produced no non-advisory findings, and reports done=true once it
// reaches clean_rounds_to_stop (setting TermConverged). A round with reviewer
// errors RESETS the streak: "consecutive clean rounds" means consecutive
// fully-successful clean rounds.
//
// Convergence is also where the run's last chance to mention withheld work is, so
// warnConvergedWithUnresolved is consulted before the verdict is set.
func (o *Orchestrator) checkCleanStreak(rec *model.RoundRecord, round int, sum *model.RunSummary, cleanStreak *int) (done bool) {
	if len(rec.ReviewErrors) == 0 {
		*cleanStreak++
	} else {
		*cleanStreak = 0
		o.logf("round %d had reviewer errors; clean streak reset", round)
	}
	// Convergence is decided here, so the streak is journaled here -- including the
	// reset case, where a clean round produced no progress because a reviewer failed.
	o.journal(model.EvRoundClean, round, model.JournalRoundClean{
		Streak:       *cleanStreak,
		Needed:       o.cfg.Loop.CleanRoundsToStop,
		ReviewErrors: len(rec.ReviewErrors),
	})
	if *cleanStreak >= o.cfg.Loop.CleanRoundsToStop {
		o.warnConvergedWithUnresolved()
		sum.Termination = model.TermConverged
		return true
	}
	o.logf("clean round (%d/%d consecutive needed)", *cleanStreak, o.cfg.Loop.CleanRoundsToStop)
	return false
}

// warnConvergedWithUnresolved names the issues the LEDGER still holds unresolved
// at the moment the loop declares convergence.
//
// The clean-round streak is computed from THIS round's observations, so it only
// knows what reviewers reported now. An issue the cap deferred was withheld from
// the coder deliberately, and it reaches the coder only through a reviewer
// re-reporting it in a later round -- if none does (a `once` lens that already had
// its turn, a rotated panel, a reviewer that simply stopped mentioning it), the
// round reads as clean and the loop stops over work fixpoint itself held back. An
// issue a dead coder left with no verdict at all is dropped the same way.
//
// The loop is NOT extended for them: they are not in this round's issue list, so a
// further round has nothing to hand over and would only re-ask the review that
// just came back empty. This names them before the closing phase, which can still
// settle them; holdConverged then decides how the run ends over what is left. FIXED
// and REJECTED are decided and not counted, what the floor withheld or a person has to
// decide is reported by reportLeftOpen; advisory findings never enter the
// ledger at all.
func (o *Orchestrator) warnConvergedWithUnresolved() {
	issues := o.ledger.Issues()
	parts := make([]string, 0, len(issues))
	for _, it := range issues {
		st := it.StatusOrDefault()
		if st == model.VerdictFixed || st == model.VerdictBelowFloor || model.Settled(st) {
			continue
		}
		loc := it.Loc()
		if loc != "" {
			loc = " " + loc
		}
		parts = append(parts, fmt.Sprintf("%s (%s)%s: %s", it.ID, st, loc, it.Title))
	}
	if len(parts) == 0 {
		return
	}
	o.logf("WARNING: the loop is done with %d issue(s) never resolved -- deferred by the per-round cap or left undecided, and not re-reported since, so no round handed them to the coder: %s",
		len(parts), strings.Join(parts, "; "))
}

// unansweredIssues counts the round's issues that reached the coder and came back
// without an answer: neither rejected nor left for a person. It is the same question
// as activeIssues, asked AFTER the coder answered, so anything it counts is still
// open work: a fixed issue whose verification correction reverted the edits arrives
// here with no verdict at all, because reopenFixedIssue withdrew it.
func unansweredIssues(rec *model.RoundRecord) int {
	return len(activeIssues(rec))
}

// finalizeRound recognizes a round's terminal state once every fix in it has been
// verified and committed individually by runFixSessions. Nothing committed means
// the coder rejected everything it was handed (or left it for a person, which
// settleDecisions turns into its own outcome) -- a successful terminal state, but
// only when the round's review was complete, nothing was held back, and every
// issue really does carry a rejection.
func (o *Orchestrator) finalizeRound(rec *model.RoundRecord, round int, sum *model.RunSummary, committed int) (done bool, err error) {
	if committed > 0 {
		return false, nil
	}
	// Nothing committed: a genuine all-rejected round. It is a successful terminal
	// state only when the round's review was complete; with reviewer errors it may
	// just mean the failed reviewers' findings never arrived.
	if len(rec.ReviewErrors) > 0 {
		return false, roundReviewErr(rec)
	}
	// Nothing committed is not proof of a rejection. A verification correction can
	// revert a reported fix outright, and verifyAndCommitFix then withdraws the
	// verdict and reopens the issue without producing a commit. Ending the run as
	// all-rejected there would report a decision nobody made, over a defect still
	// sitting in the tree -- so keep looping while any issue is still open.
	if open := unansweredIssues(rec); open > 0 {
		o.logf("round %d: nothing committed, but %d issue(s) are still open (a reverted fix, not a rejection); continuing", round, open)
		return false, nil
	}
	// Deferred findings never reached the coder, so "everything was rejected"
	// does not hold for the round as a whole -- keep looping so they get
	// their turn.
	if deferred := deferredFindings(rec); deferred > 0 {
		o.logf("round %d: coder rejected all active findings but %d deferred remain; continuing", round, deferred)
		return false, nil
	}
	// A round the coder left to a person rejected nothing, so "all-rejected" would be
	// false. When what is left holds the run up, settleDecisions names it; when it is
	// below the floor, the next round decides whether the work is clean. One rejection
	// is enough to end the run here, as it would without the decision beside it: going
	// on could turn it into a clean exit.
	if rec.Undecided > 0 && rec.Rejected == 0 && !sum.WaitsForDecision() {
		o.logf("round %d: nothing committed; %d issue(s) wait for your decision, all below loop.fix_at (%s); continuing", round, rec.Undecided, o.cfg.Loop.FixAt)
		return false, nil
	}
	sum.Termination = model.TermAllRejected
	return true, nil
}

// journalAssignments renders the round's lens-to-agent mapping in the same
// "lens→agent" form the summary uses, so the two artifacts read alike.
func journalAssignments(asgs []model.Assignment) []string {
	out := make([]string, 0, len(asgs))
	for _, a := range asgs {
		s := config.LensName(a.Lens) + "->" + a.Agent
		if a.Advisory {
			s += " (advisory)"
		}
		out = append(out, s)
	}
	return out
}

// corroboratedCount is how many issues more than one agent reported independently.
// It is the panel's strongest evidence and is invisible in any raw count.
func corroboratedCount(issues []model.Issue) int {
	n := 0
	for _, it := range issues {
		if len(it.Agents()) > 1 {
			n++
		}
	}
	return n
}

// roundReviewErr aggregates a round's reviewer failures into one error.
func roundReviewErr(rec *model.RoundRecord) error {
	return fmt.Errorf("round %d: %d reviewer(s) failed: %s",
		rec.Round, len(rec.ReviewErrors), strings.Join(rec.ReviewErrors, "; "))
}

// warnInheritedEnv reports agents that opted out of environment filtering. Worth a
// warning rather than silence: the filtered default is what keeps an exported
// secret out of a prompt-injectable reviewer, and inherit_all gives that up for
// one agent without changing anything visible in the run's output.
//
// A warning is the right level only because these declarations are the OPERATOR's:
// an agent file resolved from inside the target cannot set inherit_all at all
// (config.rejectProjectSuppliedInheritAll refuses the run while the configuration
// is compiled), so nothing that reaches here was authored by the reviewed code.
func (o *Orchestrator) warnInheritedEnv() {
	for _, n := range o.activeAgentNames() {
		if !o.cfg.Agents[n].Env.InheritAll {
			continue
		}
		o.logf("WARNING: agent %q sets env.inherit_all -- it receives fixpoint's ENTIRE environment, so every exported secret (cloud credentials, database passwords, tokens for other services) is readable by that agent and can be quoted into a finding. Declare the variables it actually needs under env.pass instead", n)
	}
}

// warnArgModePrompts logs a warning for every agent this run will use that is
// configured prompt_via: arg. Such an agent receives the full prompt on its
// process argument list, where the embedded review material (in git-diff/pr
// mode the diff -- which often IS the credential under review) and any secret a
// reviewer quotes into a finding are world-readable via ps / /proc for the
// invocation's lifetime, bypassing the 0600 log permissions and on-disk
// redaction. The exposure is not silent; stdin is the secure default.
func (o *Orchestrator) warnArgModePrompts() {
	for _, n := range o.activeAgentNames() {
		if o.cfg.Agents[n].PromptVia != config.PromptViaArg {
			continue
		}
		o.logf("WARNING: agent %q uses prompt_via: arg -- the full prompt (reviewed material, plus any secret quoted into a finding) is placed on the process argument list and is readable by other local users via ps / /proc for the run's duration, bypassing the 0600 log permissions and on-disk redaction; prefer prompt_via: stdin for material that may contain secrets", n)
	}
}

// warnTargetSuppliedCommand reports an agent command element that resolves inside
// target.path -- or a PATH entry that does, for a bare command name, which is the
// same file substitution one lookup removed -- while the target is a pull request.
// config.Validate REFUSES that
// combination absent a trust assertion (the PR's `gh pr checkout` decides what
// fixpoint execs as the agent process); with -trusted-target/-allow-untrusted-fix
// the run proceeds, and this is where the operator learns that the assertion also
// accepted direct target-controlled code execution -- not merely the coder
// prompt-injection risk the flags are documented for.
//
// Only pr mode, matching the refusal: in every other mode no checkout replaces
// the file between validation and the invocation that runs it.
func (o *Orchestrator) warnTargetSuppliedCommand() {
	if o.cfg.Target.Mode != config.ModePR {
		return
	}
	for _, n := range o.activeAgentNames() {
		argv := o.cfg.Agents[n].Argv()
		if len(argv) == 0 {
			continue
		}
		if tok := config.TargetSuppliedArg(argv, o.cfg.Target.Path); tok != "" {
			o.logf("WARNING: agent %q has command element %q inside target %s, and in mode pr that path's content is the PR's -- `gh pr checkout` writes the branch before the first round, so PR-authored code runs as the agent process itself, with the credentials this agent declares and before any reviewer sandbox; -trusted-target/-allow-untrusted-fix accepts that on top of coder prompt-injection. Point the command at a binary outside the target, or review under an external sandbox (container/VM)", n, tok, o.cfg.Target.Path)
		}
		// The same acceptance, for the spelling argv cannot show: a bare command name
		// is re-resolved through PATH after the checkout, so a PATH entry inside the
		// target lets the PR supply or shadow the executable itself.
		if dir := config.TargetSuppliedPATHDir(argv[0], agent.WorktreeRoot(o.cfg.Target.Path)); dir != "" {
			o.logf("WARNING: agent %q runs the bare command %q, and PATH entry %s is inside target %s -- in mode pr `gh pr checkout` writes the PR's content there before the first round, so the PR can supply or shadow that executable and its code runs as the agent process itself, with the credentials this agent declares and before any reviewer sandbox; -trusted-target/-allow-untrusted-fix accepts that on top of coder prompt-injection. Give the command an absolute path outside the target, drop that PATH entry, or review under an external sandbox (container/VM)", n, argv[0], dir, o.cfg.Target.Path)
		}
	}
}

// activeAgentNames returns the sorted, distinct set of agents this run will
// invoke: the coder (unless review-only) plus every active reviewer agent and the
// judge when one is configured. Ping and warnArgModePrompts share it so "the
// agents this run uses" has a single definition. Sorted so per-agent log lines
// and failure lists are deterministic run-to-run, matching review's index-ordered
// collection.
//
// The judge is unconditional once configured: it runs on the review-only path
// too, so it is active whenever it is set. Leaving it out silently dropped all
// four per-agent preflights for it -- prompt_via: arg (the judge prompt embeds
// the material AND every finding's text, so argv exposure is at its worst there),
// env.inherit_all, a target-supplied command, and the ping that would have caught
// an expired login before the panel was paid for rather than after, where a
// failing judge downgrades the verdict to inconclusive.
func (o *Orchestrator) activeAgentNames() []string {
	seen := map[string]bool{}
	var names []string
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	// The coder only exists outside review-only/create runs -- and add() must
	// never see an empty name: a create config has no coder, and the blank entry
	// was pinged as a third "agent" on create-design's first live run.
	if !o.cfg.Loop.ReviewOnly && o.cfg.Roles.Coder.Agent != "" {
		add(o.cfg.Roles.Coder.Agent)
	}
	// An implement run's active set is the planner and the coder, EXPLICITLY --
	// the reviewer pool inherited from defaults is inert here, and pinging it
	// would bill four reviewers that never run and die on a quota blackout
	// before the first useful session. The create pipeline shipped this exact
	// bug (fixed in f424d9f); DESIGN.md §7.3 refuses it on paper, and this is
	// the refusal.
	if o.cfg.IsImplement() {
		// Mode-aware, because pinging an agent a mode never invokes turns that
		// agent's outage into a refusal of a run that did not need it: -plan-only
		// never reaches the coder, and -plan/-continue never run a planner
		// (review run 20260818-234734). The default set -- both -- covers the
		// full pipeline. `names` may already hold the coder from the block
		// above; a plan-only run must drop it.
		switch {
		case o.cfg.Implement.PlanOnly:
			// The planner ALONE -- not "reset and re-add", because the seen map
			// above may already hold this very agent when one CLI serves both
			// roles, and a reset that kept the map would then produce an empty
			// ping set.
			return []string{o.cfg.Roles.Planner.Agent}
		case o.cfg.Implement.Plan != "" || o.cfg.Implement.Continue != "":
			// coder only, already added above
		default:
			add(o.cfg.Roles.Planner.Agent)
		}
		sort.Strings(names)
		return names
	}
	for _, a := range o.cfg.Roles.Review.ActiveAgents() {
		add(a)
	}
	if o.cfg.Roles.Judge.Agent != "" {
		add(o.cfg.Roles.Judge.Agent)
	}
	// Triage runs before the first round and its failure costs the operator every
	// answer to every comment, so it belongs in the preflight ping like any other
	// agent the run will actually invoke -- an expired login should fail here rather
	// than after the panel has been paid for.
	if o.cfg.Roles.Triage.Agent != "" {
		add(o.cfg.Roles.Triage.Agent)
	}
	// The editor is invoked like any other agent and its expired login should
	// fail at preflight, not after the propose phase was paid for.
	if o.cfg.Roles.Editor.Agent != "" {
		add(o.cfg.Roles.Editor.Agent)
	}
	sort.Strings(names)
	return names
}

// pingTimeout caps each preflight ping so a hung CLI cannot stall startup.
const pingTimeout = 3 * time.Minute

// pingTimeoutFor caps an agent's configured timeout to pingTimeout for the
// preflight ping: a hung agent (or one left on the generous default timeout)
// must not stall startup for its full run timeout on each retry. A timeout at or
// below pingTimeout is preserved unchanged.
func pingTimeoutFor(a config.Agent) config.Duration {
	if a.Timeout.Std() > pingTimeout {
		return config.Duration(pingTimeout)
	}
	return a.Timeout
}

// Scope reports how much material a run would review, for --check. It goes
// through the orchestrator's own collector rather than a fresh one so the
// estimate honors the same exclusions the run will apply -- including the logs
// directory, which only the orchestrator knows the location of.
func (o *Orchestrator) Scope(ctx context.Context) (string, error) {
	return o.collector.Scope(ctx)
}

// Ping invokes every distinct agent this run will use with a trivial prompt,
// in parallel, and returns an error naming every agent that failed. Success is
// a zero exit with non-empty stdout (models decorate output; content is not
// checked).
func (o *Orchestrator) Ping(ctx context.Context) error {
	// A replay serves every reply from the recording, so pinging would launch the
	// very CLIs the run exists to avoid launching -- spending quota on a run
	// advertised as spending none, and failing outright on a machine where the
	// agent CLI is not even installed, which is exactly the machine a replay is
	// most useful on. Suppressed here rather than at the call sites so every entry
	// point is covered by one rule; -check-live, whose whole purpose IS the ping,
	// refuses the combination instead of silently reporting a green it never
	// measured.
	if o.replay != nil {
		o.logf("replay: skipping the agent ping -- every reply comes from the recording")
		return nil
	}
	// activeAgentNames includes the write-capable coder unless review-only, and
	// pinging it launches that CLI in target.path with permission checks disabled
	// -- where it loads repository instructions (AGENTS.md, CLAUDE.md) that an
	// untrusted target could weaponize. A real run refuses a fix round without a
	// trust signal (checkFixTrust); -check-live must not offer an unguarded path
	// around that gate, so enforce it here before any agent is invoked.
	if err := o.checkFixTrust(); err != nil {
		return err
	}
	// The target-integrity gates belong here for the same reason: a ping launches
	// each CLI with its working directory INSIDE the target, and those CLIs run
	// `git status`/`git diff`/`git log` while exploring, so a repo-supplied
	// filter.<name>.clean (or core.sshCommand, or a credential helper) executes with
	// fixpoint's inherited environment, and a core.worktree redirect points them at
	// a tree outside the target. That holds in EVERY mode, including directory
	// review-only -- which is why this is PreflightGuards and not the narrower
	// no-agent variant --check uses. -check-live reaches Ping without going through
	// run() -- and it is strictly more invasive than -check, which is gated -- so
	// gating at the ping rather than at the caller keeps every agent-invoking entry
	// point covered. PreflightGuards is idempotent, so run() still probes once.
	if err := o.PreflightGuards(ctx); err != nil {
		return err
	}
	names := o.activeAgentNames()

	type ping struct {
		err error
		dur time.Duration
		// out is what the last attempt printed, for codexLoginRejected.
		out string
	}
	results := make([]ping, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			a := o.cfg.Agents[name]
			// Cap once, before the retry loop, so both attempts use the bounded
			// timeout rather than the agent's full run timeout.
			a.Timeout = pingTimeoutFor(a)
			// One retry: CLIs occasionally fail transiently on cold start,
			// and a false-negative preflight aborts a wanted run.
			var err error
			var dur time.Duration
			var out string
			for range 2 {
				res := agent.Run(ctx, a, "Reply with the single word: OK", o.cfg.Target.Path)
				err = res.Err
				dur += res.Duration
				out = res.Stdout + "\n" + res.Stderr
				if err == nil && strings.TrimSpace(res.Stdout) == "" {
					err = errors.New("no output")
				}
				if err == nil || ctx.Err() != nil {
					break
				}
			}
			results[i] = ping{err: err, dur: dur, out: out}
		}(i, name)
	}
	wg.Wait()

	var failed, loginRejected []string
	for i, name := range names {
		p := results[i]
		desc := agentDesc(o.cfg.Agents[name])
		switch {
		case p.err == nil:
			o.logf("ping: %s %s ok (%s)", name, desc, p.dur.Round(time.Second))
		case codexLoginRejected(o.cfg.Agents[name], p.err, p.out):
			o.logf("ping: %s %s FAILED (%s): %v", name, desc, p.dur.Round(time.Second), p.err)
			loginRejected = append(loginRejected, name)
		default:
			o.logf("ping: %s %s FAILED (%s): %v", name, desc, p.dur.Round(time.Second), p.err)
			failed = append(failed, name)
		}
	}
	var msgs []string
	if len(loginRejected) > 0 {
		u := operatorName()
		msgs = append(msgs, fmt.Sprintf("codex login of %s rejected (401) and refresh failed; run `codex login` as %s (%s)", u, u, strings.Join(loginRejected, ", ")))
	}
	if len(failed) > 0 {
		msgs = append(msgs, "agent(s) not working: "+strings.Join(failed, ", "))
	}
	if len(msgs) > 0 {
		return errors.New(strings.Join(msgs, "; "))
	}
	return nil
}

// codexLoginRejected reports whether a failed ping is codex refusing the
// operator's ChatGPT login: the server answered 401 and codex's own recovery --
// reload the login, then refresh it -- did not get past it. Its messages
// (codex-rs, login/src/auth/manager.rs and the app-server's workspace routing)
// are "workspace routing discovery unauthorized (401)" and "Your access token
// could not be refreshed ...". A route with a model_provider of its own
// authenticates with an API key, not the login, and is left to the generic report.
func codexLoginRejected(a config.Agent, err error, out string) bool {
	if len(a.Command) == 0 || filepath.Base(a.Command[0]) != "codex" {
		return false
	}
	for _, arg := range a.Command {
		if strings.Contains(arg, "model_provider=") {
			return false
		}
	}
	text := strings.ToLower(err.Error() + "\n" + out)
	for _, sign := range []string{"unauthorized (401)", "401 unauthorized", "access token could not be refreshed"} {
		if strings.Contains(text, sign) {
			return true
		}
	}
	return false
}

// operatorName is the account fixpoint runs as, whose codex login the agents use.
func operatorName() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "this user"
}

// agentDesc renders an agent's model (and effort, when set) for log lines:
// "[fable, high]" or "[gemma4:31b-cloud]".
func agentDesc(a config.Agent) string {
	if a.Effort != "" {
		return fmt.Sprintf("[%s, %s]", a.Model, a.Effort)
	}
	return fmt.Sprintf("[%s]", a.Model)
}

// assignments pairs lenses with agents for one round, per the strategy.
func (o *Orchestrator) assignments(round int) []model.Assignment {
	rv := o.cfg.Roles.Review
	var out []model.Assignment
	unpinned := 0
	for _, l := range rv.Prompts {
		pinned := l.Agent != ""
		// Give every unpinned lens a rotation index fixed by its position in the
		// full configured prompt list, advancing the counter BEFORE the once-only
		// skip below. Otherwise skipping an unpinned once:true lens after round 1
		// would shift the indices of the recurring lenses that follow it,
		// re-selecting the same agent across rounds and defeating rotation (and
		// letting a clean-round confirmation reuse the previous round's reviewer).
		idx := unpinned
		if !pinned {
			unpinned++
		}
		if l.Once && round > 1 {
			continue // once-per-run lens (e.g. design/architecture): round 1 only
		}
		// A final lens does not run in the loop at all -- finalAssignments runs it
		// once after the loop, on the whole pool. In a review-only run there IS no
		// closing round (no coder to hand anything to), so it runs here instead,
		// which keeps a review-only config a complete preview of its fix sibling.
		if l.Final && !o.cfg.Loop.ReviewOnly {
			continue
		}
		// agents is the shared "who may serve this lens" policy (config.LensAgents):
		// the pinned agent, or the whole pool. The log-collision validator enumerates
		// the same set, so validation cannot drift from what actually runs.
		agents := rv.LensAgents(l)
		switch {
		case pinned: // pinned under every strategy
			out = append(out, model.Assignment{Lens: l.Prompt, Agent: agents[0], Advisory: l.Advisory, Pinned: true})
		// An unpinned final lens fans out to the whole panel regardless of the
		// review strategy, exactly as finalAssignments does it: breadth on the
		// last look, with no next round to catch what one model missed. Only
		// reachable in a review-only run (the skip above removed the rest), and
		// letting rotate pick a single agent here would make that run a subset
		// of its fix sibling's closing round rather than a preview of it.
		case l.Final, rv.Strategy == config.StrategyAll:
			for _, a := range agents {
				out = append(out, model.Assignment{Lens: l.Prompt, Agent: a, Advisory: l.Advisory})
			}
		default: // rotate
			a := agents[(idx+round-1)%len(agents)]
			out = append(out, model.Assignment{Lens: l.Prompt, Agent: a, Advisory: l.Advisory})
		}
	}
	return out
}

// heartbeatDefault is how often a still-running agent invocation emits a
// progress line, so a long silent stretch is visibly alive rather than
// ambiguous (thinking-heavy coders can run 20+ minutes without output).
const heartbeatDefault = 5 * time.Minute

// heartbeat calls log on every tick until done closes. The inner re-check of
// done is load-bearing: when a tick is already queued as the agent finishes,
// both channels are ready and select picks between them at random, so the tick
// branch can win and announce "still running" for an agent that has already
// returned -- while the caller waits on the join for that stale line.
func heartbeat(done <-chan struct{}, ticks <-chan time.Time, log func()) {
	for {
		select {
		case <-done:
			return
		case <-ticks:
			select {
			case <-done:
				return
			default:
			}
			log()
		}
	}
}

// runAgent persists the prompt (before invoking, so a killed or hung agent's
// input is still inspectable), invokes the agent with a heartbeat, and
// returns the result. label prefixes the heartbeat lines, e.g.
// "fix: claude-coder".
func (o *Orchestrator) runAgent(ctx context.Context, label, role, agentName, lensName string, round int, text string) agent.Result {
	return o.runAgentIn(ctx, o.cfg.Target.Path, label, role, agentName, lensName, round, text)
}

// runAgentIn is runAgent with an explicit working directory, so a create phase
// can run its agent inside the assignment snapshot rather than the target. Only
// the directory differs: the same prompt log, the same heartbeat, the same
// timeout.
func (o *Orchestrator) runAgentIn(ctx context.Context, dir, label, role, agentName, lensName string, round int, text string) agent.Result {
	if err := o.logs.Prompt(role, agentName, lensName, round, text); err != nil {
		o.logf("WARNING: writing %s prompt log: %v", role, err)
	}
	start := time.Now()
	// Defensive: New always sets the interval, but a hand-built Orchestrator
	// (several tests construct one directly) leaves it zero, and NewTicker(0)
	// panics -- which would take the whole run down over a progress line.
	every := o.heartbeatEvery
	if every <= 0 {
		every = heartbeatDefault
	}
	done := make(chan struct{})
	// Awaited, not just signaled: a tick already inside logf would otherwise
	// still be printing after runAgent returns, interleaving a "still running"
	// line with whatever the caller logs next (or with the end-of-run table).
	var hb sync.WaitGroup
	hb.Add(1)
	go func() {
		defer hb.Done()
		t := time.NewTicker(every)
		defer t.Stop()
		heartbeat(done, t.C, func() {
			o.progressf("%s still running (%s elapsed)", label, time.Since(start).Round(time.Second))
		})
	}()
	res := o.invoke(ctx, role, agentName, lensName, round, text, dir)
	close(done)
	hb.Wait()
	// Record AFTER the heartbeat is joined, so the recording is written from the
	// same goroutine that owns the result and no half-filled Result can reach it.
	// A recording failure is a warning, never a run failure: losing this artifact
	// costs a future replay, while failing the step would discard a review that was
	// already paid for -- the same rule the journal follows.
	if o.replay == nil {
		if err := o.logs.Replay(role, agentName, lensName, round, text, res); err != nil {
			o.logf("WARNING: recording %s step for replay: %v", role, err)
		}
	}
	return res
}

// invoke runs one agent, or serves its recorded reply when the run is a replay.
//
// A replay deliberately does NOT re-record: the recording it is reading is the
// record, and writing a second one would turn a replayed run into a source other
// replays could be built on, each further from the agent that actually answered.
func (o *Orchestrator) invoke(ctx context.Context, role, agentName, lensName string, round int, text, dir string) agent.Result {
	if o.replay == nil {
		return agent.Run(ctx, o.cfg.Agents[agentName], text, dir)
	}
	res, err := o.replay.Serve(role, agentName, lensName, round, text)
	if err != nil {
		// Returned as a failed STEP rather than raised: a missing record means the
		// replayed run diverged from the recorded one, and the pipeline already knows
		// how to report a step that failed -- including resetting the clean streak, so
		// a replay that lost a reviewer cannot be mistaken for a clean round.
		return agent.Result{Err: err}
	}
	return res
}

// stepStat assembles the per-invocation I/O record for the run summary.
func stepStat(role, agentName, lensName string, promptLen int, res agent.Result, failed bool) model.StepStat {
	return model.StepStat{
		Role:        role,
		Agent:       agentName,
		Lens:        lensName,
		PromptBytes: promptLen,
		OutputBytes: len(res.Stdout) + len(res.Stderr),
		DurationMS:  res.Duration.Milliseconds(),
		Failed:      failed,
		Usage:       res.Usage,
	}
}

// runReviewAssignment renders, invokes, parses, and logs one reviewer
// assignment synchronously, returning the raw findings it reported.
func (o *Orchestrator) runReviewAssignment(ctx context.Context, asg model.Assignment, round int, material string, history []model.RoundRecord) ([]model.ReviewFinding, model.StepStat, error) {
	lensName := config.LensName(asg.Lens)
	label := fmt.Sprintf("review: %s via %s", asg.Agent, lensName)
	d := prompt.ReviewData{
		Mode:         o.cfg.Target.Mode,
		Path:         o.cfg.Target.Path,
		Round:        round,
		ModeGuidance: o.guidance(),
		Target:       material,
		History:      prompt.FormatHistory(history),
		// Nothing lens- or agent-specific may reach the prelude: it is what the
		// round's reviewers share a cache prefix on, and one varying byte costs all
		// of it. asg is deliberately not consulted here.
		OutputContract: prompt.ReviewContract,
		Task:           prompt.FormatTask(o.cfg.Target.Task, o.task),
	}
	d.Prelude = prompt.FormatPrelude(d)
	text, err := prompt.Render(o.templates[asg.Lens], d)
	if err != nil {
		// No agent ran, so there is no output/duration to record; route through
		// stepStat anyway so both paths build the record the same way.
		return nil, stepStat("review", asg.Agent, lensName, len(text), agent.Result{}, true), err
	}
	o.logf("%s starting (prompt %s)", label, logstore.SizeDesc(len(text)))
	res := o.runAgent(ctx, label, "review", asg.Agent, lensName, round, text)
	// Earlier attempts billed to this step: a rerun of an empty reply, a reformat of
	// a broken one, or both in that order. See salvageCost.
	var salvage salvageCost
	// An agent that exited cleanly with NO reply never reviewed anything, so there
	// is nothing to restate -- the reformat below would only make it start over
	// under a prompt that says not to. Run the review itself once more. See
	// rerunReview for what this has been seen to be.
	reran := false
	if res.Err == nil && ctx.Err() == nil && noReply(res) {
		res = o.rerunReview(ctx, label, asg, lensName, round, text, res, &salvage)
		reran = true
	}
	var out model.ReviewOutput
	parseErr := res.Err
	if parseErr == nil && noReply(res) {
		parseErr = errNoReply
		if reran {
			parseErr = fmt.Errorf("%w, and a rerun came back empty too", errNoReply)
		}
	}
	if parseErr == nil {
		parseErr = agent.ExtractJSON(res.Stdout, "review", &out)
	}
	if parseErr == nil {
		parseErr = validateReviewFindings(out.Findings)
	}
	// A reply that broke the CONTRACT rather than the review gets one chance to
	// restate it. See reformatReview for why this is worth a second invocation.
	if parseErr != nil && res.Err == nil && !noReply(res) && ctx.Err() == nil {
		out, res, parseErr = o.reformatReview(ctx, label, asg, lensName, round, res, parseErr, &salvage)
	}
	// Bill every earlier attempt's usage and wall clock to the step, whatever the
	// outcome: a salvage that fails must not look cheaper than one that succeeds.
	res = salvage.bill(res)

	// Per-step logs (IDs are assigned later; md/json here carry raw findings).
	findings := toFindings(out.Findings, asg, lensName, nil, 0)
	md := logstore.RenderReviewMD(asg.Agent, lensName, round, findings, parseErr)
	o.logStep("review", asg.Agent, lensName, round, parseErr == nil, out, md, res, salvage.priorRaw())
	outBytes := len(res.Stdout) + len(res.Stderr) + salvage.outputBytes
	if parseErr != nil {
		o.logf("%s FAILED after %s (%v)", label, res.Duration.Round(time.Second), parseErr)
	} else {
		o.logf("%s done (%d findings, %s, output %s)", label, len(out.Findings), res.Duration.Round(time.Second), logstore.SizeDesc(outBytes))
	}
	// A salvaged step is billed for every invocation: res already carries the
	// summed usage and duration, and salvage carries the byte counts that cannot
	// live on a single Result. See salvageCost.
	stat := stepStat("review", asg.Agent, lensName, len(text)+salvage.promptBytes, res, parseErr != nil)
	stat.OutputBytes = outBytes
	return out.Findings, stat, parseErr
}

// logStep writes one agent invocation's step logs, downgrading a log-write
// failure to a WARNING (a run must not abort because a log file could not be
// written). parsed is persisted only when ok, so a failed step never writes a
// JSON payload that would read as a clean result.
//
// priorRaw is every earlier invocation billed to this same step -- currently only
// a review's rerun or reformat (see salvageCost.priorRaw) -- already under its
// banners, and is written ahead of res in the .raw log. Empty for a step that ran
// once. Without it the .raw of a salvaged step would hold only the last reply and
// silently omit the very output whose failure triggered the salvage, which is
// precisely what the fidelity record exists to show.
func (o *Orchestrator) logStep(role, agentName, promptName string, round int, ok bool, out any, md string, res agent.Result, priorRaw string) {
	var parsed any
	if ok {
		parsed = out
	}
	raw := priorRaw + res.Raw(o.cfg.Agents[agentName].Argv())
	if err := o.logs.Step(role, agentName, promptName, round, parsed, md, raw); err != nil {
		o.logf("WARNING: writing %s log: %v", role, err)
	}
}

// errNoReply is a review step whose agent exited cleanly and said nothing.
var errNoReply = errors.New("the agent exited cleanly but returned no reply (its turn ended without a final message)")

// noReply reports whether a clean exit carried no reply at all. Whitespace counts
// as nothing: there is no review in it to extract or to restate.
func noReply(res agent.Result) bool { return strings.TrimSpace(res.Stdout) == "" }

// rerunReview runs a review whose first attempt exited cleanly with NO reply once
// more, on the same prompt, and returns the second attempt.
//
// Not the reformat: that asks an agent to restate a review it already wrote, and
// here there is none. What this has been seen to be is a transport fault, not a
// reviewer one. On 2026-10-20 the beam seat (ollama, codex harness) lost 14 lenses
// in 25 minutes the same way: a model response that billed ~60 output tokens --
// the size of a tool call -- arrived with no output item at all, and codex took
// the empty response for the end of the turn. The ollama server logged a plain
// 200. Each loss then went to the reformat, which restarted the exploration under
// a prompt that said not to, and died the same way. The day before, 462 requests
// on the same seat produced none.
//
// One rerun, not a loop: a burst like that one would fail a second attempt too,
// and the step must then fail where the operator can see it rather than spend the
// run's budget retrying. The rerun logs under the lens's own name -- it sends the
// same prompt, so its prompt log is the same bytes, and a replay serves the lens's
// recorded replies in order.
func (o *Orchestrator) rerunReview(ctx context.Context, label string, asg model.Assignment, lensName string, round int, text string, first agent.Result, salvage *salvageCost) agent.Result {
	o.logf("%s ended without a reply after %s (the agent exited cleanly with no final message); running the review once more", label, first.Duration.Round(time.Second))
	salvage.absorb("ended without a reply", "rerun", first, o.cfg.Agents[asg.Agent].Argv(), len(text))
	return o.runAgent(ctx, label+" (rerun)", "review", asg.Agent, lensName, round, text)
}

// reformatReview asks a reviewer whose reply broke the output contract to restate
// it, and returns whichever attempt to believe.
//
// Only a CONTRACT failure reaches here -- res.Err == nil, so the agent ran and
// exited cleanly, and what failed was the extractor or the finding validator.
// A crashed, timed-out or rate-limited agent is a different thing and is not
// retried: it has nothing to restate. Neither is one that returned no reply at
// all; see rerunReview.
//
// The trade is a few hundred tokens against a whole session. Three reviews in this
// project's history were lost to the format rather than the work, each one tens of
// turns and millions of tokens, and each also counted as a reviewer error -- which
// resets the convergence streak and denies the run a clean round it had earned.
//
// On failure the FIRST error is kept, not the second. The first says what the agent
// actually did wrong; a second failure of the same kind adds nothing and the
// operator should not have to read two to learn one. The returned Result is the
// reformat's own; first is absorbed into salvage, which the caller bills to the
// step either way, so the scoreboard never under-reports what a salvage cost.
func (o *Orchestrator) reformatReview(ctx context.Context, label string, asg model.Assignment, lensName string, round int, first agent.Result, firstErr error, salvage *salvageCost) (model.ReviewOutput, agent.Result, error) {
	o.logf("%s output did not meet the contract (%v); asking it to restate the block", label, firstErr)
	text := prompt.FormatReformat(first.Stdout, firstErr, prompt.ReviewContract)
	salvage.absorb("output did not meet the contract", "reformat", first, o.cfg.Agents[asg.Agent].Argv(), len(text))
	res := o.runAgent(ctx, label+" (reformat)", "review", asg.Agent, config.ReformatLensName(lensName), round, text)

	var out model.ReviewOutput
	err := res.Err
	if err == nil {
		err = agent.ExtractJSON(res.Stdout, "review", &out)
	}
	if err == nil {
		err = validateReviewFindings(out.Findings)
	}
	if err != nil {
		o.logf("%s reformat also failed (%v); reporting the original contract error", label, err)
		return model.ReviewOutput{}, res, firstErr
	}
	o.logf("%s reformat recovered %d finding(s) from a reply that would have been discarded", label, len(out.Findings))
	return out, res, nil
}

// salvageCost is what a review step's earlier attempts cost -- a rerun of an empty
// reply, a reformat of a broken one, or both in that order -- kept apart from the
// final attempt's agent.Result until the caller bills it (bill). Stdout cannot be
// summed (it is what the parser reads, so it stays the last reply's own), so the
// byte counts travel here, as does each earlier attempt's rendered .raw, which the
// step's log would otherwise lose.
type salvageCost struct {
	// promptBytes is every prompt sent AFTER the step's own first one: the rerun's
	// copy of it, the reformat's restatement request.
	promptBytes int
	outputBytes int
	usage       model.Usage
	duration    time.Duration
	// attempts are the earlier attempts' Result.Raw renderings (already redacted),
	// each under a banner naming why it did not stand.
	attempts []string
	// final names the last invocation ("rerun", "reformat") for its banner.
	final string
}

// absorb records prev as an earlier attempt that did not stand (why), followed by
// an invocation of kind next whose prompt is nextPromptBytes long.
func (c *salvageCost) absorb(why, next string, prev agent.Result, argv []string, nextPromptBytes int) {
	c.attempts = append(c.attempts, fmt.Sprintf("=== attempt %d (%s) ===\n%s", len(c.attempts)+1, why, prev.Raw(argv)))
	c.outputBytes += len(prev.Stdout) + len(prev.Stderr)
	c.usage.Add(prev.Usage)
	c.duration += prev.Duration
	c.promptBytes += nextPromptBytes
	c.final = next
}

// bill adds the earlier attempts' usage and wall clock to the final attempt's
// Result, so the step reports what the whole step cost.
func (c salvageCost) bill(res agent.Result) agent.Result {
	res.Usage.Add(c.usage)
	res.Duration += c.duration
	return res
}

// priorRaw is the earlier attempts for the step's .raw log, ending with the banner
// the final attempt's own rendering goes under. Its duration line is the step's
// summed wall clock (bill), so the banner says so rather than leaving it to be
// misread as that attempt's own. Empty when the step ran once.
func (c salvageCost) priorRaw() string {
	if len(c.attempts) == 0 {
		return ""
	}
	return strings.Join(c.attempts, "\n\n") +
		fmt.Sprintf("\n\n=== attempt %d (%s; duration below is the step total) ===\n", len(c.attempts)+1, c.final)
}

// validateReviewFindings enforces the review contract's required fields before
// findings are accepted. It also closes a subtle failure mode in ExtractJSON:
// when a reviewer echoes its prompt and then emits no valid output, extraction
// can fall back to the contract's own example block -- whose placeholder
// severity ("critical|high|medium|low") is not a real value. Rejecting invalid
// severities turns that silent placeholder into an honest reviewer error
// instead of a fabricated finding handed to the coder.
func validateReviewFindings(findings []model.ReviewFinding) error {
	for _, f := range findings {
		if strings.TrimSpace(f.Title) == "" {
			return errors.New("finding has an empty title")
		}
		if !model.ValidSeverity(f.Severity) {
			return fmt.Errorf("finding %q has invalid severity %q (want %s)", f.Title, f.Severity, strings.Join(model.Severities, " | "))
		}
	}
	return nil
}

// review schedules all assigned reviewers in parallel, collects their results
// deterministically, and updates the round record, assigning finding IDs.
func (o *Orchestrator) review(ctx context.Context, rec *model.RoundRecord, material string, history []model.RoundRecord) {
	type result struct {
		asg      model.Assignment
		findings []model.ReviewFinding
		stat     model.StepStat
		err      error
	}
	results := make([]result, len(rec.Assignments))
	var wg sync.WaitGroup
	for i, asg := range rec.Assignments {
		wg.Add(1)
		go func(i int, asg model.Assignment) {
			defer wg.Done()
			findings, stat, err := o.runReviewAssignment(ctx, asg, rec.Round, material, history)
			results[i] = result{asg: asg, findings: findings, stat: stat, err: err}
		}(i, asg)
	}
	wg.Wait()

	seq := 0
	for _, r := range results {
		rec.Steps = append(rec.Steps, r.stat)
		lensName := config.LensName(r.asg.Lens)
		if r.err != nil {
			rec.ReviewErrors = append(rec.ReviewErrors, fmt.Sprintf("%s via %s: %v", r.asg.Agent, lensName, r.err))
			continue
		}
		fs := toFindings(r.findings, r.asg, lensName, &seq, rec.Round)
		if r.asg.Advisory {
			rec.Advisory = append(rec.Advisory, fs...)
		} else {
			rec.Findings = append(rec.Findings, fs...)
		}
	}
}

// toFindings converts model output to findings; when seq is non-nil, IDs
// r<round>.<n> are assigned.
func toFindings(in []model.ReviewFinding, asg model.Assignment, lensName string, seq *int, round int) []model.Finding {
	out := make([]model.Finding, 0, len(in))
	for _, f := range in {
		nf := model.Finding{
			Agent: asg.Agent,
			Lens:  lensName,
			// The reviewer's own cross-round declaration: "this is issue i3, reworded".
			// It has to survive into the observation, because it is the ONLY signal that
			// identifies a finding whose text and line have both moved -- the ledger's
			// fingerprint fallback cannot. Dropping it here silently created a second
			// issue for a re-report, which restarted deferral aging and resubmitted
			// issues the coder had already rejected.
			IssueID:  f.Issue,
			Category: f.Category,
			// Severity is stored in the form ValidSeverity validated, not the form the
			// reviewer typed: it is the one field consumers treat as a closed vocabulary
			// rather than free text, so the raw spelling has no use downstream and does
			// have a cost -- see model.NormalizeSeverity.
			Severity:    model.NormalizeSeverity(f.Severity),
			File:        f.File,
			Line:        f.Line,
			Title:       f.Title,
			Description: f.Description,
			Suggestion:  f.Suggestion,
			Advisory:    asg.Advisory,
			Round:       round,
		}
		if seq != nil {
			*seq++
			nf.ID = fmt.Sprintf("r%d.%d", round, *seq)
		}
		out = append(out, nf)
	}
	return out
}

// errInterruptedTreeDirty marks the one cancellation-time error that must NOT
// be softened into a clean interruption by Run: the coder's edits could not be
// stashed, so the working tree is left dirty and the user must see a hard
// failure (with the reason recorded in the summary), consistent with the
// salvage path's own reconcile-failure handling.
var errInterruptedTreeDirty = errors.New("working tree left dirty after interruption")

// stashForReconcile performs the stash every abnormal-exit path uses to return
// the tree to a clean state, with the two adjustments a cancellation demands.
//
// Cancellation can land at any instant, including between a caller's ctx.Err()
// check and this call. Passing an already-canceled ctx to StashDirty would fail
// its first git operation instantly, so nothing gets stashed and the tree stays
// dirty -- hence the fresh context, exactly as reconcileInterrupt uses (each git
// operation is still bounded by target's own deadline). And a stash failure at
// that moment must carry errInterruptedTreeDirty, or recordRunError softens it
// into a clean interruption: in a loop round that hides a dirty tree behind
// TermInterrupted, and in the CLOSING round -- where a termination like
// "converged" is already set -- it reports a successful run while the coder's
// unreconciled edits sit in the repository and block the next run's preflight.
//
//nolint:contextcheck // deliberate fresh context: the run's context is already canceled and would fail every git operation in the stash
func (o *Orchestrator) stashForReconcile(ctx context.Context, msg string) (bool, error) {
	canceled := ctx.Err() != nil
	if canceled {
		ctx = context.Background()
	}
	stashed, err := o.collector.StashDirty(ctx, msg, o.gitExclude...)
	if err != nil && canceled {
		err = fmt.Errorf("%w: %w", err, errInterruptedTreeDirty)
	}
	return stashed, err
}

// discard is one abnormal exit's description: what happened, what to stash it
// under, and what the caller wants surfaced.
type discard struct {
	round int
	// issue scopes the discard to ONE coder session -- the issue it was handed.
	// Set, it changes the contract: the record is journaled as session_discarded,
	// and a successful stash returns nil because the round continues with its
	// remaining issues. A failed stash is fatal at either scope; the dirty tree
	// is what the next step trips over, whoever left it.
	issue string
	// reason is a model.Discard* constant.
	reason string
	// base is the error to return, already phrased for the operator.
	base error
	// stashMsg labels the stash entry the operator will find.
	stashMsg string
	// checks names the blocking gate commands, when the gate is why this happened.
	checks []string
	// recovered is logged (not returned) when the stash succeeded and the caller
	// treats this exit as recoverable rather than fatal -- a failed commit whose
	// error is surfaced on its own, for instance.
	recovered string
	// returnBase suppresses the "the edits were stashed" suffix, for a caller whose
	// error is passed through verbatim (an interruption, a commit failure).
	returnBase bool
}

// discardEdits is the one path off an abnormal exit: stash the tree back to clean,
// record what happened in the journal, and return the error to surface. With
// d.issue set the discard is session-scoped -- journaled as session_discarded, and
// a successful stash returns nil because the round continues -- but the fail-closed
// half is identical at both scopes.
//
// Every caller used to do this itself, and the copies had diverged in a way that
// only the journal showed. Two of them journaled BEFORE testing the stash error, so
// their record said `stashed: false` and nothing more -- indistinguishable from
// "there was nothing to stash", when in fact the stash had FAILED and the working
// tree was left dirty. That is the single most important thing this record can say:
// it is the one exit where fixpoint knowingly leaves unreconciled edits behind, the
// run summary may never be written, and the next run refuses at preflight over a
// dirty tree the operator never made. Six paths, one of which is right, is a bug
// factory -- so there is now one.
func (o *Orchestrator) discardEdits(ctx context.Context, d discard) error {
	stashed, serr := o.stashForReconcile(ctx, d.stashMsg)
	ev := model.JournalDiscarded{
		Reason:  d.reason,
		Issue:   d.issue,
		Stashed: stashed,
		Checks:  d.checks,
		Error:   d.base.Error(),
	}
	if serr != nil {
		ev.Error = fmt.Sprintf("%v; tree left dirty: %v", d.base, serr)
	}
	// Journaled on BOTH paths, and after the stash result is known: recording the
	// outcome is the point, and a stash failure is the outcome worth recording most.
	event := model.EvRoundDiscarded
	if d.issue != "" {
		event = model.EvSessionDiscarded
	}
	o.journal(event, d.round, ev)
	if serr != nil {
		return fmt.Errorf("%w; and the modified working tree could not be reconciled (it is left dirty): %w", d.base, serr)
	}
	if stashed && d.recovered != "" {
		o.logf("%s", d.recovered)
	}
	// A session-scoped discard that reconciled cleanly is not the run's exit: the
	// caller moves on to the round's remaining issues.
	if d.issue != "" {
		return nil
	}
	if stashed && !d.returnBase {
		return fmt.Errorf("%w. The edits were stashed -- inspect or recover them with `git stash pop`", d.base)
	}
	return d.base
}

// fix hands the round's active findings to the coder and applies its
// verdicts. When the coder fails mid-round (timeout, session limit, malformed
// output) but already edited files, the partial work is committed and
// salvaged=true is returned: the loop continues and the next round re-reviews
// everything. This recovery was performed manually four times before being
// automated here.
//
// allowSalvage is what makes that bargain explicit. It holds only while a LATER
// round will re-review the salvaged commit; the closing round passes false, and a
// failed coder there discards its edits instead (see discardFailedFix).
//
// batch is the issues THIS session handles -- one, under every commit policy. The
// caller decides, so a commit can honestly claim to contain a single fix: a session
// handed eight issues edits files for all eight at once, and nothing in its report
// says which change served which issue.
//
// stale names files an earlier session of this same round has already committed to
// since the reviewers read the tree; empty when nothing moved. See staleFiles.
func (o *Orchestrator) fix(ctx context.Context, rec *model.RoundRecord, history []model.RoundRecord, allowSalvage bool, batch []model.Issue, stale []string) (salvaged bool, replies []model.FixReply, err error) {
	coder := o.cfg.Roles.Coder
	promptName := config.LensName(coder.Prompt)
	label := "fix: " + coder.Agent
	active := batch
	if len(active) == 1 {
		// Qualify the artifact identity by issue. logs.pattern renders one path per
		// (role, agent, prompt, round, timestamp), and timestamp_format is
		// second-granularity by default -- so several fix sessions in one round would
		// otherwise write the same prompt/output files and silently overwrite each
		// other. This is the same axis the review role uses to keep its lenses apart.
		promptName += "-" + active[0].ID
		label += " on " + active[0].ID
	}
	d := prompt.FixData{
		Mode:     o.cfg.Target.Mode,
		Path:     o.cfg.Target.Path,
		Round:    rec.Round,
		Findings: prompt.FormatIssues(active),
		History:  prompt.FormatHistory(history),
		Stale:    prompt.FormatStale(stale),
		// What the change says it is. The coder gets no material of its own, so this
		// is the only place it can learn what the work is FOR -- which is what the
		// value judgments in fix.md ("does this restate a deliberate decision?", "is
		// this worth the change it asks for?") actually rest on.
		Intent:         prompt.FormatIntent(o.collector.Intent(ctx)),
		Task:           prompt.FormatTask(o.cfg.Target.Task, o.task),
		Conversations:  o.conversations(),
		OutputContract: prompt.FixContractFor(o.task != ""),
	}
	text, err := o.renderFix(d)
	if err != nil {
		return false, nil, err
	}
	o.phasef("FIX %s  %s", fixSubject(active), firstLineOf(fixTitle(active)))
	o.logf("%s starting on %d issue(s) (prompt %s)", label, len(active), logstore.SizeDesc(len(text)))
	mark, err := o.collector.MarkHead(ctx)
	if err != nil {
		return false, nil, err
	}
	res := o.runAgent(ctx, label, "fix", coder.Agent, promptName, rec.Round, text)
	var out model.FixOutput
	runErr := res.Err
	if runErr == nil {
		runErr = agent.ExtractJSON(res.Stdout, "fix", &out)
	}

	// The coder contract requires every finding exactly once with a valid
	// verdict; anything else fails the round rather than being silently
	// miscounted (an empty result set must not read as "all rejected").
	//
	// Checked BEFORE applyVerdicts, which is what writes the verdicts onto rec: a
	// session refused for owing an answer must leave its issue exactly as it found
	// it, not recorded as fixed by a round that then failed.
	if runErr == nil {
		runErr = o.unansweredCommission(active, out.Results, out.Replies)
	}
	// The record counts the round; the journal reports this session.
	fixed, rejected, undecided := rec.Fixed, rec.Rejected, rec.Undecided
	if runErr == nil {
		runErr = o.applyVerdicts(rec, out.Results, active)
	}
	// The replies are carried back to the caller rather than posted here. They may
	// only go out once the fix they describe is COMMITTED -- see runFixSessions.
	if runErr == nil {
		replies = out.Replies
	}

	rec.Steps = append(rec.Steps, stepStat("fix", coder.Agent, promptName, len(text), res, runErr != nil))
	// The session's OWN observations, not the round's: this artifact is written per
	// invocation, and the invocation only ever saw `active`. Rendering rec.Findings
	// would attribute the round's other verdicts to this session -- and disagree with
	// the .json log beside it, which carries only this session's FixOutput.
	var seen []model.Finding
	for _, it := range active {
		seen = append(seen, issueFindings(rec, it.ID)...)
	}
	md := logstore.RenderFixMD(coder.Agent, rec.Round, seen, out.Notes, runErr)
	o.logStep("fix", coder.Agent, promptName, rec.Round, runErr == nil, out, md, res, "")
	if runErr != nil {
		o.logf("%s FAILED after %s (%v)", label, res.Duration.Round(time.Second), runErr)
	} else {
		o.logf("%s done (%s, output %s)", label, res.Duration.Round(time.Second), logstore.SizeDesc(len(res.Stdout)+len(res.Stderr)))
	}
	// The coder's self-report, recorded as such. Whether any of it survives is
	// decided by the verify_finished record that follows.
	fixEv := model.JournalFixFinished{
		Agent:     coder.Agent,
		Issues:    len(active),
		Fixed:     rec.Fixed - fixed,
		Rejected:  rec.Rejected - rejected,
		Undecided: rec.Undecided - undecided,
	}
	if runErr != nil {
		fixEv.Error = runErr.Error()
	}
	o.journal(model.EvFixFinished, rec.Round, fixEv)
	// Before anything below reads the tree: the salvage, the stash and the caller's
	// clean check all ask what is UNCOMMITTED, and a session that committed its own
	// work answers "nothing" to every one of them.
	if err := o.reclaimCoderCommits(ctx, rec.Round, label, mark); err != nil {
		return false, nil, err
	}
	// A context cancellation (e.g. Ctrl-C) is the user asking to stop, not a
	// salvageable coder failure: committing the coder's edits would defy that
	// request. This holds even when the coder returned valid output (runErr ==
	// nil) but the context was canceled before we could commit -- checking only
	// runErr would miss that race and commit anyway. In every canceled case,
	// reconcile the tree by stashing any edits (kept recoverable via `git
	// stash`) and return the interruption -- run() maps a cancellation-time
	// error to TermInterrupted. A timeout or malformed response (ctx still live)
	// stays on the salvage path below.
	if ctx.Err() != nil {
		interrupted := runErr
		if interrupted == nil {
			interrupted = ctx.Err()
		}
		return false, nil, o.reconcileInterrupt(rec.Round, interrupted) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
	}
	if runErr != nil {
		if !allowSalvage {
			return false, nil, o.discardFailedFix(ctx, rec.Round, runErr)
		}
		salvaged, err := o.salvagePartialFix(ctx, rec, runErr)
		return salvaged, nil, err
	}
	return false, replies, nil
}

// reclaimCoderCommits takes back commits a coder session made itself. The work is
// kept, staged, so it meets the same verify gate, commit message and record as any
// other edit; left in place it would sit in the branch unverified and appear in no
// report. The implement pipeline does the same in checkInvariants.
//
// A session that switched branches or rewrote history is an error, and nothing is
// reset: there is no base to go back to that fixpoint can vouch for.
//
// It runs even when ctx is canceled, because the interrupt path that follows stashes
// only what is uncommitted.
func (o *Orchestrator) reclaimCoderCommits(ctx context.Context, round int, label string, mark target.HeadMark) error {
	moved, err := o.collector.ReclaimCommits(context.WithoutCancel(ctx), mark)
	if err != nil {
		return fmt.Errorf("round %d: %s: %w", round, label, err)
	}
	if moved {
		o.logf("WARNING: %s committed its own work; the commits were soft-reset and the changes go through the gate like any other edit", label)
	}
	return nil
}

// discardFailedFix handles a failed coder in a round nothing follows -- the
// closing round. salvagePartialFix commits a failed coder's partial edits
// specifically because the NEXT round re-reviews them; after the closing round
// there is no next round, so the same commit would leave work no reviewer ever
// looked at sitting in the repository under a run that still reports the loop's
// successful termination. The edits are stashed instead (recoverable with
// `git stash`) and the round fails, the same fail-closed shape as every other
// abnormal exit.
func (o *Orchestrator) discardFailedFix(ctx context.Context, round int, runErr error) error {
	return o.discardEdits(ctx, discard{
		round:     round,
		reason:    model.DiscardFinalCoderFailed,
		base:      fmt.Errorf("closing round %d: coder failed: %w; no round follows to re-review partial work, so its edits were not committed", round, runErr),
		stashMsg:  fmt.Sprintf("fixpoint: closing round %d discarded (coder failed)", round),
		recovered: fmt.Sprintf("closing round %d: coder failed (%v); its edits were stashed, clean tree restored", round, runErr),
	})
}

// reconcileInterrupt stashes any working-tree edits left by a canceled coder
// so the stop request never leaves a committed round or a dirty tree behind,
// and returns cause (the interruption) -- or errInterruptedTreeDirty when the
// stash itself fails. It uses a fresh context because the run's context is
// already canceled; target.Collector still bounds each git subprocess with its
// own operation deadline.
func (o *Orchestrator) reconcileInterrupt(round int, cause error) error {
	// An already-canceled context, because that is what this path IS. It is how
	// stashForReconcile knows to run the stash on a fresh context (the run's would
	// fail every git operation instantly, stashing nothing) and to mark a stash
	// failure with errInterruptedTreeDirty, so recordRunError cannot soften a dirty
	// tree into a clean interruption.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// returnBase: an interruption surfaces as the interruption. The operator asked
	// to stop and does not need the stash narrated back at them.
	return o.discardEdits(ctx, discard{
		round:      round,
		reason:     model.DiscardInterrupted,
		base:       fmt.Errorf("coder round %d interrupted: %w", round, cause),
		stashMsg:   fmt.Sprintf("fixpoint: interrupted round %d", round),
		returnBase: true,
	})
}

// reconcileFailedCommit stashes the edits that Commit's `git add -A` staged
// before the commit itself failed (non-cancellation), so the tree is never left
// staged and dirty -- which would violate the clean-tree invariant and block the
// next run. It mirrors salvagePartialFix's failed-commit handling: return the
// original commit error to surface, or a combined error if the stash also fails.
func (o *Orchestrator) reconcileFailedCommit(ctx context.Context, round int, commitErr error) error {
	// returnBase: the commit error is what the caller surfaces, unchanged -- the
	// stash is cleanup, not part of the diagnosis.
	return o.discardEdits(ctx, discard{
		round:      round,
		reason:     model.DiscardCommitFailed,
		base:       fmt.Errorf("round %d commit failed: %w", round, commitErr),
		stashMsg:   fmt.Sprintf("fixpoint: recovered edits from failed commit in round %d", round),
		recovered:  fmt.Sprintf("round %d: commit failed (%v); edits stashed (recover with `git stash`), clean tree restored", round, commitErr),
		returnBase: true,
	})
}

// reconcileUnfixedSession handles a session that rejected its one issue, or left it
// for a person, yet left edits in the working tree. No verdict claims those edits, so they must not reach
// a commit -- but they are also often the sign of a job done WELL: disproving a
// finding can mean writing the reproducer or probe test that shows it false, and
// the first session this guard ever tripped on had done exactly that. Treating it
// as the run's exit was disproportionate -- it threw away the round's remaining
// issues, and the verified commits already made, over a session that did what was
// asked. So the edits are stashed through the same path every abnormal exit uses
// (recoverable, named by issue), the stash is recorded on the round, and the loop
// moves to the next issue. Only a stash failure still stops the run: that leaves
// the dirty tree the next session's own verdict reconciliation would trip over.
func (o *Orchestrator) reconcileUnfixedSession(ctx context.Context, rec *model.RoundRecord, it model.Issue) error {
	reason, did, was := model.DiscardRejectedWithEdits, "rejected", "rejected"
	if issueVerdict(rec, it.ID) == model.VerdictNeedsDecision {
		reason, did, was = model.DiscardUndecidedWithEdits, "asked for a decision on", "undecided"
	}
	if err := o.discardEdits(ctx, discard{
		round:     rec.Round,
		issue:     it.ID,
		reason:    reason,
		base:      fmt.Errorf("round %d: coder %s %s yet modified the working tree; refusing to commit edits no verdict accounts for", rec.Round, did, it.ID),
		stashMsg:  fmt.Sprintf("fixpoint: round %d: session edits from %s %s", rec.Round, was, it.ID),
		recovered: fmt.Sprintf("round %d: %s was left unfixed but its session edited the tree; the edits were stashed (recover with `git stash pop`) and the round continues", rec.Round, it.ID),
	}); err != nil {
		return err
	}
	rec.StashedRejects = append(rec.StashedRejects, it.ID)
	return nil
}

// salvageHeader and salvageBody are the commit message for work a failed coder
// left behind. The salvage commit itself and both squashes that may replace it --
// per_round and per_run -- use them, because the fact a reader must not lose is the
// same in every shape: part of that commit has no verdict behind it. On a per_run
// squash the round number is the run's extent, exactly as it is in the plain
// per_run header, and the body names the rounds that actually salvaged.
func salvageHeader(round int) string {
	return fmt.Sprintf("fixpoint: round %d (partial, coder failed)", round)
}

// pending are the issues the coder was handed and left undecided.
func salvageBody(coderErr string, pending []model.Issue) string {
	var b strings.Builder
	// coderErr can quote the coder's own malformed output, so it is flattened like
	// the finding text below it.
	fmt.Fprintf(&b, "Coder failed before reporting verdicts: %s\n\nIssues left without a verdict:\n", flattenField(coderErr))
	for _, it := range pending {
		fmt.Fprintf(&b, "- [%s] (%s, %s) %s\n", it.ID, flattenField(it.Category), flattenField(it.Severity), flattenField(it.Title))
	}
	return b.String()
}

// salvagePartialFix handles a coder failure (timeout, session limit,
// malformed output). The coder edits files before it reports, so a failure
// can leave real, per-file-complete work in the tree. That work is committed
// as a clearly-labeled partial round and the loop continues -- the next round
// re-reviews everything, so an incomplete state is caught by reviewers rather
// than stranded. Only when nothing can be committed (clean tree, or the commit
// itself fails) does the round become a hard error; a failing commit additionally
// stashes the edits so the tree is never left dirty.
//
// The partial work passes the SAME verification gate as a normal round. A coder
// that died mid-edit is the case most likely to leave a tree that does not build,
// and committing it unverified would break the invariant verifyAndCommit exists to
// hold: every commit a later round builds on, and that convergence can be declared
// over, has passed the gate. "The next round re-reviews everything" is not a
// substitute -- reviewers are models reading content, not a compiler.
//
// Unlike verifyRound this does NOT attempt a coder correction: the coder just
// failed, so re-invoking it would most likely burn another timeout. Verification
// here is a single pass, and a failure preserves the work and stops the run.
func (o *Orchestrator) salvagePartialFix(ctx context.Context, rec *model.RoundRecord, runErr error) (salvaged bool, err error) {
	if blocking, verr := o.verifyPass(ctx, rec, "", model.VerifyAttemptSalvage); verr != nil {
		return false, verr
	} else if len(blocking) > 0 {
		return false, o.rejectUnverifiedSalvage(ctx, rec, runErr, blocking)
	}
	// Redact reviewer-authored finding text before it lands in the pushed
	// commit message, mirroring the normal round commit and the logstore.
	// pendingIssues, not the single-issue batch this session was handed: the caller
	// abandons the round's remaining issues the moment this returns salvaged, so the
	// commit must name every issue the round left undecided -- the one the coder died
	// on plus the ones no session reached. Anything decided already carries a verdict
	// and is excluded. This is the same set the per_round and per_run squashes use, so
	// all three shapes of the salvage message account for the same work.
	sha, cerr := o.collector.Commit(ctx, salvageHeader(rec.Round),
		agent.RedactSecrets(salvageBody(fmt.Sprint(runErr), pendingIssues(rec))), o.gitExclude...)
	if cerr != nil {
		// A cancellation that lands during the salvage commit is a stop request,
		// not a salvageable failure. Passing the already-canceled ctx to
		// StashDirty below would make its git operations fail instantly and return
		// a reconcile error that lacks errInterruptedTreeDirty, which Run would
		// then soften into a clean interruption even though the tree is dirty.
		// Route it through reconcileInterrupt (fresh context) so the tree is
		// stashed, or the dirty tree is flagged as a hard interruption failure.
		if ctx.Err() != nil {
			return false, o.reconcileInterrupt(rec.Round, runErr) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
		}
		// Both failures are the answer: runErr says why the coder stopped, cerr says
		// why its verified partial work could not be kept. Returning only runErr made
		// the API error and the run summary report a malformed output or a timeout while
		// omitting the actual reason nothing landed (a failing commit signature, say).
		base := fmt.Errorf("coder round %d failed: %w; and the partial work it left could not be committed: %w", rec.Round, runErr, cerr)
		stashMsg := fmt.Sprintf("fixpoint: recovered edits from failed round %d", rec.Round)
		stashed, serr := o.stashForReconcile(ctx, stashMsg)
		ev := model.JournalDiscarded{
			Reason:  model.DiscardSalvageCommitFailed,
			Stashed: stashed,
			Error:   base.Error(),
		}
		if serr != nil {
			ev.Error = fmt.Sprintf("%v; tree left dirty: %v", base, serr)
			o.journal(model.EvRoundDiscarded, rec.Round, ev)
			return false, fmt.Errorf("%w; and the modified working tree could not be reconciled (it is left dirty): %w", base, serr)
		}
		o.journal(model.EvRoundDiscarded, rec.Round, ev)
		if stashed {
			o.logf("round %d: coder failed and the salvage commit also failed (%v); edits stashed (recover with `git stash`), clean tree restored", rec.Round, cerr)
		}
		return false, base
	}
	if sha == "" {
		// Clean tree: the coder did nothing before failing -- a genuine error.
		return false, fmt.Errorf("coder round %d failed: %w", rec.Round, runErr)
	}
	rec.CoderError = runErr.Error()
	rec.CommitSHA = sha
	rec.Commits = append(rec.Commits, sha)
	o.logf("round %d: coder failed (%v) but had modified the tree; partial work committed as %s -- continuing, next round re-reviews", rec.Round, runErr, shortSHA(sha))
	// Partial: committed with UNKNOWN verdicts, because the coder died before
	// reporting them. A reader must be able to tell this commit apart from a normal
	// round, since its Fixed count is not a claim anyone made.
	o.journal(model.EvRoundCommitted, rec.Round, model.JournalRoundCommitted{
		SHA:     sha,
		Partial: true,
	})
	return true, nil
}

// shortSHA abbreviates a commit SHA for a log line without ever slicing past its
// end: Commit returns git's own output, but an unguarded sha[:12] would panic on
// a shorter-than-expected value and lose a run (along with the just-committed
// round it was about to report) over a cosmetic detail.
func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// unansweredCommission refuses a session that claims to have FIXED a commissioned
// issue without writing the answer its conversation is owed.
//
// A reply is optional in the contract because a panel finding has nobody waiting
// on it. A commissioned issue does: a person asked for the change, the prompt tells
// this session to answer them once its fix is committed, and triage reserved that
// conversation for THIS session alone -- postReplies turns away every other
// session's reply to it (commissionedThreads). Taking the fix anyway marked the
// issue fixed, which is what drops it from the commissioned queue
// (mergeCommissioned), so the run went on to converge with the comment that
// commissioned all of it never answered by anybody.
//
// Refusing is the only remedy available here, and it is the fail-closed one:
// nothing is committed yet, so the issue stays open, its conversation stays
// reserved and unanswered, and a later round can do both halves of the job. The
// alternative -- posting an answer fixpoint wrote itself -- is ruled out by
// model.FixReply: a reply lands under a person's comment with the operator's
// identity on it, so the words have to come from the agent that did the work.
//
// Only conversations the session was actually SHOWN are required (threadOpen). A
// thread this run cannot see is one the coder was never given and cannot answer,
// and demanding a reply for it would fail every session forever.
func (o *Orchestrator) unansweredCommission(batch []model.Issue, results []model.FixResult, replies []model.FixReply) error {
	fixed := make(map[string]bool, len(results))
	for _, r := range results {
		// The exact spelling applyVerdicts accepts: anything else is its error to
		// report, not a missing answer.
		if r.Verdict == model.VerdictFixed {
			fixed[r.ID] = true
		}
	}
	answered := make(map[string]bool, len(replies))
	for _, r := range replies {
		// Blank is not an answer: postReplies would put the signature under a person's
		// comment with nothing above it.
		if strings.TrimSpace(r.Message) != "" {
			answered[r.Thread] = true
		}
	}
	for _, it := range batch {
		if !fixed[it.ID] {
			continue
		}
		for _, c := range it.Conversations() {
			if answered[c.Thread] || !o.threadOpen(c.Thread) {
				continue
			}
			return fmt.Errorf("coder reported %s fixed but wrote no reply to conversation %s, which commissioned it; "+
				"no other session may answer that conversation, so the fix is not accepted without it", it.ID, c.Thread)
		}
	}
	return nil
}

// applyVerdicts validates the coder's result set against the round's ISSUES --
// every id exactly once, only known ids, only valid verdicts -- and applies it.
// Any violation fails the round, and nothing is applied unless the whole set is
// valid: the always-written run summary must never carry a partially applied
// response.
//
// Verdicts land on the issue and are mirrored onto every observation that reported
// it, so the summary and the reviewers' history keep speaking in the terms the
// reviewers used.
// batch is what this session was actually handed: a verdict is expected for each of
// those and accepted for nothing else. Deriving the set from the record instead
// would demand verdicts for issues the session never saw, which is what every other
// issue in the round now is.
func (o *Orchestrator) applyVerdicts(rec *model.RoundRecord, results []model.FixResult, batch []model.Issue) error {
	inBatch := make(map[string]bool, len(batch))
	for _, it := range batch {
		inBatch[it.ID] = true
	}
	// Issues that were never handed to the coder -- outside this batch, deferred by
	// the cap, or rejected in an earlier round -- neither expect nor accept a verdict.
	index := map[string]int{}
	expected := 0
	for i := range rec.Issues {
		if !coderWork(rec.Issues[i]) || !inBatch[rec.Issues[i].ID] {
			continue
		}
		index[rec.Issues[i].ID] = i
		expected++
	}
	seen := map[string]bool{}
	for _, r := range results {
		if _, ok := index[r.ID]; !ok {
			return fmt.Errorf("coder referenced unknown issue id %q", r.ID)
		}
		if seen[r.ID] {
			return fmt.Errorf("coder returned issue id %q more than once", r.ID)
		}
		seen[r.ID] = true
		if err := o.checkVerdict(r); err != nil {
			return err
		}
	}
	if len(seen) != expected {
		// Range the ordered issues slice, not the index map, so reported ids keep
		// their order and the error text is deterministic.
		var missing []string
		for _, it := range rec.Issues {
			if coderWork(it) && inBatch[it.ID] && !seen[it.ID] {
				missing = append(missing, it.ID)
			}
		}
		return fmt.Errorf("coder did not give a verdict for issue(s): %s", strings.Join(missing, ", "))
	}
	for _, r := range results {
		o.setIssueVerdict(rec, index[r.ID], r.Verdict, r.Detail)
		switch r.Verdict {
		case model.VerdictFixed:
			rec.Fixed++
		case model.VerdictNeedsDecision:
			rec.Undecided++
		default:
			rec.Rejected++
		}
	}
	return nil
}

// checkVerdict accepts the verdicts the coder's prompt offered: needs_decision is one
// of them only when the coder was shown a task to measure a fix against.
func (o *Orchestrator) checkVerdict(r model.FixResult) error {
	want := "fixed | rejected"
	switch r.Verdict {
	case model.VerdictFixed, model.VerdictRejected:
		return nil
	case model.VerdictNeedsDecision:
		if o.task != "" {
			return nil
		}
	}
	if o.task != "" {
		want += " | " + model.VerdictNeedsDecision
	}
	return fmt.Errorf("coder gave unknown verdict %q for %s (want %s)", r.Verdict, r.ID, want)
}

// writeVerdictSection writes a "<title>:" header followed by one line per
// finding carrying the given verdict, so the fixed and rejected sections of a
// commit body share a single formatting site.
//
// One line per finding is the format, so every agent-authored field is flattened
// -- which is also what keeps an injected newline from forging a trailer.
func writeVerdictSection(b *strings.Builder, title string, findings []model.Finding, verdict string) {
	b.WriteString(title + ":\n")
	for _, f := range findings {
		if f.Verdict == verdict {
			fmt.Fprintf(b, "- [%s] %s — %s\n", flattenField(f.Category), flattenField(f.Title), flattenField(f.VerdictDetail))
		}
	}
}

// captureVerifyBaseline records how the project's own checks behave BEFORE any
// fix round, so a later failure can be attributed. Without it, no_regressions has
// nothing to compare against and fixpoint could only offer must_pass -- which
// would refuse to work on any repository that already has a failing check, i.e.
// most real ones.
//
// A baseline failure is not an error: it is the fact being recorded.
//
// It runs under must_pass too, even though Report.Blocking never reads the
// baseline on that path. Two things justify the gate run: the journal record of
// how the project stood before fixpoint touched it, which is what a later reader
// needs to attribute a failure under ANY policy, and the up-front warning below
// that a red repository under must_pass will have every round refused. That
// warning costs one gate run and saves the alternative -- max_iterations rounds
// of coder work, each one gated, corrected, refused, and stashed.
func (o *Orchestrator) captureVerifyBaseline(ctx context.Context) {
	if !o.cfg.Verify.Enabled() || o.cfg.Loop.ReviewOnly {
		return
	}
	o.phasef("BASELINE  capturing %d verification command(s)", len(o.cfg.Verify.Commands))
	// Closed on every path, including the returns in the middle: the block's summary
	// is the last thing said about the baseline, and an unclosed block would indent
	// the whole run under it.
	outcome := "no baseline"
	defer func() { o.endPhasef("BASELINE  %s", outcome) }()
	rep := verify.Run(ctx, o.cfg.Verify, o.cfg.Target.Path, o.verifyEnv)
	// A cancellation inside the baseline is ordinary -- it is the longest step before
	// round 1, a full build and test suite over an untouched tree -- and it leaves a
	// SHORT report: the in-flight command carries the interruption the teardown caused
	// and the rest never started. Neither is a fact about the project, so this must not
	// become the baseline, and least of all be narrated as pre-existing failures the
	// policy tolerates. The run aborts immediately after this (resolveRunBase fails on
	// the dead context), so an unset baseline never reaches a Regressions judgement;
	// what would outlive the run is the journal record, so it says interrupted rather
	// than a verdict. Mirrors verifyPass's post-run ctx check, minus the reconcile:
	// captureVerifyBaseline runs before round 1, so there is no round to reconcile.
	if ctx.Err() != nil {
		o.journal(model.EvVerifyBaseline, 0, model.JournalVerifyFinished{
			Policy:      string(o.cfg.Verify.Policy),
			Interrupted: true,
			Checks:      journalChecks(rep.Results),
		})
		o.logf("verify baseline: interrupted (%v) -- no baseline was captured; the commands that had started were stopped by the run, not by the project", ctx.Err())
		outcome = "interrupted; no baseline captured"
		return
	}
	o.verifyBaseline = rep
	// The gate has now RUN once, so pass tracking starts here rather than in
	// verifyPass: a run whose review finds nothing never reaches verifyPass, and
	// with the map still nil reportUnverifiedChecks read that as "the gate never
	// ran" and stayed silent -- on a Go gate over a Node tree that converged
	// clean, the misconfiguration went unreported although the very next run would
	// commit under it (review run 20260907-084831). Nil now means only "no
	// baseline was captured", which is the review-only and interrupted paths.
	if o.verifyEverPassed == nil {
		o.verifyEverPassed = map[string]bool{}
	}
	// The baseline is what makes every later "blocking" judgement meaningful under
	// no_regressions, so it is recorded rather than only logged: a reader cannot
	// otherwise tell whether a failing check was this run's fault.
	o.journal(model.EvVerifyBaseline, 0, model.JournalVerifyFinished{
		Policy: string(o.cfg.Verify.Policy),
		Passed: rep.Passed(),
		Checks: journalChecks(rep.Results),
	})
	if rep.Passed() {
		outcome = "all checks pass"
		return
	}
	outcome = rep.Summary()
	o.logf("verify baseline: %s", rep.Summary())
	// What a red baseline MEANS depends entirely on the policy, and saying the
	// wrong one here is worse than saying nothing: Report.Blocking reads the
	// baseline only under no_regressions, so under must_pass these very failures
	// block every round and the operator has to be told that up front rather than
	// discovering it when round 1's edits are refused and stashed.
	if o.cfg.Verify.Policy == config.VerifyMustPass {
		o.logf("verify baseline: the failing checks above are pre-existing, but policy must_pass ignores the baseline -- they WILL block every round until they are fixed or marked optional; switch to no_regressions to work on a repository that starts red")
		return
	}
	// Worth stating plainly: under no_regressions these checks are permitted to
	// keep failing, which is easy to misread later as fixpoint ignoring them.
	o.logf("verify baseline: the failing checks above are pre-existing; policy %s permits them to keep failing", o.cfg.Verify.Policy)
	// Except the ones that never ran: those recorded no fact about the project, so
	// verify.Regressions treats them as having no baseline at all and a later
	// failure of theirs blocks the round. Say so here rather than letting the line
	// above imply the gate is merely tolerating them.
	if unrunnable := rep.Unrunnable(); len(unrunnable) > 0 {
		names := make([]string, 0, len(unrunnable))
		for _, res := range unrunnable {
			names = append(names, fmt.Sprintf("%s (%s)", res.Name, res.Err))
		}
		o.logf("verify baseline: %s could not run at all, so there is no usable baseline for them; a later failure of these WILL block the round -- fix the command or mark it optional",
			strings.Join(names, ", "))
	}
}

// verifyRound runs the gate over the coder's edits, giving the coder one bounded
// correction attempt if it fails. It reports blocked=true when the round must not
// be committed.
//
// One retry, not a loop: a coder that cannot make the project's own checks pass
// with the failure output in hand is unlikely to succeed on the third attempt, and
// an unbounded repair loop is how a run silently burns an entire budget.
func (o *Orchestrator) verifyRound(ctx context.Context, rec *model.RoundRecord, fixed model.Issue) (blocked bool, err error) {
	blocking, err := o.verifyPass(ctx, rec, fixed.ID, model.VerifyAttemptInitial)
	if err != nil || len(blocking) == 0 {
		return false, err
	}

	o.logf("round %d verify: %d blocking failure(s) after fixing %s; asking the coder to correct them", rec.Round, len(blocking), fixed.ID)
	if err := o.fixVerification(ctx, rec, blocking, fixed); err != nil {
		return false, err
	}
	if issueVerdict(rec, fixed.ID) == model.VerdictNeedsDecision {
		return false, nil // nothing will be committed, so there is nothing to check again
	}
	blocking, err = o.verifyPass(ctx, rec, fixed.ID, model.VerifyAttemptCorrection)
	return len(blocking) > 0, err
}

// journalChecks reduces gate results to the journal's per-check shape, dropping
// each command's output: the journal is an index of what happened, and the full
// output is already in the round's own artifacts.
func journalChecks(results []model.VerifyResult) []model.JournalCheck {
	out := make([]model.JournalCheck, 0, len(results))
	for _, r := range results {
		out = append(out, model.JournalCheck{
			Name:     r.Name,
			Passed:   r.Passed,
			Optional: r.Optional,
			ExitCode: r.ExitCode,
			Error:    r.Err,
		})
	}
	return out
}

// blockingNames lists the checks that block a commit under the active policy --
// narrower than "the failing checks", since no_regressions permits a check that was
// already failing at the baseline to keep failing.
func blockingNames(blocking []verify.Result) []string {
	out := make([]string, 0, len(blocking))
	for _, r := range blocking {
		out = append(out, r.Name)
	}
	return out
}

// verifyPass runs the verification commands once over the current working tree
// and returns the failures that block under the configured policy. It records the
// results on the round and logs a summary; label distinguishes repeated passes in
// the log.
//
// Extracted so every path that can produce a commit gates on the SAME check.
// verifyRound adds one bounded coder correction on top of this; the salvage path
// deliberately does not (see salvagePartialFix).
//
// issue is the issue whose fix is being gated (empty on a salvage pass, which gates
// a failed coder's partial work rather than one fix), and attempt is one of
// model.VerifyAttempt*: it names the occasion for the journal and selects the log
// line's human suffix, so the machine and human records of one gate run cannot
// drift apart.
func (o *Orchestrator) verifyPass(ctx context.Context, rec *model.RoundRecord, issue, attempt string) ([]verify.Result, error) {
	if !o.cfg.Verify.Enabled() {
		return nil, nil
	}
	rep := verify.Run(ctx, o.cfg.Verify, o.cfg.Target.Path, o.verifyEnv)
	o.logf("round %d verify%s: %s", rec.Round, verifyAttemptLabel[attempt], rep.Summary())
	// Normally allocated by captureVerifyBaseline; kept here for a gate that runs
	// without one (a run driven by hand in tests), and so that a non-nil map means
	// "the gate ran" and an empty one "it ran and nothing ever passed". The first
	// version allocated inside `if res.Passed`, which made the two states
	// indistinguishable and silenced reportUnverifiedChecks in exactly the all-red
	// case it exists for -- caught by the panel on review run 20260907-000650.
	if o.verifyEverPassed == nil {
		o.verifyEverPassed = map[string]bool{}
	}
	for _, res := range rep.Results {
		if res.Passed {
			o.verifyEverPassed[res.Name] = true
		}
	}
	blocking := rep.Blocking(o.cfg.Verify.Policy, o.verifyBaseline)
	// Appended, not assigned: the gate runs once per fix, so a round holds one record
	// per run. The blocking set is recorded next to the results it was derived from --
	// the baseline is not part of the summary, so nothing downstream could otherwise
	// tell a pass the gate cleared from one it stopped.
	rec.Verify = append(rec.Verify, model.VerifyRun{
		Issue:    issue,
		Attempt:  attempt,
		Results:  rep.Results,
		Blocking: blockingNames(blocking),
	})
	// Journal before the cancellation check: the gate DID run and its verdict is the
	// one fact in the loop no model produced, so an interruption immediately after
	// must not be the reason it goes unrecorded.
	o.journal(model.EvVerifyFinished, rec.Round, model.JournalVerifyFinished{
		Attempt:  attempt,
		Policy:   string(o.cfg.Verify.Policy),
		Passed:   len(blocking) == 0,
		Checks:   journalChecks(rep.Results),
		Blocking: blockingNames(blocking),
	})
	if ctx.Err() != nil {
		return nil, o.reconcileInterrupt(rec.Round, ctx.Err()) //nolint:contextcheck // deliberate fresh context: ctx is already canceled
	}
	return blocking, nil
}

// verifyAttemptLabel is the human suffix for each gate occasion, kept beside the
// machine names so one is never updated without the other.
var verifyAttemptLabel = map[string]string{
	model.VerifyAttemptInitial:    "",
	model.VerifyAttemptCorrection: " (after correction)",
	model.VerifyAttemptSalvage:    " (partial work from the failed coder)",
}

// rejectUnverifiedRound discards a round whose edits do not survive the gate:
// stash the coder's work so the tree returns to its pre-round state, and fail.
//
// Discarding rather than committing is the fail-closed choice, and consistent with
// the rest of the design: committing edits that break the project would put later
// rounds on top of a broken base and let "converged" mean "converged on something
// that does not build". The work is stashed rather than deleted so an operator can
// inspect or recover it.
func (o *Orchestrator) rejectUnverifiedRound(ctx context.Context, rec *model.RoundRecord) error {
	// The blocking set, not every non-optional failure: under no_regressions a check
	// that was already red at the baseline fails without blocking, and naming it here
	// would accuse a check the policy permits while hiding the one that actually
	// caused the discard. The LAST run is the pass that blocked: verifyPass appends one
	// record per run, and earlier runs in this round are the fixes already committed.
	last, _ := rec.LastVerify()
	blocking := last.Blocking
	return o.discardEdits(ctx, discard{
		round:  rec.Round,
		reason: model.DiscardVerifyFailed,
		base: fmt.Errorf("round %d: verification failed after a correction attempt (%s); the round was not committed",
			rec.Round, strings.Join(blocking, ", ")),
		stashMsg: fmt.Sprintf("fixpoint: round %d discarded (verification failed)", rec.Round),
		checks:   blocking,
	})
}

// rejectUnverifiedSalvage handles the one case where a failed coder's partial work
// cannot be kept: it does not pass verification. The work is stashed rather than
// discarded (it may well contain the useful part of a fix an operator wants to
// finish by hand) and the run stops.
//
// Stopping is the point. The alternative -- commit it and let the next round
// re-review -- is what this replaces: it would put every later round on a base
// known to be broken, and the run could then end as "converged" on a tree that
// does not build.
func (o *Orchestrator) rejectUnverifiedSalvage(ctx context.Context, rec *model.RoundRecord, runErr error, blocking []verify.Result) error {
	names := make([]string, 0, len(blocking))
	for _, r := range blocking {
		names = append(names, r.Name)
	}
	return o.discardEdits(ctx, discard{
		round:  rec.Round,
		reason: model.DiscardSalvageFailed,
		base: fmt.Errorf("coder round %d failed (%w) and the partial work it left does not pass verification (%s); it was not committed",
			rec.Round, runErr, strings.Join(names, ", ")),
		stashMsg: fmt.Sprintf("fixpoint: unverified partial work from failed round %d", rec.Round),
		checks:   names,
	})
}

// fixVerification invokes the coder a second time with the verification failures
// in hand. It reuses the coder's own prompt template so the instructions,
// contract, and history stay identical; only the extra Verification block differs.
func (o *Orchestrator) fixVerification(ctx context.Context, rec *model.RoundRecord, blocking []verify.Result, fixed model.Issue) error {
	coder := o.cfg.Roles.Coder
	a := o.cfg.Agents[coder.Agent]
	d := prompt.FixData{
		Mode:  o.cfg.Target.Mode,
		Path:  o.cfg.Target.Path,
		Round: rec.Round,
		// The gate runs per fix, so the only edits in the tree are the ones the coder
		// just made for this issue -- everything earlier is already committed and
		// verified, and the issues it has not been given yet changed nothing. Naming
		// anything else would ask it to correct a check using work it cannot see.
		Findings:     prompt.FormatIssues([]model.Issue{fixed}),
		Verification: verify.FormatForCoder(blocking),
		// The same intent the fix session got. This render carries fix.md's value
		// judgments ("does this restate a deliberate decision?") whole, so leaving it
		// empty would ask those questions of a coder that cannot answer them -- and
		// this pass is the one that edits files with a check already red.
		Intent: prompt.FormatIntent(o.collector.Intent(ctx)),
		// And the same task, or the correction could build what the fix session was told
		// to leave alone.
		Task:           prompt.FormatTask(o.cfg.Target.Task, o.task),
		OutputContract: prompt.FixContractFor(o.task != ""),
	}
	text, err := o.renderFix(d)
	if err != nil {
		return fmt.Errorf("render coder prompt for the verification correction: %w", err)
	}
	// Logged under its own prompt name so the correction attempt is a distinct,
	// inspectable artifact rather than overwriting the fix log it follows -- and
	// qualified by issue, since a round now gates (and can correct) each fix in turn.
	lens := "fix-verify-" + fixed.ID
	if err := o.logs.Prompt("fix", coder.Agent, lens, rec.Round, text); err != nil {
		o.logf("WARNING: failed to write the verification-correction prompt: %v", err)
	}
	mark, err := o.collector.MarkHead(ctx)
	if err != nil {
		return err
	}
	res := agent.Run(ctx, a, text, o.cfg.Target.Path)
	var out model.FixOutput
	parseErr := agent.ExtractJSON(res.Stdout, "fix", &out)
	stepErr := res.Err
	if stepErr == nil {
		stepErr = parseErr
	}
	// Failed the same way logStep gates below: a run whose output would not parse
	// produced nothing usable, so the step summary must not report it as a success.
	rec.Steps = append(rec.Steps, stepStat("fix", coder.Agent, lens, len(text), res, stepErr != nil))
	// Rendered like the fix step it corrects, so the one attempt where a coder is
	// re-invoked with the gate's failures in hand has a human-readable record: the
	// issue under correction, the coder's notes, and the failure if there was one.
	md := logstore.RenderFixMD(coder.Agent, rec.Round, issueFindings(rec, fixed.ID), out.Notes, stepErr)
	// Routed through logStep so the correction attempt gets the same ok-gating as
	// every other step: a run that failed or whose output would not parse must not
	// persist a zero FixOutput that reads back as a clean "no results" report.
	o.logStep("fix", coder.Agent, lens, rec.Round, stepErr == nil, out, md, res, "")
	// A failed or unparseable correction attempt is not fatal here: the caller
	// re-verifies regardless, and the gate -- not the coder's self-report -- decides
	// whether the round proceeds.
	if res.Err != nil {
		o.logf("round %d: verification-correction attempt failed: %v", rec.Round, res.Err)
	} else if parseErr != nil {
		o.logf("round %d: verification-correction output was unparseable: %v", rec.Round, parseErr)
	}
	// An answer that parsed counts even from a session that then exited nonzero: the
	// gate can pass on the edits it made, and the fix would be committed over the
	// coder's own word that it is not one.
	if parseErr == nil {
		o.takeCorrectionDecision(rec, fixed.ID, out.Results)
	}
	return o.reclaimCoderCommits(ctx, rec.Round, lens, mark)
}

// renderFix renders the coder's prompt and refuses one that lost the task on the way:
// a template can use {{.Task}} and still leave it out of this session, and the contract
// would then offer a verdict about a task the coder was never shown. checkTaskIsUsed
// catches the likely cases before the run starts.
func (o *Orchestrator) renderFix(d prompt.FixData) (string, error) {
	name := o.cfg.Roles.Coder.Prompt
	text, err := prompt.Render(o.templates[name], d)
	if err != nil {
		return "", err
	}
	if d.Task != "" && !strings.Contains(text, d.Task) {
		return "", fmt.Errorf("roles.coder.prompt (%s) left the task out of this session -- use {{.Task}} unconditionally, or under {{if .Task}} only", config.LensName(name))
	}
	return text, nil
}

// takeCorrectionDecision records a needs_decision that a correction session gave for the
// issue it was correcting. It replaces the fix reported before the gate ran, which is
// then not committed: the coder has found out that finishing it would take something
// the task does not ask for. Every other answer of a correction session stays a
// self-report, and the gate decides.
func (o *Orchestrator) takeCorrectionDecision(rec *model.RoundRecord, id string, results []model.FixResult) {
	if o.task == "" {
		return
	}
	for _, r := range results {
		if r.ID != id || r.Verdict != model.VerdictNeedsDecision || !o.reopenFixedIssue(rec, id) {
			continue
		}
		for i := range rec.Issues {
			if rec.Issues[i].ID == id {
				o.setIssueVerdict(rec, i, r.Verdict, r.Detail)
				rec.Undecided++
			}
		}
	}
}

// decideVerdict computes a review run's conclusion and records it on the summary.
//
// The inputs are all facts the round already carries: which agents were assigned,
// which of their steps failed, and what survived as issues. Nothing here asks a
// model anything -- see internal/review for why the verdict must not.
//
// The verdict itself never fails; the error is the one from publishing it, passed
// through from postReview so the caller can fail the run over a post the operator
// asked for and did not get.
func (o *Orchestrator) decideVerdict(ctx context.Context, rec *model.RoundRecord, sum *model.RunSummary, judged bool) error {
	// Only failures on GATING lenses may deny a quorum. An advisory lens is
	// reported for a human and QuorumFrom leaves it out of the panel entirely, so
	// counting its failure here would let a lens that gates nothing for the
	// findings gate everything for the verdict: an agent that answered every
	// gating lens and merely timed out on an advisory one would be Missing, and on
	// a small panel that alone turns an approval into INCONCLUSIVE.
	//
	// Assignment.Lens is the configured reference and StepStat.Lens the basename it
	// was logged under, so the two are matched through config.LensName.
	advisory := map[string]bool{}
	for _, a := range rec.Assignments {
		if a.Advisory {
			advisory[a.Agent+"\x00"+config.LensName(a.Lens)] = true
		}
	}
	failed := map[string]int{}
	for _, st := range rec.Steps {
		if st.Role != "review" || !st.Failed {
			continue
		}
		if advisory[st.Agent+"\x00"+st.Lens] {
			o.logf("advisory lens %s failed for %s; it gates nothing, so it does not cost a quorum slot", st.Lens, st.Agent)
			continue
		}
		failed[st.Agent]++
	}
	unchecked, err := o.taskUnchecked(rec)
	if err != nil {
		return err
	}
	d := review.Decide(review.Input{
		Issues:        rec.Issues,
		Quorum:        review.QuorumFrom(rec.Assignments, failed),
		CI:            o.ci,
		BlockAt:       o.cfg.Review.BlockAt,
		FilterFailed:  !judged,
		TaskUnchecked: unchecked,
	})
	sum.Verdict = d.Summary()
	o.phasef("VERDICT  %s", model.VerdictLabel(string(d.Outcome)))
	for _, r := range d.Reasons {
		o.logf("%s", r)
	}
	err = o.writeReviewBody(ctx, rec, sum, d)
	// The closing banner names what happened to the review as well as what it
	// concluded. This is the last bold line of the run, and until now it said
	// APPROVE whether that approval had reached the pull request or was sitting in
	// a file -- the one thing an operator running -post-if-approved is watching for.
	//
	// Only where there is a pull request to publish to. A review-branch or
	// review-code run has no forge in the picture at all, and "NOT POSTED" on every
	// one of those is a caveat about something nobody was expecting to happen, which
	// is how a banner stops being read.
	if o.cfg.Target.Mode == config.ModePR && o.cfg.Target.PR > 0 {
		o.endPhasef("VERDICT  %s · %s", model.VerdictLabel(string(d.Outcome)), postState(sum))
	} else {
		o.endPhasef("VERDICT  %s", model.VerdictLabel(string(d.Outcome)))
	}
	return err
}

// taskUnchecked names the round's lenses that read target.task and that no reviewer
// completed. Each has to be completed by somebody, because fixpoint cannot tell which
// of several holds the criteria that matter. An advisory lens gates nothing here either.
func (o *Orchestrator) taskUnchecked(rec *model.RoundRecord) ([]string, error) {
	if o.cfg.Target.Task == "" {
		return nil, nil
	}
	completed := map[string]bool{}
	for _, st := range rec.Steps {
		if st.Role == "review" && !st.Failed {
			completed[st.Lens] = true
		}
	}
	var out []string
	for _, a := range rec.Assignments {
		lens := config.LensName(a.Lens)
		if a.Advisory || completed[lens] || slices.Contains(out, lens) {
			continue
		}
		reads, err := lensReadsTask(o.templates[a.Lens])
		if err != nil {
			return nil, err
		}
		if reads {
			out = append(out, lens)
		}
	}
	return out, nil
}

// publishesVerdict is the ONE answer to "is a publication still due for this
// outcome?", and both places that need it ask here.
//
// It has to be shared because -post-if-approved sets Review.Post: a caller that
// reads Post alone now sees "publishing was requested" on a run the gate will
// withhold, which is how the body-write failure below came to fail a withheld
// changes-requested run with exit 1 over a publication that was never going to
// be attempted.
func (o *Orchestrator) publishesVerdict(outcome string) bool {
	if !o.cfg.Review.Post {
		return false
	}
	return !o.cfg.Review.PostIfApproved || outcome == model.VerdictApprove
}

// postFlagName is the flag the operator actually typed, for the messages that
// name it. Reading Review.Post would name -post to someone who passed the gate.
func (o *Orchestrator) postFlagName() string {
	if o.cfg.Review.PostIfApproved {
		return "-post-if-approved"
	}
	return "-post"
}

// withheldReason says, in the summary's voice, why this run publishes nothing.
// The counterpart to publishesVerdict: one decides, one explains, and they are
// written next to each other so they cannot come to disagree.
func (o *Orchestrator) withheldReason(outcome string) string {
	if !o.cfg.Review.Post {
		return "publishing was not requested (-post / -post-if-approved)"
	}
	return "-post-if-approved and the verdict is " + model.VerdictLabel(outcome)
}

// postState says, in a few words, whether the review reached the forge.
// It is rendered into the closing banner beside the verdict, where the pair reads
// as the run's whole answer: what was decided, and what was done about it.
func postState(sum *model.RunSummary) string {
	if sum.ReviewPosted != "" {
		return "POSTED as " + model.EventLabel(sum.ReviewPosted)
	}
	// Attempted and unresolved is its own answer: saying NOT POSTED here would
	// assert something the run does not know. See RunSummary.ReviewPostAttempted.
	state := "NOT POSTED"
	if sum.ReviewPostAttempted {
		state = "UNCONFIRMED"
	}
	if sum.ReviewPostSkipped != "" {
		return state + " (" + sum.ReviewPostSkipped + ")"
	}
	return state
}

// writeReviewBody renders the review document and puts it in the run directory.
//
// It is written even when the verdict is an approval with nothing to say: the file
// is the run's answer, and an operator who has to work out from its ABSENCE
// whether the review ran is being asked the wrong question. Failure to write it is
// a warning, not a run failure -- the verdict is already in the summary, the
// journal and the exit code. WITH -post it is a run failure, because then the file
// is not the only thing lost: see the write path below.
//
// The returned error is the POSTING one, which is a different matter: see
// postReview for why a publish the operator asked for and did not get has to reach
// the exit status.
func (o *Orchestrator) writeReviewBody(ctx context.Context, rec *model.RoundRecord, sum *model.RunSummary, d review.Decision) error {
	panel := map[string]bool{}
	for _, a := range rec.Assignments {
		panel[a.Agent] = true
	}
	agents := make([]string, 0, len(panel))
	for name := range panel {
		agents = append(agents, name)
	}
	sort.Strings(agents)

	// What this pull request has ALREADY been told by an earlier review of it.
	//
	// Running a review twice over one commit is legitimate -- a second panel sees
	// what the first missed -- but repeating what is already posted is not. Since the
	// panel is not deterministic the repeat would not even read as a copy: it
	// overlaps, differs in wording, and a reader cannot tell it is one finding
	// described twice. So the new findings are published and the rest are counted.
	//
	// Read from the forge rather than from the previous run's summary, because the
	// pull request is the record that matters and the earlier run may have been on
	// another machine.
	alreadySaid := o.publishedFindings(ctx)

	// One signature for the whole review, used by the summary AND by every inline
	// comment: an inline comment is read on its own in the Files tab, with no sight
	// of the review it belongs to, so an unsigned one is an unattributed assertion
	// sitting on somebody's code.
	signature := review.Signature(o.cfg.Review.Signature, review.SignatureFacts{
		Agents:  agents,
		Run:     o.logs.RunID(),
		Version: review.Version(),
		Config:  configBaseName(o.source.Config),
		Verdict: string(d.Outcome),
	})
	body := review.RenderBody(review.BodyInput{
		Config:    configBaseName(o.source.Config),
		Target:    describeTarget(o.cfg.Target),
		Decision:  d,
		Issues:    rec.Issues,
		Advisory:  rec.Advisory,
		Panel:     agents,
		Signature: signature,
		// Carried by the identity marker the body ends each finding with, which is how
		// the next review of this pull request recognizes what this one already said --
		// including the findings that never anchor to a line and live in the body alone.
		RunID: o.logs.RunID(),
		// And WHICH COMMIT it was said about, so the next review can tell an omission
		// that still describes the code from one whose code has been pushed over since.
		ReviewedHead: sum.ReviewedHead,
		// Findings this pull request already carries. The body states how many it left
		// out rather than dropping them silently -- the count is what tells a reader
		// that the short list is a delta, not a clean bill of health.
		AlreadyPublished: alreadySaid,
	})
	// The PUBLISHED bytes, computed once and used for both the file and the post.
	//
	// This used to write agent.RedactSecrets(body) to disk and post the raw body,
	// so a credential a prompt-injected reviewer had quoted into a finding was
	// masked in the 0600 log directory and published verbatim on the pull request.
	// It also falsified the control the whole posting design rests on: an operator
	// reads review-body.md, sees [REDACTED], and publishes believing they checked
	// the bytes that go out. Caught by the panel reviewing this branch.
	//
	// Redaction is what every other artifact already gets; the terminal escaping
	// comes with it because logstore applies both, and passing the same string
	// through keeps the two copies identical rather than merely similar. Both
	// transforms are idempotent, so logstore re-applying them changes nothing.
	published := publishedText(body)
	path, err := o.logs.ReviewBody(published)
	if err != nil {
		// A warning here used to swallow the publish as well: the early return skipped
		// postReview, so a run given -post exited 0 having posted nothing, and an
		// approval was reported as delivered when it never left the machine.
		//
		// It fails rather than posting the bytes it still holds, because the file is
		// half of what posting means here -- it is what the operator inspects, what
		// `-post-run` replays, and the only local record of what went out. Publishing
		// under the operator's identity with no such record is the wrong half to keep.
		//
		// Only when a publication was actually DUE. Under -post-if-approved on a
		// verdict the gate will withhold, nothing was ever going to be posted, so
		// failing the run here would trade the verdict's own exit code (4 or 5) for a
		// generic 1 over a submission that was not going to happen -- and the message
		// would name a flag the operator did not pass.
		if o.publishesVerdict(string(d.Outcome)) {
			return fmt.Errorf("%s was given but the review body could not be written: %w -- nothing was posted", o.postFlagName(), err)
		}
		o.logf("WARNING: failed to write the review body: %v", err)
		// postReview is not reached from here, so the reason it would have recorded is
		// recorded here instead; otherwise the scoreboard's posted row would fall back
		// to a bare NOT PUBLISHED on exactly the runs that have the most to explain.
		sum.ReviewPostSkipped = o.withheldReason(string(d.Outcome))
		return nil
	}
	sum.ReviewBody = path
	o.logf("review body: %s", path)
	// Recorded before any posting, so `-post-run` can publish exactly this review
	// later without re-running the panel -- and so an operator who reads the file
	// first is reading the bytes that will actually go out.
	for _, c := range inlineComments(rec, o.material, signature, o.logs.RunID(), sum.ReviewedHead, alreadySaid) {
		sum.ReviewInline = append(sum.ReviewInline, model.ReviewAnchor{Path: c.Path, Line: c.Line, Body: c.Body})
	}
	return o.postReview(ctx, sum, published)
}

// publishedText is the ONE transform between text an agent wrote and text that
// leaves fixpoint -- to a file, to a terminal, or onto a pull request.
//
// It exists as a function because the review has TWO channels out: the summary
// body and the inline comments. When only the body went through this pair, a
// credential a prompt-injected reviewer had quoted into a finding was masked in
// review-body.md and published verbatim in that finding's line comment -- the
// operator read [REDACTED] and approved the post, and the leak went out beside it.
// Naming the transform is what keeps the two channels from drifting again.
//
// forge.SanitizeText and forge.CodeSpan already redact agent text, before they
// escape it, so an escape cannot split a secret past a rule. This pass can still
// change what they rendered -- an escape can grow a value past a rule's minimum,
// and a mask can run on over a code span's closing backtick -- and that is safe
// only because they escape the INSIDE of a span like prose: however the spans
// pair once masked, nothing an agent wrote is live.
//
// Both transforms are idempotent, so logstore re-applying them changes nothing.
func publishedText(s string) string {
	return agent.EscapeTerminalBlock(agent.RedactSecrets(s))
}

// describeTarget names what was reviewed in one phrase, for the review's footer.
func describeTarget(t config.Target) string {
	if t.Mode == config.ModePR && t.PR > 0 {
		return fmt.Sprintf("pull request #%d", t.PR)
	}
	if t.Mode == config.ModeGitDiff && t.BaseRef != "" {
		return "the changes since " + t.BaseRef
	}
	return string(t.Mode)
}

// configBaseName is the config's bare name, as `fixpoint --list` shows it.
func configBaseName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// readForgeChecks asks the forge what its own checks say about the reviewed head,
// and records the answer for the verdict and the review body.
//
// Reading the forge rather than RUNNING the project's checks is the whole point.
// A review run reviews code somebody else wrote: `make test` on a pull request
// executes that pull request's Makefile, which is arbitrary code on this host with
// this operator's credentials. The forge already ran those checks in its own
// sandbox and will tell us the answer for free.
//
// pr mode only, because that is where a pull request exists to ask about. It is
// also entirely best-effort: no gh/glab installed, no remote, a private repo the
// token cannot see, a head that moved out from under the read -- every one of those
// leaves CI unknown, which never blocks a verdict but is stated in its reasons, so
// an approval never silently rests on a check nobody ran, nor on one that ran on a
// commit nobody read.
//
// sum.ReviewedHead is what the answer must be about: recordReviewedHead pinned it
// just above, and the provider refuses rather than reporting the checks of whatever
// the pull request proposes now. The summary is passed rather than the SHA so that
// binding lives inside the function a test can drive, not at the call site.
func (o *Orchestrator) readForgeChecks(ctx context.Context, sum *model.RunSummary) {
	if o.cfg.Target.Mode != config.ModePR || o.cfg.Target.PR <= 0 {
		return
	}
	p := checkerFor(ctx, o.cfg.Target.Path)
	if p == nil {
		o.logf("no GitHub or GitLab remote recognized; the verdict will carry no CI evidence")
		return
	}
	checks, err := p.Checks(ctx, o.cfg.Target.Path, o.cfg.Target.PR, sum.ReviewedHead)
	if err != nil {
		o.logf("WARNING: could not read %s checks (%v); the verdict will carry no CI evidence", p.Kind(), err)
		return
	}
	o.ci = review.CI{Known: checks.Known, Failing: checks.Failing, Pending: checks.Pending}
	switch {
	case len(checks.Failing) > 0:
		o.logf("%s checks: FAILING (%s)", p.Kind(), strings.Join(checks.Failing, ", "))
	case len(checks.Pending) > 0:
		o.logf("%s checks: none failing, %d still running (%s)", p.Kind(), len(checks.Pending), strings.Join(checks.Pending, ", "))
	default:
		o.logf("%s checks: all passing", p.Kind())
	}
}

// runRefutation asks every reviewer on the panel to take a position on the MERGED
// finding set, and drops what they unanimously refute.
//
// It exists because agreement cannot sort signal from noise in this panel.
// Measured across 19 runs: under 4% of findings were reported by more than one
// reviewer, and 0 of 25 findings the coder rejected as false positives were among
// them -- so an intersection would filter none of the noise while discarding 237
// of 248 confirmed defects. What is left is to judge each finding on its own
// evidence, which is a better test than counting votes anyway.
//
// Every reviewer sees the same canonical set and nothing about who reported what.
// Attribution would hand a reviewer a reason that is not evidence: "this came from
// the model I have disagreed with twice today" is not a fact about the code.
func (o *Orchestrator) runRefutation(ctx context.Context, rec *model.RoundRecord, material string) {
	if o.cfg.Review.Refute == "" || len(rec.Issues) == 0 || ctx.Err() != nil {
		return
	}
	panel := panelAgents(rec.Assignments)
	if len(panel) == 0 {
		return
	}
	// Only what the gate protects. Everything below the floor goes straight to the
	// judge, which may already drop it alone -- a second opinion there buys nothing
	// it can act on. See ReviewPolicy.RefuteAt for the measurement.
	floor := o.cfg.Review.RefuteFloor()
	subject := issuesAtOrAbove(rec.Issues, floor)
	if len(subject) == 0 {
		o.logf("refutation: skipped -- none of the %d finding(s) is %s or above", len(rec.Issues), floor)
		return
	}
	o.phasef("REFUTE  %d reviewer(s) judging %d of %d finding(s) at %s or above",
		len(panel), len(subject), len(rec.Issues), floor)

	type reply struct {
		agent     string
		answered  bool
		positions []model.RefutePosition
		step      *model.StepStat
	}
	replies := make([]reply, len(panel))
	var wg sync.WaitGroup
	for i, name := range panel {
		wg.Add(1)
		// i and name are passed in rather than captured, matching review() and Ping().
		// Per-iteration loop variables would make this correct today, but the slot a
		// goroutine writes decides which agent's positions land in which reply -- and
		// applyRefutations counts one vote per distinct agent -- so the binding is
		// fixed at spawn time instead of resting on what a later edit to the loop body
		// does to i or name.
		go func(i int, name string) {
			defer wg.Done()
			positions, answered, step := o.refuteWith(ctx, name, rec.Round, subject, material)
			replies[i] = reply{agent: name, answered: answered, positions: positions, step: step}
		}(i, name)
	}
	wg.Wait()
	// Collected AFTER the join, into rec in panel order. Appending from inside the
	// goroutines raced -- two refuters could write the same slice index and one
	// step would vanish, taking that reviewer's tokens out of the run's reported
	// cost. This mirrors review(), which already collects into an indexed slice for
	// the same reason; doing it here also makes the step order deterministic
	// instead of dependent on which refuter finished first.
	for _, r := range replies {
		if r.step != nil {
			rec.Steps = append(rec.Steps, *r.step)
		}
	}

	// An interrupt during the fan-out is not a verdict. A killed refuter answers
	// nothing, so aggregating whoever is left reads a PARTIAL panel as the round's
	// judgment: the survivors' positions are counted, and a finding they refuted
	// comes out Contested with their names in ContestedBy -- a recorded doubt from a
	// round most of the panel never finished, which is then persisted and can be
	// published. applyRefutations' responded == panel rule already stops a shrunken
	// electorate from DELETING anything, but it reads a killed reviewer and one that
	// failed on its own as the same fact, and they are not: nobody stopped the second
	// one. Fail closed in the same shape as runJudge -- a round the operator
	// interrupted records no judgment at all, and an operator's Ctrl-C can never
	// be part of what happens to a finding.
	if ctx.Err() != nil {
		o.logf("refutation: interrupted before it could run; every finding stands")
		o.endPhasef("REFUTE  interrupted; every finding stands")
		return
	}

	// Keyed by issue AND by the agent that spoke, at most one position each.
	//
	// A flat list let one reviewer forge unanimity: counting position RECORDS rather
	// than distinct agents meant a single prompt-injected refuter emitting four
	// duplicate refutes for one finding satisfied "every responder refuted it" while
	// the other three never mentioned it -- deleting a genuine high before the
	// verdict ever saw it, which on a malicious pull request turns CHANGES_REQUESTED
	// into APPROVE. Identity is the fix: a reviewer gets one vote per finding no
	// matter how many times it says the same thing.
	// Keyed on what the refuters were SHOWN, not on every finding in the round: a
	// position on an id that was below the floor is a position on something this
	// reviewer never read, and counting it would let the round act on a finding it
	// deliberately did not ask about.
	known := make(map[string]bool, len(subject))
	for _, it := range subject {
		known[it.ID] = true
	}
	byIssue := map[string]map[string]model.RefutePosition{}
	responded := 0
	// "This reviewer answered" and "this reviewer listed positions" are separate
	// facts, and conflating them was the second way to forge unanimity: an agent
	// whose reply parsed but omitted the positions key (or set it to null) left a
	// nil slice, was skipped here, and never counted toward `responded`. Three
	// reviewers answering `{}` plus one refuter made responded == 1 and unanimity
	// trivial. An answer with nothing in it is still an answer: it counts as a
	// responder and casts no vote, which is what makes the count safe.
	for _, r := range replies {
		if !r.answered {
			continue
		}
		responded++
		for _, p := range r.positions {
			switch {
			case !known[p.Issue]:
				// An id nobody was shown. It cannot affect a finding that exists, but a
				// reviewer inventing them is worth saying out loud.
				o.logf("WARNING: refute: %s took a position on %q, which was not in the set it was shown; ignored", r.agent, p.Issue)
				continue
			case byIssue[p.Issue] != nil && byIssue[p.Issue][r.agent] != model.RefutePosition{}:
				o.logf("WARNING: refute: %s gave more than one position on %s; only the first counts", r.agent, p.Issue)
				continue
			}
			if byIssue[p.Issue] == nil {
				byIssue[p.Issue] = map[string]model.RefutePosition{}
			}
			byIssue[p.Issue][r.agent] = p
		}
	}
	if responded == 0 {
		// Nobody judged anything. Dropping findings on the strength of an empty round
		// would be the worst possible reading of silence.
		o.logf("refutation: no reviewer returned a usable position; every finding stands")
		o.endPhasef("REFUTE  no usable position returned; every finding stands")
		return
	}
	dropped, contested := applyRefutations(rec, byIssue, responded, len(panel), o.logf)
	o.endPhasef("REFUTE  %d of %d responder(s), %d dropped, %d contested", responded, len(panel), dropped, contested)
}

// guidance is the mode line every prompt opens with, document-aware: a directory
// target narrowed to one file is reviewed as a document shown in full, and telling
// the panel the material is "an index, not the content" would send it exploring a
// repository that is not the subject.
func (o *Orchestrator) guidance() string {
	if o.cfg.Target.Document != "" {
		return prompt.DocumentGuidance
	}
	return prompt.ModeGuidance(o.cfg.Target.Mode)
}

// maxRounds is the ceiling the round banner shows. A review-only run ends after
// one round BY DESIGN -- it produces a verdict and nothing follows -- so showing
// loop.max_iterations there promised rounds that cannot happen: review-code
// inherits 5 from defaults and printed "round 1/5" for a run that always has one.
// Caught by the operator on review-design's first real run.
func (o *Orchestrator) maxRounds() int {
	if o.cfg.Loop.ReviewOnly {
		return 1
	}
	return o.cfg.Loop.MaxIterations
}

// issuesAtOrAbove selects the findings a refutation round is asked about: those
// at or worse than the floor, in the order they were merged.
//
// Undecided only. A finding the coder already fixed or rejected in an earlier
// round is not a claim anyone still needs a position on, and asking would spend a
// reviewer's pass on settled work.
func issuesAtOrAbove(issues []model.Issue, floor string) []model.Issue {
	rank := model.SeverityRank(floor)
	out := make([]model.Issue, 0, len(issues))
	for _, it := range issues {
		switch it.StatusOrDefault() {
		case model.VerdictFixed, model.VerdictRejected:
			continue
		}
		if model.SeverityRank(it.Severity) <= rank {
			out = append(out, it)
		}
	}
	return out
}

// panelAgents lists the distinct non-advisory agents a round assigned, in a
// stable order.
func panelAgents(assignments []model.Assignment) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(assignments))
	for _, a := range assignments {
		if a.Advisory || seen[a.Agent] {
			continue
		}
		seen[a.Agent] = true
		out = append(out, a.Agent)
	}
	sort.Strings(out)
	return out
}

// refuteWith runs one reviewer's refutation pass. The second return says whether
// this reviewer ANSWERED -- which is not the same as whether it took any position,
// and the caller needs both separately to count unanimity safely. A failed refuter
// is not a round failure: it simply does not get a vote. Nor does its silence help
// anyone delete a finding -- unanimity is measured over the whole assigned panel,
// so a reviewer that never answered counts as one that did not refute.
func (o *Orchestrator) refuteWith(ctx context.Context, agentName string, round int, subject []model.Issue, material string) ([]model.RefutePosition, bool, *model.StepStat) {
	label := "refute: " + agentName
	d := prompt.RefuteData{
		Mode:           o.cfg.Target.Mode,
		Path:           o.cfg.Target.Path,
		Round:          round,
		ModeGuidance:   o.guidance(),
		Target:         material,
		Canonical:      prompt.FormatCanonical(subject),
		Task:           prompt.FormatTask(o.cfg.Target.Task, o.task),
		OutputContract: prompt.RefuteContract,
	}
	d.Prelude = prompt.FormatPrelude(prompt.ReviewData{
		Mode: d.Mode, Path: d.Path, Round: d.Round, ModeGuidance: d.ModeGuidance, Target: d.Target,
	})
	tmpl, ok := o.templates[o.cfg.Review.Refute]
	if !ok || tmpl == nil {
		o.logf("WARNING: %s: refute prompt %q was never loaded; this reviewer casts no position", label, o.cfg.Review.Refute)
		return nil, false, nil
	}
	text, err := prompt.Render(tmpl, d)
	if err != nil {
		o.logf("WARNING: %s: render failed (%v); this reviewer casts no position", label, err)
		return nil, false, nil
	}
	res := o.runAgent(ctx, label, "refute", agentName, o.cfg.Review.Refute, round, text)
	var out model.RefuteOutput
	parseErr := res.Err
	if parseErr == nil {
		parseErr = agent.ExtractJSON(res.Stdout, "review", &out)
	}
	step := stepStat("refute", agentName, o.cfg.Review.Refute, len(text), res, parseErr != nil)
	// Persisted like a review step. The product of this round is JUDGMENT WITH
	// EVIDENCE, and without the artifact none of it survives: a refuter that is
	// outvoted leaves no trace of what it argued, and "who refuted what, on what
	// grounds" cannot be answered even from a run you have in front of you. That
	// was true of the first three runs and made the round impossible to evaluate.
	o.logStep("refute", agentName, o.cfg.Review.Refute, round, parseErr == nil, out,
		logstore.RenderRefuteMD(agentName, round, out.Positions, parseErr), res, "")
	if parseErr != nil {
		o.logf("WARNING: %s failed (%v); this reviewer casts no position", label, parseErr)
		return nil, false, &step
	}
	valid := make([]model.RefutePosition, 0, len(out.Positions))
	for _, p := range out.Positions {
		if !model.ValidPosition(p.Position) {
			o.logf("WARNING: %s returned an unknown position %q on %s; ignored", label, p.Position, p.Issue)
			continue
		}
		p.Position = strings.ToLower(strings.TrimSpace(p.Position))
		// A refutation with no evidence is not a refutation. Only this position
		// DELETES a finding, and the contract, the prompt and RefutePosition's own
		// doc all say the deletion has to be grounded in code -- but nothing checked
		// it, so a bare {"issue":"i1","position":"refute"} counted toward unanimity
		// and could drop a high finding, then leave the record asserting "refuted by
		// every reviewer that judged it: " with nothing after the colon. Dropped
		// here rather than in the aggregation so the reviewer still counts as a
		// responder and casts no vote on this id, which fails closed: the finding is
		// kept and marked contested instead of deleted.
		if p.Position == model.PositionRefute && strings.TrimSpace(p.Evidence) == "" {
			o.logf("WARNING: %s refuted %s with no evidence; ignored -- a refutation must say what in the code disproves it", label, p.Issue)
			continue
		}
		valid = append(valid, p)
	}
	o.logf("%s done (%d position(s), %s)", label, len(valid), res.Duration.Round(time.Second))
	return valid, true, &step
}

// applyRefutations drops the findings every responder refuted, and marks the rest.
//
// UNANIMOUS, not majority. A refutation deletes a finding from the review and
// nothing downstream will look for it again, while a wrongly-kept finding costs a
// human one paragraph. With that asymmetry the bar for deletion belongs at the top:
// one reviewer still standing behind a defect is enough to keep it.
//
// Unanimity is measured over the whole ASSIGNED PANEL -- not over the positions
// that happen to have arrived for one finding, and not over the reviewers that
// merely responded. Both narrower readings let one reviewer delete a finding on its
// own word, and the difference is the whole safety property.
//
// Counting `refuted == len(positions)` made a single refuter enough whenever the
// others simply omitted that id, which is the likely failure: the contract asks for
// a position on every finding and nothing enforces coverage, so a refuter working
// through thirty of them truncates.
//
// Counting against the RESPONDERS left the same hole one step out, because a
// refuter that fails its contract is not counted as a responder at all. Three of a
// four-agent panel timing out or returning unparseable output alongside one that
// refutes made responded == 1, and unanimity trivial again -- and a pull request is
// input the panel reads, so an injection that breaks one model's output format
// while another refutes a security finding is a way to arrange exactly that. The
// finding is then rejected, the judge skips it, and the run can approve. An
// electorate an attacker can shrink is not an electorate: a reviewer that never
// answered is a reviewer that did not refute, and it keeps the finding.
//
// Issues nobody took a position on are untouched, for the same reason. panel is the
// number of reviewers the round asked, from panelAgents.
func applyRefutations(rec *model.RoundRecord, byIssue map[string]map[string]model.RefutePosition, responded, panel int, logf func(string, ...any)) (dropped, contested int) {
	for i := range rec.Issues {
		it := &rec.Issues[i]
		positions := byIssue[it.ID]
		if len(positions) == 0 {
			continue
		}
		refuted, maintained, unsure := 0, 0, 0
		var evidence string
		// Who doubted it, not just how many: the judge gate downstream must be able to
		// tell a second agent's refutation from the judge's own.
		var refuters []string
		// In agent order, not map order: the evidence a dropped finding records is
		// persisted, and which refuter's words it quotes must not depend on a map
		// walk. Two refuters produced a different VerdictDetail on every run.
		names := make([]string, 0, len(positions))
		for name := range positions {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			p := positions[name]
			switch p.Position {
			case model.PositionRefute:
				refuted++
				refuters = append(refuters, name)
				if evidence == "" {
					evidence = p.Evidence
				}
			case model.PositionMaintain:
				maintained++
			case model.PositionUnsure:
				unsure++
				// Deliberately not collected: see the all-unsure branch below.
			}
		}
		switch {
		case refuted == responded && len(positions) == responded && responded == panel:
			it.Status = model.VerdictRejected
			it.Verdict = model.VerdictRejected
			it.VerdictDetail = "refuted by every reviewer on the panel: " + evidence
			dropped++
			logf("refutation: %s dropped -- all %d reviewer(s) on the panel refuted it", it.ID, panel)
		case refuted == len(positions) && len(positions) == responded && responded < panel:
			// Every reviewer that answered refuted it, but some never answered. Their
			// silence is not a refutation, and treating it as one would hand a single
			// refuter the deletion whenever the rest of the panel fails -- which is
			// something the code under review can influence. Kept and flagged.
			it.Contested = true
			it.ContestedBy = refuters
			contested++
			logf("refutation: %s refuted by all %d reviewer(s) that answered, but %d of %d never answered -- kept",
				it.ID, refuted, panel-responded, panel)
		case refuted == len(positions) && len(positions) < responded:
			// Everyone who spoke about this finding refuted it, but not everyone spoke.
			// Silence is not agreement: the reviewers that omitted the id may never have
			// looked at it. Kept and flagged rather than deleted on a partial count.
			it.Contested = true
			it.ContestedBy = refuters
			contested++
			logf("refutation: %s refuted by %d of %d responding reviewer(s), the rest did not say -- kept",
				it.ID, refuted, responded)
		case refuted > 0:
			// Kept, but the disagreement is recorded: a reader deciding what to do about
			// this finding should know somebody who looked did not believe it.
			it.Contested = true
			it.ContestedBy = refuters
			contested++
			logf("refutation: %s contested (%d refute, %d maintain, %d unsure) -- kept", it.ID, refuted, maintained, unsure)
		case unsure == len(positions):
			// Marked for the reader, but NOT recorded as doubt the judge may build on.
			//
			// ContestedBy is what authorizes a judge to drop a merge-blocking finding, and
			// the documented rule is that removing a blocker takes a second agent's
			// EVIDENCE -- refuteWith requires it for a refutation and deliberately does not
			// for an unsure, whose whole meaning is "I could not decide". Letting that
			// satisfy the gate would make the strongest control here reachable by the
			// weakest possible statement: an agent with nothing to say could unlock the
			// deletion of the finding that blocks the merge.
			it.Contested = true
			contested++
			logf("refutation: %s uncertain -- no reviewer could decide it from the evidence; recorded for the reader, not as grounds to drop it", it.ID)
		}
	}
	return dropped, contested
}

// runJudge is the last filter before a review is published: one read-only agent
// sees what survived refutation and decides which findings are worth a human's
// attention.
//
// It is a separate role from the coder, deliberately. The coder already makes this
// judgment in a fix run -- fix.md asks it to reject what is correct but not worth
// fixing -- but the coder is can_edit, and a review- config's whole promise is that
// it never invokes anything that can modify the target. Same judgment, different
// hands.
//
// It became necessary rather than nice-to-have when the verdict gained a hard
// severity gate: if one `high` blocks a merge, something must filter severity
// BEFORE the gate, or the noisiest reviewer decides the outcome. Measured, that
// reviewer is real -- one panel member's highs were rejected half the time.
//
// Fails closed. A judge that dies leaves every finding standing AND prevents an
// approval, because a review whose filter never ran has not been filtered, and
// approving on that basis would be trusting a step that did not happen.
func (o *Orchestrator) runJudge(ctx context.Context, rec *model.RoundRecord, material string) (ran bool) {
	j := o.cfg.Roles.Judge
	if j.Agent == "" || j.Prompt == "" || len(rec.Issues) == 0 {
		return true // not configured is not a failure; there is nothing to fail closed about
	}
	// A judge that was STOPPED is the opposite: it was configured, it did not run, and
	// saying otherwise here approves a review whose filter never happened. This
	// line read `|| ctx.Err() != nil` above the early return and so reported a
	// killed judge as having filtered -- caught by the panel reviewing this branch.
	if ctx.Err() != nil {
		o.logf("judge: interrupted before it could run; every finding stands and the review cannot approve")
		return false
	}
	open := 0
	for _, it := range rec.Issues {
		if it.StatusOrDefault() != model.VerdictRejected {
			open++
		}
	}
	if open == 0 {
		return true
	}
	o.phasef("JUDGE  %s weighing %d surviving finding(s)", j.Agent, open)

	d := prompt.JudgeData{
		Mode:           o.cfg.Target.Mode,
		Path:           o.cfg.Target.Path,
		Round:          rec.Round,
		ModeGuidance:   o.guidance(),
		Target:         material,
		Canonical:      prompt.FormatCanonical(undecidedIssues(rec)),
		Task:           prompt.FormatTask(o.cfg.Target.Task, o.task),
		OutputContract: prompt.JudgeContract,
	}
	d.Prelude = prompt.FormatPrelude(prompt.ReviewData{
		Mode: d.Mode, Path: d.Path, Round: d.Round, ModeGuidance: d.ModeGuidance, Target: d.Target,
	})
	tmpl, ok := o.templates[j.Prompt]
	if !ok || tmpl == nil {
		// Defensive: New loads this template, so reaching here means a hand-built
		// Orchestrator. Rendering a nil template PANICS, which would take down a run
		// over a filter -- fail the filter closed instead.
		o.logf("WARNING: judge prompt %q was never loaded; every finding stands and the review cannot approve", j.Prompt)
		o.endPhasef("JUDGE  did not run; every finding stands")
		return false
	}
	text, err := prompt.Render(tmpl, d)
	if err != nil {
		o.logf("WARNING: judge: render failed (%v); every finding stands and the review cannot approve", err)
		o.endPhasef("JUDGE  did not run; every finding stands")
		return false
	}
	res := o.runAgent(ctx, "judge: "+j.Agent, "judge", j.Agent, j.Prompt, rec.Round, text)
	var out model.JudgeOutput
	parseErr := res.Err
	if parseErr == nil {
		parseErr = agent.ExtractJSON(res.Stdout, "review", &out)
	}
	rec.Steps = append(rec.Steps, stepStat("judge", j.Agent, j.Prompt, len(text), res, parseErr != nil))
	// Persisted for the same reason as the refutation: a dropped finding's reason
	// reaches the summary, but a KEPT one's does not, and neither does anything
	// about how the judge weighed the rest.
	o.logStep("judge", j.Agent, j.Prompt, rec.Round, parseErr == nil, out,
		logstore.RenderJudgeMD(j.Agent, rec.Round, out.Verdicts, parseErr), res, "")
	if parseErr != nil {
		o.logf("WARNING: judge failed (%v); every finding stands and the review cannot approve", parseErr)
		o.endPhasef("JUDGE  did not finish; every finding stands")
		return false
	}
	kept, dropped := applyJudgment(rec, out.Verdicts, o.cfg.Review.BlockAt, j.Agent, o.logf)
	o.endPhasef("JUDGE  %d kept, %d dropped", kept, dropped)
	return true
}

// undecidedIssues are the findings still standing after refutation -- the only
// ones worth a judge's session.
func undecidedIssues(rec *model.RoundRecord) []model.Issue {
	out := make([]model.Issue, 0, len(rec.Issues))
	for _, it := range rec.Issues {
		if it.StatusOrDefault() != model.VerdictRejected {
			out = append(out, it)
		}
	}
	return out
}

// applyJudgment records the arbiter's decisions.
//
// A finding it does not mention is KEPT. The judge is a filter, and a filter that
// removes what it forgot to consider is not a filter -- it is a leak whose size
// depends on how long the reply was.
//
// A drop with no reason is also kept. The reason is the only thing standing between
// a filter and an unaccountable one, and an empty string cannot be disagreed with.
//
// Above all, ONE judge cannot delete a BLOCKING finding on its own word. The judge
// prompt already forbids dropping a high or critical for cost or unlikelihood --
// only for being wrong -- but a prompt is not a control: this single agent reads the
// same untrusted material the panel read, so a pull request carrying injection text
// aimed at the judge could retract exactly the finding that was about to block it,
// and -post-verdict would then approve it. Code cannot check whether the judge
// PROVED a finding wrong, so it checks the one mechanical fact that a second,
// independent agent produced: the refutation round recorded disagreement about it.
// A blocking finding every responding reviewer stood behind survives the judge, and
// the verdict blocks -- the wrong answer costs a human one paragraph, and the other
// wrong answer is an approval nobody gave. Two agents must now agree to remove a
// blocker, one of them in a round that never sees the judge's reasoning.
//
// INDEPENDENT is the operative word, and a boolean could not carry it. The shipped
// pr configuration makes the same agent both a panel refuter and the judge, so
// injection text could buy both halves of the corroboration from one agent: refute
// the finding in the panel round, drop it in the judging round. The doubt therefore
// has to come from an agent that is not the judge -- which is why the refutation
// round records WHO doubted each finding and not merely that somebody did.
func applyJudgment(rec *model.RoundRecord, verdicts []model.JudgeVerdict, blockAt, judge string, logf func(string, ...any)) (kept, dropped int) {
	if blockAt == "" {
		blockAt = model.DefaultBlockAt
	}
	floor := model.SeverityRank(blockAt)
	decided := map[string]model.JudgeVerdict{}
	// Two verdicts on one finding is not a judgment, it is a contract violation, and
	// whichever one arrived last is not more authoritative than the other. Keeping
	// the finding is the same fail-closed reading applied to an unknown verdict
	// below: a judge that answered "keep and drop" did not decide to drop.
	ambiguous := map[string]bool{}
	for _, v := range verdicts {
		if !model.ValidJudgeVerdict(v.Verdict) {
			logf("WARNING: judge returned an unknown verdict %q on %s; the finding stands", v.Verdict, v.Issue)
			continue
		}
		v.Verdict = strings.ToLower(strings.TrimSpace(v.Verdict))
		if _, seen := decided[v.Issue]; seen {
			if !ambiguous[v.Issue] {
				logf("WARNING: judge returned more than one verdict on %s; one finding gets one answer -- kept", v.Issue)
			}
			ambiguous[v.Issue] = true
			continue
		}
		decided[v.Issue] = v
	}
	for i := range rec.Issues {
		it := &rec.Issues[i]
		v, ok := decided[it.ID]
		if !ok || ambiguous[it.ID] || v.Verdict != model.JudgeDrop || it.StatusOrDefault() == model.VerdictRejected {
			continue
		}
		reason := strings.TrimSpace(v.Reason)
		if reason == "" {
			logf("WARNING: judge dropped %s with no reason; a drop nobody can argue with is not a judgment -- kept", it.ID)
			continue
		}
		if model.SeverityRank(it.Severity) <= floor && !doubtedByOther(*it, judge) {
			// Recorded as contested for the reader: the judge is a reviewer of the panel's
			// work, and its dissent is evidence even when it is not authority. Its own
			// name is NOT added to ContestedBy: that list is what the gate above reads,
			// and writing to it here would let this round's refusal authorize the next
			// round's drop on nothing but the judge's repeated opinion.
			it.Contested = true
			logf("judge: %s is %s and no other reviewer refuted it, so one judge may not drop it alone -- kept and contested (%s)",
				it.ID, model.NormalizeSeverity(it.Severity), firstLineOf(reason))
			continue
		}
		it.Status = model.VerdictRejected
		it.Verdict = model.VerdictRejected
		it.VerdictDetail = "judged not worth reporting: " + v.Reason
		dropped++
		logf("judge: %s dropped -- %s", it.ID, firstLineOf(reason))
	}
	for _, it := range rec.Issues {
		if it.StatusOrDefault() != model.VerdictRejected {
			kept++
		}
	}
	return kept, dropped
}

// doubtedByOther reports whether the refutation round recorded doubt about this
// finding from an agent other than the judge.
//
// A judge that refuted the finding itself corroborates nothing: it is the same
// model, reading the same untrusted material, reachable by the same injection. An
// issue carrying Contested from an older summary with no names recorded also fails
// this test, which is the safe direction -- the finding stands.
func doubtedByOther(it model.Issue, judge string) bool {
	for _, name := range it.ContestedBy {
		if name != judge {
			return true
		}
	}
	return false
}

// fixSubject and fixTitle name a coder session's block. One issue per session is
// the rule (see runFixSessions), so the usual answer is that issue's id and title;
// the plural forms exist only for a config that batches, and for the closing
// round's correction pass.
func fixSubject(active []model.Issue) string {
	switch len(active) {
	case 0:
		return "(nothing)"
	case 1:
		return active[0].ID
	default:
		return fmt.Sprintf("%d issues", len(active))
	}
}

func fixTitle(active []model.Issue) string {
	if len(active) != 1 {
		return ""
	}
	return active[0].Title
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// posterFor is forge.PosterFor behind a variable so a test can observe what would
// be published without a network call. The seam is here rather than in forge
// because what needs asserting is the ORCHESTRATOR's choice of bytes and event,
// not the CLI invocation.
var posterFor = forge.PosterFor

// readerFor is forge.ReaderFor behind a variable, for the same reason.
var readerFor = forge.ReaderFor

// checkerFor is forge.For behind a variable, for the same reason: what needs
// asserting is that readForgeChecks asks about the commit the panel READ rather
// than whatever the pull request proposes now, and that a refusal costs the
// verdict its CI evidence instead of the run.
var checkerFor = forge.For

// postReview publishes the rendered review on the pull request.
//
// Two assertions, because there are two risk levels and collapsing them would
// price the smaller one at the larger one's rate. -post publishes the findings as
// a COMMENT: the review becomes visible and nothing is spent -- no approval given,
// nobody's merge blocked. -post-verdict additionally lets it carry the verdict,
// which either approves somebody's change or formally requests changes on it, and
// that is a social act as much as a technical one.
//
// Both are command-line flags and neither can come from YAML: the first bundle on
// the search path belongs to the target, so a config key here would let reviewed
// code arrange for a review to be posted under the operator's identity.
//
// A failed post is REPORTED, never swallowed. Reads in this package fail soft
// because a missing datum only weakens the evidence; a write that the operator
// asked for and did not get is the opposite -- silence there would tell them the
// review is on the pull request when it is not.
//
// "Reported" means the RUN fails, which is why this returns an error instead of
// only logging one. A log line is not observable to automation: the caller went on
// to record a normal review-only termination, so `fixpoint review-pr -post` exited
// 0 on an expired token, a 5xx or a timeout, and on the head-moved mismatch
// confirmApproval exists to raise -- the case where an approval IS on the pull
// request and a human has to dismiss it. Two exceptions stay warnings: a run with
// no pull request to post to never had anywhere to publish, and an interruption
// already terminates the run non-zero on its own.
func (o *Orchestrator) postReview(ctx context.Context, sum *model.RunSummary, body string) error {
	if !o.cfg.Review.Post {
		sum.ReviewPostSkipped = o.withheldReason("")
		return nil
	}
	// Which of the two flags asked for this, so a refusal names the one the
	// operator actually typed rather than one they did not pass.
	askedBy := o.postFlagName()
	// cmd/fixpoint refuses -replay with a posting flag at startup; this is the same
	// rule for a caller that does not come through it. -post-run refuses the
	// finished replay for the same reason (unreplayable in cmd/fixpoint/postrun.go).
	if o.replay != nil {
		sum.ReviewPostSkipped = "a replayed review is never published"
		return fmt.Errorf("%s was given but this run replays %s: no reviewer read this code, so its verdict is not a review anybody produced", askedBy, o.replayDir())
	}
	if o.cfg.Target.Mode != config.ModePR || o.cfg.Target.PR <= 0 {
		sum.ReviewPostSkipped = askedBy + " was given but this run reviews no pull request"
		o.logf("WARNING: %s was given but this run reviews no pull request; the review is in %s", askedBy, sum.ReviewBody)
		return nil
	}
	if ctx.Err() != nil {
		sum.ReviewPostSkipped = "interrupted before posting"
		o.logf("WARNING: interrupted before posting; the review is in %s", sum.ReviewBody)
		return nil //nolint:nilerr // the round already records an interruption, which exits non-zero on its own
	}
	// The gate, before the forge is resolved and before anything is rendered for
	// it: a run that will not publish must not depend on a remote being recognized
	// to reach that conclusion, or -post-if-approved would fail runs it is supposed
	// to let pass quietly.
	//
	// Fail-closed on a MISSING verdict as well as on an unwanted one. Nothing
	// should reach here without one -- decideVerdict records it before this is
	// called -- but "we could not tell what the review concluded" is not a reason
	// to publish under a flag whose whole content is a condition on that conclusion.
	outcome := ""
	if sum.Verdict != nil {
		outcome = sum.Verdict.Outcome
	}
	if !o.publishesVerdict(outcome) {
		sum.ReviewPostSkipped = o.withheldReason(outcome)
		o.logf("-post-if-approved: the verdict is %s, so nothing was published; the review is in %s", model.VerdictLabel(outcome), sum.ReviewBody)
		return nil
	}
	p := posterFor(ctx, o.cfg.Target.Path)
	if p == nil {
		// A requested publish that did not happen, so it fails the run like any other
		// -- cmd/fixpoint/postrun.go answers the same situation with exit 1. In pr mode
		// this means the forge remote is not the one PosterFor looks at, not that there
		// is no forge: Prepare already reached the pull request to check it out.
		sum.ReviewPostSkipped = "no GitHub or GitLab remote was recognized"
		return fmt.Errorf("%s was given but no GitHub or GitLab remote was recognized; the review is in %s", askedBy, sum.ReviewBody)
	}
	// forge.EventFor, not a switch here: -post-run publishes the same verdicts from
	// a finished run, and two hand-copied mappings of "which verdict approves
	// somebody's pull request" is one edit away from disagreeing.
	//
	// A summary with no verdict posts as a comment. It should not happen -- the
	// verdict is recorded before this is reached -- but the fallback a missing one
	// deserves is the one that spends nothing. (Under -post-if-approved the gate
	// above has already refused that case outright.)
	event := forge.EventFor(outcome, o.cfg.Review.PostVerdict)
	// The anchors RECORDED for this review, not a second computation of them.
	// writeReviewBody already stored them, and recomputing here would let the posted
	// review and the replayable one drift apart over the same run.
	inline := make([]forge.InlineComment, 0, len(sum.ReviewInline))
	for _, a := range sum.ReviewInline {
		inline = append(inline, forge.InlineComment{Path: a.Path, Line: a.Line, Body: a.Body})
	}
	// sum.ReviewedHead binds the review to the commit the panel actually read. The
	// poster refuses when the pull request has moved since -- an author who pushes
	// while a review runs must not collect a verdict about the commit before it.
	url, err := p.PostReview(ctx, o.cfg.Target.Path, o.cfg.Target.PR, sum.ReviewedHead, body, event, inline)
	if forge.AnchorRejection(err) {
		// The forge refused the anchors, not the review. Publishing the summary alone
		// is strictly better than publishing nothing: every finding is in it, they
		// just lose their line links. Any other failure is reported below and NOT
		// retried -- it may have been accepted before it failed.
		o.logf("WARNING: %s rejected the inline comments (%v); posting the summary without them", p.Kind(), err)
		url, err = p.PostReview(ctx, o.cfg.Target.Path, o.cfg.Target.PR, sum.ReviewedHead, body, event, nil)
	}
	// Recorded from the URL, not from the absence of an error. A poster that returns
	// a URL has SUBMITTED the review, and one failure arrives after that succeeded:
	// confirmApproval re-reads the head and reports a mismatch as an error on an
	// approval that is already on the pull request. Leaving ReviewPosted empty there
	// would make the summary -- documented as empty when nothing was posted -- deny a
	// review a human has to go and dismiss, and send a later `-post-run` to publish
	// it a second time.
	if err == nil || url != "" {
		sum.ReviewPosted = string(event)
	}
	if err != nil {
		if sum.ReviewPosted == "" {
			// ATTEMPTED, not withheld. An error with no URL back does not prove the forge
			// holds nothing: a timeout can arrive after the request was accepted, and the
			// GitLab provider posts the body and its inline notes before the approve call
			// that may be what failed -- so the comments can already be on the merge
			// request while this branch runs. Saying NOT PUBLISHED here would be the run
			// asserting something it cannot know.
			sum.ReviewPostAttempted = true
			sum.ReviewPostSkipped = "the submission to " + string(p.Kind()) + " failed and may or may not have been accepted"
		}
		return fmt.Errorf("posting the review to %s failed: %w -- it is written at %s", p.Kind(), err, sum.ReviewBody)
	}
	if url != "" {
		o.logf("review posted to %s as %s: %s", p.Kind(), event, url)
	} else {
		o.logf("review posted to %s as %s", p.Kind(), event)
	}
	// An approval outlives the commit it was given for -- see forge.ApprovalNotice.
	// Said after the post, and only when one happened, because it is about something
	// that is now on the pull request; a run that exits 0 here otherwise reads as
	// "the approval is bound to what was reviewed", which the forge does not promise.
	if notice := forge.ApprovalNotice(p.Kind(), event, o.cfg.Target.PR, sum.ReviewedHead); notice != "" {
		o.logf("WARNING: %s", notice)
	}
	return nil
}

// inlineComments anchors each surviving finding to its line, so a reader meets it
// where the code is rather than in a list at the bottom.
//
// Only findings with a file AND a line: a forge has nowhere to hang the rest, and
// including one without a location fails the whole submission. Decided findings
// are left out for the same reason the body omits them -- they are not work
// anybody has to act on.
//
// The text is the finding's own, already sanitized by the body renderer's rules,
// with the severity leading so a reader skimming the Files tab can tell a blocker
// from a note without opening anything.
func inlineComments(rec *model.RoundRecord, diff, signature, runID, head string, published review.Published) []forge.InlineComment {
	// A forge accepts an anchor only inside the pull request's own diff, and it
	// rejects the WHOLE review when one falls outside -- with a 422 that names
	// nothing. Measured on this project's own pull request: without this filter
	// every anchor was refused, every time, because most findings point at code the
	// change did not touch.
	addressable := forge.AddressableLines(diff)
	out := make([]forge.InlineComment, 0, len(rec.Issues))
	for _, it := range rec.Issues {
		switch it.StatusOrDefault() {
		case model.VerdictFixed, model.VerdictRejected:
			continue
		}
		if it.File == "" || it.Line <= 0 || !addressable[it.File][it.Line] {
			continue
		}
		id := review.FindingID(it)
		if published.Carries(id, it.File) {
			// Already on this pull request from an earlier review of it, AS A STATEMENT
			// ABOUT THIS CODE. Posting it again would start a SECOND thread saying the same
			// thing -- and since the panel is not deterministic, the two would be worded
			// differently enough that a reader could not tell they were one finding. An
			// earlier review of a file that has moved since is not that; see
			// review.Published.
			continue
		}
		out = append(out, forge.InlineComment{
			Path: it.File,
			Line: it.Line,
			// Through publishedText, exactly like the body: an inline comment is the
			// second way agent text reaches the pull request, and a finding about a
			// hardcoded credential quotes that credential on a line the diff contains,
			// which is precisely the case that anchors.
			//
			// The marker carries this finding's identity AND the commit it is being said
			// about, which is how the NEXT review of this pull request knows it has already
			// been said -- and whether it was said about the code that is still there.
			Body: publishedText(review.RenderInline(it, signature) + "\n" + forge.FindingMarker(runID, head, id)),
		})
	}
	return out
}

// readForgeThreads loads the pull request's OPEN review conversations, so a fix
// run can answer the humans who asked for the change rather than making it
// silently.
//
// Unresolved only, and that filter is the point: a resolved thread is a settled
// question, and handing it to a coder invites it to reopen something a person
// already closed.
//
// Best-effort, like every other read: no gh, no permission, a forge without the
// concept -- all leave the list empty, and a fix run then behaves exactly as it
// did before conversations existed.
func (o *Orchestrator) readForgeThreads(ctx context.Context) {
	if o.cfg.Target.Mode != config.ModePR || o.cfg.Target.PR <= 0 || o.cfg.Loop.ReviewOnly {
		return
	}
	r := readerFor(ctx, o.cfg.Target.Path)
	if r == nil {
		return
	}
	// Which conversations are already answered is decided below by "did THIS account
	// post the last word", and that question has no answer without the account. Asked
	// first, and a run that cannot get it reads no conversations at all.
	//
	// The alternative -- let the copyable marker decide on its own -- is what makes a
	// failed lookup exploitable: anybody who can comment on the pull request could
	// append a marker to a maintainer's thread and have it skipped here, unseen by
	// triage and by the coder. Unread is the honest answer to "we do not know who we
	// are", and it is the same best-effort empty list a missing gh already produces.
	me := r.Login(ctx, o.cfg.Target.Path)
	if me == "" {
		o.logf("WARNING: could not determine which account this tool posts under; the pull request's conversations are left unread this run")
		return
	}
	threads, err := r.Threads(ctx, o.cfg.Target.Path, o.cfg.Target.PR)
	if err != nil {
		o.logf("WARNING: could not read the pull request's conversations (%v); the coder will not see them", err)
		return
	}
	// A conversation whose last word is ours is not waiting on anything. Skipping it
	// is what stops a run from answering the same comment again -- and again the run
	// after that -- since a reply does not resolve a thread and every later run reads
	// it as unresolved. The moment a person writes under it, the thread is live again
	// and is read afresh, with the whole exchange including what we said last time.
	//
	// "Ours" needs the login as well as the marker: the marker is copyable, so
	// without the author check anybody who can comment could append one to their own
	// message and drop that conversation out of every run from then on.
	live := make([]forge.Thread, 0, len(threads))
	answered := 0
	for _, t := range threads {
		if t.AnsweredByMachine(me) {
			answered++
			continue
		}
		live = append(live, t)
	}
	o.threads = live
	// Kept for conversations(), which has to mark our own comments and cannot ask
	// the forge again: it renders from o.threads long after this read.
	o.threadsLogin = me
	switch {
	case answered > 0:
		o.logf("%d open conversation(s) on this pull request; %d already carry this tool's answer as the last word and are left alone",
			len(live), answered)
	case len(live) > 0:
		o.logf("%d open conversation(s) on this pull request will be shown to the coder", len(live))
	}
}

// conversations renders the open threads for the coder prompt.
//
// Each comment is marked ours or not here, because this is the layer that can
// prove it -- the marker plus the account this run posts under (forge's
// ThreadComment.Ours). A long thread drops its middle when it is rendered, and
// that flag is what keeps this tool's own answer out of the part that is dropped.
func (o *Orchestrator) conversations() string {
	if len(o.threads) == 0 {
		return ""
	}
	out := make([]prompt.Conversation, 0, len(o.threads))
	for _, t := range o.threads {
		c := prompt.Conversation{ID: t.ID, Path: t.Path, Line: t.Line, Author: t.Author, Body: t.Body}
		c.Comments = promptComments(t, o.threadsLogin)
		out = append(out, c)
	}
	return prompt.FormatConversations(out)
}

// promptComments is one thread's exchange as the renderer takes it, each message
// marked ours or not, where me is the account this run posts under.
//
// Shared with the triage gate on purpose: that gate asks what the rendering
// dropped, and it can only get the same answer the renderer would if it asks over
// the same comments -- the Ours flags are what decide whether anything is dropped
// at all.
func promptComments(t forge.Thread, me string) []prompt.Comment {
	msgs := make([]prompt.Comment, 0, len(t.Comments))
	for _, m := range t.Comments {
		msgs = append(msgs, prompt.Comment{Author: m.Author, Body: m.Body, Ours: m.Ours(me)})
	}
	return msgs
}

// postReplies answers the conversations the coder said its work addressed.
//
// own is the set of threads that commissioned this session's issue -- more than
// one when two comments about the same defect were merged onto it -- and is empty
// for an ordinary panel finding.
//
// Gated on -post, like every other write to a forge: an answer appears under a
// human's comment with the operator's identity on it. Gated on the thread being
// one we actually SHOWED the coder, too -- a reply addressed to an id it invented,
// or to a resolved thread it remembered from somewhere, would post into a
// conversation nobody asked it to touch.
//
// Gated, finally, on the thread still being unanswered, and on a commissioned
// thread being answered by the session that owes it. Every session is a fresh
// agent shown the same list, so without those two rules one human comment
// collects a reply from each of them, all under the operator's name.
//
// Failures are reported per reply and never abort the round: the fix is already
// committed and verified, and losing that over a comment would be the wrong trade.
func (o *Orchestrator) postReplies(ctx context.Context, own map[string]bool, replies []model.FixReply) {
	if len(replies) == 0 || len(o.threads) == 0 {
		return
	}
	if !o.cfg.Review.Post {
		o.logf("%d conversation repl(y|ies) were written but not posted (-post was not given)", len(replies))
		return
	}
	r := readerFor(ctx, o.cfg.Target.Path)
	if r == nil {
		// Said out loud, like answerConversations says its own skip: this was the one
		// path here that discarded a coder's answers with no line at all, so an
		// operator who asked for -post saw nothing happen and nothing explaining it.
		o.logf("WARNING: %d conversation repl(y|ies) were not posted: no GitHub or GitLab remote recognized", len(replies))
		return
	}
	// Signed with the CODER, because that is who is answering. A reply lands in a
	// human's notifications looking exactly like a colleague's, and until now it
	// carried nothing at all to say otherwise -- the one place in this tool where a
	// reader could be misled about who they were talking to. Built once: it is the
	// same run, the same agent, for every thread.
	signature := o.replySignature(o.cfg.Roles.Coder.Agent)
	for _, reply := range replies {
		if !o.threadOpen(reply.Thread) {
			// Covers an invented id, a thread from some other pull request, and one this
			// run has already answered -- a session is shown only the conversations still
			// open, so all three are "not something you were asked about".
			o.logf("WARNING: the coder answered thread %q, which it was not shown as an open conversation; not posted", reply.Thread)
			continue
		}
		if o.commissionedThreads[reply.Thread] && !own[reply.Thread] {
			o.logf("WARNING: conversation %s commissioned a different issue and is answered by that issue's session; this reply is not posted", reply.Thread)
			continue
		}
		// The signature goes AFTER the sanitized agent text and is sanitized
		// separately, exactly as RenderBody places the review's: appending it to text
		// that has not been through the forge funnel yet would let a reply ending in
		// an unclosed HTML comment swallow its own attribution.
		body := publishedText(forge.SanitizeText(reply.Message) + "\n\n" + signature)
		if err := r.Reply(ctx, o.cfg.Target.Path, o.cfg.Target.PR, reply.Thread, body); err != nil {
			// Closed anyway, and that is the point: an error is not proof that nothing
			// reached the forge. gh can time out, be canceled, or lose the response after
			// GitHub has already accepted the comment, and a thread left open is one the
			// NEXT session of this run is shown, answers again, and posts a second machine
			// answer under the operator's name for the same question.
			//
			// The trade is deliberately asymmetric. Closing costs at most one conversation
			// going unanswered for the rest of this run -- if the post really did fail,
			// the next run reads the thread as still unanswered and picks it up, since the
			// answered check is a read of the forge, not of this list. Leaving it open
			// costs a duplicate comment on a person's review, which is public and cannot
			// be taken back.
			o.closeThread(reply.Thread)
			o.logf("ERROR: replying to conversation %s failed: %v; the comment may still have been posted, so nothing further will be posted to it this run",
				reply.Thread, err)
			continue
		}
		o.closeThread(reply.Thread)
		o.logf("replied to conversation %s", reply.Thread)
	}
}

// threadOpen reports whether a conversation is still one this run may answer.
func (o *Orchestrator) threadOpen(id string) bool {
	for _, t := range o.threads {
		if t.ID == id {
			return true
		}
	}
	return false
}

// closeThread takes an answered conversation out of the open list, so no later
// session is shown it and none can post to it a second time.
func (o *Orchestrator) closeThread(id string) {
	for i, t := range o.threads {
		if t.ID == id {
			o.threads = append(o.threads[:i:i], o.threads[i+1:]...)
			return
		}
	}
}

// publishedFindings asks the forge which of this tool's findings are already on
// the pull request.
//
// Empty on every path that cannot answer -- not a pull request, no forge, an
// unreadable login, a failed read -- which fails toward saying something twice
// rather than staying quiet about something new. A duplicate is visible and
// annoying; a finding suppressed because a lookup failed is invisible.
//
// Deliberately NOT gated on Review.Post. The delta belongs to the RENDERED
// review, not to this process: a run without -post still writes review-body.md
// and sum.ReviewInline, and `fixpoint -post-run <dir>` publishes exactly those
// recorded bytes later. Gating on Review.Post made the inspect-then-publish
// workflow -- the one the README tells operators to prefer -- post a second
// thread for every finding the pull request already carried. The read is
// read-only, so the cost of doing it in a run that never publishes is one
// forge query.
func (o *Orchestrator) publishedFindings(ctx context.Context) review.Published {
	if o.cfg.Target.Mode != config.ModePR || o.cfg.Target.PR <= 0 {
		return review.Published{}
	}
	r := readerFor(ctx, o.cfg.Target.Path)
	if r == nil {
		return review.Published{}
	}
	me := r.Login(ctx, o.cfg.Target.Path)
	if me == "" {
		o.logf("WARNING: could not establish which account this run posts as; findings already on this pull request may be posted again")
		return review.Published{}
	}
	// AllThreads, not Threads: a resolved conversation is the strongest form of
	// "already said" there is -- resolving a review comment is how a maintainer
	// says handled, or won't fix. Reading the unresolved ones alone made every
	// finding a human had closed look unreported, and the next review posted it
	// again as new. These threads feed the published set and nothing else; the
	// conversations an agent is shown still come from Threads.
	threads, err := r.AllThreads(ctx, o.cfg.Target.Path, o.cfg.Target.PR)
	if err != nil {
		o.logf("WARNING: could not read what this pull request already carries (%v); findings may be posted again", err)
		return review.Published{}
	}
	// The review SUMMARIES too, because most findings are only ever in one. An
	// anchor has to fall inside the pull request's own diff and most findings do
	// not, so they are published in the body -- as is every finding of a review
	// whose anchors the forge refused. Threads alone recognized the anchored
	// minority.
	//
	// A failed read here is a warning and not a return: the conversations were read,
	// and recognizing the findings they carry is strictly better than recognizing
	// none. Like every other failure on this path it errs toward repeating a
	// finding, never toward withholding one.
	reviews, err := r.Reviews(ctx, o.cfg.Target.Path, o.cfg.Target.PR)
	if err != nil {
		o.logf("WARNING: could not read this pull request's earlier reviews (%v); findings that carry no line may be posted again", err)
	}
	published := review.Published{At: forge.PublishedFindings(threads, reviews, me)}
	if published.Len() > 0 {
		published.Moved = o.movedSincePublished(ctx, published.At)
		o.logf("%d finding(s) are already on this pull request from an earlier review; the ones whose code has not moved since will not be repeated", published.Len())
	}
	return published
}

// movedSincePublished asks, for every commit an earlier review published a finding
// about, which paths have changed between it and the commit under review. It is
// what turns "this was said once" into "this is still a statement about the code a
// reader is looking at" -- see review.Published, which does the weighing.
//
// Best-effort per commit, and the failure direction is the one the whole path uses.
// A head that cannot be diffed -- force-pushed away, never fetched, git unavailable
// -- is left out of the map, and everything published against it is published
// again rather than withheld on a claim nothing can check.
func (o *Orchestrator) movedSincePublished(ctx context.Context, at map[string][]string) map[string]map[string]bool {
	moved := make(map[string]map[string]bool, len(at))
	for _, heads := range at {
		for _, head := range heads {
			if _, done := moved[head]; done {
				continue
			}
			if !looksLikeCommit(head) {
				// Not spelled like a commit, so it is not asked about. An empty one especially:
				// ChangedSince reads "" as an unborn branch and answers "nothing moved", which is
				// the claim this whole binding exists to stop being made on nothing.
				continue
			}
			changed, err := o.collector.ChangedSince(ctx, head)
			if err != nil {
				o.logf("WARNING: could not tell what has changed since %s, a commit an earlier review was published against (%v); the findings it carried may be posted again", head, err)
				continue
			}
			moved[head] = changed
		}
	}
	return moved
}

// looksLikeCommit reports whether a string read back out of a marker is spelled
// like a git object id: hex digits and nothing else.
//
// It is there because that string reaches a git argument list, ahead of the
// revisions in `git diff`, and git has options a value beginning with a dash could
// impersonate -- `--output=<file>` writes one. Only comments from the account this
// tool posts under are read at all, so this is a second lock on a door that is
// already shut, and it costs one pass over forty characters.
func looksLikeCommit(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// preflightPing is the agent-reachability check every pipeline runs before it
// spends anything, in one place so a fourth pipeline inherits it instead of
// re-deriving it. runPipeline dispatches create and implement BEFORE run()'s
// own preflight, so each needs its own call -- and implement shipped without
// one (review run 20260813-180828, i5).
//
// A no-op when ping_agents is off; the active set is already narrowed per
// pipeline by activeAgentNames, so an implement run pings its planner and coder
// and never the inert reviewer pool.
func (o *Orchestrator) preflightPing(ctx context.Context) error {
	if !o.cfg.Ping() {
		return nil
	}
	o.phasef("PREFLIGHT  pinging %d agent(s)", len(o.activeAgentNames()))
	if err := o.Ping(ctx); err != nil {
		o.endPhasef("PREFLIGHT  failed")
		return err
	}
	o.endPhasef("PREFLIGHT  every agent responded")
	return nil
}
