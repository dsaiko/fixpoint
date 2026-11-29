# nvidia/nemotron-3-ultra-550b-a55b:free · cpp · run 20261129-222312 (repeat 1)

recall **43/64** · 74 finding(s), 6 unmatched · 134349 tokens · 472s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | — | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer |  |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() inverts expiry check - deletes valid links and ret; review-concurrency: Logic bug: resolve erases valid links |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates 'from' code twice instead of 'from' and ' |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: page() has off-by-one in end calculation |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: success_rate() uses wrong integer division order - returns 0 |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: remove() doesn't decrement owner's quota |
| P07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending but comment says "most hits first" |
| P08 | — | CPP-ONLY top calls resize(n) without clamping, so asking for more link |  |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() uses substring match instead of exact match; review-security: by_owner uses substring match instead of exact match |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite comment saying expiry |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-concurrency: Internal map exposed for unsynchronized mutation |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all() not atomic - partial batch can be stored on fai; review-security: import_all not atomic and lacks validation |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-bugs: prune() has iterator invalidation - erases while iterating; review-concurrency: Iterator invalidation in Store::prune |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns wrong value - returns remaining count instea |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: last_code() returns dangling string_view to local variable; review-concurrency: Dangling string_view from last_code() |
| P16 | — | CPP-ONLY create returns a raw pointer into the map; any later erase or |  |
| P17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded default secret used when LINKD_SECRET not set |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Cryptographically insecure session token generation using st |
| P19 | — | parallel: S03 every issued session token is printed in cleartext |  |
| P20 | — | parallel: S04 verify never looks at expires_at, so a token works forev |  |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin always rejects valid admin/owner sessions; review-security: require_admin logic bug always returns false |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Extremely weak password hashing (DJB2, no salt, no stretchin |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-security: Buffer overflow and null pointer dereference in bearer_token |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: bearer_token has buffer overflow and null pointer dereferenc |
| P25 | YES | secret_equals is documented as not leaking how much matched and return | review-security: Timing attack vulnerability in secret_equals |
| P26 | — | CPP-ONLY verify hands out a pointer into the sessions map; a concurren |  |
| P27 | YES | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele | review-bugs: Memory leak - Entry objects allocated with new but never del; review-concurrency: Memory leak in Cache destructor |
| P28 | — | CPP-ONLY the destructor clears the map without deleting the Entry poin |  |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: set() evicts wrong entry - uses map order not LRU |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: sweep() has iterator invalidation - erases while iterating; review-concurrency: Iterator invalidation in Cache::sweep |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: utilization() uses wrong integer division order - always ret; review-security: Integer division bug in Cache::utilization |
| P32 | YES | parallel: CA02 the cache has no mutex at all, while the janitor thread | review-concurrency: Data race on entries_ map in Cache |
| P33 | YES | parallel: CF01 atoi cannot report failure and returns 0, so a malforme | review-security: Unsafe atoi usage for configuration parsing |
| P34 | — | parallel: CF02 the failure branch logs 'keeping default' and then assi |  |
| P35 | — | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st |  |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT parsed but never assigned to config |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even when validation fails; review-security: validate() always returns true even when validation fails |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-bugs: export_csv and archive_all vulnerable to path traversal via ; review-security: Path traversal in export_csv via user-controlled name parame |
| P40 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| P41 | — | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in |  |
| P42 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot uses fixed /tmp path - race condition and cro; review-security: TOCTOU race condition and predictable temp file in write_sna |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row returns pointer to local stack array |
| P45 | — | CPP-ONLY the errors_ counter has no initializer while its siblings do, |  |
| P46 | YES | parallel: X01 the counters are plain longs incremented from the janito | review-concurrency: Data race on Metrics counters |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: start_janitor() has iterator invalidation and use-after-free; review-concurrency: Janitor bypasses encapsulation, races with other threads |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: warm_cache() creates detached threads that are never joined ; review-concurrency: Thread leak in warm_cache |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: check_targets reads out of bounds with off-by-one loop; review-concurrency: Out-of-bounds access in check_targets |
| P51 | — | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en |  |
| P52 | YES | CPP-ONLY the janitor thread is heap-allocated, never joined and never  | review-concurrency: Thread leak and use-after-free in janitor thread |
| P53 | — | CPP-ONLY the handler reads query parameters with .at(), which throws s |  |
| P54 | — | parallel: C28 the link owner comes from the query string instead of th |  |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-bugs: delete_link doesn't verify ownership - any authenticated use; review-security: Missing authorization check in delete_link endpoint |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect vulnerability in /out endpoint |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint protected only by spoofable header |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: stats() divides by zero when store is empty; review-security: Division by zero in stats endpoint |
| P59 | — | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv |  |
| P60 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Invalid CORS configuration: wildcard origin with credentials |
| P61 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Token leaked in error message |
| P62 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() filename mismatch when name is empty; review-bugs: handle() calls bearer_token with empty string causing crash |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) config.cpp:21 — LINKD_TIMEOUT_MS and LINKD_CACHE_TTL_MS truncated from milliseconds to seconds
- (low) auth.cpp:38 — verify() uses O(n) linear search instead of O(log n) map lookup
- (critical) auth.cpp:10 — Data race on sessions_ map in Authenticator
- (critical) store.cpp:9 — Data race on links_ and quota_ maps in Store
- (critical) main.cpp:23 — No synchronization for global shared state
- (low) store.cpp:81 — Integer division bug in Store::success_rate
