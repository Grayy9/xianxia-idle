# 山海行首领横扫

## Goal

为第五境首领加入可读、可闪避、可持久化的周期性横扫招式，并保持普通敌人、营地战斗和局外经济规则不变。

## Current Phase

Complete: implemented, reviewed, regression strengthened, browser verified and documented with UI/model polish.

## Phases

### Phase 1: Discovery
- [x] Read action simulation, UI renderer, current tests, and the latest design records
- [x] Choose a narrow server-authoritative boss-only mechanic
- **Status:** complete

### Phase 2: TDD Implementation
- [x] Add failing action tests for the third-attack sweep and jump/dash evasion
- [x] Implement persisted boss attack cycle and sweep resolution
- [x] Add visible sweep telegraph in the Canvas renderer
- **Status:** complete

### Phase 3: Verification
- [x] Run focused Go/Web tests and inspect failures
- [x] Run full Go, vet, build, JS, Web, and diff checks
- [x] Perform isolated browser smoke test or document why it is unavailable
- **Status:** complete

### Phase 4: Delivery
- [x] Add design record and update README/index
- [x] Update progress and mark plan complete
- [x] Preserve preview data path, formal save, old executable, and unrelated worktree changes; update preview to new code
- **Status:** complete

## Decisions Made

- Only the boss (`Enemy.Boss`) receives the new move; ordinary monsters and existing turn combat are unchanged.
- The third boss attack becomes a 26-step (1.3 second) telegraph and then a 260px ground sweep. Jumping above 55px or dashing through invulnerability avoids it.
- The boss cycle and active sweep flag are JSON fields with `omitempty`, so old action saves default to the existing attack pattern.
- The client renders the existing windup plus a distinct world-space ground zone and countdown; the server remains authoritative.
