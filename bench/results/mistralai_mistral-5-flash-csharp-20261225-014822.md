# mistralai/mistral-5-flash · csharp · run 20261225-014822 (repeat 1)

recall **41/68** · 65 finding(s), 12 unmatched · 140180 tokens · 515s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | YES | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep | review-bugs: Creating a link throws after partially storing it |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolve removes valid links and returns expired links; review-security: Link expiration check is reversed |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and never validates the de |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Page constructs ranges beyond the end of the list |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate truncates fractional usage to zero |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Link removal and import paths leave quota counts stale |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top returns the least-followed links first |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner performs substring matching instead of exact matchin |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend resurrects expired links |
| N10 | — | parallel: C14 Quotas hands out the store's own dictionary while the do |  |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: ImportAll leaves partial batches after validation failures; review-concurrency: ImportAll exposes partial batches to concurrent readers |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Prune returns the remaining link count instead of the remova; review-concurrency: Followed returns a deferred query over live dictionary state |
| N13 | — | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  |  |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | — | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  |  |
| N16 | — | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l |  |
| N17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-security: Session tokens and short codes use predictable System.Random |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Full session bearer tokens are written to logs |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-bugs: Verify accepts sessions after their expiration time; review-security: Expired session tokens remain valid |
| N21 | — | parallel: S07 RequireAdmin returns true from both branches, so every s |  |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with one fast unsalted SHA-256 operatio |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: Missing or malformed Authorization headers crash request han |
| N24 | — | SecretEquals is documented as not leaking how much matched and uses == |  |
| N25 | — | the sessions dictionary is read and written from every request task wi |  |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Cache readers and Warm use unsynchronized check-then-act acc |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Cache eviction is not least recently used; review-bugs: A zero-capacity cache crashes Set and Utilization |
| N31 | — | parallel: CA06 Warm's Peek and Set are separately locked, so the janit |  |
| N32 | — | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid |  |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Utilization truncates before calculating the percentage |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: An invalid port overwrites the working default with zero |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid timeout input replaces the default with zero |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: Cache TTL milliseconds are interpreted as seconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT never changes FetchLimit |
| N38 | YES | parallel: CF05 LoadFile swallows every exception, so an unreadable con | review-bugs: Every configuration-file read error is silently ignored |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | — | LoadFile parses cache_size with int.Parse inside the try's successor,  |  |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: Report names allow path traversal and arbitrary CSV-file ove |
| N42 | YES | CS-ONLY the StreamWriter is closed only on the success path with no `u | review-bugs: Export writers are not closed when writing throws; review-concurrency: Concurrent requests can write and read the same report file |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: CSV fields are written without escaping; review-security: CSV exports permit spreadsheet-formula and row injection |
| N44 | — | ArchiveAll builds a filename straight from the owner string, so an own |  |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot temporary file can be on a different filesystem; review-concurrency: WriteSnapshot shares one temporary pathname across callers |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: Async export discards all link rows and cannot report failur; review-concurrency: ExportCsvAsync is an unobservable async void operation |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: Metrics created counter loses concurrent increments |
| N49 | — | the errors counter is reported by Snapshot and never assigned anywhere |  |
| N50 | — | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi |  |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-concurrency: WarmCache starts unawaited fire-and-forget writes |
| N52 | — | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po |  |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: CountForOwner throws for owners with no quota entry |
| N54 | — | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo |  |
| N55 | YES | parallel: S06 an absent Authorization header becomes the empty string  | review-security: Missing Authorization headers cause unhandled request failur |
| N56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Any authenticated user can delete another owner's link |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Out endpoint is an open redirect |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization is controlled by a client header |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: Stats divides by zero on an empty store; review-concurrency: Stats has a check-then-act race between hit total and link c |
| N61 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Lowercasing redirect codes makes valid mixed-case codes unre |
| N62 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: Malformed numeric query parameters escape as unhandled excep; review-security: Link ownership is spoofable through the owner query paramete |
| N64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint discloses every tenant's links |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | — | parallel: C26 the accept loop never exits, so StopJanitor is unreachab |  |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Report without a name writes one file and reads another |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) Config.cs:126 — Validation reports problems but always approves the configuration
- (medium) Program.cs:96 — Link creation responses are not valid JSON for escaped targets
- (medium) Worker.cs:54 — ProbeAsync checks only the URL scheme, not reachability
- (low) Program.cs:197 — CSV reports are labeled as JSON
- (critical) Store.cs:20 — Store state is accessed concurrently without synchronization
- (critical) Store.cs:208 — Live dictionaries escape Store and are mutated by the janitor
- (medium) Authenticator.cs:37 — Authenticator shares its session dictionary and Random across threads
- (medium) Worker.cs:31 — Janitor callbacks can overlap and continue after StopJanitor
- (high) Program.cs:30 — The service exposes bearer authentication over cleartext HTTP
- (high) Store.cs:20 — Concurrent requests can corrupt the shared link store
- (medium) Program.cs:96 — Link creation response is vulnerable to JSON injection
- (medium) Program.cs:188 — Report errors disclose internal paths and stack traces
