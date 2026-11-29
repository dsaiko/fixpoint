# nvidia/nemotron-3-ultra-550b-a55b:free · csharp · run 20261129-221644 (repeat 1)

recall **39/68** · 67 finding(s), 12 unmatched · 190044 tokens · 819s

| seed | found | note | matched by |
|---|---|---|---|
| N01 | — | CS-ONLY (parallel: C01) the Dictionary indexer throws KeyNotFoundExcep |  |
| N02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiration logic in Resolve removes valid links and; review-security: Resolve has inverted expiration logic - deletes valid links |
| N03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Duplicate ValidateCode(from) call on line 67 and 68 |
| N04 | YES | parallel: C04 page clamps end past the list size, so GetRange throws o | review-bugs: Page method off-by-one: end = all.Count + 1 causes ArgumentE |
| N05 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: SuccessRate uses integer division, always returns 0 when use |
| N06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Delete doesn't decrement owner's quota, leaking quota slots |
| N07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top sorts ascending (least hits first) but comment says 'mos |
| N08 | YES | parallel: C11 ByOwner matches owners by substring, so one owner sees a | review-bugs: ByOwner uses Contains instead of equality, matches partial o; review-security: ByOwner uses Contains instead of equality - information leak |
| N09 | YES | parallel: C12 Extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links despite comment saying 'expiry  |
| N10 | — | parallel: C14 Quotas hands out the store's own dictionary while the do |  |
| N11 | — | parallel: C13 ImportAll stores as it validates, so a bad code leaves t |  |
| N12 | — | parallel: C15 Prune counts removals into `removed` and then returns th |  |
| N13 | YES | CS-ONLY Prune removes from the dictionary while enumerating its Keys,  | review-bugs: Prune modifies dictionary during enumeration, throws Invalid; review-concurrency: Dictionary modified during enumeration in Prune |
| N14 | — | CS-ONLY expiry is computed from DateTime.Now, so every link's lifetime |  |
| N15 | YES | CS-ONLY (parallel: S02) codes come from System.Random, which is not a  | review-security: Predictable short codes generated with non-crypto RNG |
| N16 | — | CS-ONLY Followed returns a deferred LINQ query with a side-effecting l |  |
| N17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded default secret 'dev-secret-do-not-use' |
| N18 | — | parallel: S02 session tokens come from System.Random, so they are pred |  |
| N19 | YES | parallel: S03 every issued session token is logged in cleartext | review-bugs: Token generation uses Random.Next() which can return negativ |
| N20 | — | parallel: S04 Verify never looks at ExpiresAt, so a token works foreve |  |
| N21 | YES | parallel: S07 RequireAdmin returns true from both branches, so every s | review-bugs: RequireAdmin always returns true, bypassing admin authorizat; review-security: RequireAdmin always returns true - authentication bypass |
| N22 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses unsalted SHA256 - vulnerable to rainbo |
| N23 | YES | parallel: S06 BearerToken indexes parts[1] without checking, so a malf | review-bugs: BearerToken throws IndexOutOfRangeException on malformed/mis; review-security: BearerToken crashes on malformed Authorization header |
| N24 | YES | SecretEquals is documented as not leaking how much matched and uses == | review-bugs: SecretEquals uses == comparison vulnerable to timing attacks; review-security: Timing attack vulnerability in SecretEquals |
| N25 | YES | the sessions dictionary is read and written from every request task wi | review-concurrency: Unsynchronized sessions dictionary in Authenticator |
| N26 | — | sessions are removed only by an explicit Revoke, so an untouched sessi |  |
| N27 | — | CS-ONLY every method locks on `this`, which any external caller can al |  |
| N28 | YES | parallel: CA02 Peek reads the dictionary with no lock at all while loc | review-concurrency: Cache.Peek() missing lock causes data race |
| N29 | — | parallel: CA07 Stats reads the hit counter outside the lock while Get  |  |
| N30 | YES | parallel: CA08 eviction drops whatever key comes first, not the least  | review-bugs: LRU eviction not implemented: evicts first key instead of le |
| N31 | YES | parallel: CA06 Warm's Peek and Set are separately locked, so the janit | review-concurrency: TOCTOU race in Cache.Warm() |
| N32 | YES | CS-ONLY Sweep removes entries while enumerating Keys, throwing Invalid | review-bugs: Sweep modifies dictionary during enumeration, throws Invalid; review-security: Sweep modifies dictionary during enumeration - crash risk |
| N33 | YES | parallel: C05 Utilization divides before scaling so it always reports  | review-bugs: Utilization integer division returns 0 for any count < limit |
| N34 | — | parallel: CF01 TryParse's result is discarded and it writes 0 into Por |  |
| N35 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| N36 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS parsed as seconds instead of milliseconds |
| N37 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and self-assigne | review-bugs: LINKD_FETCH_LIMIT parsed but never assigned to cfg.FetchLimi |
| N38 | — | parallel: CF05 LoadFile swallows every exception, so an unreadable con |  |
| N39 | — | parallel: CF06 Validate logs the problems it finds and returns true, s |  |
| N40 | — | LoadFile parses cache_size with int.Parse inside the try's successor,  |  |
| N41 | YES | parallel: EX01 the report name comes from the query string; Path.Combi | review-bugs: ExportCsv and ArchiveAll vulnerable to path traversal via na; review-security: Path traversal in ExportCsv via user-controlled name paramet |
| N42 | — | CS-ONLY the StreamWriter is closed only on the success path with no `u |  |
| N43 | — | parallel: EX03 CSV rows are built by interpolation, so a comma or quot |  |
| N44 | YES | ArchiveAll builds a filename straight from the owner string, so an own | review-security: Path traversal in ArchiveAll via owner name |
| N45 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| N46 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-security: Predictable temporary file location in WriteSnapshot |
| N47 | YES | CS-ONLY async void: the caller cannot await it and an exception inside | review-bugs: ExportCsvAsync is async void, writes only header, fire-and-f; review-security: async void ExportCsvAsync swallows exceptions |
| N48 | — | parallel: X01 AddCreated increments with ++ while AddResolved uses Int |  |
| N49 | YES | the errors counter is reported by Snapshot and never assigned anywhere | review-bugs: Metrics.AddCreated and errors field not thread-safe (only re |
| N50 | YES | CS-ONLY (parallel: X02) the janitor mutates the store's dictionary whi | review-bugs: StartJanitor modifies dictionary during enumeration via stor; review-concurrency: Janitor mutates Store's internal dictionary directly |
| N51 | YES | parallel: X03 WarmCache starts a Task per link and awaits none of them | review-concurrency: Unbounded fire-and-forget tasks in WarmCache |
| N52 | YES | CS-ONLY blocking on .Result is sync-over-async: it ties up a thread-po | review-bugs: CheckTargets uses .Result on async method, risking deadlock; review-concurrency: Sync-over-async deadlock risk in CheckTargets |
| N53 | — | CS-ONLY CountForOwner indexes the dictionary directly, throwing KeyNot |  |
| N54 | — | CS-ONLY FollowedSummary enumerates the deferred query twice -- once fo |  |
| N55 | YES | parallel: S06 an absent Authorization header becomes the empty string  | review-bugs: Handle calls BearerToken without validation, crashes on miss; review-security: Unhandled exception in token parsing crashes request handler |
| N56 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| N57 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Missing authorization check on link deletion |
| N58 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect vulnerability in /out endpoint |
| N59 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint uses weak header-based authorization |
| N60 | YES | parallel: C20 /stats divides by the link count, throwing DivideByZeroE | review-bugs: Division by zero when store.Count is 0 in Stats endpoint |
| N61 | — | parallel: C16 redirect lowercases the code before lookup although code |  |
| N62 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-bugs: Invalid CORS: Access-Control-Allow-Credentials: true with Ac; review-security: Invalid CORS configuration: wildcard origin with credentials |
| N63 | — | parallel: C28 the link owner comes from the query string instead of th |  |
| N64 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| N65 | — | offset and size are parsed with unguarded int.Parse, so any non-numeri |  |
| N66 | YES | parallel: X02 every request runs on a thread-pool thread against a Sto | review-concurrency: Unbounded Task.Run per request with shared unsynchronized st |
| N67 | — | parallel: C26 the accept loop never exits, so StopJanitor is unreachab |  |
| N68 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) Config.cs:126 — Validate always returns true even when validation problems exist
- (medium) Store.cs:228 — NewCode uses Random.Next() which can return negative, producing variable-length codes
- (high) Store.cs:20 — Unsynchronized shared mutable state in Store
- (high) Metrics.cs:16 — Non-atomic counter increment in Metrics.AddCreated
- (high) Store.cs:208 — Internal dictionary escapes via Store.All()
- (critical) Export.cs:75 — Path traversal in ReadReport via user-controlled name parameter
- (high) Authenticator.cs:19 — Non-cryptographic Random used for session token generation
- (high) Program.cs:30 — HTTP listener binds to all interfaces (*) instead of localhost
- (high) Store.cs:27 — No SSRF protection - allows targeting internal services
- (high) Store.cs:208 — All() exposes internal dictionary - breaks encapsulation
- (medium) Program.cs:127 — /l redirect endpoint requires no authentication
- (low) Config.cs:126 — Validate() always returns true even when configuration is invalid
