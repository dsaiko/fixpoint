# gpt-6.3-astra · python · run 20261212-143912 (repeat 1)

recall **50/66** · 82 finding(s), 16 unmatched · 149602 tokens · 333s

| seed | found | note | matched by |
|---|---|---|---|
| Y01 | — | PY-ONLY the default `tags=[]` is created once at definition time and s |  |
| Y02 | YES | PY-ONLY (parallel: C01) the quota dict has no entry for a new owner, s | review-bugs: Creating a link for a new owner raises KeyError after storin |
| Y03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link deletes it and expired links remain us; review-security: Resolving a live link deletes it while expired links remain  |
| Y04 | YES | parallel: C03 rename validates `frm` twice; `to` is never validated | review-bugs: Rename validates the source twice and never validates the de |
| Y05 | — | parallel: C04 page clamps end past the list length; Python slicing sil |  |
| Y06 | YES | PY-ONLY (parallel: C05) floor division is applied before the multiply, | review-bugs: The success-rate metric discards all partial percentages |
| Y07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting links never restores their owners' quota counts |
| Y08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: The leaderboard returns the least followed links first |
| Y09 | YES | parallel: C11 by_owner uses `in`, a substring test, so one owner sees  | review-bugs: Owner filtering matches substrings instead of exact owners; review-security: Substring ownership matching returns other users' links |
| Y10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link can shorten its lifetime or revive an expir |
| Y11 | YES | parallel: C14 quotas hands out the store's own dict while the doc call | review-bugs: The quota snapshot exposes mutable store state |
| Y12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: A failed batch import leaves partially applied changes; review-concurrency: Concurrent readers can observe partially imported batches |
| Y13 | YES | PY-ONLY prune deletes from the dict while iterating it, raising Runtim | review-bugs: Pruning fails after deleting the first expired link |
| Y14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Successful imports leave per-owner counts stale; review-bugs: Prune returns the number of remaining links instead of remov |
| Y15 | — | PY-ONLY find_expired returns a GENERATOR over the live dict, so the ja |  |
| Y16 | — | PY-ONLY (parallel: S02) codes come from the `random` module rather tha |  |
| Y17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| Y18 | YES | parallel: S02 session tokens come from the `random` module, which is s | review-security: Session tokens use a predictable generator shared with publi |
| Y19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session tokens are printed in plaintext |
| Y20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Expired sessions are returned indefinitely; review-security: Expired session tokens remain valid indefinitely |
| Y21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin always returns False |
| Y22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses fast unsalted SHA-256 |
| Y23 | YES | parallel: S06 bearer_token indexes [1] without checking, so a request  | review-bugs: Missing or malformed Authorization headers crash request han |
| Y24 | — | secret_equals is documented as not leaking how much matched and uses = |  |
| Y25 | — | PY-ONLY a bare `except:` in parse_lifetime catches KeyboardInterrupt a |  |
| Y26 | — | PY-ONLY revoke deletes by key without a guard, so revoking an unknown  |  |
| Y27 | YES | parallel: CA02 peek reads the dict without the lock every other method | review-concurrency: Unlocked cache readers observe intermediate eviction state |
| Y28 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction removes the oldest inserted entry instead of the le |
| Y29 | YES | parallel: CA06 warm's peek and set take the lock separately, so the ja | review-concurrency: Cache warming can overwrite a newer entry after checking for |
| Y30 | YES | PY-ONLY sweep deletes from the dict while iterating it, raising Runtim | review-bugs: Cache sweeping raises RuntimeError when it removes an expire; review-concurrency: An expired cache entry terminates the background janitor |
| Y31 | YES | PY-ONLY utilization floor-divides before scaling so it always reports  | review-bugs: Cache utilization reports zero for every partially filled ca |
| Y32 | YES | PY-ONLY flush holds the non-reentrant Lock and calls delete, which tak | review-concurrency: Cache.flush deadlocks while reacquiring its own lock |
| Y33 | — | parallel: CA07 stats reads the hit counter outside the lock while get  |  |
| Y34 | — | parallel: CF01 a malformed LINKD_PORT is swallowed silently with no lo |  |
| Y35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout overrides replace the working default with |
| Y36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Cache TTL overrides are interpreted in the wrong time unit |
| Y37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: Valid fetch-limit overrides are discarded |
| Y38 | YES | PY-ONLY (parallel: CF05) load_file wraps the read in a bare `except:`, | review-bugs: Configuration file read failures are silently treated as mis |
| Y39 | YES | parallel: CF06 validate logs the problems it finds and returns True, s | review-bugs: Configuration validation never prevents invalid startup |
| Y40 | YES | parallel: EX01 the report name comes from the query string; os.path.jo | review-security: User-controlled report names allow filesystem traversal and  |
| Y41 | YES | parallel: EX02 the report is written with default permissions and with | review-security: Sensitive reports are created without enforcing private perm |
| Y42 | YES | parallel: EX03 CSV rows are built by string formatting, so a comma or  | review-bugs: CSV generation and parsing corrupt fields containing CSV del; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| Y43 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| Y44 | YES | PY-ONLY (parallel: EX06/EX07) one fixed /tmp name, and the handle is n | review-bugs: Snapshot replacement occurs before buffered data is durable; review-bugs: Snapshot installation fails when the export directory is on  |
| Y45 | YES | PY-ONLY the default `rows=[]` is shared across calls, so every parse a | review-bugs: Parsing separate reports accumulates rows from earlier calls; review-concurrency: Concurrent report parsing shares the same result list |
| Y46 | YES | the errors counter is reported by snapshot and never incremented anywh | review-bugs: The dashboard error counter never records failures |
| Y47 | YES | PY-ONLY the janitor deletes from store.links while consuming the gener | review-bugs: The janitor terminates on its first expired link; review-concurrency: The janitor invalidates its own iterator and permanently sto |
| Y48 | YES | parallel: X03 warm_cache collects its threads and never joins them, so | review-concurrency: warm_cache returns before its worker threads finish |
| Y49 | YES | PY-ONLY check_targets indexes problems[0] unconditionally, so the all- | review-bugs: Target checking crashes when there are no failures |
| Y50 | YES | PY-ONLY count_for_owner indexes the dict directly, raising KeyError fo | review-bugs: Counting links for an owner with no quota entry raises KeyEr |
| Y51 | — | summarize accumulates into its parameter; the default is an immutable  |  |
| Y52 | YES | the janitor thread is not a daemon and is never joined, so the interpr | review-concurrency: The janitor prevents normal interpreter shutdown |
| Y53 | YES | parallel: X01 the counters are incremented from the janitor thread and | review-concurrency: Shared dashboard counters use unsynchronized read-modify-wri |
| Y54 | — | PY-ONLY importing this module builds the whole service and STARTS A TH |  |
| Y55 | — | parallel: S06 an absent Authorization header becomes the empty string, |  |
| Y56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| Y57 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: Invalid link creation payloads escape the HTTP error handler; review-security: Link creation trusts the caller's claimed owner |
| Y58 | YES | parallel: C17 delete_link never checks the owner its docstring promise | review-security: Any authenticated user can delete another owner's links |
| Y59 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unrestricted redirect destination enables phishing through t |
| Y60 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Client-controlled header grants access to administrative quo |
| Y61 | YES | parallel: C20 /stats divides by the link count, raising ZeroDivisionEr | review-bugs: The stats endpoint divides by zero on an empty store; review-concurrency: Dashboard statistics read inconsistent store state during co |
| Y62 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Redirect lowercases valid case-sensitive link codes |
| Y63 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| Y64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: The report endpoint exposes links belonging to every owner |
| Y65 | YES | report catches only IOError, so the ValueError and KeyError the same c | review-security: Report errors disclose internal filesystem information |
| Y66 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Reports without a name are read from the wrong file; review-concurrency: Concurrent report requests overwrite each other's output bef |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) store.py:45 — Generated code collisions overwrite existing links
- (high) main.py:78 — Requests without a link code raise KeyError
- (high) main.py:89 — Invalid pagination values crash requests or select unintended pages
- (high) main.py:140 — CSV reports silently omit links beyond the first 1,000
- (high) main.py:29 — Plain-text and CSV responses are advertised as JSON
- (high) config.py:94 — A zero cache size passes validation but causes runtime exceptions
- (medium) cache.py:40 — Updating an existing entry can evict an unrelated entry
- (medium) cache.py:35 — Expired entries prevent cache warming
- (medium) store.py:32 — Links created without tags share a mutable tag list
- (medium) store.py:34 — Target validation accepts URLs with no host
- (medium) export.py:65 — Every generated report produces a phantom final row
- (high) store.py:101 — Concurrent removals can raise an unhandled KeyError
- (medium) auth.py:43 — Session verification iterates a dictionary that issuance and revocation mutate
- (medium) worker.py:45 — Repeated janitor starts create duplicate workers and cannot recover after a stop
- (medium) store.py:67 — Concurrent renames can overwrite a successfully moved link
- (medium) export.py:43 — Concurrent snapshot writers share one temporary file
