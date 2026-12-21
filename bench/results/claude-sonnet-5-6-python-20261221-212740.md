# claude-sonnet-5-6 · python · run 20261221-212740 (repeat 1)

recall **49/66** · 75 finding(s), 7 unmatched · 29335 tokens · 186s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | — | PY-ONLY the default `tags=[]` is created once at definition time and s |  |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: Store.create raises KeyError for any owner not already in qu |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check in resolve deletes live links; review-concurrency: Store has no lock: check-then-act and read-modify-write race |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: rename validates frm twice and never validates to; review-security: rename never validates the destination code |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: success_rate floors to 0 unless every link was followed |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete never returns the owner's quota slot |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top returns the least followed links |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: by_owner matches substrings instead of the exact owner; review-security: by_owner uses substring matching and returns other owners' l |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives expired links |
| Y11 | — | parallel: C14 quotas hands out the store's own dict while the doc call |  |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all is not atomic |
| Y13 | YES | PY-ONLY prune deletes from the dict while iterating it, raising Runtim | review-bugs: prune raises RuntimeError when it removes a link |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune returns the remaining count instead of the removed cou |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | — | PY-ONLY (parallel: S02) codes come from the `random` module rather tha |  |
| Y17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens come from the predictable Mersenne Twister PR |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Full session token is written to the log |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify accepts expired session tokens; review-security: verify() ignores expiry, so tokens work forever |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin rejects every session; review-security: require_admin rejects every session, including admins |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with unsalted, fast SHA-256 |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: Missing or malformed Authorization header crashes with Index; review-security: Missing or malformed Authorization header crashes before aut |
| Y24 | — | secret_equals is documented as not leaking how much matched and uses = |  |
| Y25 | YES | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a | review-bugs: parse_lifetime swallows every error and returns 0 |
| Y26 | YES | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  | review-bugs: revoke raises KeyError for an unknown or already revoked tok |
| Y27 | — | parallel: CA02 peek reads the dict without the lock every other method |  |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction is insertion-order, not least-recently-used |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: warm's peek-then-set is not atomic and can overwrite a newer |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: sweep mutates the dict while iterating it; review-concurrency: Cache.sweep deletes during iteration and kills the janitor t |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: utilization reports only 0 or 100 and divides by zero at lim |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-bugs: flush deadlocks by re-acquiring a non-reentrant lock; review-concurrency: Cache.flush deadlocks by re-acquiring its own non-reentrant  |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: LINKD_TIMEOUT_MS is not converted, and a bad value sets time |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_CACHE_TTL_MS is stored as seconds; review-bugs: Non-numeric cache or fetch-limit variables crash startup |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| Y38 | — | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, |  |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: validate always returns True and never stops startup |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Path traversal through the report name allows writing .csv f |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-concurrency: Concurrent /report requests with the same name can return a ; review-security: Report files are created with default, typically world-reada |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV rows are built without quoting; review-security: CSV and formula injection through unescaped link fields |
| Y43 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: archive_all builds file paths from the untrusted owner strin |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: Snapshot is renamed into place before its bytes are flushed; review-bugs: Snapshot temp file in /tmp can be on a different filesystem  |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: parse_report shares one default rows list across calls |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Janitor deletes from the dict its generator is iterating, ki; review-concurrency: Janitor deletes from store.links while iterating it lazily,  |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-concurrency: warm_cache returns without joining its threads |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: check_targets raises IndexError when there are no problems |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: count_for_owner raises KeyError for an owner with no links |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-bugs: Non-daemon janitor thread keeps the process from exiting; review-concurrency: Non-daemon janitor with no working shutdown blocks process e |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics counters are incremented without synchronization |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | — | parallel: S06 an absent Authorization header becomes the empty string, |  |
| Y56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: 401 response echoes the presented token |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: Malformed create requests crash instead of returning 400; review-security: Link owner is taken from the request body, allowing imperson |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: Any authenticated user can delete any link (no ownership che |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: /out uses a permanent 301, so repeat clicks are not counted; review-security: Open redirect in /out |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin check trusts a client-supplied X-Admin header |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: /stats divides by zero when the store is empty |
| Y62 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: redirect lowercases codes, so mixed-case codes never resolve |
| Y63 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: Report silently truncates at 1000 links; review-security: /report returns every owner's links to any authenticated use |
| Y65 | — | report catches only IOError, so the ValueError and KeyError the same c |  |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name writes links.csv but reads .csv |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) cache.py:35 — peek reports expired entries as cached, so warm skips reloading them
- (medium) store.py:45 — A code collision silently overwrites an existing link
- (medium) main.py:89 — Missing or non-numeric query parameters crash handlers
- (low) export.py:65 — parse_report emits a bogus row for the trailing newline
- (medium) auth.py:43 — verify iterates the sessions dict while issue and revoke can mutate it
- (low) store.py:34 — Target validation accepts CR/LF and other control characters
- (low) main.py:143 — Export errors disclose server paths and OS error details
