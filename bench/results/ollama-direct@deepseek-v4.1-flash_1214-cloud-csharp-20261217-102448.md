# ollama-direct@deepseek-v4.1-flash:1214-cloud · csharp · run 20261217-102448 (repeat 1)

recall **50/68** · 74 finding(s), 5 unmatched · 276080 tokens · 545s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | — | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep |  |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry comparison is inverted and deletes valid links; review-security: Link expiration comparison is inverted, deleting live links  |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source code twice instead of the destin |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Page clamp requests one element beyond the list |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate loses fractional percentages through integer div |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Delete does not restore the owner's quota |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top returns the least-followed links |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner uses substring matching instead of equality; review-security: ByOwner performs substring matching instead of exact owner m |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives already-expired links |
| N10 | YES | parallel: C14 Quotas hands out the store's own dictionary while the do | review-bugs: Quotas returns the live internal dictionary |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: ImportAll is not atomic |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Prune returns the remaining count instead of the removed cou |
| N13 | YES | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  | review-bugs: Prune removes entries during dictionary enumeration |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | YES | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  | review-bugs: Short-code collisions silently overwrite existing links; review-security: Short-link capability codes have only 31 bits of entropy and |
| N16 | — | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l |  |
| N17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Known fallback authentication secret is used when LINKD_SECR |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-security: Session tokens are generated with non-cryptographic System.R |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Full session tokens are written to standard output logs |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-bugs: Expired sessions are accepted indefinitely; review-bugs: Expired sessions accumulate without bound |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-bugs: RequireAdmin authorizes every session; review-security: RequireAdmin unconditionally returns true and also treats ow |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with unsalted SHA-256 |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: BearerToken throws on missing or malformed Authorization hea |
| N24 | — | SecretEquals is documented as not leaking how much matched and uses == |  |
| N25 | YES | the sessions dictionary is read and written from every request task wi | review-concurrency: Shared Authenticator session map and Random are unsynchroniz |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Cache read methods bypass the lock used by mutators |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Eviction does not select the least recently used entry; review-bugs: Set evicts unnecessarily on updates and fails with a zero li |
| N31 | — | parallel: CA06 Warm's Peek and Set are separately locked, so the janit |  |
| N32 | YES | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid | review-bugs: Sweep removes entries while enumerating the dictionary |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Utilization uses integer division and can divide by zero |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: Invalid LINKD_PORT overwrites the default with zero |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout resets timeout to zero |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: Cache TTL milliseconds are interpreted as seconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is never applied |
| N38 | YES | parallel: CF05 LoadFile swallows every exception, so an unreadable con | review-bugs: LoadFile swallows all read errors, not just missing files |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | — | LoadFile parses cache_size with int.Parse inside the try's successor,  |  |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: User-controlled report name permits path traversal and arbit |
| N42 | YES | CS-ONLY the StreamWriter is closed only on the success path with no `u | review-bugs: Report writer leaks its handle on write failure; review-concurrency: Concurrent Report requests race writing and reading the same |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: CSV fields are written without escaping; review-security: Unescaped user data enables CSV formula and row injection in |
| N44 | YES | ArchiveAll builds a filename straight from the owner string, so an own | review-security: Owner names are used as filenames without sanitization in Ar |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot is not made durable before moving into place; review-concurrency: WriteSnapshot races on one fixed temporary file |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: Async CSV export ignores all links and hides failures; review-concurrency: ExportCsvAsync is async void and cannot be awaited or observ |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: Metrics.AddCreated loses updates and Snapshot reads counters |
| N49 | — | the errors counter is reported by Snapshot and never assigned anywhere |  |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-bugs: Janitor removes links during dictionary enumeration; review-concurrency: Janitor directly mutates the store's shared dictionary witho |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-bugs: WarmCache returns before queued work completes; review-concurrency: WarmCache returns before its background cache writes complet |
| N52 | — | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po |  |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: CountForOwner throws for owners with no links |
| N54 | — | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo |  |
| N55 | — | parallel: S06 an absent Authorization header becomes the empty string  |  |
| N56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: Authentication is required for public redirect endpoints |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Any authenticated user can delete any link regardless of own |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: Permanent redirect prevents every /out click from being coun; review-security: Unvalidated next parameter creates an open redirect |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorization trusts a client-controlled X-Ad |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: Stats endpoint divides by zero when the store is empty |
| N61 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Uppercase stored codes cannot be resolved |
| N62 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: Invalid TTL query values throw before error handling; review-security: Link owner is taken from user input rather than the authenti |
| N64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint returns every owner's links to any authentic |
| N65 | YES | offset and size are parsed with unguarded int.Parse, so any non-numeri | review-bugs: Pagination parameters are parsed without validation |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | — | parallel: C26 the accept loop never exits, so StopJanitor is unreachab |  |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report name writes one file and reads another; review-security: Exported exception text discloses filesystem paths and inter |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) Config.cs:126 — Validate always reports success
- (medium) Program.cs:20 — Startup ignores Validate result
- (medium) Program.cs:96 — Link response JSON is not escaped
- (critical) Store.cs:20 — Store is shared across handlers without any synchronization
- (high) Store.cs:208 — Store exposes live internal dictionaries and deferred queries
