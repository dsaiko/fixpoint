# gpt-6.3-astra · java · run 20261212-142521 (repeat 1)

recall **54/69** · 89 finding(s), 20 unmatched · 302349 tokens · 461s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: Code-based equality has no matching hashCode implementation |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: Creating the first link for an owner throws after inserting ; review-bugs: Missing targets cause an uncaught null dereference |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link deletes it and expired links remain us; review-security: The resolver serves expired links and deletes active ones |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and accepts invalid destin |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: Partial pages use an end index beyond the list; review-bugs: Pagination accepts negative bounds and overflowing ranges |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: Success percentages are truncated to zero or one hundred |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting and expiring links never releases owner quota |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: The leaderboard returns the least followed links first |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: Owner lookup performs substring matching; review-security: Owner filtering includes records from other accounts |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode compares String references instead of code values |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link can shorten its lifetime or revive an expir |
| J12 | YES | parallel: C14 quotas hands out the store's own map while the doc calls | review-bugs: The quota snapshot exposes mutable store state |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: A failed batch import leaves partial changes in the store; review-concurrency: Concurrent readers can observe a partially imported batch |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: Pruning multiple links can fail after a partial removal |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | YES | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr | review-bugs: Short hexadecimal random values crash code generation |
| J17 | — | parallel: X02 the store's HashMap is mutated by request threads and th |  |
| J18 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| J19 | YES | parallel: S02 session tokens come from java.util.Random, so they are p | review-security: Session tokens use a predictable non-cryptographic generator |
| J20 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session issuance writes complete bearer tokens to stdout |
| J21 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Session lifetime is never checked and expired sessions accum |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: Token verification compares object identities; review-security: Session verification ignores expiration and compares token r |
| J23 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses unsalted single-pass SHA-256 |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: Missing or malformed Authorization headers crash request han |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: requireAdmin rejects every role |
| J26 | — | secretEquals is documented as not leaking how much matched and uses St |  |
| J27 | — | the sessions map is read and written from every request thread with no |  |
| J28 | — | JAVA-ONLY hashPassword returns the empty string when the digest is una |  |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-concurrency: Lazy cache initialization can return different singleton ins |
| J30 | YES | parallel: CA02 peek reads the map with no synchronization while synchr | review-concurrency: Cache readers bypass the lock protecting mutable state |
| J31 | — | parallel: CA07 stats reads the non-volatile hit counter with no synchr |  |
| J32 | YES | parallel: CA08 eviction drops whatever key the iterator yields first,  | review-bugs: Cache eviction ignores recency and evicts on replacements |
| J33 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: Cache warming can overwrite a newer entry between the presen |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: Cache sweep can throw while removing expired entries |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: Cache utilization loses fractional occupancy and crashes at  |
| J36 | — | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b |  |
| J37 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout settings replace the working default with  |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Cache TTL milliseconds are treated as seconds |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: LINKD_FETCH_LIMIT never changes the configured limit |
| J40 | YES | parallel: CF05 loadFile swallows every IOException, so an unreadable c | review-bugs: Configuration file read failures are silently treated as mis |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Invalid configurations pass validation and startup continues |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-concurrency: Concurrent CSV exports share a non-thread-safe date formatte |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Report filenames permit directory traversal and file overwri |
| J44 | YES | JAVA-ONLY the FileWriter is closed only on the success path; any excep | review-bugs: File writers leak when a write fails |
| J45 | YES | parallel: EX03 CSV rows are built by concatenation, so a comma or quot | review-bugs: CSV fields are written without escaping; review-security: Sensitive CSV exports do not enforce owner-only permissions |
| J46 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| J47 | YES | parallel: EX06 renameTo's boolean result is discarded and it fails sil | review-bugs: Snapshot publication can silently fail |
| J48 | YES | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy | review-concurrency: Snapshot writers share a single temporary file; review-security: The snapshot uses a predictable shared temporary file |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-concurrency: Created metrics lose concurrent increments |
| J51 | YES | the errors counter is exposed on /stats and never incremented anywhere | review-bugs: The dashboard error counter can never increase |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: The janitor can terminate permanently while removing expired; review-concurrency: Janitor traverses the live store map concurrently with reque |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: Cache warming leaks worker pools and returns before completi; review-concurrency: Each cache warm-up leaks a fixed thread pool |
| J55 | YES | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null | review-bugs: Counting links for an unknown owner throws |
| J56 | — | the janitor thread is not a daemon and is never joined, so the JVM can |  |
| J57 | YES | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin | review-concurrency: A blocked HTTP exchange stalls the entire server |
| J58 | — | parallel: S06 the Authorization header may be absent, and bearerToken  |  |
| J59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Authentication failures reflect submitted credentials in res |
| J60 | YES | parallel: C28 the link owner comes from the request instead of the aut | review-security: Link creation trusts a caller-supplied owner |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Link deletion does not enforce ownership |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: Permanent redirects bypass subsequent click counting; review-security: The email redirect endpoint accepts arbitrary destinations |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization trusts a client-controlled heade |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: The stats endpoint divides by zero on an empty store; review-concurrency: Statistics combine hit totals and link counts from different |
| J65 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Redirect handling crashes on missing codes and changes valid |
| J66 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| J67 | — | offset and size are parsed with unguarded parseInt, so any non-numeric |  |
| J68 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: Reports silently omit links beyond the first thousand |
| J69 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Unnamed reports are read from a different file than the one  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (critical) src/linkd/Store.java:27 — Generated code collisions silently overwrite existing links
- (high) src/linkd/Main.java:32 — The server never establishes any usable sessions
- (high) src/linkd/Main.java:57 — Query parameters are never URL-decoded
- (high) src/linkd/Main.java:156 — The quotas endpoint discards every owner's link count
- (medium) src/linkd/Cache.java:58 — Expired cache entries prevent warming
- (medium) src/linkd/Export.java:68 — Snapshot writes do not provide the promised crash durability
- (medium) src/linkd/Main.java:35 — A listener startup failure leaves the process running
- (medium) src/linkd/Main.java:86 — Invalid numeric request parameters escape the HTTP error handling
- (medium) src/linkd/Main.java:188 — CSV and plain-text responses are advertised as JSON
- (medium) src/linkd/Store.java:163 — Successful imports omit owner quota accounting
- (medium) src/linkd/Store.java:192 — The all accessor exposes the backing links map
- (medium) src/linkd/Worker.java:77 — Target checking never probes destinations or stops at the first failure
- (high) src/linkd/Main.java:35 — Failed server startup leaves the janitor running indefinitely
- (medium) src/linkd/Worker.java:56 — Stopping the janitor neither awaits termination nor permits restart
- (medium) src/linkd/Authenticator.java:49 — Session verification races with issuance and revocation
- (medium) src/linkd/Store.java:45 — Concurrent resolutions lose link hits
- (medium) src/linkd/Store.java:53 — Concurrent renames can overwrite a link after both destination checks pass
- (medium) src/linkd/Export.java:41 — Concurrent reports with the same name can overwrite each other's output
- (high) src/linkd/Main.java:37 — The service accepts bearer credentials over plaintext HTTP
- (medium) src/linkd/Main.java:179 — Report generation exposes links belonging to other accounts
