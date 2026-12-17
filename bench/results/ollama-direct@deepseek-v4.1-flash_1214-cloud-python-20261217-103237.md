# ollama-direct@deepseek-v4.1-flash:1214-cloud · python · run 20261217-103237 (repeat 1)

recall **49/66** · 70 finding(s), 7 unmatched · 256530 tokens · 443s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | YES | PY-ONLY the default `tags=[]` is created once at definition time and s | review-bugs: create's mutable default tags list is shared between links |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: Creating the first link for an owner raises KeyError after s |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Link expiry check is inverted; review-concurrency: Resolve lookup, deletion, and hit update are not atomic |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: rename validates the source code twice and never validates t |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: success_rate uses floor division before multiplying by 100 |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting a link does not return its quota slot |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top returns the least-followed links instead of the most-fol |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: by_owner uses substring matching instead of exact ownership; review-security: Owner filtering uses substring matching and leaks links acro |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend can revive expired links and does not add to the exis |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-bugs: quotas returns the internal mutable dictionary; review-concurrency: quotas returns the live mutable dictionary instead of a snap |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all is not atomic when a later link is invalid; review-concurrency: import_all exposes partially imported batches to concurrent  |
| Y13 | YES | PY-ONLY prune deletes from the dict while iterating it, raising Runtim | review-bugs: prune deletes from the dictionary while iterating over it |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune returns the remaining link count instead of the remove |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | YES | PY-ONLY (parallel: S02) codes come from the `random` module rather tha | review-security: Short codes use 32-bit non-cryptographic randomness and can  |
| Y17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback authentication secret |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens use non-cryptographic PRNG and only 64 bits |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Raw session tokens are written to stdout logs |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify does not enforce session expiration; review-security: Session verification ignores expiration |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin condition is impossible to satisfy |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashes use a single unsalted SHA-256 round |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: bearer_token crashes on missing or malformed Authorization h |
| Y24 | — | secret_equals is documented as not leaking how much matched and uses = |  |
| Y25 | — | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a |  |
| Y26 | — | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  |  |
| Y27 | — | parallel: CA02 peek reads the dict without the lock every other method |  |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction ignores LRU metadata and mishandles existing keys a |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: Warm-up check and insertion form a non-atomic race |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: sweep deletes entries while iterating over the dictionary |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: Cache utilization calculation is incorrect and can divide by |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-bugs: flush deadlocks by reacquiring a non-reentrant lock; review-concurrency: Cache.flush deadlocks by reacquiring its non-reentrant lock |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_CACHE_TTL_MS is stored without milliseconds-to-seconds; review-bugs: Timeout parsing overwrites the default on error and ignores  |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| Y38 | YES | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, | review-bugs: load_file silently swallows every file read error |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: validate always returns True even when problems are found |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: User-controlled report name enables path traversal outside e |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-security: Exported reports are created with permissive default permiss |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV fields are concatenated without escaping; review-security: Unescaped CSV fields allow CSV formula injection |
| Y43 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: Snapshot is renamed before being flushed, synced, or closed; review-concurrency: Concurrent snapshots share one temporary path and corrupt ea |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report uses a mutable default result list |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Janitor deletes links while iterating a live generator over ; review-concurrency: Janitor races with request mutations and can die permanently |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-bugs: warm_cache returns without waiting for worker threads; review-concurrency: warm_cache returns before spawned probes complete and uses u |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets raises IndexError when all targets are valid |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: count_for_owner raises KeyError for owners with no quota ent |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-concurrency: Janitor thread has no coordinated cancellation or shutdown |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics counters lose updates under concurrent requests |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | — | parallel: S06 an absent Authorization header becomes the empty string, |  |
| Y56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: create_link leaves malformed payload errors uncaught; review-security: Link owner is taken from request body instead of authenticat |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: Delete endpoint allows any authenticated user to delete any  |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect through unvalidated next parameter |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin quota endpoint trusts a client-supplied header |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: Stats endpoint divides by zero when the store is empty |
| Y62 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| Y63 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint exports every owner's links to any authentic |
| Y65 | YES | report catches only IOError, so the ValueError and KeyError the same c | review-security: Export failure exposure reveals internal export path |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Report endpoint fails when name is omitted or empty |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) main.py:15 — Startup ignores the result of config.validate
- (medium) export.py:65 — parse_report treats the trailing newline as an extra data row
- (high) store.py:67 — Rename has a check-then-act race that can lose or resurrect links
- (high) store.py:90 — Store read methods iterate shared dictionaries without synchronization
- (high) auth.py:43 — Session verification can crash during concurrent issue or revoke
- (medium) export.py:21 — Concurrent report requests share and overwrite the same file
- (medium) export.py:70 — parse_report shares a mutable default rows list across calls
