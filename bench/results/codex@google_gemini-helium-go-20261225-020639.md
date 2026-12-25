# codex@google/gemini-helium · go · run 20261225-020639 (repeat 1)

recall **50/56** · 93 finding(s), 4 unmatched · 325819 tokens · 390s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Store.Resolve expiry check is inverted; review-security: Inverted expiry check keeps expired links resolvable indefin |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Store.Rename validates from twice instead of validating to; review-security: Store.Rename validates from twice and skips validating to |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Store.Page panics with slice bounds out of range |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: Store.SuccessRate truncates every rate below 100% to 0 |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Store.Delete never decrements owner quota |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Store.Extend revives expired links and resets expiry from no; review-security: Store.Extend resurrects already-expired links |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Store.Import is not atomic and skips quota updates; review-security: Store.Import overwrites existing links without collision or  |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Store.Quotas returns internal map instead of a snapshot |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: createLink swallows strconv.Atoi error on req.TTL |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: preview never closes HTTP response body; review-security: Unclosed HTTP response body in GET /preview/{code} leaks con |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: SSRF in GET /preview/{code} via unvalidated target URLs |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: redirect lowercases case-sensitive short codes |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-security: Missing ownership check in DELETE /links/{code} (IDOR) |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-security: Admin authorization bypass via client-controlled X-Admin hea |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: stats panics with division by zero when store is empty |
| C21 | YES | the export handler returns the server's filesystem path and raw error  | review-security: Verbose error in GET /report leaks ExportDir and OS errors |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: writeJSON calls WriteHeader before setting response headers |
| C23 | YES | wildcard CORS combined with Allow-Credentials on every JSON response | review-security: Overly permissive CORS headers (wildcard with credentials) a |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | YES | ListenAndServe with the default server: no read, write or header timeo | review-security: Plaintext HTTP listener with no server timeouts |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | YES | the signing secret falls back to a hardcoded development value when th | review-security: Hardcoded fallback secret in NewAuthenticator |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens generated with non-cryptographic math/rand |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Plaintext session token written to logs |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Authenticator.Verify never checks session expiration; review-security: Authenticator.Verify never enforces session expiration |
| S05 | YES | passwords are stored as a single unsalted SHA-256, crackable offline a | review-security: Unsalted fast SHA-256 used for password hashing |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin condition is a tautology that rejects every ses; review-security: RequireAdmin logic bug denies all roles including admins and |
| S08 | YES | the 401 response echoes the rejected token back to the caller | review-security: Rejected bearer token reflected in 401 HTTP response |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator.sessions map accessed without synchronization; review-security: Non-constant-time token comparison and unsynchronized sessio |
| CF01 | YES | a malformed LINKD_PORT silently becomes port 0 | review-bugs: LoadConfig ignores invalid LINKD_PORT parse error |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: LoadConfig overwrites default timeout with 0 on parse error; review-security: Invalid LINKD_TIMEOUT_MS disables outbound HTTP timeout (and |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: LINKD_CACHE_TTL_MS is parsed as seconds instead of milliseco |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LoadConfig parses LINKD_FETCH_LIMIT then discards it |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Config.Validate always returns nil |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-concurrency: Concurrent ExportCSV calls race writing and serving the same; review-security: Path traversal in ExportCSV allows arbitrary .csv write and  |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: ExportCSV and ArchiveAll create files with 0666 permissions |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-bugs: ExportCSV formats rows without CSV escaping; review-security: CSV formula and row injection in ExportCSV and ArchiveAll |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-bugs: ArchiveAll defers Close in a loop and ignores write/close er; review-security: ArchiveAll defers f.Close() inside loop (FD exhaustion risk) |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: WriteSnapshot creates temp file in /tmp instead of target di; review-bugs: WriteSnapshot ignores rename and close errors and leaks temp |
| EX07 | — | nothing fsyncs before the rename the comment calls durable, and the te |  |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Cache.Get mutates map, entry.used, and hits under RLock |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Cache.Peek reads map c.m without holding c.mu |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-bugs: Cache.Delete returns without unlocking mutex on missing key; review-concurrency: Cache.Delete returns without unlocking c.mu when key is miss |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Cache timers leak and stale timers delete refreshed entries; review-concurrency: Cache timers are never stopped or cleaned up, allowing stale |
| CA06 | YES | Warm's Peek and Set are separately locked, so the janitor and a handle | review-concurrency: Cache.Warm has a check-then-act TOCTOU race between Peek and |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Cache.Stats reads c.hits without synchronization |
| CA08 | YES | evict drops whatever entry map iteration yields first, not the least r | review-bugs: Cache.evict ignores LRU order and Set evicts on overwrite or |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: Owner spoofing in POST /links |
| C29 | YES | listing, stats and report all return every owner's links to any authen | review-security: Cross-tenant data exposure in GET /links; review-security: Cross-tenant data exposure in GET /report |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | YES | the janitor expires links without touching the quota map, so an owner' | review-bugs: StartJanitor deletes expired links without freeing owner quo |
| X06 | YES | WarmCache and CheckTargets take no context, so their in-flight probes  | review-concurrency: StartJanitor stop function returns without awaiting goroutin |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | — | ArchiveAll discards every WriteString error and still returns nil, so  |  |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: mustHead returns nil on error, causing panic in client.Do |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: Metrics.AddResolved uses a value receiver and discards incre |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | YES | Prune counts removals but returns the number of links left |
| C18 | YES | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | YES | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | YES | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) main.go:25 — main never calls cfg.Validate
- (low) main.go:91 — preview increments link hit count
- (low) main.go:96 — preview ignores request context when fetching target URL
- (low) export.go:71 — AppendAudit does not sanitize newlines (log forging)
