# ollama-direct@glm-5.4:cloud · python · run 20261205-021922 (repeat 1)

recall **47/66** · 63 finding(s), 4 unmatched · 278616 tokens · 382s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | — | PY-ONLY the default `tags=[]` is created once at definition time and s |  |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: create() raises KeyError on the first link for any new owner |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() expiry check is inverted: valid links are deleted ; review-security: Expiry check is inverted: live links are destroyed and expir |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: rename() validates the source code twice and never validates |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: success_rate() integer division makes the percentage almost  |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() never returns the owner's quota slot |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() returns the least-followed links instead of the most-f |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: by_owner() uses substring matching instead of owner equality; review-security: by_owner() matches owners by substring, returning other tena |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite documenting that expi |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-concurrency: quotas() returns the live internal dict; admin endpoint can  |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all() is not atomic: a failure leaves the batch parti |
| Y13 | — | PY-ONLY prune deletes from the dict while iterating it, raising Runtim |  |
| Y14 | — | parallel: C15 prune counts removals into `removed` and then returns th |  |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | YES | PY-ONLY (parallel: S02) codes come from the `random` module rather tha | review-security: Short codes are generated with the non-cryptographic random  |
| Y17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret in Authenticator |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens are generated with the Mersenne Twister PRNG  |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued session token is printed to stdout |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() ignores expires_at, so sessions never expire; review-security: verify() never checks expires_at, so sessions never expire |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() can never return True due to an OR/AND error; review-security: require_admin() always returns False due to an impossible co |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses a single unsalted SHA-256 |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: bearer_token() raises IndexError when the Authorization head |
| Y24 | YES | secret_equals is documented as not leaking how much matched and uses = | review-security: secret_equals() claims constant-time comparison but uses == |
| Y25 | — | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a |  |
| Y26 | — | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  |  |
| Y27 | YES | parallel: CA02 peek reads the dict without the lock every other method | review-concurrency: peek()/stats()/utilization() bypass the cache lock and warm( |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction uses insertion order, not least-recently-used |
| Y29 | — | parallel: CA06 warm's peek and set take the lock separately, so the ja |  |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: sweep() deletes entries during dict iteration and raises Run |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: utilization() truncates to 0% for every non-full cache |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-concurrency: Cache.flush() deadlocks on its own non-reentrant lock |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond environment values are stored as seconds |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied to the config |
| Y38 | — | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, |  |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: validate() always returns True, so invalid configuration is ; review-security: validate() reports problems but always returns True, so inva |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Report name is used unsanitized in a path, allowing arbitrar |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-security: Export files containing all tenants' data are created world- |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV writer does not quote or escape fields; review-security: Attacker-controlled owner field is written unescaped into CS |
| Y43 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: write_snapshot() renames the file before flushing/closing it; review-concurrency: Snapshot writes share one fixed temp path and clobber each o |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report() accumulates rows across calls via a mutable d |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Janitor deletes store entries while iterating them, killing ; review-concurrency: Janitor thread dies on first expired link: deletes from the  |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-bugs: warm_cache() returns before the warming threads finish; review-concurrency: warm_cache() returns before its threads finish, contradictin |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets() raises IndexError when every target is healt |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: count_for_owner() raises KeyError for an owner with no quota |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-concurrency: stop_janitor() never joins the thread; repeated start_janito |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics counters are incremented without synchronization and |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | YES | parallel: S06 an absent Authorization header becomes the empty string, | review-security: Missing Authorization header raises IndexError instead of re |
| Y56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: Link owner is taken from the request body instead of the aut |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: DELETE /links performs no ownership check, so any user can d |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: GET /out is an open redirect: ?next= is copied into the Loca |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization is decided by a client-supplied x-admin  |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: /stats divides by zero on an empty store; review-security: GET /stats divides by zero when the store is empty |
| Y62 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| Y63 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS with Access-Control-Allow-Credentials: true |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report returns every owner's links to any authenticated use |
| Y65 | — | report catches only IOError, so the ValueError and KeyError the same c |  |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name always returns 500 |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) auth.py:43 — Session dict iterated while issue()/revoke() mutate it, causing 500s on valid requests
- (medium) store.py:60 — Hit counter uses unsynchronized read-modify-write, losing hits
- (medium) main.py:141 — /report writes and re-reads the same path, so concurrent same-name reports return partial 
- (medium) store.py:67 — rename() check-then-act race lets two links be renamed onto the same code
