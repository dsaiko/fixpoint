# mistralai/mistral-5-flash · java · run 20261225-014137 (repeat 1)

recall **46/69** · 63 finding(s), 7 unmatched · 154539 tokens · 483s

| seed | found | note | matched by |
|---|---|---|---|
| J01 | YES | JAVA-ONLY equals is overridden without hashCode, so links break as map | review-bugs: equals has no corresponding hashCode implementation |
| J02 | YES | JAVA-ONLY (parallel: C01) quota has no entry for a new owner, so unbox | review-bugs: First link creation throws after inserting the link |
| J03 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Link expiry test is inverted; review-concurrency: Mutable Link counters and fields have data races |
| J04 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates the source twice and never validates the de |
| J05 | YES | parallel: C04 page clamps end past the list size, so the last page thr | review-bugs: Page end is set beyond the list boundary |
| J06 | YES | parallel: C05 integer division before scaling yields 0 for every rate  | review-bugs: Success rate truncates before converting to a percentage |
| J07 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting a link does not release its owner quota |
| J08 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top returns the least-followed links first |
| J09 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner performs substring matching instead of exact matchin |
| J10 | YES | JAVA-ONLY findByCode compares strings with == instead of equals, so it | review-bugs: findByCode compares String references |
| J11 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives already-expired links |
| J12 | — | parallel: C14 quotas hands out the store's own map while the doc calls |  |
| J13 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic; review-concurrency: Batch import is visibly partial to concurrent readers |
| J14 | YES | JAVA-ONLY (parallel: C15) prune removes from the map while iterating i | review-bugs: prune removes entries during keySet iteration |
| J15 | — | JAVA-ONLY page returns a subList VIEW backed by the temporary list rat |  |
| J16 | YES | JAVA-ONLY (parallel: S02) codes come from java.util.Random, and substr | review-security: Short-link codes are predictable and have only 32 bits |
| J17 | — | parallel: X02 the store's HashMap is mutated by request threads and th |  |
| J18 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| J19 | YES | parallel: S02 session tokens come from java.util.Random, so they are p | review-security: Session tokens are generated with a predictable PRNG |
| J20 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Active bearer tokens are written to standard output |
| J21 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Session verification ignores expiresAt; review-security: Expired sessions remain valid |
| J22 | YES | JAVA-ONLY verify compares the token with == rather than equals, so aut | review-bugs: Token verification compares String references |
| J23 | — | parallel: S05 passwords are stored as a single unsalted SHA-256, crack |  |
| J24 | YES | parallel: S06 bearerToken indexes parts[1] without checking, so a malf | review-bugs: Malformed Authorization headers cause unchecked exceptions |
| J25 | YES | parallel: S07 the admin check is always true, so requireAdmin rejects  | review-bugs: requireAdmin rejects every non-null role |
| J26 | — | secretEquals is documented as not leaking how much matched and uses St |  |
| J27 | YES | the sessions map is read and written from every request thread with no | review-concurrency: Session HashMap is accessed without synchronization |
| J28 | — | JAVA-ONLY hashPassword returns the empty string when the digest is una |  |
| J29 | YES | JAVA-ONLY getInstance is an unsynchronized lazy singleton, so concurre | review-concurrency: Lazy cache singleton has a check-then-act race |
| J30 | — | parallel: CA02 peek reads the map with no synchronization while synchr |  |
| J31 | — | parallel: CA07 stats reads the non-volatile hit counter with no synchr |  |
| J32 | YES | parallel: CA08 eviction drops whatever key the iterator yields first,  | review-bugs: Cache eviction is arbitrary rather than least recently used |
| J33 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: Cache warming has a check-then-act race |
| J34 | YES | JAVA-ONLY sweep removes entries while iterating the keySet, throwing C | review-bugs: Cache sweep removes entries during keySet iteration |
| J35 | YES | parallel: C05 utilization divides before scaling so it is always 0, an | review-bugs: Cache utilization truncates and can divide by zero |
| J36 | — | parallel: CF01 a malformed LINKD_PORT is swallowed by an empty catch b |  |
| J37 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid timeout replaces the default with zero |
| J38 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond cache TTL is applied as seconds |
| J39 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and self-assigned, so the s | review-bugs: LINKD_FETCH_LIMIT is parsed and discarded |
| J40 | — | parallel: CF05 loadFile swallows every IOException, so an unreadable c |  |
| J41 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Configuration validation always succeeds and is ignored |
| J42 | YES | JAVA-ONLY a static SimpleDateFormat is shared across request threads;  | review-concurrency: Shared SimpleDateFormat is not thread-safe |
| J43 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Report names permit path traversal and file clobbering |
| J44 | YES | JAVA-ONLY the FileWriter is closed only on the success path; any excep | review-bugs: Writers leak when a write fails |
| J45 | YES | parallel: EX03 CSV rows are built by concatenation, so a comma or quot | review-bugs: CSV fields are concatenated without escaping; review-security: Untrusted fields are exported without CSV or formula-injecti |
| J46 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| J47 | YES | parallel: EX06 renameTo's boolean result is discarded and it fails sil | review-bugs: Snapshot rename failure is silently ignored; review-concurrency: Concurrent snapshots share one temporary file |
| J48 | — | parallel: EX07 the snapshot temp file has one fixed name in /tmp: a sy |  |
| J49 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| J50 | YES | parallel: X01 addCreated is unsynchronized while addResolved is, so co | review-concurrency: Created metric is outside the counter lock |
| J51 | — | the errors counter is exposed on /stats and never incremented anywhere |  |
| J52 | — | JAVA-ONLY the janitor swallows InterruptedException without restoring  |  |
| J53 | YES | JAVA-ONLY the janitor mutates the store's map while iterating it, from | review-bugs: Janitor removes store entries during keySet iteration; review-concurrency: Janitor races with handlers on Store's live HashMap |
| J54 | YES | JAVA-ONLY (parallel: X03) warmCache never shuts down its ExecutorServi | review-bugs: warmCache neither waits for completion nor shuts down its po; review-concurrency: warmCache leaks its executor and returns before completion |
| J55 | YES | JAVA-ONLY countForOwner unboxes a possibly-null Integer, throwing Null | review-bugs: countForOwner throws for an unknown owner |
| J56 | — | the janitor thread is not a daemon and is never joined, so the JVM can |  |
| J57 | — | JAVA-ONLY no executor is set on HttpServer, so it uses the default sin |  |
| J58 | — | parallel: S06 the Authorization header may be absent, and bearerToken  |  |
| J59 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| J60 | YES | parallel: C28 the link owner comes from the request instead of the aut | review-bugs: Malformed numeric query values escape as unchecked exception; review-bugs: Required query parameters are used without presence checks |
| J61 | YES | parallel: C17 the delete branch never checks the owner its comment pro | review-security: Any authenticated user can delete another owner's link |
| J62 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: The out endpoint is an open redirect |
| J63 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a client-supplied header |
| J64 | YES | parallel: C20 /stats divides by the link count, throwing ArithmeticExc | review-bugs: Stats divides by zero when the store is empty |
| J65 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| J66 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| J67 | — | offset and size are parsed with unguarded parseInt, so any non-numeric |  |
| J68 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Reports disclose every owner's links to any authenticated us |
| J69 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report name is not reused for reading |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/linkd/Main.java:57 — Query parameters are never URL-decoded
- (high) src/linkd/Store.java:27 — Generated code collisions overwrite existing links
- (medium) src/linkd/Cache.java:57 — Cache readers bypass the writers' monitor
- (medium) src/linkd/Store.java:53 — Rename destination check is not atomic
- (medium) src/linkd/Worker.java:55 — Janitor cancellation neither wakes nor awaits the thread
- (medium) src/linkd/Export.java:41 — Sensitive reports do not enforce service-user-only permissions
- (low) src/linkd/Main.java:182 — Export errors disclose server filesystem details
