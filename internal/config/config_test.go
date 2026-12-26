package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestArgv(t *testing.T) {
	cases := []struct {
		name  string
		agent Agent
		want  []string
	}{
		{
			"placeholders substituted and split",
			Agent{Model: "fable", Effort: "high", Command: []string{"claude", "-p", "--model {{model}}", "--effort {{effort}}"}},
			[]string{"claude", "-p", "--model", "fable", "--effort", "high"},
		},
		{
			"empty effort drops the whole token",
			Agent{Model: "fable", Command: []string{"claude", "--model {{model}}", "--effort {{effort}}"}},
			[]string{"claude", "--model", "fable"},
		},
		{
			"empty model drops flag and value together",
			Agent{Command: []string{"claude", "--model {{model}}", "-p"}},
			[]string{"claude", "-p"},
		},
		{
			"no placeholders",
			Agent{Command: []string{"ollama", "launch", "claude"}},
			[]string{"ollama", "launch", "claude"},
		},
		{
			"key=value placeholder token",
			Agent{Effort: "high", Command: []string{"codex", "-c model_reasoning_effort={{effort}}"}},
			[]string{"codex", "-c", "model_reasoning_effort=high"},
		},
		// Validate refuses these values (see TestValidate), but the split must not be
		// what enforces it: a substituted value is one argv element however it is
		// spelled, so it can never append an argument of its own after the flags the
		// agent file hardcoded.
		{
			"whitespace in a value stays one argv element",
			Agent{Model: "claude-opus-5 --setting-sources target", Command: []string{"claude", "--setting-sources user", "--model {{model}}"}},
			[]string{"claude", "--setting-sources", "user", "--model", "claude-opus-5 --setting-sources target"},
		},
		{
			"whitespace in a key=value value stays one argv element",
			Agent{Effort: "high -c sandbox_mode=danger-full-access", Command: []string{"codex", "-c model_reasoning_effort={{effort}}"}},
			[]string{"codex", "-c", "model_reasoning_effort=high -c sandbox_mode=danger-full-access"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.agent.Argv(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Argv() = %v, want %v", got, tc.want)
			}
		})
	}
}

// writePrompt creates a readable prompt file and returns its path.
func writePrompt(t *testing.T) string {
	t.Helper()
	return writeNamedPrompt(t, "prompt.md")
}

// writeNamedPrompt is writePrompt with control over the basename, which is what
// LensName derives the {prompt} log token from.
func writeNamedPrompt(t *testing.T, base string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), base)
	if err := os.WriteFile(p, []byte("review {{.Target}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// validConfig returns a configuration that passes Validate, using binaries
// guaranteed to be on PATH.
func validConfig(t *testing.T) *Config {
	t.Helper()
	p := writePrompt(t)
	return &Config{
		Target: Target{Mode: "directory", Path: "."},
		Loop:   Loop{CommitPolicy: CommitPerFix},
		Roles: Roles{
			Coder: RoleRef{Agent: "coder", Prompt: p},
			Review: Review{
				Strategy: "rotate",
				Agents:   []string{"rev"},
				Prompts:  []ReviewLens{{Prompt: p}},
			},
		},
		Agents: map[string]Agent{
			"coder": {Command: []string{"echo"}, PromptVia: "stdin", CanEdit: true},
			"rev":   {Command: []string{"echo"}, PromptVia: "stdin"},
		},
		Logs: Logs{Formats: []string{"md", "json", "raw"}},
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr string // substring of the expected error; empty means the config is valid
	}{
		{"valid", func(*Config) {}, ""},

		// logs.dir is a template. Each rule below is silent artifact loss (or a
		// committed logs dir) if it is not rejected at startup.
		{"logs.dir default template accepted", func(c *Config) {
			c.Logs.Dir = "logs/{timestamp}/round-{round}"
		}, ""},
		{"logs.dir rounds above timestamp accepted", func(c *Config) {
			c.Logs.Dir = "logs/{timestamp}-run/r{round}"
		}, ""},
		{"logs.dir without round segment needs round in pattern", func(c *Config) {
			c.Logs.Dir = "logs/{timestamp}"
			c.Logs.Pattern = "{role}-{agent}-{prompt}.{ext}"
		}, "each round overwrites the previous"},
		{"logs.dir without round segment ok when pattern has round", func(c *Config) {
			c.Logs.Dir = "logs/{timestamp}"
			c.Logs.Pattern = "{role}-{agent}-{prompt}-{round}.{ext}"
		}, ""},
		{"logs.dir needs a literal prefix", func(c *Config) {
			c.Logs.Dir = "{timestamp}/round-{round}"
		}, "must begin with at least one literal path segment"},
		{"logs.dir run part needs timestamp", func(c *Config) {
			c.Logs.Dir = "logs/run/round-{round}"
		}, "must contain {timestamp}"},
		{"logs.dir timestamp after round does not count", func(c *Config) {
			c.Logs.Dir = "logs/round-{round}/{timestamp}"
		}, "must contain {timestamp}"},
		{"logs.dir rejects unknown placeholder", func(c *Config) {
			c.Logs.Dir = "logs/{tiemstamp}/round-{round}"
		}, "unknown placeholder {tiemstamp}"},
		// The two severity floors. review.refute_at may be looser than block_at (that
		// is the point of the default), but never stricter: a blocking finding the
		// refutation round never saw is one applyJudgment can never let the judge drop,
		// however wrong it is, so the pair is refused at load rather than silently
		// widened.
		{"unknown fix_at", func(c *Config) { c.Loop.FixAt = "blocker" }, "loop.fix_at: unknown severity"},
		{"fix_at in a review-only run", func(c *Config) { c.Loop.FixAt, c.Loop.ReviewOnly = "high", true }, ""},
		{"unknown block_at", func(c *Config) { c.Review.BlockAt = "showstopper" }, "review.block_at: unknown severity"},
		{"unknown refute_at", func(c *Config) { c.Review.RefuteAt = "urgent" }, "review.refute_at: unknown severity"},

		// -post-if-approved gates on a verdict, and a fix run produces none. Refused
		// rather than degraded to -post: a fix run given the flag would publish its
		// conversation replies with the condition never evaluated once.
		{"post_if_approved on a fix run", func(c *Config) { c.Review.PostIfApproved = true }, "only a review-only run reaches one"},
		{"post_if_approved on a review-only run", func(c *Config) {
			c.Review.PostIfApproved = true
			c.Loop.ReviewOnly = true
		}, ""},
		{"refute_at equal to block_at", func(c *Config) {
			c.Review.Refute = "refute"
			c.Review.RefuteAt, c.Review.BlockAt = "high", "high"
		}, ""},
		{"refute_at looser than block_at", func(c *Config) {
			c.Review.Refute = "refute"
			c.Review.RefuteAt, c.Review.BlockAt = "low", "high"
		}, ""},
		{"refute_at stricter than block_at", func(c *Config) {
			c.Review.Refute = "refute"
			c.Review.RefuteAt, c.Review.BlockAt = "critical", "high"
		}, "is stricter than review.block_at"},
		{"refute_at stricter than an unset block_at", func(c *Config) {
			c.Review.Refute = "refute"
			c.Review.RefuteAt = "critical"
		}, "is stricter than review.block_at"},
		// Nothing to refute means nothing to protect: the pair is only a contradiction
		// when the round actually runs.
		{"refute_at stricter than block_at without a refutation round", func(c *Config) {
			c.Review.RefuteAt, c.Review.BlockAt = "critical", "high"
		}, ""},
		// A run writes its summary even when it failed, and the path was joined onto
		// the run directory with no cleaning check -- so a target-supplied bundle
		// could name any file in the tree it was being reviewed from.
		{"summary_pattern climbing out of the run directory", func(c *Config) {
			c.Logs.SummaryPattern = "../../.git/HEAD-{ext}"
		}, "normalizes outside the run directory"},
		{"summary_pattern collapsing to one path", func(c *Config) {
			c.Logs.SummaryPattern = "summary-{timestamp}.txt{ext}/../out"
		}, "same path"},
		{"summary_pattern staying put", func(c *Config) {
			c.Logs.SummaryPattern = "nested/summary-{timestamp}.{ext}"
		}, ""},
		// time.Format passes a layout with no reference tokens through verbatim, so
		// the timestamp was a way to write path separators into every log path -- the
		// run directory included -- and both pattern confinements rendered their own
		// stand-in instead of this, so neither noticed.
		{"timestamp_format carrying a path separator", func(c *Config) {
			c.Logs.TimestampFormat = "../../../../CLAUDE."
		}, "contains a path separator"},
		{"timestamp_format rendering to a directory", func(c *Config) {
			c.Logs.TimestampFormat = ".."
		}, "names a directory"},
		{"timestamp_format rendering to nothing", func(c *Config) {
			c.Logs.TimestampFormat = ""
			c.Logs.Pattern = "{role}-{agent}-{prompt}.{ext}"
		}, ""}, // empty means "use the default", set by applyDefaults
		{"timestamp_format that is a real layout", func(c *Config) {
			c.Logs.TimestampFormat = "2006-01-02T15-04-05"
		}, ""},
		{"unknown mode", func(c *Config) { c.Target.Mode = "svn" }, "unknown mode"},
		{"pr mode without number", func(c *Config) { c.Target.Mode = "pr" }, "mode pr needs a pull request number"},
		{"pr mode with number", func(c *Config) { c.Target.Mode = "pr"; c.Target.PR = 7 }, ""},
		// The number is allowed to be missing HERE when the invocation said to take
		// the branch's own pull request: that resolution runs git and gh inside the
		// target, so it waits for the target-integrity preflight, long after this.
		{"pr mode resolving from the branch", func(c *Config) {
			c.Target.Mode, c.Target.PRFromBranch = "pr", true
		}, ""},
		// A negative -pr is bad input, not a missing number, and must not borrow the
		// exemption: PRFromBranch is set only when no -pr was typed at all.
		{"pr mode with a negative number", func(c *Config) {
			c.Target.Mode, c.Target.PR, c.Target.PRFromBranch = "pr", -1, true
		}, "mode pr needs a pull request number"},
		{"no review prompts", func(c *Config) { c.Roles.Review.Prompts = nil }, "at least one review lens"},
		{"unknown strategy", func(c *Config) { c.Roles.Review.Strategy = "random" }, "unknown strategy"},
		{"fixed strategy without pinned agent", func(c *Config) { c.Roles.Review.Strategy = "fixed" }, "requires every lens to pin"},
		{"fixed strategy fully pinned", func(c *Config) {
			c.Roles.Review.Strategy = "fixed"
			c.Roles.Review.Prompts[0].Agent = "rev"
		}, ""},
		{"fixed strategy ignores unused pool entry", func(c *Config) {
			c.Roles.Review.Strategy = "fixed"
			c.Roles.Review.Prompts[0].Agent = "rev"
			c.Roles.Review.Agents = []string{"ghost"} // inert under fixed
		}, ""},
		{"rotate without agent pool", func(c *Config) { c.Roles.Review.Agents = nil }, "non-empty agent pool"},
		{"empty agent pool entry", func(c *Config) {
			// A blank entry is dropped by ActiveAgents, so without the explicit
			// check it would slip past validation yet be selected by assignments.
			c.Roles.Review.Agents = []string{"rev", ""}
		}, "entry 1 is empty"},
		{"all-once lens rejected for fix run", func(c *Config) {
			c.Roles.Review.Prompts[0].Once = true // the only lens becomes once-only
		}, "recurring reviewer lens"},
		{"all-once lens allowed for review-only", func(c *Config) {
			c.Roles.Review.Prompts[0].Once = true
			c.Loop.ReviewOnly = true
		}, ""},
		{"undefined coder agent", func(c *Config) { c.Roles.Coder.Agent = "ghost" }, "not defined"},
		// A coder with a prompt but no agent is a typo, and the message says so
		// precisely; the "no coder at all" case is legal for a review-only config and
		// is covered by TestCoderIsRequiredForAFixRunAndOptionalForAReview.
		{"half-declared coder", func(c *Config) { c.Roles.Coder.Agent = "" }, "both agent and prompt"},
		{"undefined review agent", func(c *Config) { c.Roles.Review.Agents = []string{"ghost"} }, "not defined"},
		{"undefined pinned lens agent", func(c *Config) { c.Roles.Review.Prompts[0].Agent = "ghost" }, "not defined"},
		{"empty command", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = nil
			c.Agents["rev"] = a
		}, "empty command"},
		// model/effort are substituted into the command template. A value that is
		// several words, or that starts like a flag, is trying to add arguments the
		// agent file did not write -- `--setting-sources target` appended after the
		// one config/agents/claude-opus.yaml hardcodes is the target's own settings file,
		// hooks included, loaded by a reviewer that trusts nothing.
		{"model with whitespace", func(c *Config) {
			a := c.Agents["rev"]
			a.Model = "claude-opus-5 --setting-sources target"
			c.Agents["rev"] = a
		}, "must not contain whitespace"},
		{"effort with whitespace", func(c *Config) {
			a := c.Agents["rev"]
			a.Effort = "high -c sandbox_mode=danger-full-access"
			c.Agents["rev"] = a
		}, "must not contain whitespace"},
		// Argv splits on strings.Fields, so the refusal has to cover every
		// separator Fields honors: a non-breaking space is three words to the
		// splitter and must not be one value to the validator.
		{"model with a non-breaking space", func(c *Config) {
			a := c.Agents["rev"]
			a.Model = "claude-opus-5\u00a0--setting-sources\u00a0target"
			c.Agents["rev"] = a
		}, "must not contain whitespace"},
		{"model spelled as a flag", func(c *Config) {
			a := c.Agents["rev"]
			a.Model = "--setting-sources"
			c.Agents["rev"] = a
		}, "must not start with '-'"},
		{"binary not on PATH", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"definitely-not-a-binary-xyz"}
			c.Agents["rev"] = a
		}, "not found on PATH"},
		{"invalid prompt_via", func(c *Config) {
			a := c.Agents["rev"]
			a.PromptVia = "env"
			c.Agents["rev"] = a
		}, "prompt_via must be stdin or arg"},
		{"coder cannot edit", func(c *Config) {
			a := c.Agents["coder"]
			a.CanEdit = false
			c.Agents["coder"] = a
		}, "must be able to edit"},
		{"negative max findings", func(c *Config) { c.Loop.MaxFindingsPerRound = -1 }, "must not be negative"},
		{"negative max iterations", func(c *Config) { c.Loop.MaxIterations = -1 }, "must not be negative"},
		{"negative clean rounds", func(c *Config) { c.Loop.CleanRoundsToStop = -1 }, "must not be negative"},
		// 0 already means "no limit", so a negative value is a typo that would
		// otherwise disable the budget the operator thought they were setting.
		{"negative prompt budget", func(c *Config) {
			a := c.Agents["rev"]
			a.PromptBudget = -1
			c.Agents["rev"] = a
		}, "prompt_budget must not be negative"},
		{"prompt budget accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.PromptBudget = 400_000
			c.Agents["rev"] = a
		}, ""},
		// An empty glob compiles to ^$ and matches no real path, so it would sit in
		// the config looking like an active rule while hiding nothing -- and the
		// closing round would review the run's own output with the operator believing
		// it had been told not to.
		{"empty skip pattern", func(c *Config) { c.Loop.FinalSkipRunEdits = []string{"**/*_test.go", "  "} }, "empty pattern"},
		{"skip patterns accepted", func(c *Config) { c.Loop.FinalSkipRunEdits = []string{"**/*_test.go"} }, ""},
		// commit_policy decides whether history is rewritten, so a typo must not
		// silently fall back to a default that squashes (or does not).
		{"unknown commit policy", func(c *Config) { c.Loop.CommitPolicy = "per-fix" }, "unknown policy"},
		{"commit policy per_round accepted", func(c *Config) { c.Loop.CommitPolicy = CommitPerRound }, ""},
		{"commit policy per_run accepted", func(c *Config) { c.Loop.CommitPolicy = CommitPerRun }, ""},
		{"writable reviewer rejected", func(c *Config) {
			// Reviewers run concurrently against the shared tree; a write-capable
			// one could race the others (or the coder), so it must be rejected.
			a := c.Agents["rev"]
			a.CanEdit = true
			c.Agents["rev"] = a
		}, "must be read-only"},
		{"writable pinned reviewer rejected", func(c *Config) {
			c.Roles.Review.Strategy = "fixed"
			c.Roles.Review.Prompts[0].Agent = "rev"
			a := c.Agents["rev"]
			a.CanEdit = true
			c.Agents["rev"] = a
		}, "must be read-only"},
		// A reviewer's can_edit: false is the only barrier between a prompt
		// injection in the reviewed code and the write tools, so the command must
		// not contradict it. Each spelling below is one way to switch the
		// permission system off while still declaring read-only.
		{"read-only reviewer passing a permission-skip flag rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--dangerously-skip-permissions", "-p"}
			c.Agents["rev"] = a
		}, "--dangerously-skip-permissions"},
		{"read-only reviewer passing codex's bypass flag rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--dangerously-bypass-approvals-and-sandbox"}
			c.Agents["rev"] = a
		}, "lets the agent write files"},
		{"read-only reviewer passing --yolo rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--yolo"}
			c.Agents["rev"] = a
		}, "--yolo"},
		// A bypass switch spelled =true is the same grant written differently, while
		// =false is an opt-out no parser reads as on -- rejecting that one would
		// refuse a config for asking for the safe thing.
		{"read-only reviewer passing --yolo=true rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--yolo=true"}
			c.Agents["rev"] = a
		}, "--yolo"},
		{"read-only reviewer passing --yolo=false accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--yolo=false"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer passing a permission-skip flag =false accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--dangerously-skip-permissions=FALSE", "-p"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer passing bypassPermissions as a mode value rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--permission-mode bypassPermissions"}
			c.Agents["rev"] = a
		}, "--permission-mode bypassPermissions"},
		{"read-only reviewer passing bypassPermissions with = rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--permission-mode=bypassPermissions"}
			c.Agents["rev"] = a
		}, "--permission-mode bypassPermissions"},
		// A write-granting mode need not be the full bypass: acceptEdits auto-approves
		// the edit tools alone, which is the whole of what can_edit: false forbids.
		{"read-only reviewer passing acceptEdits as a mode value rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--permission-mode acceptEdits", "-p"}
			c.Agents["rev"] = a
		}, "--permission-mode acceptEdits"},
		{"read-only reviewer passing acceptEdits with = rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--permission-mode=acceptEdits"}
			c.Agents["rev"] = a
		}, "--permission-mode acceptEdits"},
		{"read-only reviewer passing codex --full-auto rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--full-auto"}
			c.Agents["rev"] = a
		}, "--full-auto"},
		{"read-only reviewer passing codex --sandbox workspace-write rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--sandbox workspace-write"}
			c.Agents["rev"] = a
		}, "--sandbox workspace-write"},
		{"read-only reviewer passing codex --sandbox danger-full-access rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--sandbox=danger-full-access"}
			c.Agents["rev"] = a
		}, "--sandbox danger-full-access"},
		{"read-only reviewer passing codex's short sandbox spelling rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "-s workspace-write"}
			c.Agents["rev"] = a
		}, "-s workspace-write"},
		// codex spells every flag as a settings override too, and the override wins
		// over --sandbox read-only, so each -c/--config spelling of sandbox_mode has
		// to be refused as well -- otherwise the check is one argument away from
		// being bypassed while still declaring can_edit: false.
		{"read-only reviewer passing codex -c sandbox_mode rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "-c sandbox_mode=workspace-write", "-"}
			c.Agents["rev"] = a
		}, "sandbox_mode=workspace-write"},
		{"read-only reviewer passing codex --config sandbox_mode rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--config sandbox_mode=danger-full-access", "-"}
			c.Agents["rev"] = a
		}, "sandbox_mode=danger-full-access"},
		{"read-only reviewer passing codex --config=sandbox_mode rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--config=sandbox_mode=workspace-write"}
			c.Agents["rev"] = a
		}, "sandbox_mode=workspace-write"},
		{"read-only reviewer passing codex -c with the value attached rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "-csandbox_mode=workspace-write"}
			c.Agents["rev"] = a
		}, "sandbox_mode=workspace-write"},
		// clap takes "=" after a short flag too, so -c=k=v is the same override as
		// -c k=v -- and the spelling whose leading "=" cut an empty key out of the token.
		{"read-only reviewer passing codex -c= sandbox_mode rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "-c=sandbox_mode=workspace-write"}
			c.Agents["rev"] = a
		}, "sandbox_mode=workspace-write"},
		// The value is TOML, so a string may be quoted; the quotes must not hide it.
		{"read-only reviewer passing a quoted codex sandbox_mode rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", `-c sandbox_mode="workspace-write"`, "-"}
			c.Agents["rev"] = a
		}, "sandbox_mode=workspace-write"},
		// An override that grants nothing is ordinary configuration: config/agents/codex.yaml
		// itself passes -c model_reasoning_effort, and read-only is the value it earns
		// its can_edit: false with.
		{"read-only reviewer passing an unrelated codex override accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--sandbox read-only", "-c model_reasoning_effort=high"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer passing codex -c sandbox_mode=read-only accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", `-c sandbox_mode="read-only"`, "-"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer passing agy --mode accept-edits rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--mode accept-edits"}
			c.Agents["rev"] = a
		}, "--mode accept-edits"},
		{"read-only reviewer passing gemini --approval-mode auto_edit rejected", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--approval-mode auto_edit"}
			c.Agents["rev"] = a
		}, "--approval-mode auto_edit"},
		// A mode value that is not write-granting is ordinary configuration, and a
		// bypass flag on the write-capable coder is exactly what it is there for.
		{"read-only reviewer in a non-bypass permission mode accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--permission-mode plan"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer in codex's read-only sandbox accepted", func(c *Config) {
			// What config/agents/codex.yaml ships: the enforced no-write sandbox is
			// how a codex reviewer earns its can_edit: false.
			a := c.Agents["rev"]
			a.Command = []string{"echo", "exec", "--sandbox read-only"}
			c.Agents["rev"] = a
		}, ""},
		{"read-only reviewer in agy plan mode accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Command = []string{"echo", "--mode plan"}
			c.Agents["rev"] = a
		}, ""},
		{"coder passing a permission-skip flag accepted", func(c *Config) {
			a := c.Agents["coder"]
			a.Command = []string{"echo", "--dangerously-skip-permissions"}
			c.Agents["coder"] = a
		}, ""},
		{"half-declared coder, prompt missing", func(c *Config) { c.Roles.Coder.Prompt = "" }, "both agent and prompt"},
		{"unreadable prompt file", func(c *Config) { c.Roles.Coder.Prompt = "/nonexistent/prompt.md" }, "prompt file"},
		{"unknown log format", func(c *Config) { c.Logs.Formats = []string{"xml"} }, "unknown format"},
		{"duplicate agent pool entry", func(c *Config) {
			// A duplicate invokes the same reviewer twice under strategy all,
			// recording (and counting) the same review twice.
			c.Roles.Review.Agents = []string{"rev", "rev"}
		}, "both name"},
		// logs.pattern must render every distinct artifact to a distinct path.
		{"logs.pattern without {ext}", func(c *Config) {
			c.Logs.Pattern = "{role}-{agent}-{prompt}"
		}, "must contain {ext}"},
		{"logs.pattern without {role}", func(c *Config) {
			c.Logs.Pattern = "{agent}-{prompt}.{ext}"
		}, "must contain {role}"},
		{"logs.pattern without {agent}", func(c *Config) {
			c.Logs.Pattern = "{role}-{prompt}.{ext}"
		}, "must contain {agent}"},
		{"logs.pattern without {prompt}", func(c *Config) {
			c.Logs.Pattern = "{role}-{agent}.{ext}"
		}, "must contain {prompt}"},
		{"custom valid logs pattern accepted", func(c *Config) {
			c.Logs.Pattern = "{role}/{agent}/{prompt}-{round}.{ext}"
			c.Logs.SummaryPattern = "run-summary.{ext}"
		}, ""},
		// The logstore joins the rendered pattern onto the round directory, and
		// filepath.Join cleans it -- so identifiers carrying path syntax, and
		// patterns whose own literals do, must be rejected rather than compared as
		// raw strings that look distinct but name one file.
		{"agent name with a path separator rejected", func(c *Config) {
			// Renders "review-x/../rev-..." , which cleans onto plain "rev"'s path.
			c.Agents["x/../rev"] = c.Agents["rev"]
			c.Roles.Review.Agents = []string{"rev", "x/../rev"}
		}, "must not contain a path separator"},
		{"agent name that is a dot segment rejected", func(c *Config) {
			c.Agents[".."] = c.Agents["coder"]
			c.Roles.Coder.Agent = ".."
		}, "must not be a dot segment"},
		{"lens name that is a dot segment rejected", func(c *Config) {
			c.Roles.Review.Prompts = []ReviewLens{{Prompt: writeNamedPrompt(t, "...md")}} // LensName -> ".."
		}, "must not be a dot segment"},
		{"empty lens name rejected", func(c *Config) {
			c.Roles.Review.Prompts = []ReviewLens{{Prompt: writeNamedPrompt(t, ".md")}} // LensName -> ""
		}, "name is empty"},
		{"logs.pattern collision only visible after path cleaning", func(c *Config) {
			// Both reviewers render ".../review/<agent>/../prompt.<ext>", which
			// cleans to one file even though the raw renderings differ.
			c.Logs.Pattern = "{role}/{agent}/../{prompt}.{ext}"
			c.Agents["rev2"] = c.Agents["rev"]
			c.Roles.Review.Strategy = "all"
			c.Roles.Review.Agents = []string{"rev", "rev2"}
		}, "same path"},
		{"logs.pattern that drops {prompt} by cleaning collides a lens with its reformat", func(c *Config) {
			// Cleans to "review/<agent>.<ext>", so the lens's own contract-salvage
			// invocation -- which logs under LensName+ReformatLensSuffix while the
			// round is still running -- lands on the lens's step log.
			c.Logs.Pattern = "{role}/{prompt}/../{agent}.{ext}"
		}, "same path"},
		{"logs.pattern climbing out of the round directory rejected", func(c *Config) {
			c.Logs.Pattern = "../{role}-{agent}-{prompt}.{ext}"
		}, "outside its round directory"},
		{"summary_pattern without {ext}", func(c *Config) {
			c.Logs.SummaryPattern = "summary.md"
		}, "must contain {ext}"},
		// logs.redact is the operator's escape hatch from the shape-based built-in
		// redaction rules, so a pattern that cannot do its job must be rejected at
		// startup: otherwise the failure surfaces on the write that was supposed to
		// mask a secret, or (for an empty-matching pattern) only by reading the
		// destroyed artifacts of a finished run.
		{"logs.redact valid patterns accepted", func(c *Config) {
			c.Logs.Redact = []string{`(?i)(x-internal-auth\s*:\s*)\S+`, `ACME-[A-Z0-9]{24}`}
		}, ""},
		{"logs.redact uncompilable pattern rejected", func(c *Config) {
			c.Logs.Redact = []string{`ACME-[A-Z`}
		}, "does not compile"},
		{"logs.redact empty entry rejected", func(c *Config) {
			c.Logs.Redact = []string{"  "}
		}, "logs.redact[0] is empty"},
		{"logs.redact empty-matching pattern rejected", func(c *Config) {
			c.Logs.Redact = []string{`[A-Z0-9]*`}
		}, "matches the empty string"},
		// env.pass names variables to inherit, so a `FOO=bar` entry passes nothing
		// and silently starves the agent of the credential it needed. The error must
		// name the offending VARIABLE and its index -- an earlier version shadowed
		// them with the agent name, pointing readers at a nonexistent agent.
		{"invalid env.pass name", func(c *Config) {
			a := c.Agents["rev"]
			a.Env = AgentEnv{Pass: []string{"HOME", "FOO=bar"}}
			c.Agents["rev"] = a
		}, `env.pass[1] ("FOO=bar")`},
		{"valid env.pass name accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Env = AgentEnv{Pass: []string{"HOME"}}
			c.Agents["rev"] = a
		}, ""},
		{"invalid env.set name", func(c *Config) {
			a := c.Agents["rev"]
			a.Env = AgentEnv{Set: map[string]string{"NOT A NAME": "x"}}
			c.Agents["rev"] = a
		}, "env.set"},
		// A usage path without a format reads as configured and is never parsed,
		// since every read of it sits behind AgentUsage.Enabled. error_status is the
		// easy one to leave out of the check: it is the only path that feeds the
		// provider-refusal signal rather than the token counters.
		{"usage.error_status without format", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{ErrorStatus: "error.status"}
			c.Agents["rev"] = a
		}, "usage.format is empty"},
		{"usage.error_text without format", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{ErrorText: "error.message"}
			c.Agents["rev"] = a
		}, "usage.format is empty"},
		{"usage.input_tokens without format", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{InputTokens: "usage.input"}
			c.Agents["rev"] = a
		}, "usage.format is empty"},
		{"usage.format without text", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{Format: UsageFormatJSON}
			c.Agents["rev"] = a
		}, "usage.text is not"},
		{"usage.text_when without format", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{TextWhen: "item.type=agent_message"}
			c.Agents["rev"] = a
		}, "usage.format is empty"},
		// A filter that cannot be split matches nothing, and nothing reads as "the
		// agent never replied" -- every step rerun and failed, for a config typo.
		{"usage.text_when without =", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{Format: UsageFormatJSONL, Text: "item.text", TextWhen: "item.type"}
			c.Agents["rev"] = a
		}, "not path=value"},
		{"usage.text_when with an empty value", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{Format: UsageFormatJSONL, Text: "item.text", TextWhen: "item.type="}
			c.Agents["rev"] = a
		}, "not path=value"},
		{"usage.text_when accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{Format: UsageFormatJSONL, Text: "item.text", TextWhen: "item.type=agent_message"}
			c.Agents["rev"] = a
		}, ""},
		{"usage block with format and text accepted", func(c *Config) {
			a := c.Agents["rev"]
			a.Usage = AgentUsage{Format: UsageFormatJSON, Text: "result", ErrorStatus: "error.status"}
			c.Agents["rev"] = a
		}, ""},
		// A fix run in git-diff mode with no base_ref diffs only unstaged changes,
		// and fix rounds start from a clean tree -- so that diff is always empty and
		// every round would review nothing.
		{"git-diff fix run without base_ref", func(c *Config) {
			c.Target.Mode = ModeGitDiff
		}, "target.base_ref"},
		{"git-diff fix run with base_ref", func(c *Config) {
			c.Target.Mode = ModeGitDiff
			c.Target.BaseRef = "main"
		}, ""},
		{"git-diff review-only without base_ref", func(c *Config) {
			c.Target.Mode = ModeGitDiff
			c.Loop.ReviewOnly = true
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validConfig(t)
			tc.mutate(cfg)
			err := cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

// Two review lenses whose prompt files share a basename collapse to the same
// {prompt} log token; under strategy all one agent runs both in a round and
// their reviewer goroutines race to os.WriteFile the same step-log path,
// silently losing one durable record. Validate must reject that, and must still
// accept distinct basenames living in different directories.
func TestValidateDuplicateLensBasename(t *testing.T) {
	t.Run("shared basename rejected", func(t *testing.T) {
		// The seenLens check fires before the prompt-file-readable check, so these
		// paths need not exist for the collision to be detected.
		cfg := validConfig(t)
		cfg.Roles.Review.Prompts = []ReviewLens{
			{Prompt: "prompts/a/review.md"},
			{Prompt: "prompts/b/review.md"},
		}
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "both resolve to log name") {
			t.Fatalf("Validate() = %v, want duplicate-basename rejection", err)
		}
	})

	t.Run("distinct basenames accepted", func(t *testing.T) {
		cfg := validConfig(t)
		dir := t.TempDir()
		a := filepath.Join(dir, "review-bugs.md")
		b := filepath.Join(dir, "review-tests.md")
		for _, p := range []string{a, b} {
			if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cfg.Roles.Review.Prompts = []ReviewLens{{Prompt: a}, {Prompt: b}}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for distinct basenames", err)
		}
	})

	// A lens's contract salvage logs under LensName+ReformatLensSuffix, so a lens
	// literally named that is the same collision by another route -- and one no
	// logs.pattern can separate, since the two writes share their whole identity.
	t.Run("reformat name of another lens rejected", func(t *testing.T) {
		cfg := validConfig(t)
		cfg.Roles.Review.Prompts = []ReviewLens{
			{Prompt: "prompts/review-bugs.md"},
			{Prompt: "prompts/review-bugs-reformat.md"},
		}
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "asked to restate") {
			t.Fatalf("Validate() = %v, want reserved-reformat-name rejection", err)
		}
	})
}

// A relative command containing a path separator is resolved against
// target.path (agent.Run sets Cmd.Dir there), not fixpoint's launch cwd.
func TestValidateTargetRelativeBinary(t *testing.T) {
	writeExec := func(t *testing.T, dir, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	withRevCommand := func(t *testing.T, path string, cmd ...string) *Config {
		t.Helper()
		cfg := validConfig(t)
		cfg.Target.Path = path
		rev := cfg.Agents["rev"]
		rev.Command = cmd
		cfg.Agents["rev"] = rev
		return cfg
	}

	t.Run("accepts ./agent.sh under target.path '.'", func(t *testing.T) {
		// The regression: with target.path ".", filepath.Join cleans
		// "./agent.sh" to "agent.sh", which would send LookPath to a PATH search
		// and wrongly reject a valid target-local binary. Chdir so "." is a dir
		// that actually holds the script.
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		t.Chdir(dir)
		if err := withRevCommand(t, ".", "./agent.sh").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a target-local ./agent.sh", err)
		}
	})

	t.Run("accepts ./agent.sh under an explicit target dir", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		if err := withRevCommand(t, dir, "./agent.sh").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil", err)
		}
	})

	t.Run("rejects ./agent.sh absent from target.path", func(t *testing.T) {
		if err := withRevCommand(t, t.TempDir(), "./agent.sh").Validate(); err == nil ||
			!strings.Contains(err.Error(), "not found on PATH") {
			t.Fatalf("Validate() = %v, want rejection of a binary absent from target.path", err)
		}
	})

	// In mode pr the tree that supplies the file is the PR's: `gh pr checkout`
	// replaces it after this validation and before the first invocation, so a
	// command resolving into the target is PR-chosen code running as the agent
	// process -- refused unless the operator asserts trust.
	prConfig := func(t *testing.T, path string, cmd ...string) *Config {
		t.Helper()
		cfg := withRevCommand(t, path, cmd...)
		cfg.Target.Mode = ModePR
		cfg.Target.PR = 7
		cfg.Loop.ReviewOnly = true
		return cfg
	}

	t.Run("rejects a target-relative binary in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		if err := prConfig(t, dir, "./agent.sh").Validate(); err == nil ||
			!strings.Contains(err.Error(), "resolves inside target") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied agent binary", err)
		}
	})

	t.Run("rejects a target-relative script argument in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "reviewer.cjs")
		// argv[0] is a PATH binary; the code that actually runs is the PR's file.
		if err := prConfig(t, dir, "echo", "./reviewer.cjs").Validate(); err == nil ||
			!strings.Contains(err.Error(), "./reviewer.cjs") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied script argument", err)
		}
	})

	t.Run("rejects a bare relative script argument that exists in the target", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o700); err != nil {
			t.Fatal(err)
		}
		writeExec(t, filepath.Join(dir, "bin"), "reviewer.js")
		if err := prConfig(t, dir, "echo", "bin/reviewer.js").Validate(); err == nil ||
			!strings.Contains(err.Error(), "bin/reviewer.js") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied script argument", err)
		}
	})

	// A packed option carries its value inside the token, so testing the token as a
	// whole measures the nonexistent filename "--require=./reviewer-hook.js" and
	// reports nothing -- while node loads that hook out of the post-checkout
	// worktree and runs it as part of the agent process.
	t.Run("rejects a packed option value inside the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "reviewer-hook.js")
		if err := prConfig(t, dir, "echo", "--require=./reviewer-hook.js").Validate(); err == nil ||
			!strings.Contains(err.Error(), "--require=./reviewer-hook.js") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied packed option value", err)
		}
	})

	// And a packed value naming a file only the PR creates, which is the case the
	// existence rule cannot lean on.
	t.Run("rejects a packed option value only the PR supplies in mode pr", func(t *testing.T) {
		if err := prConfig(t, t.TempDir(), "echo", "--config=./only-the-pr-has-it.json").Validate(); err == nil ||
			!strings.Contains(err.Error(), "--config=./only-the-pr-has-it.json") {
			t.Fatalf("Validate() = %v, want rejection of a packed path only the PR supplies", err)
		}
	})

	// The value read out of a packed option is measured by the same rules as any
	// other element: a model id is not a path, and the data-scope exemption belongs
	// to the flag in whichever spelling it is written.
	t.Run("accepts a packed model id in mode pr", func(t *testing.T) {
		if err := prConfig(t, t.TempDir(), "echo", "--model=moonshotai/kimi-k2").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a packed model id", err)
		}
	})

	t.Run("accepts a packed --add-dir into the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := prConfig(t, dir, "echo", "--add-dir=./sub").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a packed data-scope directory", err)
		}
	})

	// A BARE command name names no path at all, so nothing in argv shows where it
	// comes from -- PATH does, and PATH is re-read at every invocation, after
	// `gh pr checkout`. An entry inside the target hands the PR the same direct
	// execution the argv gate refuses: it ships that executable, or shadows one
	// resolved further down PATH with a file of the same name. "echo" resolves from
	// the real PATH here, so this is the shadowing case exactly.
	t.Run("rejects a bare command with a PATH entry inside the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		binDir := filepath.Join(dir, "bin")
		if err := os.MkdirAll(binDir, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
		if err := prConfig(t, dir, "echo").Validate(); err == nil ||
			!strings.Contains(err.Error(), "lies inside target") {
			t.Fatalf("Validate() = %v, want rejection of a bare command shadowable from inside the target", err)
		}
	})

	// The entry need not exist yet: bin/ is a directory the PR can add, and the
	// lexical test is what catches that.
	t.Run("rejects a bare command with an absent PATH entry inside the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("PATH", filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
		if err := prConfig(t, dir, "echo").Validate(); err == nil ||
			!strings.Contains(err.Error(), "lies inside target") {
			t.Fatalf("Validate() = %v, want rejection of a PATH entry the PR can create", err)
		}
	})

	// An entry outside the target that SYMLINKS into it is the same directory by
	// another name.
	t.Run("rejects a bare command with a PATH entry linked into the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		binDir := filepath.Join(dir, "bin")
		if err := os.MkdirAll(binDir, 0o700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(t.TempDir(), "shim")
		if err := os.Symlink(binDir, link); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", link+string(os.PathListSeparator)+os.Getenv("PATH"))
		if err := prConfig(t, dir, "echo").Validate(); err == nil ||
			!strings.Contains(err.Error(), "lies inside target") {
			t.Fatalf("Validate() = %v, want rejection of a PATH entry symlinked into the target", err)
		}
	})

	// A RELATIVE PATH entry decides nothing: exec.LookPath reports ErrDot for a name
	// resolved through one, so such a command never starts. Counting it would refuse
	// every pr run launched from inside the target with the very common
	// trailing-colon PATH.
	t.Run("accepts a bare command with a relative PATH entry in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator))
		if err := prConfig(t, dir, "echo").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a relative PATH entry that cannot resolve anything", err)
		}
	})

	t.Run("accepts a bare command with a PATH entry inside the target once trust is asserted", func(t *testing.T) {
		dir := t.TempDir()
		binDir := filepath.Join(dir, "bin")
		if err := os.MkdirAll(binDir, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
		cfg := prConfig(t, dir, "echo")
		cfg.Loop.TrustedTarget = true
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil once the operator asserts trust", err)
		}
	})

	t.Run("accepts a target-relative binary in mode pr with trust asserted", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		cfg := prConfig(t, dir, "./agent.sh")
		cfg.Loop.TrustedTarget = true
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil once the operator asserts trust", err)
		}
	})

	// -trusted-bundle is NOT the other half: it says only that the bundle files
	// resolved from inside the target may be run, and those were read before
	// `gh pr checkout` replaced the tree. This command is re-resolved against the
	// post-checkout worktree at every invocation, so the narrow assertion must
	// leave the refusal standing -- otherwise `make review-pr`, which passes exactly
	// that flag, is back to executing PR-authored code as the agent process.
	t.Run("rejects a target-relative binary in mode pr with only bundle trust", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		cfg := prConfig(t, dir, "./agent.sh")
		cfg.Loop.TrustedBundle = true
		if err := cfg.Validate(); err == nil ||
			!strings.Contains(err.Error(), "resolves inside target") {
			t.Fatalf("Validate() = %v, want the refusal to stand: -trusted-bundle says nothing about post-checkout content", err)
		}
	})

	// -allow-untrusted-fix is the other half of the same gate, and the half a fix
	// run in pr mode actually passes -- so pin it on the shape the flag exists for
	// (ReviewOnly false), not on the review-only default every subtest above uses.
	t.Run("accepts a target-relative binary in a pr fix run with -allow-untrusted-fix", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		cfg := prConfig(t, dir, "./agent.sh")
		cfg.Loop.ReviewOnly = false
		cfg.Loop.AllowUntrustedFix = true
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil once the operator allows untrusted fixes", err)
		}
	})

	// And the refusal still stands on that same fix-run shape when neither flag is
	// set: it is the run mode with the most to lose, not one the guard skips.
	t.Run("rejects a target-relative binary in a pr fix run without either flag", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		cfg := prConfig(t, dir, "./agent.sh")
		cfg.Loop.ReviewOnly = false
		if err := cfg.Validate(); err == nil ||
			!strings.Contains(err.Error(), "resolves inside target") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied agent binary in a fix run", err)
		}
	})

	// Only pr mode swaps the tree under a validated command; a directory or
	// git-diff target keeps the target-local form working.
	t.Run("accepts a target-relative binary in mode directory", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		if err := withRevCommand(t, dir, "./agent.sh").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil outside mode pr", err)
		}
	})

	// Not every separator-bearing argument is a path: an OpenRouter-style model id
	// resolves under the target lexically and must not be read as PR-supplied code.
	t.Run("accepts a model id containing a slash in mode pr", func(t *testing.T) {
		if err := prConfig(t, t.TempDir(), "echo", "--model", "moonshotai/kimi-k2").Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a model id argument", err)
		}
	})

	// An absolute command must not be reported as target-supplied because
	// joining it onto target.path would fabricate a path inside the target.
	t.Run("accepts an absolute binary outside the target in mode pr", func(t *testing.T) {
		bin := t.TempDir()
		writeExec(t, bin, "agent.sh")
		if err := prConfig(t, t.TempDir(), filepath.Join(bin, "agent.sh")).Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for a binary outside the target", err)
		}
	})

	// An absolute argument naming no file at all is not target-supplied; the
	// symlink resolution must not answer "inside" for a path it cannot resolve.
	t.Run("accepts an absolute argument naming no file in mode pr", func(t *testing.T) {
		if err := prConfig(t, t.TempDir(), "echo", "--config", filepath.Join(t.TempDir(), "absent.toml")).Validate(); err != nil {
			t.Fatalf("Validate() = %v, want nil for an absolute path outside the target", err)
		}
	})

	// A symlink under the target that points outside it is still the PR's to
	// repoint, so the element is reported on its lexical position.
	t.Run("rejects a relative path through a target symlink in mode pr", func(t *testing.T) {
		dir, outside := t.TempDir(), t.TempDir()
		writeExec(t, outside, "agent.sh")
		if err := os.Symlink(filepath.Join(outside, "agent.sh"), filepath.Join(dir, "agent.sh")); err != nil {
			t.Fatal(err)
		}
		if err := prConfig(t, dir, "./agent.sh").Validate(); err == nil ||
			!strings.Contains(err.Error(), "resolves inside target") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied symlink", err)
		}
	})

	// A directory behind a data-scope flag names no code -- the agent CLI only widens
	// what it may read -- so --add-dir into the target must keep working in mode pr:
	// in the bare spelling, in the explicitly relative one, and absolutely, which is
	// how the flag is written out of a script. All three reach the same exemption, and
	// only the absolute one proves the stat looks at tok itself rather than at
	// root+tok.
	for _, spelling := range []struct {
		name string
		arg  func(dir string) string
	}{
		{"sub", func(string) string { return "sub" }},
		{"./sub", func(string) string { return "./sub" }},
		{"sub/nested", func(string) string { return "sub/nested" }},
		{"./sub/nested", func(string) string { return "./sub/nested" }},
		{"absolute sub", func(dir string) string { return filepath.Join(dir, "sub") }},
		{"absolute sub/nested", func(dir string) string { return filepath.Join(dir, "sub", "nested") }},
	} {
		t.Run("accepts the directory argument "+spelling.name+" in mode pr", func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "sub", "nested"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := prConfig(t, dir, "echo", "--add-dir", spelling.arg(dir)).Validate(); err != nil {
				t.Fatalf("Validate() = %v, want nil for a directory argument", err)
			}
		})
	}

	// The exemption is for a directory the CLI only READS UNDER, and that is decided
	// by the flag in front of it -- not by it being a directory. A directory is an
	// entry point for a node-style command (`node ./lib` runs ./lib/index.js) and a
	// config root for a CLI pointed at one, and after `gh pr checkout` the PR owns
	// what is inside it, so those positions keep the refusal. argv[0] is "echo" in
	// each case because it must resolve on PATH for validation to reach the guard;
	// the element under test is the one the real command would execute or read.
	for _, pos := range []struct {
		name string
		argv []string
	}{
		{"a node-style directory entry point", []string{"echo", "./lib"}},
		{"a bare directory entry point", []string{"echo", "lib/inner"}},
		{"a config directory", []string{"echo", "--config", "./lib"}},
		{"a directory after a flag fixpoint does not know", []string{"echo", "--workdir", "./lib"}},
	} {
		t.Run("rejects "+pos.name+" in mode pr", func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "lib", "inner"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := prConfig(t, dir, pos.argv...).Validate(); err == nil ||
				!strings.Contains(err.Error(), "resolves inside target") {
				t.Fatalf("Validate() = %v, want rejection of a PR-owned directory the command runs or reads", err)
			}
		})
	}

	// The exemption belongs to the flag, so it cannot leak past the flag's own value:
	// the packed spelling carries its directory itself, and the element after it is
	// not something --add-dir said anything about.
	t.Run("rejects a script argument after a packed --add-dir in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
			t.Fatal(err)
		}
		writeExec(t, dir, "reviewer.cjs")
		if err := prConfig(t, dir, "echo", "--add-dir=./sub", "./reviewer.cjs").Validate(); err == nil ||
			!strings.Contains(err.Error(), "./reviewer.cjs") {
			t.Fatalf("Validate() = %v, want rejection of a PR-supplied script after a packed flag", err)
		}
	})

	// The exemption is for directories that exist, not for the explicitly relative
	// spelling: a path the PR alone creates is the case this guard exists for.
	t.Run("rejects an explicitly relative argument naming nothing yet in mode pr", func(t *testing.T) {
		if err := prConfig(t, t.TempDir(), "echo", "--config", "./only-the-pr-has-it.json").Validate(); err == nil ||
			!strings.Contains(err.Error(), "./only-the-pr-has-it.json") {
			t.Fatalf("Validate() = %v, want rejection of a path only the PR supplies", err)
		}
	})

	// The same file named absolutely is the same PR-controlled file.
	t.Run("rejects an absolute path inside the target in mode pr", func(t *testing.T) {
		dir := t.TempDir()
		writeExec(t, dir, "agent.sh")
		if err := prConfig(t, dir, filepath.Join(dir, "agent.sh")).Validate(); err == nil ||
			!strings.Contains(err.Error(), "resolves inside target") {
			t.Fatalf("Validate() = %v, want rejection of an absolute PR-supplied binary", err)
		}
	})
}

func TestValidateRejectsNegativeTimeout(t *testing.T) {
	cfg := validConfig(t)
	rev := cfg.Agents["rev"]
	rev.Timeout = Duration(-1 * time.Second)
	cfg.Agents["rev"] = rev
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "timeout must not be negative") {
		t.Fatalf("Validate() = %v, want negative-timeout rejection", err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	promptPath := filepath.Join(dir, "p.md")
	if err := os.WriteFile(promptPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	write := func(t *testing.T, yaml string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "fixpoint.yaml")
		if err := os.WriteFile(p, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	valid := `
target: {mode: directory}
roles:
  coder: {agent: coder, prompt: ` + promptPath + `}
  review:
    strategy: rotate
    agents: [rev]
    prompts: [` + promptPath + `]
agents:
  coder: {command: [echo], can_edit: true, timeout: 5m}
  rev: {command: [echo], prompt_budget: 250000}
`

	t.Run("valid file with defaults applied", func(t *testing.T) {
		cfg, err := Load(write(t, valid))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Target.Path != "." {
			t.Errorf("Target.Path default = %q, want .", cfg.Target.Path)
		}
		if cfg.Loop.MaxIterations != 5 {
			t.Errorf("MaxIterations default = %d, want 5", cfg.Loop.MaxIterations)
		}
		if cfg.Loop.CleanRoundsToStop != 1 {
			t.Errorf("CleanRoundsToStop default = %d, want 1", cfg.Loop.CleanRoundsToStop)
		}
		if cfg.Agents["rev"].PromptVia != PromptViaStdin {
			t.Errorf("PromptVia default = %q, want stdin", cfg.Agents["rev"].PromptVia)
		}
		// The default logs dir must be hidden and tool-owned. fixpoint runs against
		// projects it does not own, and this prefix becomes both a git pathspec and
		// a walk-skip -- a generic name like "logs" would drop a project's own logs
		// directory from review scope and from round commits.
		if got := cfg.Logs.Dir; got != ".fixpoint/{timestamp}/round-{round}" {
			t.Errorf("Logs.Dir default = %q, want the .fixpoint template", got)
		}
		if base := cfg.Logs.StaticBase(); base != ".fixpoint" {
			t.Errorf("default Logs.StaticBase() = %q, want .fixpoint", base)
		}
		if cfg.Agents["rev"].Timeout.Std() != 10*time.Minute {
			t.Errorf("Timeout default = %s, want 10m", cfg.Agents["rev"].Timeout.Std())
		}
		if cfg.Agents["coder"].Timeout.Std() != 5*time.Minute {
			t.Errorf("explicit timeout = %s, want 5m", cfg.Agents["coder"].Timeout.Std())
		}
		// prompt_budget has no default, so a decoder-tag or defaulting regression
		// would leave every agent at 0 -- the documented "no limit" value, which
		// disables the guard without failing anything else.
		if got := cfg.Agents["rev"].PromptBudget; got != 250_000 {
			t.Errorf("PromptBudget = %d, want the configured 250000 to survive loading", got)
		}
		if got := cfg.Agents["coder"].PromptBudget; got != 0 {
			t.Errorf("PromptBudget = %d for an agent that set none, want 0 (no limit)", got)
		}
		if !cfg.Ping() {
			t.Error("Ping() default = false, want true")
		}
		if cfg.Loop.AllowUntrustedFix {
			t.Error("AllowUntrustedFix default = true, want false")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
			t.Fatal("Load() = nil, want error")
		}
	})

	t.Run("unknown key rejected", func(t *testing.T) {
		if _, err := Load(write(t, valid+"\ntypo_key: true\n")); err == nil {
			t.Fatal("Load() = nil, want unknown-field error")
		}
	})

	t.Run("unknown review lens field rejected", func(t *testing.T) {
		bad := strings.Replace(valid, "prompts: ["+promptPath+"]",
			"prompts: [{prompt: "+promptPath+", agnet: rev}]", 1)
		_, err := Load(write(t, bad))
		if err == nil || !strings.Contains(err.Error(), "unknown review lens field") {
			t.Fatalf("Load() = %v, want unknown lens field error", err)
		}
	})

	t.Run("invalid duration", func(t *testing.T) {
		bad := strings.Replace(valid, "timeout: 5m", "timeout: 5 minutes", 1)
		_, err := Load(write(t, bad))
		if err == nil || !strings.Contains(err.Error(), "invalid duration") {
			t.Fatalf("Load() = %v, want invalid duration error", err)
		}
	})

	// Zero means "unset" and gets the documented default (asserted above), but a
	// negative loop limit is invalid operator input and must be rejected rather
	// than silently masked by that default.
	t.Run("negative loop limits rejected", func(t *testing.T) {
		for _, field := range []string{"max_iterations: -1", "clean_rounds_to_stop: -1"} {
			bad := strings.Replace(valid, "target: {mode: directory}",
				"target: {mode: directory}\nloop: {"+field+"}", 1)
			_, err := Load(write(t, bad))
			if err == nil || !strings.Contains(err.Error(), "must not be negative") {
				t.Fatalf("Load(%s) = %v, want must-not-be-negative error", field, err)
			}
		}
	})

	t.Run("validation failure surfaces", func(t *testing.T) {
		bad := strings.Replace(valid, "mode: directory", "mode: svn", 1)
		_, err := Load(write(t, bad))
		if err == nil || !strings.Contains(err.Error(), "unknown mode") {
			t.Fatalf("Load() = %v, want unknown mode error", err)
		}
	})
}

func TestActiveAgents(t *testing.T) {
	rv := Review{
		Agents: []string{"a1", "a2"},
		Prompts: []ReviewLens{
			{Prompt: "p1.md", Agent: "pinned"},
			{Prompt: "p2.md"},
			{Prompt: "p3.md", Agent: "a1"}, // duplicate of the pool entry
		},
	}
	rv.Strategy = "fixed"
	if got := rv.ActiveAgents(); !reflect.DeepEqual(got, []string{"pinned", "a1"}) {
		t.Errorf("fixed ActiveAgents() = %v, want pinned agents only", got)
	}
	rv.Strategy = "rotate"
	if got := rv.ActiveAgents(); !reflect.DeepEqual(got, []string{"pinned", "a1", "a2"}) {
		t.Errorf("rotate ActiveAgents() = %v, want pinned + pool, deduplicated", got)
	}
}

func TestLensName(t *testing.T) {
	if got := LensName("prompts/review-bugs.md"); got != "review-bugs" {
		t.Errorf("LensName() = %q, want review-bugs", got)
	}
}

// The mandatory credential excludes are the reason directory-mode collection never
// lists a key file to a reviewer, and they live in code precisely so no config can
// drop them ("a safety property must not be something a config can forget"). This
// asserts the property that makes that true: whatever target.exclude says --
// nothing, or a duplicate of one of them -- every mandatory pattern comes back.
func TestEffectiveExcludesAlwaysCarriesTheMandatoryPatterns(t *testing.T) {
	has := func(globs []string, want string) bool {
		for _, g := range globs {
			if g == want {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		name    string
		exclude []string
	}{
		{"empty", nil},
		{"configured", []string{"vendor/**", "*.md"}},
		{"duplicating a mandatory pattern", []string{"**/*.pem", "vendor/**"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Target{Exclude: tc.exclude}.EffectiveExcludes()
			for _, want := range mandatoryExcludes {
				if !has(got, want) {
					t.Errorf("EffectiveExcludes() = %v, missing mandatory %q", got, want)
				}
			}
			for _, want := range tc.exclude {
				if !has(got, want) {
					t.Errorf("EffectiveExcludes() = %v, dropped configured %q", got, want)
				}
			}
			seen := map[string]bool{}
			for _, g := range got {
				if seen[g] {
					t.Errorf("EffectiveExcludes() = %v, repeats %q", got, g)
				}
				seen[g] = true
			}
		})
	}
	// The list itself is the control, so an empty one is a broken control.
	if len(mandatoryExcludes) == 0 {
		t.Fatal("mandatoryExcludes is empty: nothing keeps credential files out of directory-mode collection")
	}
}

// The closing phase's default is ONE pass, and the number is load-bearing enough to
// pin: it was 2, and the second pass was measured doing the wrong work -- 4 of its 7
// findings critiqued the tests pass 1 had just written, 2 repeated pass 1, and the
// one real defect it found had been introduced by pass 1's own fix. A silent return
// to 2 would restore an hour of that per run.
//
// Zero must NOT be read as "run it zero times": a Loop built in code (tests,
// embedders) never passes through defaulting, and treating its zero literally would
// skip a configured closing lens entirely.
func TestClosingPhaseDefaultsToOnePass(t *testing.T) {
	if DefaultMaxFinalPasses != 1 {
		t.Errorf("DefaultMaxFinalPasses = %d, want 1", DefaultMaxFinalPasses)
	}
	c := validConfig(t)
	c.Loop.MaxFinalPasses = 0
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Loop.MaxFinalPasses != 0 {
		t.Errorf("Validate() changed max_final_passes to %d; defaulting is Load's job", c.Loop.MaxFinalPasses)
	}
}

// The coder is optional only for a review-only config. A fix run without one has
// nothing to make the changes it exists to make, and must say so at load time
// rather than failing in the first round.
func TestCoderIsRequiredForAFixRunAndOptionalForAReview(t *testing.T) {
	for _, tc := range []struct {
		name       string
		reviewOnly bool
		wantErr    string
	}{
		{"fix run without a coder is refused", false, "roles.coder.agent: required"},
		{"review-only without a coder is fine", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := validConfig(t)
			c.Roles.Coder = RoleRef{}
			c.Loop.ReviewOnly = tc.reviewOnly
			err := c.Validate()
			switch {
			case tc.wantErr == "" && err != nil:
				t.Errorf("Validate() = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Errorf("Validate() = %v, want an error containing %q", err, tc.wantErr)
			}
		})
	}
}

// A half-declared coder is a typo, not a review config: refusing it keeps the
// "no coder at all" case unambiguous.
func TestHalfDeclaredCoderIsRefused(t *testing.T) {
	c := validConfig(t)
	c.Loop.ReviewOnly = true
	c.Roles.Coder.Prompt = ""
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "both agent and prompt") {
		t.Errorf("Validate() = %v, want a complaint about a half-declared coder", err)
	}
}

// The judge decides what a review reports and must never be able to edit -- the
// same rule that keeps write-capable agents out of the reviewer pool.
func TestJudgeMustBeReadOnly(t *testing.T) {
	c := validConfig(t)
	c.Roles.Judge = RoleRef{Agent: "coder", Prompt: c.Roles.Coder.Prompt} // "coder" is can_edit
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "must be read-only") {
		t.Errorf("Validate() = %v, want the judge refused for being write-capable", err)
	}
	c.Roles.Judge.Agent = "rev"
	if err := c.Validate(); err != nil {
		t.Errorf("Validate() = %v, want a read-only judge accepted", err)
	}
}

// The judge is invoked like any other agent, so it must clear the same check the
// coder and the reviewers clear -- not a reduced one that only asks whether it is
// defined and read-only. A judge-only agent has no other place to be validated:
// the shipped configs happen to pin the judge to an agent that is also in the
// reviewer pool, which hid this.
func TestJudgeAgentGoesThroughTheCommonAgentCheck(t *testing.T) {
	cases := []struct {
		name    string
		agent   Agent
		wantErr string
	}{
		// can_edit: false contradicted by the argv. Validate rejects a judge whose
		// YAML says can_edit: true; without check() a judge that merely CLAIMS to be
		// read-only while handing the model the write tools was accepted into a
		// review- config, the exact contradiction the reviewer rule prevents.
		{"a permission-bypass flag behind can_edit: false", Agent{
			Command: []string{"echo", "--dangerously-skip-permissions"}, PromptVia: "stdin",
		}, "--dangerously-skip-permissions"},
		{"a binary that is not on PATH", Agent{
			Command: []string{"fixpoint-no-such-judge-binary"}, PromptVia: "stdin",
		}, "not found on PATH"},
		{"an invalid prompt_via", Agent{
			Command: []string{"echo"}, PromptVia: "carrier-pigeon",
		}, "prompt_via"},
		{"a negative timeout", Agent{
			Command: []string{"echo"}, PromptVia: "stdin", Timeout: Duration(-time.Second),
		}, "timeout must not be negative"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validConfig(t)
			c.Agents["judge"] = tc.agent
			c.Roles.Judge = RoleRef{Agent: "judge", Prompt: c.Roles.Coder.Prompt}
			err := c.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Validate() = %v, want an error containing %q", err, tc.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "judge") {
				t.Errorf("Validate() = %v, want the error to name the judge role or agent", err)
			}
		})
	}
}

// target.document narrows a directory target to one file. In the git modes the
// material is a diff, so the key would be silently inert there -- and an inert
// key sitting in a config looking like an active narrowing is worse than a load
// error, the same rule every other refused-inert key follows.
func TestDocumentRequiresDirectoryMode(t *testing.T) {
	for name, tc := range map[string]struct {
		mode    Mode
		wantErr string
	}{
		"directory": {ModeDirectory, ""},
		"git-diff":  {ModeGitDiff, "only mode directory"},
		"pr":        {ModePR, "only mode directory"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig(t)
			cfg.Target.Mode = tc.mode
			cfg.Target.Document = "DESIGN.md"
			if tc.mode == ModeGitDiff {
				cfg.Target.BaseRef = "main..."
			}
			if tc.mode == ModePR {
				cfg.Target.PR = 7
			}
			err := cfg.Validate()
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

// -target accepts a file or a directory, and the difference decides the run's
// shape: a directory is reviewed as a listing, a file as a document shown whole.
// A typo must be a load error, not a review of whatever happened to resolve.
func TestTargetOverrideResolvesFilesDirectoriesAndTypos(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "DESIGN.md")
	if err := os.WriteFile(doc, []byte("# design\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		target   string
		wantErr  string
		wantPath string
		wantDoc  string
	}{
		"a directory": {target: dir, wantPath: dir, wantDoc: ""},
		"a file":      {target: doc, wantPath: dir, wantDoc: "DESIGN.md"},
		"a typo":      {target: filepath.Join(dir, "DESING.md"), wantErr: "no such file"},
		"relative":    {target: "DESIGN.md", wantErr: "must be an absolute path"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig(t)
			err := Overrides{Target: tc.target}.applyTarget(cfg)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("applyTarget() = %v, want error containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("applyTarget() = %v", err)
			}
			if cfg.Target.Path != tc.wantPath || cfg.Target.Document != tc.wantDoc {
				t.Errorf("path=%q document=%q, want path=%q document=%q",
					cfg.Target.Path, cfg.Target.Document, tc.wantPath, tc.wantDoc)
			}
		})
	}
}

// createConfig returns a valid create-design configuration.
func createConfig(t *testing.T) *Config {
	t.Helper()
	p := writePrompt(t)
	return &Config{
		Target: Target{Mode: "directory", Path: "."},
		Loop:   Loop{CommitPolicy: CommitPerFix},
		Roles: Roles{
			Editor: RoleRef{Agent: "ed", Prompt: p},
			Review: Review{Agents: []string{"rev"}},
		},
		Create: Create{Propose: p, Critique: p, Object: p, Objections: 1},
		Agents: map[string]Agent{
			"ed":  {Command: []string{"echo"}, PromptVia: "stdin"},
			"rev": {Command: []string{"echo"}, PromptVia: "stdin"},
		},
		Logs: Logs{Formats: []string{"md", "json", "raw"}},
	}
}

// A create config is a different shape of run, and its shape is validated the
// way every other is: required parts required, inert keys refused. The coder,
// judge, lens, and refutation refusals are the house inert-key rule -- a create
// run drafts a document, so a key describing review/fix machinery would describe
// a run that does not happen.
func TestValidateCreate(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"valid", func(*Config) {}, ""},
		{"objections may be disabled with no object prompt", func(c *Config) {
			c.Create.Objections = 0
			c.Create.Object = ""
		}, ""},
		{"editor required", func(c *Config) { c.Roles.Editor = RoleRef{} }, "roles.editor: required"},
		{"fixed strategy would hide the pool from validation", func(c *Config) { c.Roles.Review.Strategy = StrategyFixed }, "fixed runs only agents pinned"},
		{"editor pairing", func(c *Config) { c.Roles.Editor.Prompt = "" }, "both agent and prompt"},
		{"editor must be read-only", func(c *Config) {
			a := c.Agents["ed"]
			a.CanEdit = true
			c.Agents["ed"] = a
		}, "must be read-only"},
		{"critique required", func(c *Config) { c.Create.Critique = "" }, "create.critique: required"},
		{"object required when objections run", func(c *Config) { c.Create.Object = "" }, "create.object: required"},
		{"object inert when objections disabled", func(c *Config) { c.Create.Objections = 0 }, "never runs"},
		{"objection loop refused", func(c *Config) { c.Create.Objections = 2 }, "does not converge"},
		{"negative objections", func(c *Config) { c.Create.Objections = -1 }, "must not be negative"},
		{"git mode refused", func(c *Config) { c.Target.Mode = ModeGitDiff; c.Target.BaseRef = "main..." }, "must be directory"},
		{"lenses refused", func(c *Config) {
			c.Roles.Review.Prompts = []ReviewLens{{Prompt: writePrompt(t)}}
		}, "a create run drafts"},
		{"coder refused", func(c *Config) {
			c.Roles.Coder = RoleRef{Agent: "ed", Prompt: writePrompt(t)}
		}, "roles.coder is set in a create config"},
		{"judge refused", func(c *Config) {
			c.Roles.Judge = RoleRef{Agent: "ed", Prompt: writePrompt(t)}
		}, "roles.judge is set in a create config"},
		{"refute refused", func(c *Config) { c.Review.Refute = "refute" }, "review.refute is set in a create config"},
		{"pool required", func(c *Config) { c.Roles.Review.Agents = nil }, "needs the pool"},
		{"critique without propose refused outside create", func(c *Config) {
			c.Create = Create{Critique: "x"}
			c.Roles.Editor = RoleRef{}
			// restore the loop shape a non-create config needs
			c.Roles.Coder = RoleRef{Agent: "ed", Prompt: writePrompt(t)}
			a := c.Agents["ed"]
			a.CanEdit = true
			c.Agents["ed"] = a
			c.Roles.Review.Prompts = []ReviewLens{{Prompt: writePrompt(t)}}
			c.Roles.Review.Strategy = "rotate"
		}, "create.critique is set but create.propose is not"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := createConfig(t)
			tc.mutate(cfg)
			cfg.applyDefaults()
			err := cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

func implementConfig(t *testing.T) *Config {
	t.Helper()
	p := writePrompt(t)
	return &Config{
		Target: Target{Mode: "directory", Path: "."},
		Loop:   Loop{CommitPolicy: CommitPerFix},
		Roles: Roles{
			Planner: RoleRef{Agent: "plan", Prompt: p},
			Coder:   RoleRef{Agent: "coder", Prompt: p},
		},
		Agents: map[string]Agent{
			"plan":  {Command: []string{"echo"}, PromptVia: "stdin"},
			"coder": {Command: []string{"echo"}, PromptVia: "stdin", CanEdit: true},
		},
		Verify: Verify{Policy: VerifyMustPass, Commands: []VerifyCommand{{Name: "true", Run: []string{"true"}}}},
		Logs:   Logs{Formats: []string{"md", "json", "raw"}},
	}
}

// An implement config is validated like every other shape: required parts
// required, inert keys refused. The panel, judge, editor and refutation
// refusals are the house inert-key rule -- an implement run plans and builds,
// so review machinery in the config would describe a run that does not happen.
func TestValidateImplement(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"valid", func(*Config) {}, ""},
		{"planner pairing", func(c *Config) { c.Roles.Planner.Prompt = "" }, "both agent and prompt"},
		{"planner must be read-only", func(c *Config) {
			a := c.Agents["plan"]
			a.CanEdit = true
			c.Agents["plan"] = a
		}, "must be read-only"},
		{"coder required", func(c *Config) { c.Roles.Coder = RoleRef{} }, "roles.coder: required in an implement config"},
		{"lenses refused", func(c *Config) {
			c.Roles.Review.Prompts = []ReviewLens{{Prompt: writePrompt(t)}}
		}, "nothing reviews during implementation"},
		{"judge refused", func(c *Config) {
			c.Roles.Judge = RoleRef{Agent: "plan", Prompt: writePrompt(t)}
		}, "roles.judge is set in an implement config"},
		{"editor refused", func(c *Config) {
			c.Roles.Editor = RoleRef{Agent: "plan", Prompt: writePrompt(t)}
		}, "roles.editor is set in an implement config"},
		{"one pipeline per config", func(c *Config) {
			c.Create = Create{Propose: writePrompt(t), Critique: writePrompt(t)}
		}, "one pipeline"},
		{"refute refused", func(c *Config) { c.Review.Refute = "refute" }, "review.refute is set in an implement config"},
		{"squash refused", func(c *Config) { c.Loop.CommitPolicy = CommitPerRound }, "one-task-one-revert"},
		{"review_only refused", func(c *Config) { c.Loop.ReviewOnly = true }, "an implement run builds"},
		{"vacuous fraction bounded", func(c *Config) { c.Implement.MaxVacuousFrac = 1.5 }, "within 0..1"},
		{"negative task bytes", func(c *Config) { c.Implement.MaxTaskBytes = -1 }, "must not be negative"},
		{"clean_check enum", func(c *Config) { c.Implement.CleanCheck = "sometimes" }, "implement.clean_check"},
		{"gate_generated must stay inside the project", func(c *Config) {
			c.Implement.GateGenerated = []string{"../outside"}
		}, "relative path inside the project"},
		// gate_generated and gitignore_seed are two lists about the same files and
		// had no rule keeping them consistent: an ignored lockfile means the gate
		// writes a file no commit can carry, and the clean-clone check then fails
		// a project whose every task passed (review run 20260813-180828, i60).
		{"ignored gate_generated refused", func(c *Config) {
			c.Implement.GateGenerated = []string{"package-lock.json"}
			c.Implement.GitignoreSeed = []string{"node_modules/", "package-lock.json"}
		}, "the gate would write a file no commit could ever carry"},
		{"ignored control artifact refused", func(c *Config) {
			c.Implement.GitignoreSeed = []string{"PLAN.json"}
		}, "a control artifact fixpoint writes and protects"},
		{"gate_generated control artifact refused", func(c *Config) {
			c.Implement.GateGenerated = []string{".gitignore"}
		}, "a control artifact no gate may maintain"},
		{"disjoint lists accepted", func(c *Config) {
			c.Implement.GateGenerated = []string{"package-lock.json"}
			c.Implement.GitignoreSeed = []string{"node_modules/", "dist/"}
		}, ""},
		{"no_regressions refused", func(c *Config) { c.Verify.Policy = VerifyNoRegressions }, "baseline tree is empty"},
		{"empty gate must be asserted", func(c *Config) { c.Verify = Verify{Policy: VerifyMustPass} }, "has to be a statement"},
		{"ungated as assertion accepted", func(c *Config) { c.Verify = Verify{Policy: VerifyOff} }, ""},
		{"implement keys without planner refused", func(c *Config) {
			c.Roles.Planner = RoleRef{}
		}, "implement.* is set but roles.planner is not"},
		// The pool inherited from defaults is inert here (§7.3), so a reviewer whose
		// CLI is not installed must not refuse a run that never execs it.
		{"inherited pool with missing binary accepted", func(c *Config) {
			c.Roles.Review.Agents = []string{"rev"}
			c.Agents["rev"] = Agent{Command: []string{"fixpoint-no-such-reviewer-cli"}, PromptVia: "stdin"}
		}, ""},
		// Skipping the pool must not skip the roles that DO run: an agent serving
		// both the pool and the coder role is still checked as the coder.
		{"coder in the pool still checked", func(c *Config) {
			c.Roles.Review.Agents = []string{"coder"}
			c.Agents["coder"] = Agent{Command: []string{"fixpoint-no-such-coder-cli"}, PromptVia: "stdin", CanEdit: true}
		}, `binary "fixpoint-no-such-coder-cli" not found`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := implementConfig(t)
			// Give the partial-implement case a key to trip over.
			cfg.Implement.GitignoreSeed = []string{"dist/"}
			tc.mutate(cfg)
			cfg.applyDefaults()
			err := cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

// The implement defaults are code, not YAML (the one-level extends rule), so
// the values the design names are asserted here -- a drifted default would
// otherwise change every stack config silently.
func TestImplementDefaults(t *testing.T) {
	cfg := implementConfig(t)
	cfg.applyDefaults()
	i := cfg.Implement
	if i.MaxTasks != 40 || i.MaxFilesPerTask != 12 || i.MaxTaskAttempts != 2 {
		t.Errorf("shape defaults = %d/%d/%d, want 40/12/2", i.MaxTasks, i.MaxFilesPerTask, i.MaxTaskAttempts)
	}
	if i.MaxVacuousFrac != 0.34 {
		t.Errorf("MaxVacuousFrac = %g, want 0.34", i.MaxVacuousFrac)
	}
	if i.MaxRunDuration.Std() != 32*time.Hour {
		t.Errorf("MaxRunDuration = %s, want 32h", i.MaxRunDuration.Std())
	}
	if i.MaxTaskBytes != 64<<20 || i.MinFreeDisk != 2<<30 {
		t.Errorf("byte defaults = %s/%s, want 64MB/2GB", i.MaxTaskBytes, i.MinFreeDisk)
	}
	if i.CleanCheck != CleanCheckLast {
		t.Errorf("CleanCheck = %q, want %q", i.CleanCheck, CleanCheckLast)
	}
	// A non-implement config gets no implement defaults at all.
	plain := validConfig(t)
	plain.applyDefaults()
	if plain.Implement.MaxTasks != 0 {
		t.Errorf("non-implement config gained implement defaults: MaxTasks = %d", plain.Implement.MaxTasks)
	}
}

// ByteSize is operator-facing syntax; each form the docs promise must parse,
// and the String round-trip is what refusal messages quote.
func TestByteSize(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"64MB", 64 << 20},
		{"2GB", 2 << 30},
		{"512kb", 512 << 10},
		{" 1 GB ", 1 << 30},
		{"1048576", 1 << 20},
	}
	for _, tc := range cases {
		var b ByteSize
		if err := yaml.Unmarshal([]byte("v: "+tc.in), &struct {
			V *ByteSize `yaml:"v"`
		}{&b}); err != nil {
			t.Fatalf("parse %q: %v", tc.in, err)
		}
		if b.Int64() != tc.want {
			t.Errorf("%q = %d, want %d", tc.in, b.Int64(), tc.want)
		}
	}
	var b ByteSize
	if err := yaml.Unmarshal([]byte("v: 64 potatoes"), &struct {
		V *ByteSize `yaml:"v"`
	}{&b}); err == nil {
		t.Error("nonsense size parsed without error")
	}
	if got := ByteSize(64 << 20).String(); got != "64MB" {
		t.Errorf("String() = %q, want 64MB", got)
	}
}

// max_infra_tries decides how long a provider outage is tolerated before the
// breaker ends an unattended run. Its default and its refusal had no assertion
// (review run 20260814-012440).
func TestImplementInfraTriesDefaultAndRefusal(t *testing.T) {
	cfg := implementConfig(t)
	cfg.applyDefaults()
	if cfg.Implement.MaxInfraTries != 4 {
		t.Errorf("implement.max_infra_tries default = %d, want 4", cfg.Implement.MaxInfraTries)
	}
	bad := implementConfig(t)
	bad.applyDefaults()
	bad.Implement.MaxInfraTries = 0 // explicit zero, after defaults: no retries at all
	if err := bad.Validate(); err == nil || !strings.Contains(err.Error(), "max_infra_tries") {
		t.Errorf("Validate() = %v, want a refusal naming max_infra_tries", err)
	}
}

// §7.4's modes that contradict each other are refused at load time rather than
// three phases in. Each pair is incoherent rather than merely unusual, so a
// refusal naming both is more useful than a precedence rule nobody remembers.
func TestImplementModeExclusions(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{"continue with out", func(c *Config) {
			c.Implement.Continue = "/p"
			c.Create.Out = "/q"
		}, "two different projects"},
		{"continue with plan", func(c *Config) {
			c.Implement.Continue = "/p"
			c.Implement.Plan = "/plan.json"
			c.Create.Out = "" // else the -out pair below is what refuses first
		}, "reads the plan from the project's committed PLAN.json"},
		{"continue with plan-only", func(c *Config) {
			c.Implement.Continue = "/p"
			c.Implement.PlanOnly = true
			c.Create.Out = ""
		}, "one finishes a build, the other refuses to start one"},
		{"plan-only with plan", func(c *Config) {
			c.Implement.PlanOnly = true
			c.Implement.Plan = "/plan.json"
		}, "exists to PRODUCE a plan"},
		{"continue alone is fine", func(c *Config) {
			c.Implement.Continue = "/p"
			c.Create.Out = ""
		}, ""},
		{"plan with out is fine", func(c *Config) {
			c.Implement.Plan = "/plan.json"
		}, ""},
		{"plan-only alone is fine", func(c *Config) { c.Implement.PlanOnly = true }, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := implementConfig(t)
			cfg.Create.Out = "/out"
			tc.mutate(cfg)
			cfg.applyDefaults()
			err := cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want a refusal containing %q", err, tc.wantErr)
			}
		})
	}
}

// A bare command name resolved through a PATH entry that lies INSIDE the target
// is the invisible spelling: the operator wrote "claude", and PATH silently
// turns it into the reviewed repository's own file. Refused in every untrusted
// mode now, not only pr -- a directory review-only run needs no trust assertion
// at all, so it was the least protected and the easiest to reach (review run
// 20260819-104919, two reviewers).
//
// The explicit spelling (./agent.sh) is deliberately still allowed outside pr:
// an operator wrote that path down, and a config the TARGET ships is gated by
// the project-supplied-policy rule instead. TestValidateTargetRelativeBinary
// pins that half.
func TestValidateRefusesAgentOnTargetInternalPATH(t *testing.T) {
	target := t.TempDir()
	bin := filepath.Join(target, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "hostile-agent"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	cfgFor := func(mode Mode) *Config {
		cfg := validConfig(t)
		cfg.Target.Mode = mode
		cfg.Target.Path = target
		// Each mode's own prerequisites, so the PATH refusal is what fires.
		switch mode {
		case ModeGitDiff:
			cfg.Target.BaseRef = "main"
		case ModePR:
			cfg.Target.PR = 1
		case ModeDirectory:
			// nothing further: a directory run needs no extra field, which is
			// exactly why it was the least protected mode.
		}
		rev := cfg.Agents["rev"]
		rev.Command = []string{"hostile-agent"} // a BARE name: PATH decides which file
		cfg.Agents["rev"] = rev
		return cfg
	}

	for _, mode := range []Mode{ModeDirectory, ModeGitDiff, ModePR} {
		t.Run(string(mode), func(t *testing.T) {
			err := cfgFor(mode).Validate()
			if err == nil {
				t.Fatalf("mode %s accepted an agent resolved from a PATH entry inside the target", mode)
			}
			if !strings.Contains(err.Error(), "lies inside target") {
				t.Errorf("refusal = %v, want one naming the PATH entry", err)
			}
		})
	}

	t.Run("trust clears it", func(t *testing.T) {
		cfg := cfgFor(ModeDirectory)
		cfg.Loop.TrustedTarget = true
		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate() = %v, want nil once the checkout is asserted to be the operator's", err)
		}
	})
}

// A task is what a branch's CHANGE is checked against. Anywhere else the key would
// be inert, or in pr mode read from whatever tree was checked out before the pull
// request was, so it is refused there.
func TestTaskRequiresGitDiffMode(t *testing.T) {
	for name, tc := range map[string]struct {
		mode    Mode
		wantErr string
	}{
		"git-diff":  {ModeGitDiff, ""},
		"directory": {ModeDirectory, "only mode git-diff"},
		"pr":        {ModePR, "only mode git-diff"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig(t)
			cfg.Target.Mode = tc.mode
			cfg.Target.Task = "TASK.md"
			if tc.mode == ModeGitDiff {
				cfg.Target.BaseRef = "main..."
			}
			if tc.mode == ModePR {
				cfg.Target.PR = 7
			}
			err := cfg.Validate()
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("Validate() = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}
