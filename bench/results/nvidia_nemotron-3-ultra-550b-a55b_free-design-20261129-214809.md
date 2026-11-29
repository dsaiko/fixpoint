# nvidia/nemotron-3-ultra-550b-a55b:free · design · run 20261129-214809 (repeat 1)

recall **20/34** · 32 finding(s), 0 unmatched · 84825 tokens · 480s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | YES | retrying the same POST after a timeout re-applies edits the server alr | design-data: Server partial batch application without idempotency |
| D02 | — | §5 claims one transaction per request AND that rows 1..N-1 survive a f |  |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Clock-skew-based last-writer-wins silently loses data; design-data: Clock-skew conflict resolution causes silent data loss |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-failure: Uncapped outbox grows without bound during prolonged offline |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-data: Concurrent SQLite access without concurrency strategy; design-data: No client schema migration strategy for shared SQLite file |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Health check does not verify database connectivity |
| D08 | — | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  |  |
| D09 | YES | §5 removes the server-side request timeout, so a slow or hostile clien | design-failure: No server request timeout enables connection exhaustion; design-data: No server request timeout enables connection exhaustion |
| D10 | YES | every client shares one backoff schedule with no jitter; after an outa | design-failure: Fixed retry backoff causes thundering herd after outages |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | YES | no per-user rate limit and no backpressure; one looping client can con | design-failure: No per-user rate limit enables abuse and accidental DoS |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-data: Cursor precision loses edits at millisecond boundaries |
| D14 | YES | a client that can never sync simply goes quiet; the design names that  | design-failure: No observability for clients that stop syncing |
| D15 | YES | the changes query returns every matching row unpaginated; a first sync | design-failure: Changes query has no pagination, returns unbounded result se; design-data: Unbounded changes query returns all matching rows |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-data: Deleted notes retained forever with no compaction |
| D18 | YES | the wire format carries no version, so any change that is not purely a | design-failure: No protocol versioning makes breaking changes impossible; design-data: Protocol versioning strategy only handles additive changes |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Backup restore procedure is untested; design-data: Restore procedure not rehearsed |
| D21 | — | the 30-second sync goal is unreachable with a 15-minute foreground tim |  |
| D22 | — | the reconnect spike after a regional outage is handled by 'adding inst |  |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-failure: No audit trail prevents debugging sync issues; design-data: No audit trail makes debugging impossible |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | — | every note has two identities (client id, server BIGSERIAL) with no st |  |
| D27 | YES | the outbox stores a full copy of each body beside the note table, with | design-failure: Outbox stores full note body per edit, causing storage ampli |
| D28 | YES | nothing caps a note body, so one pasted file becomes a row and a reque | design-failure: Unbounded note body size enables storage exhaustion |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | YES | tombstones are kept forever in both databases with no GC horizon; the  | design-failure: Deleted notes accumulate forever with no cleanup plan |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-data: Single cursor per user breaks multi-device sync |
| D34 | YES | notes.db is written in the clear with default permissions, while §4 tr | design-failure: No client-side encryption at rest |
| D35 | — | a reserved shared_with column is not a sharing design; the migration i |  |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | — | attachments are a URL in the note row with no lifecycle: nothing delet |  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | — | step 4 clears the whole outbox, discarding edits the user made while t |  |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
