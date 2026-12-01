# Findings

- `internal/action/action.go` currently gives bosses only a longer ordinary windup (`18` steps) and the same 110px melee hit condition as normal melee enemies.
- `Enemy` is JSON persisted, so the cycle counter and active sweep flag can be added as optional fields without a migration.
- `web/action-game.js` already renders `windup` with a red cone and countdown arc; a boss-only gold arc can reuse this stable renderer without changing input or DOM structure.
- Existing `TestTelegraphJumpAndDashAvoidRealHits` proves ground, jump, and dash evasion for ordinary telegraphs. New tests should pin the boss-only third attack separately.

- Review feedback confirmed the old JSON test stood inside ordinary range and serialized cycle0; strengthened tests now catch dropping either optional JSON field. Recording Canvas matrices catches a1.65-scaled danger area in both facings.
- Final renderer uses world-space rectangle front260/back24/height55 and a separate1.65-scaled model, with fixed boss HUD to avoid duplicate narrow-screen labels.
