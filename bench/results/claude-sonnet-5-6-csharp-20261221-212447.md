# claude-sonnet-5-6 · csharp · run 20261221-212447 (repeat 1)

recall **47/68** · 69 finding(s), 9 unmatched · 31486 tokens · 202s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | YES | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep | review-bugs: Create throws KeyNotFoundException for every owner without a; review-concurrency: Store's dictionaries and Link fields are shared across reque |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check in Resolve deletes live links and serv |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates `from` twice and never validates `to` |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Page clamps end to Count + 1, so any page reaching past the  |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate uses integer division and reports only 0 or 100 |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleted and expired links never give back the owner's quota |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top returns the least followed links |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner matches owners by substring; review-security: ByOwner matches substrings and would return other owners' li |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend brings expired links back to life |
| N10 | — | parallel: C14 Quotas hands out the store's own dictionary while the do |  |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: ImportAll is not atomic despite its contract |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Prune returns the remaining link count instead of the number |
| N13 | — | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  |  |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | YES | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  | review-bugs: New short codes are not checked for collisions; review-security: Short codes are predictable |
| N16 | — | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l |  |
| N17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset (latent |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-security: Session tokens come from System.Random |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Full session token written to stdout |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-bugs: Verify accepts expired sessions; review-security: Verify never checks ExpiresAt, so tokens never expire |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-security: RequireAdmin returns true for every role (latent) |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords hashed with a single unsalted SHA-256 (latent) |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: BearerToken indexes parts[1] without checking it exists; review-security: Unauthenticated request without a two-part Authorization hea |
| N24 | YES | SecretEquals is documented as not leaking how much matched and uses == | review-security: SecretEquals is not constant time despite its doc comment (l |
| N25 | — | the sessions dictionary is read and written from every request task wi |  |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Peek reads the entries dictionary without the lock |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Eviction is not least-recently-used and also fires on overwr |
| N31 | — | parallel: CA06 Warm's Peek and Set are separately locked, so the janit |  |
| N32 | — | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid |  |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Utilization truncates to 0 until full and throws when the li |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: Invalid LINKD_PORT sets the port to 0 instead of keeping 808 |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS overwrites the default with zero |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is read as seconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| N38 | YES | parallel: CF05 LoadFile swallows every exception, so an unreadable con | review-bugs: LoadFile swallows every read error and crashes on a bad cach |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | — | LoadFile parses cache_size with int.Parse inside the try's successor,  |  |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: Path traversal in /report lets a user write any .csv file th |
| N42 | — | CS-ONLY the StreamWriter is closed only on the success path with no `u |  |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: CSV fields are written without escaping; review-concurrency: Concurrent /report requests write and read the same file |
| N44 | YES | ArchiveAll builds a filename straight from the owner string, so an own | review-security: ArchiveAll uses the owner name as a file name (latent path t |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: WriteSnapshot's temp file in /tmp defeats the atomic, durabl; review-concurrency: WriteSnapshot uses one fixed temporary file for all callers |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: ExportCsvAsync writes only a header and is async void; review-concurrency: ExportCsvAsync is async void, so a write failure crashes the |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: AddCreated uses a non-atomic increment |
| N49 | — | the errors counter is reported by Snapshot and never assigned anywhere |  |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-concurrency: Janitor iterates the live links dictionary without a lock; a |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-concurrency: WarmCache returns before its tasks finish and drops their ex |
| N52 | — | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po |  |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: CountForOwner throws for an owner with no links |
| N54 | — | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo |  |
| N55 | — | parallel: S06 an absent Authorization header becomes the empty string  |  |
| N56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: 401 response echoes the presented token |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: DELETE /links has no ownership check |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: /out answers 301, so repeat clicks are not counted; review-security: Open redirect in /out |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint is gated only by a client-supplied X-Admin he |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: /stats divides by zero when the store is empty |
| N61 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Lower-casing the code makes codes with uppercase letters unr |
| N62 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: Link owner is taken from the query string, not the session; review-security: Unvalidated numeric parameters throw and leave requests unan |
| N64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report returns every owner's links to any authenticated use |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | YES | parallel: C26 the accept loop never exits, so StopJanitor is unreachab | review-bugs: Handler exceptions are never caught, so failed requests are ; review-concurrency: Fire-and-forget request tasks swallow exceptions and leave t |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name writes links.csv but then reads .csv |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) Authenticator.cs:28 — No code path ever issues a session, so every request is rejected
- (medium) Program.cs:96 — Create response builds JSON without escaping the target
- (medium) Config.cs:126 — Validate always returns true, so a bad configuration starts anyway
- (high) Store.cs:228 — Shared Random instance is used concurrently to mint link codes
- (low) Authenticator.cs:48 — Session dictionary and token Random are unsynchronized
- (low) Export.cs:69 — AppendAudit does not serialize concurrent appends
- (medium) Export.cs:28 — All-owner report is created with default permissions
- (low) Program.cs:188 — /report error response exposes paths and stack trace
- (low) Program.cs:96 — Link target is interpolated into JSON without escaping
