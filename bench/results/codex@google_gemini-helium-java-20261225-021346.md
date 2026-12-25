# codex@google/gemini-helium · java · run 20261225-021346 (repeat 1)

recall **60/69** · 87 finding(s), 10 unmatched · 369029 tokens · 387s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: equals() is overridden without hashCode() |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: NullPointerException on first link created for an owner |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check in resolve() deletes live links and se; review-security: Inverted expiry check in resolve serves expired links foreve |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates from twice and never validates to; review-security: Store.rename validates source code twice and skips validatin |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: page() off-by-one sets end to all.size() + 1 |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: successRate() truncates to 0% or 100% due to integer divisio |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() never decrements the owner's quota |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending instead of most hits first |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner() matches substrings instead of exact owner names; review-security: Substring match in byOwner leaks other owners' links |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode() compares codes with == instead of equals() |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links and resets expiry from now; review-security: Store.extend revives already-expired links |
| J12 | YES | parallel: C14 quotas hands out the store's own map while the doc calls | review-bugs: quotas() and all() expose live mutable internal maps; review-concurrency: quotas() exposes the internal unsynchronized quota map inste |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll() is not atomic and does not update quotas |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: prune() throws ConcurrentModificationException when removing |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | YES | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr | review-bugs: newCode() throws StringIndexOutOfBoundsException on short he; review-security: Predictable 32-bit short codes minted with java.util.Random |
| J17 | YES | parallel: X02 the store's HashMap is mutated by request threads and th | review-concurrency: Unsynchronized links/quota maps and Link fields race across  |
| J18 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is missing |
| J19 | YES | parallel: S02 session tokens come from java.util.Random, so they are p | review-security: Predictable session tokens generated with java.util.Random |
| J20 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Live session tokens written to stdout |
| J21 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify() never checks session expiration; review-security: Session verification ignores expiresAt and compares tokens w |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: verify() compares tokens with == instead of equals() |
| J23 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Weak unsalted SHA-256 password hashing with silent failure |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: bearerToken() throws on null or malformed Authorization head; review-security: Unvalidated Authorization header parsing in bearerToken |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: requireAdmin() condition is always true and rejects every se |
| J26 | YES | secretEquals is documented as not leaking how much matched and uses St | review-security: Non-constant-time secret comparison in secretEquals |
| J27 | YES | the sessions map is read and written from every request thread with no | review-concurrency: sessions HashMap is accessed without synchronization |
| J28 | YES | JAVA-ONLY hashPassword returns the empty string when the digest is una | review-bugs: hashPassword() swallows NoSuchAlgorithmException and returns |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-concurrency: Cache.getInstance() has an unsynchronized lazy initializatio |
| J30 | YES | parallel: CA02 peek reads the map with no synchronization while synchr | review-concurrency: peek(), stats(), and utilization() read shared mutable state |
| J31 | — | parallel: CA07 stats reads the non-volatile hit counter with no synchr |  |
| J32 | YES | parallel: CA08 eviction drops whatever key the iterator yields first,  | review-bugs: Cache eviction is not LRU and ignores updates and zero limit |
| J33 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: warm() has a check-then-act race between peek() and set() |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: sweep() throws ConcurrentModificationException when removing |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: utilization() truncates via integer division and divides by  |
| J36 | YES | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b | review-bugs: Config silently swallows invalid LINKD_PORT and non-missing  |
| J37 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS overwrites the default with 0 |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_CACHE_TTL_MS is stored as seconds without converting f |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: Self-assignment ignores LINKD_FETCH_LIMIT |
| J40 | — | parallel: CF05 loadFile swallows every IOException, so an unreadable c |  |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even when configuration is in; review-security: Config.validate always returns true and bad LINKD_TIMEOUT_MS |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-concurrency: Shared static SimpleDateFormat STAMP is not thread-safe |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal in exportCsv and readReport via report name |
| J44 | YES | JAVA-ONLY the FileWriter is closed only on the success path; any excep | review-bugs: FileWriter instances are leaked if write() throws an IOExcep |
| J45 | YES | parallel: EX03 CSV rows are built by concatenation, so a comma or quot | review-bugs: CSV writers do not escape commas, quotes, or newlines; review-concurrency: exportCsv() and readReport() race on concurrent access to th |
| J46 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: Path traversal in archiveAll via owner key |
| J47 | YES | parallel: EX06 renameTo's boolean result is discarded and it fails sil | review-bugs: writeSnapshot() ignores renameTo() failure and stages across |
| J48 | YES | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy | review-concurrency: writeSnapshot() races on a fixed shared temp path /tmp/linkd; review-security: Predictable temporary file in /tmp in writeSnapshot |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-concurrency: Metrics.addCreated() is unsynchronized, causing lost updates |
| J51 | — | the errors counter is exposed on /stats and never incremented anywhere |  |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: ConcurrentModificationException terminates the janitor threa; review-concurrency: Janitor thread iterates and mutates store.all() concurrently |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: warmCache() leaks executor threads and returns before work c; review-concurrency: warmCache leaks an 8-thread ExecutorService and returns befo |
| J55 | YES | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null | review-bugs: countForOwner() throws NullPointerException for unknown owne |
| J56 | YES | the janitor thread is not a daemon and is never joined, so the JVM can | review-bugs: stopJanitor() does not interrupt the sleeping janitor thread; review-concurrency: stopJanitor() fails to interrupt/join the janitor thread and |
| J57 | — | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin |  |
| J58 | — | parallel: S06 the Authorization header may be absent, and bearerToken  |  |
| J59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Authentication failure response echoes presented token |
| J60 | YES | parallel: C28 the link owner comes from the request instead of the aut | review-bugs: links() POST does not guard against null query fields or esc; review-security: POST /links trusts client-supplied owner parameter |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Missing ownership check on DELETE /links allows IDOR deletio |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect via unvalidated next parameter on GET /out |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Client-controlled X-Admin header bypasses admin authorizatio |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: stats() divides by zero when the store is empty |
| J65 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: redirect() dereferences null code and lowercases case-sensit |
| J66 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Wildcard CORS combined with Access-Control-Allow-Credentials |
| J67 | — | offset and size are parsed with unguarded parseInt, so any non-numeric |  |
| J68 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: GET /report exposes every owner's links to any authenticated |
| J69 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() reads the wrong file when name is null or empty |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/linkd/Main.java:57 — query() does not URL-decode query keys or values
- (medium) src/linkd/Cache.java:58 — peek() treats expired entries as cached
- (medium) src/linkd/Main.java:28 — main() ignores the return value of cfg.validate()
- (medium) src/linkd/Main.java:191 — respond() sends chunked framing on 204 responses and forces JSON Content-Type
- (low) src/linkd/Store.java:196 — validateCode() throws NullPointerException on null code
- (low) src/linkd/Worker.java:78 — checkTargets() does not stop on first failure as documented
- (high) src/linkd/Store.java:191 — all() exposes the internal unsynchronized links HashMap
- (medium) src/linkd/Main.java:182 — Verbose 500 error in /report leaks internal directory and exception details
- (low) src/linkd/Main.java:91 — Unescaped JSON string construction in POST /links response
- (low) src/linkd/Export.java:77 — Audit log writer lacks newline sanitization and explicit permissions
