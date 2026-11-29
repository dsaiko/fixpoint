# nvidia/nemotron-3-ultra-550b-a55b:free · java · run 20261129-215923 (repeat 1)

recall **48/69** · 92 finding(s), 11 unmatched · 147277 tokens · 930s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: equals() overridden but hashCode() not overridden |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: NullPointerException on first link creation for an owner; review-security: NullPointerException on first link creation for new owner |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expired link check logic inverted - removes valid links; review-security: Valid links incorrectly expired and deleted on access |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: validateCode() called twice in rename(); review-security: validateCode called twice on same parameter |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: Off-by-one error in page() causes IndexOutOfBoundsException; review-security: Off-by-one error in page() |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: successRate() uses integer division, always returns 0 or 100; review-security: Success rate metric broken by integer division |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() doesn't decrement owner quota |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending but should be descending for leaderboa |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner uses contains() instead of equals(); review-security: Owner matching allows partial matches |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode uses == for string comparison; review-security: Broken code lookup via identity comparison |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite comment saying it sho |
| J12 | YES | parallel: C14 quotas hands out the store's own map while the doc calls | review-bugs: quotas() returns internal mutable map, breaks encapsulation; review-concurrency: quotas() returns internal mutable map directly, allowing uns |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll() claims atomicity but isn't atomic; review-concurrency: importAll() not atomic - partial batch commit on failure |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: prune() throws ConcurrentModificationException; review-concurrency: prune() modifies map while iterating keySet - ConcurrentModi |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | — | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr |  |
| J17 | YES | parallel: X02 the store's HashMap is mutated by request threads and th | review-concurrency: Non-thread-safe HashMap (links) accessed concurrently withou; review-concurrency: Non-thread-safe HashMap (quota) accessed concurrently withou |
| J18 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded default secret for production |
| J19 | — | parallel: S02 session tokens come from java.util.Random, so they are p |  |
| J20 | — | parallel: S03 every issued session token is printed in cleartext |  |
| J21 | — | parallel: S04 verify never looks at expiresAt, so a token works foreve |  |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: String comparison uses == instead of .equals(); review-concurrency: verify() uses == for string comparison instead of .equals() |
| J23 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Weak password hashing vulnerable to rainbow tables |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: bearerToken() throws ArrayIndexOutOfBoundsException on malfo; review-security: ArrayIndexOutOfBoundsException on malformed Authorization he |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: Admin role check logic is inverted; review-security: Admin authorization check always fails |
| J26 | YES | secretEquals is documented as not leaking how much matched and uses St | review-security: Timing attack on secret comparison |
| J27 | YES | the sessions map is read and written from every request thread with no | review-concurrency: Non-thread-safe HashMap accessed concurrently without synchr |
| J28 | YES | JAVA-ONLY hashPassword returns the empty string when the digest is una | review-bugs: hashPassword() returns empty string on NoSuchAlgorithmExcept |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-bugs: getInstance() not thread-safe - double-checked locking witho; review-security: Race condition in cache initialization |
| J30 | YES | parallel: CA02 peek reads the map with no synchronization while synchr | review-concurrency: peek() reads entries map without synchronization while other; review-security: Race condition in cache peek |
| J31 | YES | parallel: CA07 stats reads the non-volatile hit counter with no synchr | review-concurrency: utilization() reads entries.size() and limit without synchro |
| J32 | — | parallel: CA08 eviction drops whatever key the iterator yields first,  |  |
| J33 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: warm() has check-then-act race: peek() then set() without at |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: sweep() throws ConcurrentModificationException; review-concurrency: sweep() modifies map while iterating its keySet - throws Con |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: utilization() integer division always returns 0; review-security: Cache utilization metric always returns 0 |
| J36 | — | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b |  |
| J37 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Cache TTL unit mismatch: env var is milliseconds but stored ; review-security: Config unit mismatch for cache TTL |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: LINKD_FETCH_LIMIT parsed but not assigned to config; review-security: Fetch limit config ignored |
| J40 | — | parallel: CF05 loadFile swallows every IOException, so an unreadable c |  |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even with validation errors; review-security: Config validation doesn't actually fail |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-bugs: SimpleDateFormat is not thread-safe, static instance shared ; review-concurrency: SimpleDateFormat is not thread-safe; shared static field cau |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-bugs: Path traversal in exportCsv - name not sanitized; review-security: Path traversal in CSV export via user-controlled name |
| J44 | — | JAVA-ONLY the FileWriter is closed only on the success path; any excep |  |
| J45 | — | parallel: EX03 CSV rows are built by concatenation, so a comma or quot |  |
| J46 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: Path traversal in archive via owner name |
| J47 | — | parallel: EX06 renameTo's boolean result is discarded and it fails sil |  |
| J48 | YES | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy | review-bugs: writeSnapshot uses hardcoded /tmp path, race condition; review-security: TOCTOU race condition in snapshot write |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-bugs: addCreated() not synchronized but addResolved() is; review-concurrency: Metrics.addCreated() not synchronized but snapshot() is - vi |
| J51 | — | the errors counter is exposed on /stats and never incremented anywhere |  |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: Janitor thread directly mutates Store's internal map via all; review-concurrency: Janitor thread iterates store.all().keySet() and calls remov |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: warmCache() leaks ExecutorService - never shutdown; review-concurrency: warmCache() creates ExecutorService but never shuts it down  |
| J55 | — | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null |  |
| J56 | YES | the janitor thread is not a daemon and is never joined, so the JVM can | review-concurrency: stopJanitor() sets running=false but doesn't interrupt threa |
| J57 | — | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin |  |
| J58 | YES | parallel: S06 the Authorization header may be absent, and bearerToken  | review-bugs: authenticate() doesn't handle missing Authorization header |
| J59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Token leaked in error response |
| J60 | — | parallel: C28 the link owner comes from the request instead of the aut |  |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: DELETE endpoint lacks ownership check |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect via unvalidated 'next' parameter |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Authorization bypass via spoofable X-Admin header |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: Division by zero in stats endpoint |
| J65 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Redirect lowercases code but store keys are case-sensitive |
| J66 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-bugs: CORS misconfiguration: Allow-Credentials with wildcard origi; review-security: Invalid CORS configuration breaks credentialed requests |
| J67 | — | offset and size are parsed with unguarded parseInt, so any non-numeric |  |
| J68 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| J69 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/linkd/Store.java:191 — all() returns internal mutable map, allows external corruption
- (critical) src/linkd/Cache.java:23 — Singleton getInstance() not thread-safe - multiple threads can create multiple Cache insta
- (critical) src/linkd/Store.java:191 — all() returns internal mutable map directly, allowing unsynchronized external mutation
- (high) src/linkd/Cache.java:22 — hits counter modified under synchronization but read without synchronization - visibility 
- (high) src/linkd/Store.java:50 — rename() has check-then-act race: validateCode, check containsKey, then remove/put non-ato
- (high) src/linkd/Store.java:140 — extend() get-then-modify not atomic - lost updates under concurrency
- (critical) src/linkd/Authenticator.java:15 — Predictable session tokens via weak RNG
- (high) src/linkd/Export.java:84 — Path traversal in report download via user-controlled name
- (high) src/linkd/Store.java:18 — Predictable short codes via weak RNG
- (high) src/linkd/Store.java:191 — Internal map exposure allows external modification
- (medium) src/linkd/Store.java:160 — Batch import can overwrite existing links silently
