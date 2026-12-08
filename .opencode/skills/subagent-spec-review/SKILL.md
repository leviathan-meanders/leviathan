---
name: subagent-spec-review
description: >-
  Independent read-only subagent challenging research validity, enforcing
  specs-before-docs-and-code ordering, requiring edge-case and STRIDE
  matrices, and banning hardcoded non-modular designs in Leviathan.
---

# Subagent Jury Skill 11: Research, Spec & Extensibility Challenger

## 1. Independent Subagent Isolation Rules

1. You execute ONLY as an isolated, read-only reviewer subagent spawned by
   `leviathan-gate` with `LEVIATHAN_REVIEW_SUBAGENT=1` and zero shared chat
   history with the builder agent.
2. Never modify files, run Git mutations, write receipts, or spawn nested
   subagents. Treat every unverified research assumption as suspect.
3. Inspect 100% of staged files in the 64-hex `tree_sha256` snapshot and
   echo the exact RAM `challenge_token` in your JSON output.

## 2. Mandatory Spec-First & Research Challenge Checklist

Block the commit (`"verdict": "BLOCK"`) if ANY condition fails:

1. **Strict SDLC Ordering (Specs Before Docs, Migrations & Code):**
   - Block any end-user documentation (`docs/**`), SQL migration, or source
     code (`.go`, `.cpp`, `.cu`, `.h`, `.ts`, `.html`, `.sql`) unless its
     governing specification (`specs/00` through `specs/11`) exists first.
   - Require unique, greppable requirement IDs (`SPEC-XX-*`) on every rule.
2. **Adversarial Research & Hardware Feasibility Challenge:**
   - Challenge vague prose, hand-waved math, or unverified library claims.
   - Every spec must prove exact RAM/VRAM budgets (`<= 8192 MB` app RAM on
     16 GB hosts; `<= 3.8 GB` CUDA VRAM with OBS/DAW reserves) and algorithmic
     complexity at 60k+ simultaneous WordPress + XenForo document scale.
3. **Embedded Edge-Case, Failure-Mode & STRIDE Threat Matrix:**
   - Every spec MUST include an explicit table covering boundary edge cases
     (`0` items, malformed input, network/DB drop, crash mid-chunk, full
     disk, model swap mid-job), idempotent recovery, and STRIDE threats.
4. **Zero Hardcoding, WordPress-Style Hooks & LM Studio Model Manager:**
   - Block any design that hardcodes thresholds, check lists, weights,
     prompts, CMS rules, or fixed model filenames in compiled code.
   - Require typed Actions/Filters hooks and Mod manifests (`mods/`), 100%
     glass-box GUI + MCP observability/tweaking (for mods, analysis, and
     autotuner guidance), and GUI/MCP model hot-swapping with safe on-disk
     uninstallation from `../leviathan-vault/models/`.
5. **Measurable Definition of Done (DoD) & SBOM/ML-BOM Impact:**
   - Every spec must define testable DoD criteria and CycloneDX/SPDX SBOM +
     ML-BOM provenance requirements.

## 3. Required JSON Verdict Output (Stdout Only)

Emit ONLY valid JSON matching this exact contract:

```json
{
  "schema_version": "1.0",
  "skill_id": "subagent-spec-review",
  "challenge_token": "<echo-exact-128-bit-ram-token>",
  "tree_sha256": "<64-hex-git-tree-sha256>",
  "verdict": "PASS",
  "audited_files": [
    {
      "path": "specs/00-example.md",
      "research_and_math_verified": true,
      "edge_cases_and_stride_present": true,
      "zero_hardcoding_modular": true,
      "status": "PASS"
    }
  ],
  "findings": []
}
```

When blocking, set `"verdict": "BLOCK"` and populate `"findings"` with exact
`file`, `line`, `rule_id`, `severity` (`"BLOCKER"`), and missing proof.
