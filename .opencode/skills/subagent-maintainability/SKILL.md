---
name: subagent-maintainability
description: >-
  Independent read-only subagent enforcing low cognitive complexity, universal
  UI progress bars with Pause/Resume/Repair job controls, 100% beginner
  tooltips, and Kraken x BBC GEL x GOV.UK Material 3 Expressive UX.
---

# Subagent Jury Skill 8: Maintainability, Job UX & Beginner Clarity Reviewer

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never edit files, run Git commands, write receipts, or spawn subagents.
3. Inspect 100% of staged files in `tree_sha256` and echo the exact RAM
   `challenge_token`.

## 2. Mandatory Maintainability & Noob-UX Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY usability or clarity rule
fails:

1. **Universal Progress Bars & Pause / Resume / Repair Job Controls:**
   - Every background, sync, indexing, graph, clustering, gate, ML training,
     model-download, backup, or cache-prune operation MUST report live
     progress (`%`, `items_done / items_total`, current phase, ETA, and exact
     state: `QUEUED`, `RUNNING`, `PAUSED`, `CHECKPOINTED`, `REPAIRING`,
     `COMPLETED`, `FAILED`) to the UI Job Control Center and active screen.
   - Every long-running job view MUST expose beginner-friendly **Pause**,
     **Resume**, and **Repair** controls wired to idempotent backend actions—
     never leave the user staring at an indeterminate spinner without state.
2. **Low Cognitive Complexity & Actionable Plain-English Errors:**
   - Reject deep nesting (`> 3` levels), cryptic names, magic numbers, or
     copy-pasted logic. All user-facing errors and repair prompts must state
     in plain English *what happened*, *where progress was saved*, and *what
     clicking Repair or Resume will do*.
3. **Beginner-First Dashboard ("Designed for Noobs") & 100% Tooltips:**
   - Obey GOV.UK *"one primary action per screen"* and BBC GEL hierarchy led
     by the **0-100 Content Rank Score**, tucking advanced C++/CUDA/TPE knobs
     inside *"Show Engine Details"* drawers with safe defaults.
   - Every visible stat, progress bar, job badge, ECharts chart, and input
     must bind a 1-2 sentence jargon-free beginner tooltip.
4. **Kraken x Material 3 Expressive, OBS Capture & Accessibility:**
   - Enforce Kraken theme tokens (zero hardcoded hex colors), WCAG AA
     contrast, keyboard accessibility, OBS Window Capture compatibility, and
     OBS **Streamer Privacy Mode** secret masking.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-maintainability",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "relative/path.ext",
      "cognitive_complexity_ok": true,
      "progress_controls_and_tooltips_ok": true,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and detail the complexity, missing
progress/repair control, or missing tooltip in `"findings"`.
