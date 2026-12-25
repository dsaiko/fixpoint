# mistralai/mistral-5-flash · python · run 20261225-015540 (repeat 1)

recall **50/66** · 77 finding(s), 9 unmatched · 128230 tokens · 557s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | YES | PY-ONLY the default `tags=[]` is created once at definition time and s | review-bugs: Default tags list is shared by all links |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: First link creation raises KeyError and leaves partial state |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry check is inverted and deletes valid links; review-concurrency: Concurrent resolves lose link-hit increments |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: Rename validates the source twice and never validates the de |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: Success rate floors the ratio before converting to percent |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting links never returns quota slots |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Leaderboard returns the least-followed links |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: Owner filtering uses substring matching; review-security: Owner lookup uses substring matching instead of isolation |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-bugs: Quota snapshot exposes the store's mutable dictionary |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Batch import is not atomic; review-concurrency: import_all exposes partial batches to concurrent readers |
| Y13 | YES | PY-ONLY prune deletes from the dict while iterating it, raising Runtim | review-bugs: Prune deletes links during dictionary iteration |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Imported links are omitted from quota counts; review-bugs: Prune returns the remaining count instead of the removal cou |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | YES | PY-ONLY (parallel: S02) codes come from the `random` module rather tha | review-security: Short-link codes are predictable and easily enumerable |
| Y17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens use predictable non-cryptographic randomness |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Full session tokens are written to logs |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Session expiration is never enforced; review-security: Expired sessions remain valid indefinitely |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Admin role check rejects every role |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are stored as fast unsalted SHA-256 hashes |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: Missing or malformed Authorization headers crash request han; review-security: Malformed Authorization headers cause unhandled exceptions |
| Y24 | — | secret_equals is documented as not leaking how much matched and uses = |  |
| Y25 | — | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a |  |
| Y26 | — | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  |  |
| Y27 | — | parallel: CA02 peek reads the dict without the lock every other method |  |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction ignores LRU timestamps and mishandles replacement |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: warm uses a non-atomic peek-then-set sequence |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: Cache sweep deletes entries during dictionary iteration |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: Cache utilization calculates only 0 or 100 percent |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-concurrency: flush self-deadlocks while holding the cache lock |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid timeout replaces the default with zero |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond duration settings are not converted |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: Fetch limit environment setting is discarded |
| Y38 | YES | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, | review-bugs: Configuration file loading swallows every error |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: Validation never rejects an invalid configuration |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: Report names allow path traversal and arbitrary CSV-file ove |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-concurrency: Concurrent same-name reports corrupt or partially read share; review-security: Sensitive exports are created without restrictive permission |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV fields are written without escaping; review-security: User-controlled fields permit CSV and spreadsheet-formula in |
| Y43 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: Owner names become unsanitized archive paths |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: Snapshot is renamed before buffered data is durable; review-bugs: Snapshot rename fails across filesystems |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: Report parser shares its default row list between calls; review-concurrency: parse_report shares one mutable result list across calls |
| Y46 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: Expiry janitor mutates the dictionary while iterating it; review-concurrency: Janitor iterates and mutates the store's live dictionary wit |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-concurrency: warm_cache returns before its worker threads finish |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: Target check crashes when there are no failures |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: Owner count crashes for owners without a quota entry |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-concurrency: Janitor shutdown neither wakes nor joins the worker |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Metrics updates lose concurrent increments |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | — | parallel: S06 an absent Authorization header becomes the empty string, |  |
| Y56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: Malformed create requests escape the intended error handling; review-security: Link ownership is taken from the request body |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: Any authenticated user can delete another owner's link |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Outbound endpoint is an open redirect |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization trusts a spoofable request heade |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: Stats crashes when the store is empty |
| Y62 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Valid uppercase codes become unresolvable |
| Y63 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: Reports silently omit links beyond the first thousand; review-security: Report endpoint discloses all tenants' links |
| Y65 | — | report catches only IOError, so the ValueError and KeyError the same c |  |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report name causes every unnamed export to fail |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) store.py:36 — Random code collisions overwrite existing links
- (medium) cache.py:57 — Cache warming skips expired entries
- (medium) config.py:94 — Zero cache size passes validation but crashes cache operations
- (medium) export.py:66 — Report parser creates bogus rows and corrupts comma-containing fields
- (medium) main.py:90 — Negative pagination values produce nonsensical slices
- (high) store.py:98 — Concurrent deletes can raise KeyError after both pass the lookup
- (high) store.py:90 — Live dictionary iteration races with concurrent store mutation
- (high) auth.py:43 — Session verification iterates a concurrently mutated dictionary
- (medium) store.py:67 — rename has a destination-check TOCTOU race that can lose links
