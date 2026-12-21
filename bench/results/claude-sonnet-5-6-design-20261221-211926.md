# claude-sonnet-5-6 · design · run 20261221-211926 (repeat 1)

recall **20/34** · 36 finding(s), 0 unmatched · 17294 tokens · 114s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | YES | retrying the same POST after a timeout re-applies edits the server alr | design-failure: Retries are not idempotent, so a lost response can duplicate |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: Partial batch failure has no client behaviour: one bad row w; design-data: Partial batch apply has no defined outbox outcome and contra |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Last-writer-wins on client clocks permanently destroys the l; design-data: Sync cursor is based on client-clock modified_at, so late-ar |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-failure: Sending the entire outbox in one unbounded request can never; design-data: Unbounded single-request sync can grow until it can never su |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-failure: Desktop and CLI share notes.db with no concurrency or schema; design-data: Two processes share notes.db with no rule for who may write  |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Liveness-only healthz keeps broken instances in rotation |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-failure: Rolling deploys do run old and new versions together, and ro; design-data: Schema migrations assume a rolling deploy never mixes versio |
| D09 | YES | §5 removes the server-side request timeout, so a slow or hostile clien | design-failure: Synchronized retries with no jitter or backpressure will pro |
| D10 | — | every client shares one backoff schedule with no jitter; after an outa |  |
| D11 | YES | retries repeat until acknowledged with no attempt limit: a batch the s | design-data: Tombstones keep deleted note bodies forever |
| D12 | YES | no per-user rate limit and no backpressure; one looping client can con | design-failure: No per-user rate limit or size cap lets one client consume s |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-failure: A per-account cursor over client modified_at silently skips  |
| D14 | — | a client that can never sync simply goes quiet; the design names that  |  |
| D15 | — | the changes query returns every matching row unpaginated; a first sync |  |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-failure: The changes query has no index or pagination, so the databas |
| D18 | YES | the wire format carries no version, so any change that is not purely a | design-failure: With no protocol version, old clients and new servers cannot; design-data: No version on the wire protocol or in notes.db |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Restoring a nightly dump loses up to a day of acknowledged e; design-data: Restoring a nightly dump loses acknowledged edits and leaves |
| D21 | YES | the 30-second sync goal is unreachable with a 15-minute foreground tim | design-failure: Sync triggers cannot meet the 30-second reconnect goal |
| D22 | — | the reconnect spike after a regional outage is handled by 'adding inst |  |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-failure: Stuck or diverged devices are invisible, so the support goal; design-data: No sync record, so the support diagnosability goal cannot be |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | YES | every note has two identities (client id, server BIGSERIAL) with no st | design-data: Random 32-bit client ids collide, and nothing defines note i; design-data: Retried batches carry no identity, so replays cannot be reco |
| D27 | — | the outbox stores a full copy of each body beside the note table, with |  |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | — | tombstones are kept forever in both databases with no GC horizon; the  |  |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-data: One cursor per account makes devices skip each other's chang |
| D34 | — | notes.db is written in the clear with default permissions, while §4 tr |  |
| D35 | YES | a reserved shared_with column is not a sharing design; the migration i | design-data: A reserved shared_with field does not prepare the data model |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | — | attachments are a URL in the note row with no lifecycle: nothing delet |  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | YES | step 4 clears the whole outbox, discarding edits the user made while t | design-failure: Clearing the whole outbox on response drops edits made while; design-data: Clearing 'the outbox' on response deletes edits made while t |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
