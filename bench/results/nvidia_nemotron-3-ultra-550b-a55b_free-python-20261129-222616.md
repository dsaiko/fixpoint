# nvidia/nemotron-3-ultra-550b-a55b:free · python · run 20261129-222616 (repeat 1)

recall **43/66** · 66 finding(s), 10 unmatched · 206929 tokens · 1265s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | YES | PY-ONLY the default `tags=[]` is created once at definition time and s | review-concurrency: Store class has no locking on shared mutable state (links an |
| Y02 | — | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s |  |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiration logic in resolve() deletes valid links a; review-security: Inverted expiration logic deletes valid links |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: rename() validates 'frm' twice instead of validating both 'f |
| Y05 | YES | parallel: C04 page clamps end past the list length; Python slicing sil | review-bugs: page() off-by-one: end = len(all_links) + 1 causes index err |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: success_rate() integer division order makes it 0 for most ca; review-security: Integer division in success_rate returns only 0 or 100 |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() doesn't decrement quota counter, breaking quota sys; review-concurrency: Store.delete() doesn't decrement quota, leaking quota slots |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending (least hits first) but should return m |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: by_owner() uses substring match (owner in l.owner) instead o; review-security: Authorization bypass via substring match in by_owner |
| Y10 | — | parallel: C12 extend re-dates an already-expired link, resurrecting a  |  |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-concurrency: Store.quotas() returns internal dict reference, allowing ext |
| Y12 | — | parallel: C13 import_all stores as it validates, so a bad code leaves  |  |
| Y13 | YES | PY-ONLY prune deletes from the dict while iterating it, raising Runtim | review-bugs: prune() modifies dictionary during iteration causing Runtime; review-concurrency: Store.prune() modifies dict during iteration causing Runtime |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns len(self.links) (remaining) instead of remov |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | — | PY-ONLY (parallel: S02) codes come from the `random` module rather tha |  |
| Y17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret for session signing |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Non-cryptographic random used for session tokens |
| Y19 | — | parallel: S03 every issued session token is printed in cleartext |  |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() does O(n) linear search instead of O(1) dict lookup |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() logic always returns False because condition; review-security: Broken admin authorization check always returns False |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Weak password hashing: unsalted SHA-256 |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: bearer_token() assumes header contains space, crashes on emp; review-security: bearer_token() crashes on malformed header |
| Y24 | YES | secret_equals is documented as not leaking how much matched and uses = | review-security: Timing attack in secret_equals uses non-constant-time compar |
| Y25 | YES | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a | review-security: Bare except clause catches KeyboardInterrupt and SystemExit |
| Y26 | — | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  |  |
| Y27 | YES | parallel: CA02 peek reads the dict without the lock every other method | review-concurrency: Cache.peek() reads self.entries without lock, racing with wr |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: LRU eviction uses first dict key (insertion order) not least |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: Cache.warm() has TOCTOU race between peek() and set() |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: sweep() modifies dictionary during iteration causing Runtime; review-concurrency: Cache.sweep() modifies dict during iteration causing Runtime |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: utilization() calculation wrong: integer division order make; review-security: utilization calculation always returns 0 for normal usage |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-concurrency: Cache.flush() calls self.delete() while already holding the ; review-security: Deadlock in flush() due to nested lock acquisition |
| Y33 | YES | parallel: CA07 stats reads the hit counter outside the lock while get  | review-concurrency: Cache.stats() and utilization() read shared state without lo |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-security: Units mismatch: timeout parsed as milliseconds but stored as |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT parsed but never assigned to cfg.fetch_lim |
| Y38 | — | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, |  |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: validate() returns True even when configuration has problems; review-security: validate() returns True even when configuration is invalid |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Path traversal in export_csv via user-controlled name parame |
| Y41 | — | parallel: EX02 the report is written with default permissions and with |  |
| Y42 | — | parallel: EX03 CSV rows are built by string formatting, so a comma or  |  |
| Y43 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-security: Race condition in write_snapshot uses predictable temp file |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report() uses mutable default argument rows=[] causing; review-security: Mutable default argument in parse_report |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-concurrency: Janitor thread accesses store.links directly without synchro |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-concurrency: warm_cache() starts threads but never joins them - thread le |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets() returns problems[0] but raises IndexError if |
| Y50 | — | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo |  |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | — | the janitor thread is not a daemon and is never joined, so the interpr |  |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics counters incremented without atomicity or locks |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | YES | parallel: S06 an absent Authorization header becomes the empty string, | review-bugs: bearer_token() crashes with IndexError on missing/malformed  |
| Y56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Session token leaked in error response |
| Y57 | — | parallel: C28 the link owner is taken from the request body instead of |  |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-bugs: delete_link() doesn't verify ownership - any authenticated u |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect vulnerability in /out endpoint |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Weak admin authentication via header check |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: stats() divides by store.size() which can be zero causing Ze |
| Y62 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| Y63 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Dangerous CORS configuration allows credentials with wildcar |
| Y64 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| Y65 | — | report catches only IOError, so the ValueError and KeyError the same c |  |
| Y66 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) main.py:79 — redirect() bypasses cache entirely, using store.resolve() directly
- (high) store.py:121 — extend() replaces expiry with now+ttl instead of adding ttl to current expiry
- (high) auth.py:23 — Authenticator.sessions dict accessed concurrently without synchronization
- (high) store.py:49 — Store.resolve() has TOCTOU between expiry check and deletion
- (medium) worker.py:29 — Global _running flag not visible to janitor thread promptly; no graceful shutdown
- (critical) auth.py:43 — Timing attack in session verification
- (medium) worker.py:56 — Unbounded thread creation in warm_cache
- (medium) store.py:34 — Insufficient URL validation allows scheme confusion
- (low) main.py:79 — KeyError on missing query parameter in redirect
- (low) worker.py:37 — Thread visibility issue with _running flag
