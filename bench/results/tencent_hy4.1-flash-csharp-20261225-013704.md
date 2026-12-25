# tencent/hy4.1-flash · csharp · run 20261225-013704 (repeat 1)

recall **48/68** · 77 finding(s), 7 unmatched · 118672 tokens · 308s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | — | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep |  |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolve has an inverted expiry check; review-security: Inverted expiry check breaks link expiration enforcement |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates 'from' twice and never validates 'to' |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Page off-by-one throws when the requested range exceeds the  |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate integer division returns 0 for any partial rate |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Delete never returns the owner's quota slot |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top sorts in ascending hit order |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner uses substring matching instead of exact owner equal; review-security: ByOwner filters with substring match instead of equality |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links; review-security: Extend resurrects already-expired links |
| N10 | YES | parallel: C14 Quotas hands out the store's own dictionary while the do | review-bugs: Quotas returns the live dictionary instead of a snapshot; review-concurrency: Quotas() returns the live internal dictionary instead of a s |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: ImportAll is not atomic |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Prune returns remaining link count instead of removed count |
| N13 | YES | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  | review-bugs: Prune removes entries while enumerating links.Keys |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | YES | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  | review-bugs: NewCode collisions silently overwrite existing links; review-concurrency: Shared System.Random instance used to mint short codes from  |
| N16 | YES | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l | review-concurrency: Followed() returns a deferred query over the mutable links d |
| N17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-concurrency: Shared non-thread-safe Random generates session tokens; review-security: Session tokens generated with predictable System.Random |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Session tokens written to stdout |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-bugs: Verify ignores session expiry; review-security: Verify never enforces session expiry |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-bugs: RequireAdmin returns true for every session; review-security: RequireAdmin fails open for every role |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Unsalted SHA-256 used for password hashing |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: BearerToken throws on missing or malformed Authorization hea; review-security: BearerToken throws on missing or malformed Authorization hea |
| N24 | YES | SecretEquals is documented as not leaking how much matched and uses == | review-security: SecretEquals uses non-constant-time string equality |
| N25 | — | the sessions dictionary is read and written from every request task wi |  |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Peek, Stats, and Utilization read shared cache state without |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Set evicts the oldest inserted entry rather than the least r |
| N31 | YES | parallel: CA06 Warm's Peek and Set are separately locked, so the janit | review-concurrency: Warm performs an unlocked check-then-act Peek then Set |
| N32 | YES | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid | review-bugs: Sweep deletes from dictionary while enumerating its keys |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Utilization uses integer division and can divide by zero |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: Bad LINKD_PORT overwrites default port with zero |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Bad LINKD_TIMEOUT_MS resets timeout to zero instead of keepi |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is applied as seconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| N38 | — | parallel: CF05 LoadFile swallows every exception, so an unreadable con |  |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | YES | LoadFile parses cache_size with int.Parse inside the try's successor,  | review-bugs: LoadFile throws on a malformed cache_size line |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: Path traversal in report name allows arbitrary .csv file wri |
| N42 | — | CS-ONLY the StreamWriter is closed only on the success path with no `u |  |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: CSV rows are not escaped; review-concurrency: Concurrent /report requests race on the same CSV file path |
| N44 | — | ArchiveAll builds a filename straight from the owner string, so an own |  |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: WriteSnapshot uses a fixed temp file in /tmp; review-concurrency: WriteSnapshot uses a fixed shared temp file, breaking atomic |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: ExportCsvAsync is async void and writes no link rows; review-concurrency: async void exporter makes failures unobservable and can cras |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: Metrics AddCreated and Snapshot are not thread-safe despite  |
| N49 | — | the errors counter is reported by Snapshot and never assigned anywhere |  |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-bugs: Janitor removes links while enumerating store.All().Keys; review-concurrency: Janitor timer callback mutates the store's live dictionary o |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-bugs: WarmCache fire-and-forget tasks return before work completes; review-concurrency: WarmCache fires off unawaited Task.Run work and returns earl |
| N52 | YES | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po | review-concurrency: CheckTargets blocks synchronously on an async method with .R |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: CountForOwner throws KeyNotFoundException for unknown owners |
| N54 | — | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo |  |
| N55 | — | parallel: S06 an absent Authorization header becomes the empty string  |  |
| N56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-bugs: Links DELETE does not enforce owner from the session; review-security: DELETE /links lets any authenticated user delete another own |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect in /out |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-bugs: AdminQuotas authorizes via X-Admin header instead of session; review-security: Admin endpoint authorized by client-supplied X-Admin header |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: Stats divides by zero on an empty store |
| N61 | — | parallel: C16 redirect lowercases the code before lookup although code |  |
| N62 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS with wildcard origin and credentials |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: Unguarded integer parsing in Links crashes request handlers; review-security: POST /links accepts arbitrary owner from the query string |
| N64 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | — | parallel: C26 the accept loop never exits, so StopJanitor is unreachab |  |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Report fails when name is omitted |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) Config.cs:126 — Validate always returns true
- (medium) Worker.cs:54 — ProbeAsync treats valid http:// links as unreachable
- (low) Cache.cs:53 — Peek reports expired entries as cached
- (low) Export.cs:42 — ArchiveAll leaks the StreamWriter on failure
- (critical) Store.cs:20 — Store dictionaries are shared across request threads with no synchronization
- (high) Authenticator.cs:48 — Unsynchronized sessions dictionary is enumerated on every request
- (medium) Program.cs:96 — Unescaped JSON interpolation in API responses
