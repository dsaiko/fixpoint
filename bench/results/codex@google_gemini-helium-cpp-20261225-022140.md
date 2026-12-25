# codex@google/gemini-helium · cpp · run 20261225-022140 (repeat 1)

recall **56/64** · 112 finding(s), 18 unmatched · 318859 tokens · 352s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | YES | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer | review-security: Predictable short link codes and silent collision overwrite |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiration check in Store::resolve; review-security: Inverted expiry check deletes valid links and keeps expired  |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store::rename validates `from` twice and never validates `to; review-security: Store::rename() validates 'from' twice and never validates ' |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: Off-by-one out-of-bounds iterator in Store::page; review-security: Out-of-bounds vector read and unchecked negative offset in S |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: Integer division truncation in Store::success_rate |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: Store::remove never decrements the owner's quota |
| P07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Store::top sorts ascending instead of descending |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: Store::top pads output with empty links when n exceeds store |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Store::by_owner performs substring matching instead of exact; review-security: Substring match in Store::by_owner() leaks other owners' lin |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store::extend revives already-expired links; review-security: Store::extend() revives already-expired links |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: Store::quotas returns a mutable internal reference instead o |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Store::import_all is not atomic and does not update owner qu |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-bugs: Iterator invalidation in Store::prune; review-security: Iterator invalidation use-after-free in Store::prune() |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Store::prune returns remaining count instead of removed coun |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: Store::last_code returns a dangling std::string_view; review-security: Dangling std::string_view returned by Store::last_code() |
| P16 | — | CPP-ONLY create returns a raw pointer into the map; any later erase or |  |
| P17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-concurrency: Non-thread-safe std::rand() called concurrently for tokens a; review-security: Predictable session tokens generated with unseeded std::rand |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Active session tokens written to stdout logs |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Authenticator::verify never checks session expiration; review-security: Session expiry never enforced in Authenticator::verify() |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Authenticator::require_admin always returns false |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Weak unsalted DJB2 algorithm used in hash_password() |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-bugs: Fixed 64-byte stack buffer overflow in bearer_token; review-security: Pre-authentication stack buffer overflow in bearer_token() |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: Null pointer dereference in bearer_token when header has no ; review-security: Pre-authentication null pointer dereference in bearer_token( |
| P25 | YES | secret_equals is documented as not leaking how much matched and return | review-security: Non-constant-time comparison in secret_equals() |
| P26 | — | CPP-ONLY verify hands out a pointer into the sessions map; a concurren |  |
| P27 | YES | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele | review-bugs: Memory leaks on eviction and overwrite in Cache::set |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Memory leak in Cache::~Cache |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Cache::set evicts lexicographically first key instead of lea |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: Memory leak in Cache::erase; review-bugs: Iterator invalidation and memory leak in Cache::sweep |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: Integer division truncation and division by zero in Cache::u |
| P32 | — | parallel: CA02 the cache has no mutex at all, while the janitor thread |  |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | — | parallel: CF02 the failure branch logs 'keeping default' and then assi |  |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: LINKD_TIMEOUT_MS uses wrong units and overwrites default on ; review-bugs: LINKD_CACHE_TTL_MS uses seconds instead of milliseconds |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT is parsed and discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even when configuration error; review-security: validate() always returns true and fails to reject unsafe co |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: Path traversal allows arbitrary .csv file write in export_cs |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Multi-tenant CSV exports created with default world-readable |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-bugs: export_csv and archive_all write unescaped CSV and ignore I/; review-security: Unescaped CSV output allows formula and row injection |
| P42 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: Path traversal via owner name in archive_all() |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot renames an unflushed/open file from /tmp and ; review-concurrency: write_snapshot() races on hardcoded temp file /tmp/linkd-sna |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row returns a pointer to a local stack buffer; review-security: Dangling pointer to stack buffer returned by format_row() |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: Metrics::errors_ has no default member initializer; review-security: Uninitialized Metrics::errors_ leaks heap memory via /stats |
| P46 | YES | parallel: X01 the counters are plain longs incremented from the janito | review-concurrency: Metrics counters are non-atomic and race across request hand |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: Iterator invalidation in start_janitor cleanup loop; review-security: Iterator invalidation use-after-free in janitor loop |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: stop_janitor never joins or deletes g_janitor; review-bugs: warm_cache never joins worker threads, triggering std::termi |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: Off-by-one out-of-bounds read in check_targets; review-security: Out-of-bounds vector read in check_targets() |
| P51 | YES | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en | review-bugs: count_for_owner inserts zero entries for unknown owners into; review-concurrency: count_for_owner() mutates Store::quotas() via unlocked opera |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: Unchecked query.at() calls throw uncaught std::out_of_range; review-security: Uncaught exceptions from std::map::at() on missing query par |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: Spoofable owner parameter in create_link(); review-security: Signed integer overflow and negative TTL accepted in create_ |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: Missing ownership authorization (IDOR) in delete_link() |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect and potential header injection in /out endpoin |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization bypass via client-controlled x-admin hea |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: Division by zero in stats() when the store is empty; review-concurrency: stats() performs separate non-atomic reads across Store (TOC |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-bugs: std::tolower called on signed char without including <cctype; review-bugs: redirect lowercases codes even though Store allows uppercase |
| P60 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS headers combine wildcard origin with credent |
| P61 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Presented token reflected verbatim in 401 error response |
| P62 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Cross-tenant link data exposure in /report endpoint |
| P63 | YES | every service object is heap-allocated with raw new and never deleted, | review-bugs: main() exits without stopping the janitor thread or freeing ; review-concurrency: main() spawns the janitor thread and exits without stopping  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() reads wrong filename when query parameter name is e; review-concurrency: report() has a write-then-read TOCTOU race on a shared CSV f |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (critical) store.cpp:59 — Use-after-free in Store::rename
- (high) store.cpp:175 — Store::last_code selects the lexicographically largest code, not the newest
- (medium) store.cpp:26 — Store::create silently overwrites existing link on code collision and accepts negative ttl
- (high) cache.cpp:20 — Memory leak when Cache::get evicts an expired entry
- (medium) cache.cpp:31 — Cache::peek reports expired entries as cached
- (critical) cache.cpp:39 — Undefined behavior in Cache::set when limit_ is 0
- (medium) export.cpp:57 — append_audit ignores file open and write failures
- (medium) export.cpp:64 — read_report silently returns an empty string on missing or unreadable files
- (medium) main.cpp:44 — Signed integer overflow in TTL calculation in create_link
- (high) main.cpp:143 — main() ignores the return value of validate(g_cfg)
- (critical) linkd.h:49 — Store has no synchronization; concurrent accesses race on links_ and quota_
- (critical) linkd.h:101 — Cache has no synchronization; data races across warm_cache(), janitor sweep(), and readers
- (critical) linkd.h:75 — Authenticator::sessions_ is unsynchronized and verify() returns a raw Session*
- (high) store.cpp:28 — Store::create() returns a raw Link* into links_, causing use-after-free under concurrency
- (high) export.cpp:63 — Path traversal allows arbitrary .csv file read in read_report()
- (high) store.cpp:59 — Use-after-free in Store::rename()
- (medium) main.cpp:62 — No CRLF/control-character filtering on Location redirect targets
- (medium) cache.cpp:20 — Memory leaks on cache eviction, expiry, erase, overwrite, and destruction
