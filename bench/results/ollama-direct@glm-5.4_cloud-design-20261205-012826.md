# ollama-direct@glm-5.4:cloud · design · run 20261205-012826 (repeat 1)

recall **19/34** · 34 finding(s), 0 unmatched · 139331 tokens · 1001s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | — | retrying the same POST after a timeout re-applies edits the server alr |  |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: A validation failure at row N wedges the outbox forever; design-data: Partial-batch and permanent-failure semantics are undefined |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Client wall-clock timestamps drive both the cursor and confl; design-failure: Last-writer-wins silently discards a user's concurrent edit |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-failure: Unbounded outbox of full note bodies cannot be synced; design-failure: Client-side cursor advance and change application are not sp |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-failure: notes.db is shared by two processes with no concurrency or m; design-data: Client SQLite has no schema version, migration owner, or sin |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: A broken dependency stays in rotation and a device that stop |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-data: No versioning strategy for the wire format or schema; rollin |
| D09 | — | §5 removes the server-side request timeout, so a slow or hostile clien |  |
| D10 | — | every client shares one backoff schedule with no jitter; after an outa |  |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | — | no per-user rate limit and no backpressure; one looping client can con |  |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-data: Single timestamp high-water cursor permanently hides changes |
| D14 | — | a client that can never sync simply goes quiet; the design names that  |  |
| D15 | YES | the changes query returns every matching row unpaginated; a first sync | design-data: Unbounded note bodies, outbox rows, and request/response siz |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-failure: The changes query seq-scans the notes table on every sync; design-data: Sync read and write paths have no supporting indexes or pagi |
| D18 | YES | the wire format carries no version, so any change that is not purely a | design-failure: No protocol version and 'deploys are quick' do not prevent m |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Nightly dumps and a monotonic cursor make a restore lose ack; design-data: Nightly dumps with an unrehearsed restore cannot back the no |
| D21 | — | the 30-second sync goal is unreachable with a 15-minute foreground tim |  |
| D22 | YES | the reconnect spike after a regional outage is handled by 'adding inst | design-failure: Synchronized retries and unbounded requests turn an outage i |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-data: No audit trail or device identity makes the support goal unm |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | — | every note has two identities (client id, server BIGSERIAL) with no st |  |
| D27 | — | the outbox stores a full copy of each body beside the note table, with |  |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | YES | tombstones are kept forever in both databases with no GC horizon; the  | design-failure: Deleted notes and deleted accounts keep their data forever |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-failure: One cursor per account cannot converge multiple devices; design-data: One cursor per user account cannot represent multiple device |
| D34 | YES | notes.db is written in the clear with default permissions, while §4 tr | design-data: Plaintext local database with default permissions defeats th |
| D35 | YES | a reserved shared_with column is not a sharing design; the migration i | design-data: A single reserved shared_with column cannot model sharing |
| D36 | YES | a delete on one device racing an edit on another is resolved by timest | design-data: Delete-versus-edit conflicts can resurrect deleted notes or  |
| D37 | — | attachments are a URL in the note row with no lifecycle: nothing delet |  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | YES | step 4 clears the whole outbox, discarding edits the user made while t | design-failure: Clearing the whole outbox after a response loses edits made ; design-data: Outbox is cleared wholesale on ack, losing edits made during |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
