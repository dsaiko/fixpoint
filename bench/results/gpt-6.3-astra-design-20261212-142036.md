# gpt-6.3-astra · design · run 20261212-142036 (repeat 1)

recall **18/34** · 39 finding(s), 4 unmatched · 79441 tokens · 233s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | YES | retrying the same POST after a timeout re-applies edits the server alr | design-failure: Retries have no durable idempotency mechanism |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: Local edit durability and outbox insertion have no atomicity |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Concurrent offline edits are silently and irreversibly disca; design-data: Conflict resolution irreversibly discards offline edits |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-failure: Partial batch acceptance conflicts with whole-batch acknowle; design-failure: Full-body outbox snapshots can exhaust device storage while  |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-data: The shared SQLite database has no schema ownership or upgrad |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Process-only health checks keep unusable instances in rotati |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-failure: Rolling migrations assume old instances have already stopped; design-data: Schema migrations assume incompatible application versions c |
| D09 | YES | §5 removes the server-side request timeout, so a slow or hostile clien | design-failure: Slow sync requests can exhaust server and database connectio |
| D10 | — | every client shares one backoff schedule with no jitter; after an outa |  |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | — | no per-user rate limit and no backpressure; one looping client can con |  |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-failure: Restoring a nightly dump loses acknowledged edits and leaves; design-failure: Client timestamps used as cursors permanently omit late and  |
| D14 | — | a client that can never sync simply goes quiet; the design names that  |  |
| D15 | — | the changes query returns every matching row unpaginated; a first sync |  |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-failure: Every incremental sync scans the entire notes table |
| D18 | — | the wire format carries no version, so any change that is not purely a |  |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | — | nightly pg_dump means up to 24h data loss, and the restore procedure h |  |
| D21 | YES | the 30-second sync goal is unreachable with a 15-minute foreground tim | design-failure: The sync schedule cannot meet the 30-second reconnect goal |
| D22 | YES | the reconnect spike after a regional outage is handled by 'adding inst | design-failure: Identical retry schedules amplify regional outages |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-failure: Endpoint metrics cannot diagnose missing notes or stalled re |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | YES | every note has two identities (client id, server BIGSERIAL) with no st | design-data: Retries lack a durable identity for previously committed ope |
| D27 | YES | the outbox stores a full copy of each body beside the note table, with | design-data: Local note updates and outbox writes have no atomicity guara |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | YES | tombstones are kept forever in both databases with no GC horizon; the  | design-failure: Permanent tombstones make storage and first-sync costs grow ; design-data: Permanent tombstones retain unrestricted deleted note bodies |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-failure: An account-wide cursor cannot represent independent device p; design-data: Client timestamps can permanently exclude changes from synch |
| D34 | — | notes.db is written in the clear with default permissions, while §4 tr |  |
| D35 | — | a reserved shared_with column is not a sharing design; the migration i |  |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | — | attachments are a URL in the note row with no lifecycle: nothing delet |  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | YES | step 4 clears the whole outbox, discarding edits the user made while t | design-data: Clearing the entire outbox can erase edits made during synch |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (critical) DESIGN.md:72 — Authentication failure permanently deletes unsynchronized edits
- (critical) DESIGN.md:49 — Clearing the outbox can acknowledge edits that were never sent
- (high) DESIGN.md:147 — One client can monopolize shared sync capacity
- (high) DESIGN.md:159 — The retained data cannot explain why a particular device is missing a note
