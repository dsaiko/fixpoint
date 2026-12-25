# mistralai/mistral-5-flash · go · run 20261225-012916 (repeat 1)

recall **38/56** · 61 finding(s), 2 unmatched · 143221 tokens · 555s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Resolve inverts expiry handling; review-security: Expiry comparison is reversed |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Page uses an out-of-range bound |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate truncates before multiplying |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Quota accounting is not maintained |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives expired links |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Import is not atomic |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas exposes mutable internal state |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: Malformed TTL becomes zero |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: Preview leaks response bodies; review-concurrency: Preview neither propagates cancellation nor closes upstream  |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: Preview provides full-read SSRF to internal services |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: Redirect lowercases case-sensitive codes |
| C17 | — | deleteLink never checks the owner its comment promises to check: any c |  |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-security: Admin authorization trusts a spoofable request header |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: Stats divides by zero when empty |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | — | writeJSON calls WriteHeader before setting headers, so Content-Type an |  |
| C23 | — | wildcard CORS combined with Allow-Credentials on every JSON response |  |
| C24 | YES | the create handler decodes an unbounded request body straight into mem | review-security: Link creation accepts unbounded request bodies |
| C25 | YES | ListenAndServe with the default server: no read, write or header timeo | review-security: HTTP server has no connection timeouts |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | — | the signing secret falls back to a hardcoded development value when th |  |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens use a non-cryptographic PRNG |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Raw bearer tokens are written to application logs |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Verify accepts expired sessions; review-security: Expired session tokens remain valid indefinitely |
| S05 | — | passwords are stored as a single unsalted SHA-256, crackable offline a |  |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin rejects every role |
| S08 | — | the 401 response echoes the rejected token back to the caller |  |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Session issuance and revocation race with verification |
| CF01 | YES | a malformed LINKD_PORT silently becomes port 0 | review-bugs: Invalid port silently becomes zero |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: Timeout parse errors overwrite the default |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: Cache TTL uses the wrong units |
| CF04 | — | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti |  |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Validation never rejects bad configuration |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: Report name permits path traversal and file overwrite |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: Cross-owner exports are created with permissive file modes |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-bugs: CSV fields are not escaped; review-security: CSV export permits spreadsheet formula and structure injecti |
| EX04 | — | defer inside the loop holds every file open until ArchiveAll returns |  |
| EX06 | — | the rename's error is discarded and /tmp is usually another filesystem |  |
| EX07 | YES | nothing fsyncs before the rename the comment calls durable, and the te | review-bugs: WriteSnapshot ignores rename failure |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Cache read paths mutate and access state without adequate lo |
| CA02 | — | Peek reads the map with no lock at all while other goroutines are writ |  |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-concurrency: Deleting a missing entry returns with the mutex locked |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Stale cache timers delete replacement entries; review-concurrency: Stale timers can delete newer cache entries |
| CA06 | YES | Warm's Peek and Set are separately locked, so the janitor and a handle | review-concurrency: Warm has a check-then-act race that overwrites fresh entries |
| CA07 | — | Stats reads the hits counter with no lock while Get is incrementing it |  |
| CA08 | — | evict drops whatever entry map iteration yields first, not the least r |  |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link creation allows owner impersonation |
| C29 | YES | listing, stats and report all return every owner's links to any authen | review-security: Any authenticated user can delete any link; review-security: List and report endpoints disclose every owner's links |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | YES | ArchiveAll discards every WriteString error and still returns nil, so  | review-bugs: ArchiveAll ignores I/O failures |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: mustHead returns nil after request errors |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: AddResolved increments a copy; review-concurrency: AddResolved copies a live mutex and updates only the copy |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | YES | Prune counts removals but returns the number of links left |
| C18 | YES | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | — | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | YES | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) export.go:36 — Archive filenames collide across owners
- (high) export.go:26 — Concurrent reports can corrupt the same CSV file
