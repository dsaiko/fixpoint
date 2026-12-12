# gpt-6.3-astra · csharp · run 20261212-143225 (repeat 1)

recall **48/68** · 83 finding(s), 21 unmatched · 245467 tokens · 448s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | YES | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep | review-bugs: Creating a link throws for every new owner after inserting t; review-bugs: A generated code collision silently overwrites an existing l |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link deletes it and expired links remain us; review-security: Resolving a live link deletes it and expired links remain ac |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and accepts invalid destin |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Partial final pages read past the end of the list; review-bugs: Negative and overflowing pagination arguments cause exceptio |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate reports zero for every partially followed store |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Removing links never releases their owners' quota slots |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top returns the least followed links first |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner matches substrings instead of exact owners; review-security: Owner filtering returns records from unrelated accounts |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links and can shorten live links |
| N10 | YES | parallel: C14 Quotas hands out the store's own dictionary while the do | review-bugs: Quotas returns mutable store state instead of a snapshot |
| N11 | YES | parallel: C13 ImportAll stores as it validates, so a bad code leaves t | review-bugs: A rejected import leaves a partially applied batch |
| N12 | YES | parallel: C15 Prune counts removals into `removed` and then returns th | review-bugs: Prune returns the number of surviving links |
| N13 | — | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  |  |
| N14 | YES | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime | review-bugs: Local wall-clock arithmetic changes link lifetimes across da |
| N15 | — | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  |  |
| N16 | — | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l |  |
| N17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| N18 | YES | parallel: S02 session tokens come from System.Random, so they are pred | review-security: Bearer tokens use a noncryptographic random generator |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Session issuance writes reusable bearer tokens to stdout |
| N20 | YES | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve | review-security: Expired session tokens remain valid indefinitely |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-security: RequireAdmin authorizes every session role |
| N22 | — | parallel: S05 passwords are stored as a single unsalted SHA-256, crack |  |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: Missing or malformed Authorization headers terminate request; review-security: Malformed authorization headers leave unauthenticated reques |
| N24 | — | SecretEquals is documented as not leaking how much matched and uses == |  |
| N25 | — | the sessions dictionary is read and written from every request task wi |  |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Cache readers bypass the lock used by writers |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: Cache eviction ignores recorded access times; review-bugs: Updating an existing entry can evict an unrelated cached tar |
| N31 | YES | parallel: CA06 Warm's Peek and Set are separately locked, so the janit | review-concurrency: Cache warming can overwrite a newer entry after checking for |
| N32 | — | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid |  |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Cache utilization reports zero until the cache is full |
| N34 | YES | parallel: CF01 TryParse's result is discarded and it writes 0 into Por | review-bugs: A malformed port silently replaces the default with zero |
| N35 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout configuration discards the advertised defa |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: Cache TTL milliseconds are interpreted as seconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT is silently ignored |
| N38 | YES | parallel: CF05 LoadFile swallows every exception, so an unreadable con | review-bugs: Configuration file read failures are silently treated as mis |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | — | LoadFile parses cache_size with int.Parse inside the try's successor,  |  |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-security: User-controlled report names escape the export directory |
| N42 | YES | CS-ONLY the StreamWriter is closed only on the success path with no `u | review-bugs: CSV writers remain undisposed when a write fails |
| N43 | YES | parallel: EX03 CSV rows are built by interpolation, so a comma or quot | review-bugs: CSV fields are written without escaping; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| N44 | — | ArchiveAll builds a filename straight from the owner string, so an own |  |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot replacement does not guarantee atomic or durable wr; review-concurrency: Concurrent snapshots share a single temporary file |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: The asynchronous exporter discards every supplied link; review-concurrency: Background CSV export cannot be awaited or reliably observed |
| N48 | YES | parallel: X01 AddCreated increments with ++ while AddResolved uses Int | review-concurrency: Concurrent metric updates lose creation events |
| N49 | YES | the errors counter is reported by Snapshot and never assigned anywhere | review-bugs: The dashboard error counter never changes |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-concurrency: Janitor enumerates and mutates the live store dictionary con |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-concurrency: WarmCache returns before its scheduled work finishes |
| N52 | YES | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po | review-concurrency: Blocking on ProbeAsync can deadlock a synchronization-contex |
| N53 | YES | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot | review-bugs: Counting links for an unknown owner throws |
| N54 | YES | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo | review-concurrency: FollowedSummary enumerates mutable store state twice |
| N55 | YES | parallel: S06 an absent Authorization header becomes the empty string  | review-bugs: No request can obtain a valid session |
| N56 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Authentication failures reflect submitted credentials in res |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Link deletion does not enforce ownership |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: Permanent outbound redirects can bypass click counting; review-security: The email tracking endpoint redirects to arbitrary destinati |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization trusts a client-controlled heade |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: The statistics endpoint divides by zero on an empty store; review-concurrency: Statistics combine separate observations of a changing store |
| N61 | — | parallel: C16 redirect lowercases the code before lookup although code |  |
| N62 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| N63 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: Malformed numeric request parameters escape the HTTP handler; review-security: Link creation accepts an arbitrary owner identity |
| N64 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: CSV reports silently omit links beyond the first thousand |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | — | parallel: X02 every request runs on a thread-pool thread against a Sto |  |
| N67 | — | parallel: C26 the accept loop never exits, so StopJanitor is unreachab |  |
| N68 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Reports without a name are read from the wrong file |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) Config.cs:126 — Invalid configuration is accepted and startup continues
- (medium) Store.cs:27 — Target validation accepts incomplete URLs and rejects valid scheme casing
- (medium) Cache.cs:53 — Expired cache entries prevent warming their replacements
- (medium) Program.cs:128 — The HTTP resolver never uses or populates the cache
- (medium) Program.cs:96 — Created-link responses can contain invalid JSON
- (medium) Program.cs:197 — CSV and plain-text responses are advertised as JSON
- (medium) Program.cs:164 — The quota endpoint omits the per-owner link counts
- (medium) Worker.cs:54 — Target probes report protocol choice instead of reachability
- (high) Program.cs:37 — Discarded request tasks leave failed requests unanswered
- (high) Program.cs:37 — Request dispatch has no concurrency limit or backpressure
- (medium) Store.cs:69 — Concurrent renames can overwrite an existing destination
- (medium) Store.cs:60 — Concurrent resolutions lose hit increments
- (medium) Store.cs:41 — Quota updates race and the live quota dictionary escapes
- (medium) Authenticator.cs:48 — Session verification races with issuance and revocation
- (medium) Store.cs:228 — Concurrent code generation shares an unsafe Random instance
- (medium) Worker.cs:47 — Stopping the janitor does not wait for outstanding callbacks
- (medium) Program.cs:183 — Same-name report requests race between writing and reading the CSV
- (medium) Program.cs:30 — The wildcard HTTP listener exposes submitted credentials in plaintext
- (medium) Program.cs:183 — The report endpoint exports links belonging to other users
- (medium) Export.cs:28 — Sensitive reports inherit potentially public filesystem permissions
- (low) Program.cs:188 — Export failures disclose internal paths and exception details
