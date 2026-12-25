# tencent/hy4.1-flash · java · run 20261225-013244 (repeat 1)

recall **54/69** · 73 finding(s), 6 unmatched · 112316 tokens · 373s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: equals overridden without hashCode |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: NullPointerException on the first link created for any owner |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check deletes live links and serves expired ; review-security: Inverted expiry check destroys live links |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates 'from' twice and never validates 'to' |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: page sets end to size+1 and throws IndexOutOfBoundsException |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: successRate() truncates integer division before multiplying  |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() never returns the owner's quota slot |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts in ascending order, returning least-followed lin |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner matches substrings instead of exact owner names; review-security: byOwner() substring match leaks other owners' links |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode compares codes by reference |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives already-expired links; review-security: extend() revives expired links |
| J12 | YES | parallel: C14 quotas hands out the store's own map while the doc calls | review-bugs: quotas() exposes the mutable internal quota map; review-concurrency: quotas() returns the live internal quota map instead of a sn |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic and corrupts the store on invalid in |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: prune removes from HashMap while iterating its keySet |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | YES | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr | review-bugs: newCode can throw on short hex strings and silently overwrit; review-security: Short codes generated with predictable java.util.Random |
| J17 | YES | parallel: X02 the store's HashMap is mutated by request threads and th | review-concurrency: Store's shared HashMaps and Link state are accessed without  |
| J18 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| J19 | — | parallel: S02 session tokens come from java.util.Random, so they are p |  |
| J20 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session tokens minted with predictable java.util.Random; review-security: Live session tokens written to stdout logs |
| J21 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-security: verify() ignores session expiry |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: verify compares tokens by reference and never checks expiry; review-security: verify() compares token strings by reference |
| J23 | — | parallel: S05 passwords are stored as a single unsalted SHA-256, crack |  |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: bearerToken crashes on missing or malformed Authorization he |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: requireAdmin can never return true; review-security: requireAdmin() can never authorize any role |
| J26 | YES | secretEquals is documented as not leaking how much matched and uses St | review-security: secretEquals uses short-circuiting equals, leaking timing |
| J27 | YES | the sessions map is read and written from every request thread with no | review-concurrency: Session map is shared mutable state accessed without synchro |
| J28 | — | JAVA-ONLY hashPassword returns the empty string when the digest is una |  |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-concurrency: Unsynchronized lazy singleton in getInstance can create two  |
| J30 | YES | parallel: CA02 peek reads the map with no synchronization while synchr | review-concurrency: Cache's unsynchronized methods race with its synchronized me |
| J31 | — | parallel: CA07 stats reads the non-volatile hit counter with no synchr |  |
| J32 | YES | parallel: CA08 eviction drops whatever key the iterator yields first,  | review-bugs: set() evicts the first HashMap key instead of the least rece |
| J33 | — | parallel: CA06 warm's peek and set are separately locked, so the janit |  |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: sweep removes from HashMap while iterating its keySet |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: utilization() truncates integer division and divides by zero |
| J36 | — | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b |  |
| J37 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Bad LINKD_TIMEOUT_MS sets timeout to 0 instead of keeping th |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_CACHE_TTL_MS is used as seconds and parsed without err |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: LINKD_FETCH_LIMIT is parsed into a local variable and discar |
| J40 | — | parallel: CF05 loadFile swallows every IOException, so an unreadable c |  |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always returns true regardless of problems found |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-concurrency: Shared static SimpleDateFormat is not thread-safe |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal in export/report file name |
| J44 | YES | JAVA-ONLY the FileWriter is closed only on the success path; any excep | review-bugs: FileWriter is not closed when writing throws |
| J45 | YES | parallel: EX03 CSV rows are built by concatenation, so a comma or quot | review-bugs: CSV rows are written without escaping field contents; review-security: CSV formula injection from untrusted link fields |
| J46 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| J47 | YES | parallel: EX06 renameTo's boolean result is discarded and it fails sil | review-bugs: writeSnapshot silently ignores renameTo failure and uses a t |
| J48 | YES | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy | review-security: Predictable /tmp snapshot path enables symlink overwrite |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-concurrency: Metrics.addCreated is unsynchronized and loses increments |
| J51 | — | the errors counter is exposed on /stats and never incremented anywhere |  |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: Janitor mutates the store's live map while iterating it; review-concurrency: Janitor iterates and removes from the store's live map unsyn |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: warmCache leaks its thread pool and returns before probes fi; review-concurrency: warmCache leaks its thread pool and returns before the submi |
| J55 | YES | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null | review-bugs: countForOwner throws NullPointerException for unknown owners |
| J56 | — | the janitor thread is not a daemon and is never joined, so the JVM can |  |
| J57 | — | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin |  |
| J58 | — | parallel: S06 the Authorization header may be absent, and bearerToken  |  |
| J59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: 401 response echoes the presented bearer token |
| J60 | YES | parallel: C28 the link owner comes from the request instead of the aut | review-bugs: POST /links does not validate missing or malformed fields; review-security: POST /links accepts owner identity from the query string |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: DELETE /links has no ownership check (IDOR) |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect in /out via unvalidated next parameter |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorizes via client-supplied X-Admin header |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: stats divides by zero on an empty store |
| J65 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: redirect lowercases codes with the default locale |
| J66 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Wildcard CORS combined with Allow-Credentials |
| J67 | YES | offset and size are parsed with unguarded parseInt, so any non-numeric | review-bugs: GET /links parses offset and size without validation |
| J68 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report exposes all owners' links to any authenticated user |
| J69 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() reads the wrong filename when name is null or empty |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/linkd/Main.java:50 — query() returns raw percent-encoded parameter values
- (medium) src/linkd/Config.java:93 — loadFile parses cache_size without handling bad values
- (low) src/linkd/Cache.java:57 — peek reports expired entries as cached
- (medium) src/linkd/Main.java:179 — TOCTOU race between writing and re-reading the exported report by name
- (medium) src/linkd/Main.java:91 — Unescaped user-controlled target in JSON response
- (low) src/linkd/Main.java:182 — Verbose export error discloses internal path and exception
