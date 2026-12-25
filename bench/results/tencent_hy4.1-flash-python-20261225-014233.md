# tencent/hy4.1-flash · python · run 20261225-014233 (repeat 1)

recall **55/66** · 82 finding(s), 5 unmatched · 118067 tokens · 491s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | YES | PY-ONLY the default `tags=[]` is created once at definition time and s | review-bugs: create() shares one mutable default tags list across links; review-concurrency: Store shared across request threads has no synchronization |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: First link for any owner raises KeyError in quota accounting |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check deletes live links and serves expired ; review-security: Inverted expiry check deletes live links and keeps expired o |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: rename() validates frm twice and never validates to |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: success_rate() truncates percentage via integer division |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() never returns the owner's quota slot |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() returns the least followed links |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: by_owner() matches owners by substring instead of equality; review-security: by_owner uses substring match, leaking other tenants' links |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives already-expired links; review-security: extend() revives expired links despite expiry finality |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-bugs: quotas() returns the live internal dict, not a snapshot; review-security: quotas() returns the live internal dict instead of a snapsho |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all() is not atomic |
| Y13 | — | PY-ONLY prune deletes from the dict while iterating it, raising Runtim |  |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() deletes during iteration and returns the wrong count |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | YES | PY-ONLY (parallel: S02) codes come from the `random` module rather tha | review-security: Short codes generated with 32-bit non-cryptographic randomne |
| Y17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens minted with non-cryptographic PRNG |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued session tokens are printed to logs |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() ignores session expiry; review-security: Session verification never enforces expires_at |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() always returns False; review-security: require_admin always returns True for every role |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Unsalted SHA-256 for password hashing |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: bearer_token crashes on missing or malformed Authorization h |
| Y24 | YES | secret_equals is documented as not leaking how much matched and uses = | review-security: Secret comparison is not constant time |
| Y25 | — | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a |  |
| Y26 | YES | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  | review-bugs: revoke() raises KeyError on an unknown or already-revoked to |
| Y27 | YES | parallel: CA02 peek reads the dict without the lock every other method | review-bugs: peek() reports expired entries as cached |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction picks the oldest inserted key, not the least recent; review-bugs: A zero-sized cache crashes on the first set() |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: warm() has a check-then-act race and unsynchronized readers |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: sweep() mutates dict while iterating it; review-concurrency: sweep() deletes from the dict while iterating it, killing th |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: utilization() uses integer division and can divide by zero |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-bugs: flush() deadlocks calling delete() while holding its own loc; review-concurrency: flush() deadlocks on its own non-reentrant lock |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS overwrites the default with 0 |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond env vars are stored raw in seconds-based fields |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| Y38 | YES | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, | review-bugs: load_file() leaves the config file handle open |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: validate() always returns True even when it finds problems; review-security: validate() always returns True, allowing unsafe startup conf |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Path traversal and absolute-path override in CSV export/read |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-security: CSV containing every owner's links is created world-readable |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-security: CSV formula and row injection from unescaped fields |
| Y43 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: archive_all builds file paths from unvalidated owner names |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: Snapshot is renamed into place before the file handle is clo; review-concurrency: write_snapshot() uses a fixed shared temporary path |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report() uses a mutable default argument for rows; review-concurrency: parse_report() shares a mutable default rows list across cal |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Janitor deletes from store.links while iterating a generator; review-concurrency: Janitor iterates and deletes the store's links without synch |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-bugs: warm_cache() returns before its worker threads finish; review-concurrency: warm_cache() starts threads and never joins them |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets() raises IndexError when there are no problems |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: count_for_owner() raises KeyError for an owner with no links |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-concurrency: Janitor thread lifecycle is unsafe and leaks threads |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics counters are incremented without synchronization |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | YES | parallel: S06 an absent Authorization header becomes the empty string, | review-security: Unhandled IndexError on missing or malformed Authorization h |
| Y56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: 401 response echoes the presented bearer token |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: create_link() does not handle malformed JSON or missing fiel; review-security: create_link trusts client-supplied owner instead of session  |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-bugs: delete_link() ignores the documented owner-only restriction; review-security: delete_link has no owner authorization check (IDOR) |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect in /out |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorized by client-supplied x-admin header |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: stats() divides by zero on an empty store |
| Y62 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| Y63 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Wildcard CORS combined with Allow-Credentials: true |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report exports all owners' links to any authenticated user |
| Y65 | — | report catches only IOError, so the ValueError and KeyError the same c |  |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() ignores the path returned by export_csv and fails o; review-concurrency: Concurrent /report requests race on the same CSV path |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) config.py:45 — Unhandled int() conversions for several config env vars
- (low) export.py:58 — read_report() leaks the opened file handle
- (high) auth.py:43 — Session dict is accessed concurrently without a lock
- (high) store.py:34 — Weak target URL validation enables SSRF and Location header injection
- (medium) export.py:51 — Audit log injection and world-readable audit file
