# beam-ollama-direct · go · run 20261205-103231 (repeat 1)

recall **41/56** · 65 finding(s), 1 unmatched · 559765 tokens · 433s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Resolve treats live links as expired (inverted condition) |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Rename validates `from` twice and never validates `to` |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Page computes end = len+1, causing slice out of range |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate uses integer division in wrong order |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Delete does not return quota slot despite documenting it |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives expired links |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Import is not atomic and updates no quota |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns the live internal map; review-concurrency: Store.Quotas hands out the live internal map |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: createLink ignores TTL parse errors, yielding zero-length TT |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: preview leaks HTTP response body on read error |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: preview endpoint fetches attacker-controlled targets (SSRF) |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: redirect lowercases code, breaking mixed-case link codes |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-security: deleteLink has no ownership check |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-bugs: adminQuotas checks a header that middleware never sets; review-security: adminQuotas authorizes via spoofable X-Admin header |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: stats divides by zero when there are no links |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: writeJSON calls WriteHeader before setting headers |
| C23 | YES | wildcard CORS combined with Allow-Credentials on every JSON response | review-security: Permissive CORS with credentials enabled |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | — | ListenAndServe with the default server: no read, write or header timeo |  |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | YES | the signing secret falls back to a hardcoded development value when th | review-security: Hardcoded fallback secret in source |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens generated with predictable math/rand |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Full session token written to logs |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Verify ignores session expiry; review-security: Verify ignores session expiry |
| S05 | YES | passwords are stored as a single unsalted SHA-256, crackable offline a | review-security: Password hashed with unsalted SHA-256 |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin condition is always true; review-security: RequireAdmin condition is always true |
| S08 | YES | the 401 response echoes the rejected token back to the caller | review-security: Unauthorized response echoes submitted token |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator.sessions map is accessed without synchronizati |
| CF01 | YES | a malformed LINKD_PORT silently becomes port 0 | review-bugs: Bad LINKD_PORT silently overwrites default with zero |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: Bad LINKD_TIMEOUT_MS still overwrites default with zero |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: LINKD_CACHE_TTL_MS multiplied by seconds despite millisecond |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT is parsed but never assigned; review-security: LINKD_FETCH_LIMIT is parsed but ignored |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Validate always returns nil, failing to refuse bad config |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: ExportCSV allows path traversal via name |
| EX02 | YES | the export holding every owner's links is written world-readable | review-bugs: ExportCSV writes report with mode 0666 despite intended 0600; review-security: Export writes report world-readable (0666) |
| EX03 | — | CSV rows are built with Sprintf, so a comma or quote in a target break |  |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-bugs: ArchiveAll uses defer inside loop, accumulating open files |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: WriteSnapshot ignores close/rename errors and temp location |
| EX07 | — | nothing fsyncs before the rename the comment calls durable, and the te |  |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Cache.Get deletes from the map while holding only a read loc |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-bugs: Peek does not check expiry or lock, reporting stale entries; review-concurrency: Cache.Peek reads the map without any lock |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-concurrency: Cache.Delete returns without unlocking on the missing-key pa |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Delete does not stop/clean scheduled timer; review-concurrency: Cache overwrites timers without stopping the previous one |
| CA06 | — | Warm's Peek and Set are separately locked, so the janitor and a handle |  |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Cache.Stats reads hits without synchronization |
| CA08 | — | evict drops whatever entry map iteration yields first, not the least r |  |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: createLink trusts Owner from request body |
| C29 | — | listing, stats and report all return every owner's links to any authen |  |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | — | ArchiveAll discards every WriteString error and still returns nil, so  |  |
| C08 | — | mustHead logs and returns nil request; client.Do(nil) panics |  |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: Metrics.AddResolved uses value receiver, so counter never up |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | — | Prune counts removals but returns the number of links left |
| C18 | YES | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | — | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | YES | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) store.go:197 — Prune returns remaining count instead of removed count
