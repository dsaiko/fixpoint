package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// shippedAgents parses every agent file in the repository's own bundle. The
// files are data, not code, so nothing else in the test suite would notice a
// flag being dropped from one of them.
func shippedAgents(t *testing.T) map[string]Agent {
	t.Helper()
	dir := filepath.Join("..", "..", projectBundleDir, agentsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	agents := make(map[string]Agent)
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != configExt {
			continue
		}
		// Generated per-run by bench/run.sh and gitignored: present whenever a
		// benchmark is running, but never shipped, so it is not this test's to
		// police (a copied baseline would double-count a real agent, and an
		// ollama candidate would demand a budget row per swept model).
		if e.Name() == "bench-candidate"+configExt {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		var a Agent
		if err := yaml.Unmarshal(b, &a); err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		agents[strings.TrimSuffix(e.Name(), configExt)] = a
	}
	if len(agents) == 0 {
		t.Fatalf("no agent files found under %s", dir)
	}
	return agents
}

// Every shipped agent that drives the claude CLI must pass
// `--setting-sources user` -- the coder included.
//
// claude runs with its working directory inside the target and by default also
// loads that directory's .claude/settings.json and .claude/settings.local.json.
// A SessionStart hook there is a shell command the CLI executes with the
// operator's full permissions BEFORE the model takes a turn, so it is not
// covered by the reviewer's missing permission-skip flag: a read-only reviewer
// pointed at a hostile PR would be arbitrary execution with its own credential
// in the environment. Review-only mode asserts no trust in the target, so this
// is the untrusted path fixpoint is meant for, not an exotic one.
//
// The coder is not exempt even though it auto-approves every tool request. A
// hook runs with no model in the loop and no tool request to approve, and the
// assertion a fix round requires does not cover it: in pr mode that is only
// -allow-untrusted-fix, which documents prompt-injection risk from an untrusted
// author, while `gh pr checkout` puts that author's settings file inside the
// worktree the coder runs in.
func TestShippedAgentsDoNotLoadTargetSettings(t *testing.T) {
	checked := 0
	for name, a := range shippedAgents(t) {
		argv := a.Argv()
		// Matches both spellings the bundle uses: `claude ...` directly, and the
		// ollama wrappers' `ollama launch claude -- ...`.
		if !slices.Contains(argv, "claude") {
			continue
		}
		checked++
		i := slices.Index(argv, "--setting-sources")
		if i < 0 || i+1 >= len(argv) {
			t.Errorf("agents/%s%s: claude agent without --setting-sources; it would load hooks, MCP servers and instructions from the target's .claude/settings.json", name, configExt)
			continue
		}
		for _, src := range strings.Split(argv[i+1], ",") {
			if src != "user" {
				t.Errorf("agents/%s%s: --setting-sources includes %q; only \"user\" is safe against a target-supplied settings file", name, configExt, src)
			}
		}
	}
	// A rename or an extension change must not turn this into a test that
	// silently inspects nothing.
	//
	// 13: claude-opus (judge, triage, planner, editor), claude-sonnet (the panel's
	// Anthropic seat; both were one file, `claude`, until 2026-10-08),
	// claude-coder, seven ollama-routed reviewers (minimax, deepseek,
	// kimi, glm-5.2, glm-5.3-flash, gemma4, beam) and three OpenRouter-routed ones
	// (kimi, glm, qwen). beam-ollama took the panel's ollama seat from
	// glm-5.3-flash on 2026-10-19 (v0.16.0), which had taken it from minimax on
	// 2026-09-14; the seat went to beam-ollama-codex and then beam-ollama-direct,
	// which both run the codex CLI and so are not counted here. glm-5.3-flash-ollama is a SEPARATE file from
	// glm-ollama, which is glm-5.2 and stays off the panel -- two tiers of one
	// family, not a rename. The
	// same model appearing under two routes is deliberate -- the route changes
	// caching and reasoning behavior that no other field records -- and both
	// routes drive the claude CLI, so both must carry --setting-sources. Agents
	// that lost their panel seat stay in the bundle: the seat is decided in
	// defaults.yaml, and a measured alternative is worth keeping ready.
	if want := 13; checked != want {
		t.Errorf("checked %d claude-backed agents, want %d -- update this test if the bundle gained or lost one", checked, want)
	}
}

// Every shipped agent must carry a prompt_budget, and carry the one its own
// comment justifies.
//
// 0 is the documented "no limit" default, so dropping or emptying the key is
// neither a parse error nor a validation error: it silently restores the
// behavior the budget exists to prevent -- the agent runs a full round of wall
// clock and returns "Prompt is too long", which looks like a crashed agent in the
// summary rather than a prompt fixpoint should never have built. Pinning the
// values (rather than only asserting > 0) makes a widening visible in the diff
// that does it.
func TestShippedAgentsCarryAPromptBudget(t *testing.T) {
	const (
		// In-house CLIs, run against a first-party endpoint: 900 kB against a
		// measured 434 kB maximum on this project. See claude-opus.yaml.
		local = 900_000
		// Agents served over someone else's HTTP endpoint, where a huge prompt is
		// also someone else's bill and rate limit. See kimi-ollama.yaml.
		remote = 400_000
		// prompt_via: arg cannot deliver more than Linux's 128 KiB per-argument
		// limit in the first place. See agy.yaml.
		onArgv = 128_000
	)
	// Keyed by file name, so a new agent file has to be added here -- the same
	// guard the claude-backed count above provides.
	want := map[string]int{
		"claude-opus":   local,
		"claude-sonnet": local,
		"claude-coder":  local,
		"codex":         local,
		// Bench candidates through the codex harness: codex.yaml with the model
		// swapped, so codex's budget. See bench/models.txt.
		"gpt-6-astra":       local,
		"gpt-6-astra-xhigh": local,
		"gpt-5.6-terra":     local,
		"gpt-6-sol":         local,
		"gpt-6.1-sol":       local,
		"gpt-6.1-terra":     local,
		"gpt-6.2-sol":       local,
		"gpt-6.2-astra":     local,
		"gpt-6.3-astra":     local,
		"agy":               onArgv,
		"deepseek-ollama":   remote,
		"gemma4-ollama":     remote,
		"glm-ollama":        remote,
		"kimi-ollama":       remote,
		"minimax-ollama":    remote,
		// The panel's ollama seat 2026-10-19 .. 2026-10-28: beam through the codex
		// harness. The budget is per ROUTE, so the ollama one.
		"beam-ollama-codex": remote,
		// The panel's ollama seat since 2026-10-28: the same model and harness
		// straight to ollama.com, no local server. Same backend, same budget.
		"beam-ollama-direct": remote,
		// beam through the claude harness: the ollama seat in v0.16.0 only.
		"beam-ollama": remote,
		// The ollama seat 2026-09-14 .. 2026-10-19, kept ready one word away.
		"glm-5.3-flash-ollama": remote,
		"glm-openrouter":       remote,
		"kimi-openrouter":      remote,
		"qwen-openrouter":      remote,
	}
	agents := shippedAgents(t)
	for name, a := range agents {
		w, ok := want[name]
		if !ok {
			t.Errorf("agents/%s%s: no expected prompt_budget for this agent -- add it to this test, and give the file a prompt_budget if it has none", name, configExt)
			continue
		}
		if a.PromptBudget != w {
			t.Errorf("agents/%s%s: prompt_budget is %d, want %d", name, configExt, a.PromptBudget, w)
		}
		if a.PromptBudget <= 0 {
			t.Errorf("agents/%s%s: prompt_budget is %d, which means no limit -- the runaway guard is off for this agent", name, configExt, a.PromptBudget)
		}
	}
	for name := range want {
		if _, ok := agents[name]; !ok {
			t.Errorf("agents/%s%s: expected by this test but not in the bundle -- drop it here if the agent was removed", name, configExt)
		}
	}
}

// Every shipped agent's environment is pinned by name, so widening one is a
// deliberate edit to this table rather than a quiet change to a YAML file.
//
// env.pass IS the credential boundary: everything outside it -- the operator's
// GitHub token, cloud credentials, database passwords -- is absent from the
// process, so a prompt-injected reviewer cannot quote what it cannot see. The
// existing shipped-agent tests covered prompt budgets and the claude
// settings-sources flag and never touched this, so making minimax-ollama an
// active reviewer relied on an allowlist nothing asserted (review run
// 20260814-012440).
func TestShippedAgentsPinTheirEnvironment(t *testing.T) {
	// The ollama route needs only the server address: the wrapped claude harness
	// authenticates to ollama, not to Anthropic, so an ANTHROPIC_API_KEY here
	// would be a credential handed to a third party for no reason.
	ollama := []string{"OLLAMA_HOST"}
	// The OpenRouter agents drive the claude CLI at a different base URL, which
	// is the one legitimate use of env.set here: a value fixpoint chooses, not a
	// credential it forwards. ANTHROPIC_API_KEY is deliberately absent from all
	// three -- it would take precedence over the auth token and silently bill
	// Anthropic for a model served by someone else.
	const openRouter = "https://openrouter.ai/api"
	want := map[string]struct {
		pass []string
		set  map[string]string
	}{
		"claude-opus":   {pass: []string{"ANTHROPIC_API_KEY"}},
		"claude-sonnet": {pass: []string{"ANTHROPIC_API_KEY"}},
		"claude-coder":  {pass: []string{"ANTHROPIC_API_KEY"}},
		"codex":         {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		// The Astra, Terra and GPT-6 Sol bench candidates are codex.yaml with the
		// model swapped, and see exactly what codex sees.
		"gpt-6-astra":       {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6-astra-xhigh": {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-5.6-terra":     {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6-sol":         {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6.1-sol":       {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6.1-terra":     {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6.2-sol":       {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6.2-astra":     {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"gpt-6.3-astra":     {pass: []string{"OPENAI_API_KEY", "CODEX_API_KEY"}},
		"agy":               {pass: []string{"GOOGLE_API_KEY", "GEMINI_API_KEY", "GOOGLE_APPLICATION_CREDENTIALS"}},
		"deepseek-ollama":   {pass: ollama},
		"gemma4-ollama":     {pass: ollama},
		"glm-ollama":        {pass: ollama},
		"kimi-ollama":       {pass: ollama},
		"minimax-ollama":    {pass: ollama},
		// The panel's ollama seat 2026-10-19 .. 2026-10-28. Sees OLLAMA_HOST and
		// nothing else -- no OpenAI credential, although it runs the codex CLI:
		// ollama configures the provider, and codex must not be able to fall back
		// to a first-party endpoint billed to the ChatGPT seat's account.
		"beam-ollama-codex": {pass: ollama},
		// The panel's ollama seat since 2026-10-28: the same codex harness pointed
		// at ollama.com itself. No server address, since there is no local server;
		// the key it needs instead is the one its provider block names, and no
		// OpenAI credential for the same reason as above.
		"beam-ollama-direct": {pass: []string{"OLLAMA_API_KEY"}},
		// beam through the claude harness: the ollama seat in v0.16.0 only.
		"beam-ollama": {pass: ollama},
		// The ollama seat 2026-09-14 .. 2026-10-19.
		"glm-5.3-flash-ollama": {pass: ollama},
		"glm-openrouter":       {pass: []string{"ANTHROPIC_AUTH_TOKEN"}, set: map[string]string{"ANTHROPIC_BASE_URL": openRouter}},
		"kimi-openrouter":      {pass: []string{"ANTHROPIC_AUTH_TOKEN"}, set: map[string]string{"ANTHROPIC_BASE_URL": openRouter}},
		"qwen-openrouter":      {pass: []string{"ANTHROPIC_AUTH_TOKEN"}, set: map[string]string{"ANTHROPIC_BASE_URL": openRouter}},
	}
	for name, a := range shippedAgents(t) {
		w, ok := want[name]
		if !ok {
			t.Errorf("agents/%s%s: no expected environment for this agent -- add it here, and think about what it is allowed to see", name, configExt)
			continue
		}
		if a.Env.InheritAll {
			t.Errorf("agents/%s%s: env.inherit_all is set, which hands this agent fixpoint's whole environment", name, configExt)
		}
		if !maps.Equal(a.Env.Set, w.set) {
			t.Errorf("agents/%s%s: env.set = %v, want %v", name, configExt, a.Env.Set, w.set)
		}
		if !slices.Equal(a.Env.Pass, w.pass) {
			t.Errorf("agents/%s%s: env.pass = %v, want exactly %v", name, configExt, a.Env.Pass, w.pass)
		}
		// No agent may be handed a credential for a provider it does not use.
		for _, v := range a.Env.Pass {
			if v == "ANTHROPIC_API_KEY" && !strings.HasPrefix(name, "claude") {
				t.Errorf("agents/%s%s: passes ANTHROPIC_API_KEY to a non-Anthropic route", name, configExt)
			}
		}
	}
}

// isCodexHarness reports whether an agent's own command drives the codex CLI.
// Derived from the file rather than listed, so a new codex-route candidate is
// covered the moment it lands in the bundle.
func isCodexHarness(a Agent) bool {
	argv := a.commandArgv()
	return len(argv) > 0 && filepath.Base(argv[0]) == "codex"
}

// Every agent any shipped config seats in the reviewer pool must be read-only,
// and a codex-harness one must be read-only BY ITS SANDBOX, not by declaration.
//
// Deliberately not a roster: who holds a seat is decided in defaults.yaml and
// changes on bench evidence, so pinning names here would make every seat change
// edit this test. The invariant is what a seat requires. can_edit: false alone is
// a claim -- Validate refuses the explicit write-granting flags, but a codex
// command that simply drops `--sandbox read-only` passes it and falls back to
// whatever ~/.codex/config.toml says, which may be workspace-write. For a panel
// reading hostile material that flag is the guard (review run 20260929-113519,
// i23).
func TestShippedReviewPoolIsReadOnly(t *testing.T) {
	bundleDir := filepath.Join("..", "..", projectBundleDir)
	paths, err := filepath.Glob(filepath.Join(bundleDir, "*"+configExt))
	if err != nil {
		t.Fatal(err)
	}
	pool := map[string]string{} // agent -> a config that seats it
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), configExt)
		// The bench configs seat bench-candidate, which bench/run.sh generates per
		// run and never ships -- see shippedAgents.
		if strings.HasPrefix(name, "bench-") {
			continue
		}
		l, err := LoadBundle(&Resolver{Bundles: []string{bundleDir}}, name, "", Overrides{})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		rv := l.Config.Roles.Review
		for _, a := range rv.Agents {
			pool[a] = name
		}
		for _, lens := range rv.Prompts {
			if lens.Agent != "" {
				pool[lens.Agent] = name
			}
		}
	}
	if len(pool) == 0 {
		t.Fatal("no shipped config seats a reviewer; this test would inspect nothing")
	}
	agents := shippedAgents(t)
	for name, from := range pool {
		a, ok := agents[name]
		if !ok {
			t.Errorf("%s seats reviewer %q, which has no agents/%s%s", from, name, name, configExt)
			continue
		}
		if a.CanEdit {
			t.Errorf("agents/%s%s: seated as a reviewer by %s but declares can_edit: true", name, configExt, from)
		}
		argv := a.Argv()
		if flag := permissionBypassFlag(argv); flag != "" {
			t.Errorf("agents/%s%s: seated as a reviewer by %s but passes %s", name, configExt, from, flag)
		}
		if !isCodexHarness(a) {
			continue
		}
		readOnly := slices.Contains(argv, "--sandbox=read-only")
		for i, tok := range argv {
			if (tok == "--sandbox" || tok == "-s") && i+1 < len(argv) && argv[i+1] == "read-only" {
				readOnly = true
			}
		}
		if !readOnly {
			t.Errorf("agents/%s%s: codex reviewer seated by %s without --sandbox read-only; can_edit: false is then a claim the CLI does not enforce", name, configExt, from)
		}
	}
}

// Every codex-harness agent must name where codex puts its failure reason.
//
// Without usage.error_text a failed codex session is explained by its last
// narration ("exit status 1: I'm reviewing the Maven wiring...") instead of the
// turn.failed error -- the misreport that hid the 2026-09-23 credits blackout. The
// key is optional in general, so nothing but this test notices it missing from a
// new candidate or dropped from an existing file (review run 20260929-113519, i26).
func TestShippedCodexAgentsReportTheirErrorText(t *testing.T) {
	checked := 0
	for name, a := range shippedAgents(t) {
		if !isCodexHarness(a) {
			continue
		}
		checked++
		if a.Usage.Format != "jsonl" {
			t.Errorf("agents/%s%s: usage.format = %q, want jsonl (codex --json streams JSONL)", name, configExt, a.Usage.Format)
		}
		if a.Usage.ErrorText != "error.message" {
			t.Errorf("agents/%s%s: usage.error_text = %q, want error.message -- a failed session would be explained by its last narration", name, configExt, a.Usage.ErrorText)
		}
	}
	if checked == 0 {
		t.Fatal("no codex-harness agent found; the detection broke, or the bundle lost every codex route")
	}
}

// A key handed to codex for its provider must not reach the model's shell.
//
// env.pass keeps every other secret out of the process, but the variable a
// provider block names in env_key has to be IN it, and codex passes its
// environment on to the commands the model runs: probed 2026-10-28, a reviewer
// running `env` saw OLLAMA_API_KEY unless shell_environment_policy.exclude named
// it. A prompt-injected reviewer could then quote the key into a finding.
func TestShippedCodexProviderKeysStayOutOfTheShell(t *testing.T) {
	checked := 0
	for name, a := range shippedAgents(t) {
		if !isCodexHarness(a) {
			continue
		}
		argv := a.Argv()
		var excluded string
		for _, tok := range argv {
			if v, ok := strings.CutPrefix(tok, "shell_environment_policy.exclude="); ok {
				excluded = v
			}
		}
		for _, tok := range argv {
			_, key, ok := strings.Cut(tok, ".env_key=")
			if !ok || !strings.HasPrefix(tok, "model_providers.") {
				continue
			}
			checked++
			if !strings.Contains(excluded, `"`+strings.Trim(key, `"`)+`"`) {
				t.Errorf("agents/%s%s: codex provider reads %s, but shell_environment_policy.exclude does not name it; the model's shell would see the key", name, configExt, key)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no codex agent with a provider env_key found; this test would inspect nothing")
	}
}

// A codex reviewer must not load the operator's ~/.codex/config.toml.
//
// That file is the Codex desktop app's as much as the CLI's: by 2026-10-28 it
// carried MCP servers and plugins for Computer Use, a browser and Atlassian, and
// `--sandbox read-only` confines the shell, not MCP tools. In bench run
// 20261029-094128 two lenses whose shell had failed to start called the Computer
// Use server and tried to open Terminal and VS Code; macOS refusing was all that
// stopped them. --ignore-user-config drops the file (and with it any server added
// later) while auth still reads CODEX_HOME. Agents launched through `ollama
// launch` are not codex-harness by argv[0] and cannot take the flag: their
// provider arrives as a profile layer, which it drops too.
//
// The file is not the whole surface. The ChatGPT login brings its own apps server
// (codex_apps: Sites create and deploy, Spaces pages and sharing, plugin
// management -- 88 tools in a 2026-10-29 probe with the flag set), so every agent
// that drives codex, the `ollama launch` ones included, switches that feature off.
func TestShippedCodexAgentsIgnoreUserConfig(t *testing.T) {
	checked := 0
	for name, a := range shippedAgents(t) {
		argv := a.Argv()
		launched := len(argv) > 2 && filepath.Base(argv[0]) == "ollama" && argv[1] == "launch" && argv[2] == "codex"
		if !isCodexHarness(a) && !launched {
			continue
		}
		checked++
		if !launched && !slices.Contains(argv, "--ignore-user-config") {
			t.Errorf("agents/%s%s: codex runs without --ignore-user-config, so the reviewer inherits every MCP server and plugin in ~/.codex/config.toml", name, configExt)
		}
		if !slices.Contains(argv, "features.apps=false") {
			t.Errorf("agents/%s%s: codex runs without -c features.apps=false, so the reviewer can reach the ChatGPT account's apps (Sites deploy, Spaces sharing)", name, configExt)
		}
	}
	if checked == 0 {
		t.Fatal("no codex-harness agent found; the detection broke, or the bundle lost every codex route")
	}
}

// Every shipped read-only agent whose CLI sandboxes itself must say what its
// command becomes inside a wrapper. Without it, -sandbox builtin leaves codex's
// own sandbox on inside bubblewrap or sandbox-exec, where it cannot start, and
// every command the reviewer runs fails: a panel that reports clean because its
// codex seat could not look at anything.
func TestShippedSelfSandboxingAgentsDeclareWhenSandboxed(t *testing.T) {
	for name, a := range shippedAgents(t) {
		if a.CanEdit || !slices.Contains(a.Command, "--sandbox read-only") {
			continue
		}
		if got := a.WhenSandboxed.Replace["--sandbox read-only"]; got != "--sandbox danger-full-access" {
			t.Errorf("%s: when_sandboxed.replace[\"--sandbox read-only\"] = %q, want \"--sandbox danger-full-access\"", name, got)
		}
		if err := a.WhenSandboxed.validate(name, a.Command); err != nil {
			t.Error(err)
		}
	}
}

// The shipped wrapper must sit where -sandbox builtin looks for it.
func TestShippedBundleCarriesTheBuiltinWrapper(t *testing.T) {
	p := filepath.Join("..", "..", projectBundleDir, filepath.FromSlash(builtinSandboxRel))
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		t.Fatalf("%s: %v; -sandbox builtin would fail on every install", p, err)
	}
}
