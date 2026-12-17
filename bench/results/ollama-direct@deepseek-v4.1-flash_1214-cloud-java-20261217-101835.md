# ollama-direct@deepseek-v4.1-flash:1214-cloud · java · run 20261217-101835 (repeat 1)

recall **54/69** · 71 finding(s), 7 unmatched · 238916 tokens · 406s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: equals is overridden without hashCode |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: Creating the first link for an owner throws NullPointerExcep |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry condition is inverted in resolve; review-concurrency: Mutable Link fields and hit increments are unsynchronized |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates the source code twice instead of validating |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: Pagination end index can exceed the list size |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: successRate performs integer division before multiplying |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting a link does not update owner quota |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top sorts links in ascending hit order |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner matches substrings rather than exact owners |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode compares strings by reference |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives already-expired links |
| J12 | YES | parallel: C14 quotas hands out the store's own map while the doc calls | review-bugs: quotas returns the mutable internal map |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: prune removes entries while iterating the key set |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | YES | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr | review-bugs: Generated codes can collide and overwrite existing links; review-security: Short-link codes come from a predictable PRNG and expose onl |
| J17 | YES | parallel: X02 the store's HashMap is mutated by request threads and th | review-concurrency: Unsynchronized Store maps race across request and janitor th |
| J18 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| J19 | YES | parallel: S02 session tokens come from java.util.Random, so they are p | review-security: Session tokens are generated with a predictable PRNG |
| J20 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Live session tokens are written to stdout logs |
| J21 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Expired sessions are never expired or removed; review-security: Session expiration is never enforced during verification |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: Session lookup compares token strings by reference |
| J23 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are stored with a single unsalted SHA-256 digest |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: bearerToken crashes on missing or malformed Authorization he |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: requireAdmin can never return true |
| J26 | — | secretEquals is documented as not leaking how much matched and uses St |  |
| J27 | YES | the sessions map is read and written from every request thread with no | review-concurrency: Session map is accessed concurrently without synchronization |
| J28 | — | JAVA-ONLY hashPassword returns the empty string when the digest is una |  |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-concurrency: getInstance uses an unsafe lazy singleton initialization |
| J30 | YES | parallel: CA02 peek reads the map with no synchronization while synchr | review-concurrency: Cache.peek reads entries without the Cache monitor |
| J31 | YES | parallel: CA07 stats reads the non-volatile hit counter with no synchr | review-concurrency: Cache.stats and utilization read mutable state without synch |
| J32 | YES | parallel: CA08 eviction drops whatever key the iterator yields first,  | review-bugs: Eviction does not select the least recently used entry |
| J33 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: Cache.warm has a check-then-act race with cache mutations |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: sweep removes entries from the map during iteration |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: Cache utilization uses integer division and can divide by ze |
| J36 | — | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b |  |
| J37 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid timeout falls back to zero instead of the default |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond TTL is stored as a second count |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| J40 | — | parallel: CF05 loadFile swallows every IOException, so an unreadable c |  |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always returns true after finding problems |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-concurrency: Shared SimpleDateFormat is not thread-safe |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: User-controlled report and owner names permit path traversal |
| J44 | YES | JAVA-ONLY the FileWriter is closed only on the success path; any excep | review-bugs: File writers are leaked when writes fail |
| J45 | YES | parallel: EX03 CSV rows are built by concatenation, so a comma or quot | review-bugs: CSV fields are not quoted or escaped; review-security: CSV export is vulnerable to formula injection |
| J46 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| J47 | YES | parallel: EX06 renameTo's boolean result is discarded and it fails sil | review-bugs: Snapshot rename result is ignored and is not guaranteed atom |
| J48 | YES | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy | review-concurrency: writeSnapshot uses a shared temporary path and races between; review-security: Snapshot uses a predictable shared temporary file |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-concurrency: Metrics.addCreated races with snapshot and other counters |
| J51 | — | the errors counter is exposed on /stats and never incremented anywhere |  |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: Janitor removes entries while iterating the store map; review-concurrency: Janitor iterates and mutates the live Store map without sync |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: warmCache returns before work completes and leaks its thread; review-concurrency: warmCache leaks a thread pool and returns before work comple |
| J55 | YES | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null | review-bugs: countForOwner throws NullPointerException for unknown owners |
| J56 | — | the janitor thread is not a daemon and is never joined, so the JVM can |  |
| J57 | — | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin |  |
| J58 | — | parallel: S06 the Authorization header may be absent, and bearerToken  |  |
| J59 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| J60 | YES | parallel: C28 the link owner comes from the request instead of the aut | review-bugs: Missing required POST parameters cause NullPointerException; review-security: Link ownership is taken from client input instead of the ses |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Any authenticated user can delete another owner's link |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated next parameter creates an open redirect |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint trusts a client-controlled X-Admin header |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: Stats endpoint divides by zero when no links exist |
| J65 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Redirect with no code dereferences null |
| J66 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| J67 | YES | offset and size are parsed with unguarded parseInt, so any non-numeric | review-bugs: Pagination query values are parsed without error handling |
| J68 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint discloses links belonging to every owner |
| J69 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Report request with omitted name writes one file and reads a; review-concurrency: Concurrent report requests race on the same output file |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) src/linkd/Authenticator.java:77 — Password hashing depends on the platform default charset
- (medium) src/linkd/Cache.java:66 — set evicts on updates and exceeds a zero limit
- (high) src/linkd/Config.java:54 — LINKD_CACHE_SIZE is parsed but never applied
- (medium) src/linkd/Main.java:28 — Configuration validation result is ignored
- (high) src/linkd/Main.java:57 — Query parameters are never URL-decoded
- (medium) src/linkd/Main.java:86 — TTL parsing can throw unchecked exceptions and accepts negative values
- (medium) src/linkd/Export.java:41 — Export files are created with default filesystem permissions despite containing all owners
