# codex@google/gemini-helium · python · run 20261225-022357 (repeat 1)

recall **57/66** · 88 finding(s), 8 unmatched · 308118 tokens · 363s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | YES | PY-ONLY the default `tags=[]` is created once at definition time and s | review-bugs: Store.create uses a mutable default argument for tags; review-concurrency: Store has no synchronization for self.links, self.quota, or  |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: Store.create raises KeyError for every new owner |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Store.resolve has an inverted expiry comparison; review-security: Inverted expiry check serves expired links and deletes activ |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: Store.rename validates frm twice and never validates to; review-security: rename validates frm twice and leaves destination code unval |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: Store.success_rate uses floor division instead of true divis |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Store.delete does not decrement the owner's quota |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Store.top returns the least-followed links instead of most-f |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: Store.by_owner performs a substring match instead of exact e; review-security: Substring owner matching in by_owner leaks other users' link |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store.extend revives already-expired links; review-security: extend allows reviving already-expired links |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-bugs: Store.quotas returns internal mutable state instead of a sna; review-concurrency: Store.quotas() returns the live self.quota dict without copy |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Store.import_all is not atomic and fails to update quotas |
| Y13 | — | PY-ONLY prune deletes from the dict while iterating it, raising Runtim |  |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Store.prune mutates dict during iteration, returns remaining |
| Y15 | YES | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja | review-bugs: Store.find_expired returns a lazy generator over self.links. |
| Y16 | YES | PY-ONLY (parallel: S02) codes come from the `random` module rather tha | review-security: Short codes generated with predictable 32-bit random PRNG |
| Y17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Predictable session tokens generated with non-cryptographic  |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Plaintext bearer session tokens logged to stdout |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Authenticator.verify never checks session expiration; review-security: Session expiry is never enforced in Authenticator.verify |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin always returns False |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Unsalted single-pass SHA-256 used for password hashing |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: bearer_token crashes with IndexError on missing or malformed; review-security: Unvalidated bearer_token parsing crashes on missing or malfo |
| Y24 | YES | secret_equals is documented as not leaking how much matched and uses = | review-security: Non-constant-time comparison in secret_equals |
| Y25 | YES | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a | review-bugs: parse_lifetime uses a bare except clause |
| Y26 | YES | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  | review-bugs: Authenticator.revoke raises KeyError for unknown or already- |
| Y27 | YES | parallel: CA02 peek reads the dict without the lock every other method | review-concurrency: Cache.peek(), stats(), and utilization() read shared state w |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Cache.set evicts FIFO instead of LRU and evicts on overwrite |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: Check-then-act TOCTOU race in Cache.warm() |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: Cache.sweep deletes from self.entries while iterating; review-security: Cache.sweep mutates dict while iterating and crashes janitor |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: Cache.utilization uses floor division and divides by zero wh |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-bugs: Cache.flush deadlocks unconditionally on self.lock; review-concurrency: Self-deadlock in Cache.flush() acquiring non-reentrant Lock  |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_TIMEOUT_MS sets timeout to 0 on parse error and treats; review-bugs: LINKD_CACHE_TTL_MS assigns milliseconds to a seconds field w |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is never stored in cfg.fetch_limit |
| Y38 | YES | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, | review-bugs: load_file leaks the file handle and swallows all exceptions |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: config.validate always returns True on invalid configuration; review-security: validate always returns True and bad timeout env silently di |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Path traversal in export_csv allows arbitrary .csv write |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-security: Sensitive CSV exports created with default world-readable pe |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV exports do not escape commas, quotes, or newlines; review-security: CSV formula injection and unescaped output in export_csv and |
| Y43 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: Path traversal via unvalidated owner name in archive_all |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: write_snapshot renames an unflushed, unclosed temp file acro; review-concurrency: write_snapshot() races on fixed /tmp/linkd-snapshot.json and |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report uses a mutable default argument; review-security: Mutable default argument in parse_report leaks prior report  |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Janitor crashes on dict mutation and leaks owner quotas; review-concurrency: Janitor deletes from store.links while iterating a live gene |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-bugs: warm_cache returns before its worker threads finish; review-concurrency: warm_cache() spawns non-daemon threads without joining them |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets raises IndexError when no target fails |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: count_for_owner raises KeyError for owners without links |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-bugs: Janitor cannot be restarted and blocks clean shutdown; review-concurrency: Non-daemon janitor thread uses uninterruptible sleep and sto |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Unsynchronized Metrics counters lose updates and produce tor |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | — | parallel: S06 an absent Authorization header becomes the empty string, |  |
| Y56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Unknown bearer token reflected in 401 response body |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: create_link accepts untrusted owner from request body |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: Missing ownership check (IDOR) in delete_link |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect and potential header injection in /out |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint trusts client-supplied X-Admin header |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: stats raises ZeroDivisionError when the store is empty; review-concurrency: stats() computes hits_per_link from two separate unsynchroni |
| Y62 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: redirect lowercases codes, breaking links renamed with upper |
| Y63 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Insecure CORS wildcard paired with Allow-Credentials |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint exports every owner's links to any authentic |
| Y65 | YES | report catches only IOError, so the ValueError and KeyError the same c | review-security: Export directory and raw IOError details leaked in /report e |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report fails with 500 when the name query parameter is empty; review-concurrency: Concurrent /report requests race on the same CSV file betwee |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) cache.py:41 — Cache.set raises IndexError when limit is 0
- (medium) cache.py:35 — Cache.peek reports expired entries as cached
- (medium) export.py:58 — File handles are leaked in export.py
- (medium) export.py:63 — parse_report emits a bogus row for the trailing newline
- (high) auth.py:43 — Unsynchronized iteration over Authenticator.sessions races with issue() and revoke()
- (critical) export.py:58 — Path traversal in read_report allows arbitrary .csv read
- (medium) store.py:34 — Weak URL validation allows control characters and CRLF injection
- (medium) export.py:52 — Audit log injection and default permissions in append_audit
