# codex@google/gemini-helium · csharp · run 20261225-021852 (repeat 1)

recall **57/68** · 96 finding(s), 22 unmatched · 324820 tokens · 411s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | YES | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep | review-bugs: Store.Create throws KeyNotFoundException for every new owner |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Store.Resolve expiry check is inverted; review-security: Inverted expiry check keeps expired links active and deletes |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store.Rename validates 'from' twice and never validates 'to'; review-security: Store.Rename validates from twice and skips validating to |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Store.Page sets end to all.Count + 1 and crashes GetRange |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: Store.SuccessRate uses integer division before multiplying b |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Store.Delete does not decrement owner quota |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Store.Top sorts ascending instead of descending |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: Store.ByOwner performs substring matching instead of exact e; review-security: Store.ByOwner uses substring matching instead of exact equal |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Store.Extend revives expired links and resets expiry from No |
| N10 | YES | parallel: C14 Quotas hands out the store's own dictionary while the do | review-bugs: Store.Quotas returns the mutable internal dictionary |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: Store.ImportAll is not atomic and skips quota updates |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Store.Prune returns remaining count instead of removed count |
| N13 | — | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  |  |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | YES | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  | review-security: Short codes use non-cryptographic System.Random without coll |
| N16 | YES | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l | review-concurrency: Followed() returns a deferred LINQ query over the live dicti |
| N17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-security: Session tokens generated with non-cryptographic System.Rando |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Raw session tokens written to stdout logs |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-bugs: Authenticator.Verify never checks session expiration; review-security: Verify ignores Session.ExpiresAt so tokens never expire |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-bugs: Authenticator.RequireAdmin unconditionally returns true; review-security: RequireAdmin unconditionally returns true |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords hashed with unsalted SHA-256 |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: Authenticator.BearerToken throws IndexOutOfRangeException on; review-security: Unchecked BearerToken parsing crashes request tasks and acce |
| N24 | YES | SecretEquals is documented as not leaking how much matched and uses == | review-security: SecretEquals uses non-constant-time comparison |
| N25 | YES | the sessions dictionary is read and written from every request task wi | review-concurrency: Unsynchronized concurrent access to the sessions dictionary; review-concurrency: Thread-unsafe Random instance shared in Authenticator.Issue |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | YES | CS-ONLY every method locks on `this`, which any external caller can al | review-concurrency: Cache locks on this, exposing its internal monitor lock |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Cache.Peek reads entries dictionary without acquiring the lo |
| N29 | YES | parallel: CA07 Stats reads the hit counter outside the lock while Get  | review-concurrency: Unsynchronized reads in Cache.Stats and Cache.Utilization |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Cache.Set does not evict LRU, breaks on limit <= 0, and over |
| N31 | YES | parallel: CA06 Warm's Peek and Set are separately locked, so the janit | review-concurrency: Check-then-act TOCTOU race in Cache.Warm |
| N32 | — | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid |  |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Cache.Utilization truncates via integer division and divides |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: Invalid LINKD_PORT clobbers default port with zero |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS still overwrites default timeout wi |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is interpreted as seconds instead of mill |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT uses a no-op self-assignment |
| N38 | YES | parallel: CF05 LoadFile swallows every exception, so an unreadable con | review-bugs: Config.LoadFile swallows all exceptions instead of only miss |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | YES | LoadFile parses cache_size with int.Parse inside the try's successor,  | review-bugs: Config.LoadFile uses unchecked int.Parse for cache_size |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: Path traversal in CSV export and report reading |
| N42 | YES | CS-ONLY the StreamWriter is closed only on the success path with no `u | review-bugs: ExportCsv and ArchiveAll leak StreamWriter handles if Write ; review-concurrency: Concurrent requests race on the same CSV report path and lac |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: ExportCsv and ArchiveAll do not escape CSV fields; review-security: CSV and spreadsheet formula injection in exported reports |
| N44 | YES | ArchiveAll builds a filename straight from the owner string, so an own | review-security: Path traversal in ArchiveAll via unvalidated owner key |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: WriteSnapshot stages temp file in /tmp instead of target dir; review-concurrency: Fixed shared temp path in WriteSnapshot races under concurre |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: ExportCsvAsync is async void and ignores the links parameter; review-concurrency: async void ExportCsvAsync prevents awaiting and can crash th |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: Non-atomic increment and unsynchronized reads in Metrics |
| N49 | — | the errors counter is reported by Snapshot and never assigned anywhere |  |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-concurrency: Janitor timer races with handlers, can crash the process, an |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-bugs: Worker.WarmCache returns before background tasks finish; review-concurrency: WarmCache drops Task.Run tasks and returns before completion |
| N52 | YES | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po | review-bugs: Worker.CheckTargets blocks synchronously on ProbeAsync(...).; review-concurrency: Sync-over-async .Result in CheckTargets risks deadlock and t |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: Worker.CountForOwner throws KeyNotFoundException for owners  |
| N54 | YES | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo | review-bugs: Worker.FollowedSummary enumerates deferred IEnumerable twice |
| N55 | — | parallel: S06 an absent Authorization header becomes the empty string  |  |
| N56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Missing ownership check on DELETE /links (IDOR) |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect in GET /out |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint trusts client-supplied X-Admin header |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: Stats divides by zero when the store is empty; review-concurrency: TOCTOU race between store.TotalHits() and store.Count in Sta |
| N61 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Redirect lowercases code before lookup, breaking uppercase r |
| N62 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive wildcard CORS combined with Allow-Credentials |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: Links endpoint uses unchecked int.Parse on query parameters; review-security: Owner field on POST /links is taken from query string instea |
| N64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Cross-tenant link disclosure via GET /report |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | YES | parallel: C26 the accept loop never exits, so StopJanitor is unreachab | review-concurrency: Unbounded, unawaited Task.Run per request with no exception  |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Report fails with FileNotFoundException when name query para |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) Config.cs:126 — Config.Validate always returns true
- (high) Program.cs:37 — Unhandled exceptions in Handle fault the task and hang client connections
- (medium) Store.cs:40 — Store.Create overwrites existing links on code collision
- (medium) Store.cs:208 — Store.All exposes the mutable internal links dictionary
- (medium) Cache.cs:53 — Cache.Peek reports expired entries as cached
- (medium) Worker.cs:31 — Worker.StartJanitor leaks prior timers and bypasses quota cleanup
- (medium) Program.cs:20 — Main ignores the return value of cfg.Validate()
- (medium) Program.cs:96 — POST /links builds JSON with raw string interpolation
- (medium) Program.cs:197 — Respond unconditionally sets Content-Type to application/json
- (critical) Store.cs:20 — Unsynchronized concurrent access to the links dictionary
- (critical) Store.cs:21 — Unsynchronized access and escaped mutable reference for quota dictionary
- (high) Store.cs:22 — Thread-unsafe Random instance shared across concurrent Create calls
- (high) Store.cs:10 — Data races on mutable Link fields (Hits, ExpiresAt, Code)
- (high) Store.cs:69 — Check-then-act TOCTOU race in Store.Rename
- (medium) Store.cs:104 — TOCTOU race in Store.SuccessRate can throw DivideByZeroException
- (medium) Export.cs:69 — Unsynchronized concurrent File.AppendAllText calls in AppendAudit
- (high) Program.cs:30 — Plaintext HTTP listener bound to all network interfaces
- (high) Store.cs:20 — Unsynchronized concurrent access to Store and janitor removal during iteration
- (medium) Program.cs:96 — Raw string interpolation enables JSON injection and reflects tokens
- (medium) Program.cs:188 — Verbose exception and filesystem path leaked in GET /report
- (medium) Store.cs:27 — Weak URL validation in Store.Create and missing validation in ImportAll
- (low) Config.cs:126 — Config.Validate fails open and always returns true
