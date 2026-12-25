# tencent/hy4.1-flash · cpp · run 20261225-013902 (repeat 1)

recall **49/64** · 77 finding(s), 6 unmatched · 114209 tokens · 380s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | YES | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer | review-security: Short codes come from unseeded rand() and overwrite collisio |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check in Store::resolve deletes live links a; review-security: Inverted expiry check deletes live links and keeps expired l |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store::rename validates 'from' twice and never validates 'to |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: Store::page constructs an out-of-range iterator when size ex; review-security: Store::page constructs an out-of-bounds iterator range |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: Store::success_rate truncates integer division to 0 |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: Store::remove never decrements the owner's quota |
| P07 | — | parallel: C10 top sorts by hits ascending, so the leaderboard shows th |  |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: Store::top sorts ascending and pads results with empty links |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Store::by_owner performs substring matching instead of exact; review-security: by_owner uses substring matching and leaks other owners' lin |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store::extend revives expired links; review-security: extend() revives expired links |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: Store::quotas returns the live internal map instead of a sna |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Store::import_all is not atomic and does not update quotas |
| P13 | — | CPP-ONLY prune erases through the iterator and then increments it: the |  |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Store::prune invalidates its iterator and returns the wrong  |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: Store::last_code returns a string_view into a destroyed loca |
| P16 | — | CPP-ONLY create returns a raw pointer into the map; any later erase or |  |
| P17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-concurrency: Concurrent std::rand() calls race on shared libc PRNG state; review-security: Session tokens are predictable because they use unseeded std |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued session tokens are written to stdout |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Authenticator::verify ignores session expiry; review-concurrency: verify() returns an internal Session* that concurrent issue( |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Authenticator::require_admin rejects every session |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Unsalted fast DJB2 hash used for passwords |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-bugs: bearer_token overflows a fixed stack buffer and dereferences; review-security: Unauthenticated stack buffer overflow and null dereference i |
| P24 | — | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no |  |
| P25 | YES | secret_equals is documented as not leaking how much matched and return | review-security: secret_equals compares secrets with early exit |
| P26 | — | CPP-ONLY verify hands out a pointer into the sessions map; a concurren |  |
| P27 | YES | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele | review-security: Cache leaks Entry allocations and invalidates iterators duri |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Cache never deletes heap-allocated Entry objects |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Cache::set evicts the first key instead of the LRU entry and |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: Cache::sweep erases elements while advancing the invalidated |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: Cache::utilization truncates integer division and divides by |
| P32 | YES | parallel: CA02 the cache has no mutex at all, while the janitor thread | review-concurrency: Cache entries_, Entry pointers and hits_ accessed by multipl |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | — | parallel: CF02 the failure branch logs 'keeping default' and then assi |  |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_TIMEOUT_MS is treated as seconds and a zero value over; review-bugs: LINKD_CACHE_TTL_MS is assigned to Seconds without millisecon |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT is parsed and discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even when configuration is in; review-security: validate() always returns true and main() ignores the result |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: Path traversal in report name permits arbitrary file read an |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Export files are written with world-readable permissions |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-security: CSV formula injection in exported reports |
| P42 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot renames the temp file before flushing its con; review-security: Predictable /tmp snapshot path enables symlink clobbering |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row returns a pointer to a local stack buffer |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: Metrics::errors_ is left uninitialized |
| P46 | YES | parallel: X01 the counters are plain longs incremented from the janito | review-concurrency: Metrics counters are plain longs modified from concurrent re |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: Janitor erases from store.all() while incrementing the inval; review-concurrency: Janitor mutates Store::links_ concurrently with request thre |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: warm_cache detaches its worker threads and terminates the pr; review-bugs: stop_janitor never joins the janitor thread |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: check_targets reads one element past the end of the vector; review-security: Off-by-one out-of-bounds read in check_targets |
| P51 | YES | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en | review-bugs: count_for_owner mutates the store's quota map on read; review-concurrency: count_for_owner inserts into the shared quota_ map during a  |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: create_link throws uncaught exceptions on missing or invalid |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: create_link trusts client-supplied owner and ttl |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-bugs: delete_link never checks that the session owner owns the lin; review-security: delete_link performs no ownership or authorization check |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect and header injection via /out?next= |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-bugs: admin_quotas trusts an x-admin header instead of the session; review-security: Admin endpoint authorized by spoofable x-admin header instea |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: stats divides by zero on an empty store; review-security: Division by zero in /stats when the store is empty |
| P59 | — | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv |  |
| P60 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive wildcard CORS with allow-credentials |
| P61 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: 401 response reflects the presented token into the body |
| P62 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) store.cpp:59 — Store::rename uses a dangling reference after erasing the map node
- (high) export.cpp:63 — report() exports links.csv but reads /.csv when name is omitted
- (medium) store.cpp:26 — Store::create overwrites an existing link on code collision
- (low) cache.cpp:31 — Cache::peek reports expired entries as cached
- (high) main.cpp:62 — CRLF injection and unvalidated redirect target in Location header
- (high) store.cpp:59 — Store::rename uses a dangling reference and skips destination validation
