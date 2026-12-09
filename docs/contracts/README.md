# Contracts index

This index summarizes the current binding rules and classifies all 34 proposal documents in `docs/contracts/`.
Individual proposal documents remain historical records of what the maintainer approved on a given date and retain their original line references and earlier version numbers.
Do not change an approved contract document without maintainer approval.

## Current binding versions and invariants

- **Formats**: project version `1`, saved-state version `14` (superseding versions `12` and `13` cited in earlier contracts), WebSocket stream version `10`, and HTTP state media type `application/vnd.podsim.state-7+json`.
- **Simulation clock**: 30 Hz (`30` ticks per simulated second).
- **Clearance and shared track**: always-on shape clearance applies to every network (`shapeClearance` and `lateralMerges` network fields are removed), with anchor-front shared-track clearance and the compiled envelope-reach oracle.
- **Virtual platoons**: virtual platoons can link across mixed-speed routes when `speedBeforeLane` braking keeps the follower's stop point at least the link clearance behind its predecessor.
- **Incidents**: faults and emergencies are always enabled (except during the traffic demo) with no project switch.
  Per section 5.1.5 of the stage 7 contract, service-impact counters (`clearedTicks`, `delayedRiderTicks`, `endedTicks`, `maxTicks`) advance only while a random sampler of their kind is live (`perHour > 0`).
  Per the incident suspension and recovery-drive contracts, an evacuated empty-recovery pod keeps its destination station until arrival (unless debris forces a reroute) and is bounded by its frozen free-flow remaining time plus 30 simulated minutes.
- **Restore**: physical restore preserves pod speeds, reserved track, and exact whole routes within route limits without block-end snapping.
  Damaged or invalid saved states move aside with no partial recovery; only files over 128 MiB stay untouched.
- **LondonFull variants**: `london-full:shared-compact` is the local default (paired curved approaches at 287 of 309 passenger stations, +40 m at Bank, -10 m access roads at 5 stations; desktop Chrome review pending).
  The adopted `london-full:wharf` variant (+60 m at Waterloo, SHA-256 `e4ac6a12...`) supersedes the original `d68a69b8...` hash in the wharf qualification proposal; see [station admission](../studies/station-admission.md#branch-and-ci-checks) for its passing reruns.

## Active binding contracts and amendments

| Document | Scope | Notes |
| --- | --- | --- |
| [Service contracts](service-contract-proposals.md) | Order consent, vehicle classes, and service rules | Cites saved-state version 12; current version is 14. |
| [Service byte limits](service-byte-contract-proposal.md) | Saved-state, stream, and HTTP byte bounds | Active caps for plain and Express formats. |
| [Express physical and encoding](express-physical-encoding-contract-proposal.md) | `express-v1` order contract and wire encoding | Cites saved-state version 13; current version is 14. |
| [Express standees](express-standees-contract-proposal.md) | 6 m Express body, standees, dwell, polyline tail | Amended by shape-clearance and shared-track contracts. |
| [Generated-order consent](generated-order-consent-contract-proposal.md) | `generatedOrderConsent` project setting | Active project and command-digest extension. |
| [Tick rate](tick-rate-contract-proposal.md) | 30 Hz simulation clock | Implemented and active. |
| [Incident service transitions](incident-service-transitions-contract-proposal.md) | Stage 1 service withdrawal and pickup release | Active base for faults and emergencies. |
| [Incident suspension](incident-suspension-contract-proposal.md) | Stage 2 pod faults, debris, and evacuation | Amended by recovery-drive gate. |
| [Incident emergency](incident-emergency-contract-proposal.md) | Stage 3 rider emergency unloading | Amended by emergency berth-claim and claim-yield contracts. |
| [Marker removal](marker-removal-contract-proposal.md) | Always-on incidents without project markers | Active; removed incident contract markers. |
| [Incident stage 7](incident-stage7-contract-proposal.md) | Random fault and emergency samplers and release soaks | Cites saved-state version 12; current version is 14. Section 5.1.5 binds rate-0 counters. |
| [Berth claim deadlock](berth-claim-deadlock-proposal.md) | Prevent empty-move claim deadlock behind unclaimed pickups | Option A approved and built. |
| [Emergency berth claim](emergency-berth-claim-proposal.md) | Bound emergency priority over far empty berth claims | Option A approved and built. |
| [Emergency claim yield amendment](emergency-claim-yield-amendment-proposal.md) | Far berth claim yields to bound emergency | Approved and built. |
| [Recovery drive gate](recovery-drive-gate-proposal.md) | Frozen deadline for empty recovery pods after clear | Option A approved and built. |
| [Bank load choice](bank-load-choice-proposal.md) | Multi-bank load balancing at Bank | Option A landed. |
| [Second shared-track amendment](shared-track-amendment-2-proposal.md) | Anchor front and compiled envelope-reach oracle | Replaces local front and reach bound from first amendment. |
| [Shape clearance always-on](shape-clearance-always-on-proposal.md) | Always-on shape clearance and all-pairs audit | Removes `shapeClearance` and `lateralMerges` fields. |
| [London road fillets](london-fillets-proposal.md) | Tangent curved station and parking roads with ramp speed | Built on `london-full` variants (`dedicated` keeps chords). |
| [Restore speed](restore-speed-proposal.md) | Restore pod speed and reserved track with stop check | Option A built; extended by exact restore coordinates. |
| [Exact restore coordinates](exact-restore-coordinates-proposal.md) | Whole-route save and restore without block-end snap | Option D built; introduced saved-state version 14. |
| [LondonFull variant names](london-full-variant-names-amendment-proposal.md) | `london-full:<variant>` naming and `-express` flag | Approved; `shared-compact` is the local default. |
| [Express London qualification](express-london-qualification-proposal.md) | Qualification of internal fixture `london-full:dedicated` (D) | Qualified as an internal fixture. |
| [Express shared-track qualification](express-shared-track-qualification-proposal.md) | Qualification of opt-in `london-full:shared` | Qualified on filleted roads. |
| [Express wharf qualification](express-wharf-qualification-proposal.md) | Qualification rows HX1 to HX13 for `london-full:wharf` | Original hash `d68a69b8...` failed HX11; adopted +60 m hash `e4ac6a12...` passed HX7, HX10 to HX12 (Chrome pending). |

## Superseded interim amendments

| Document | Superseded by |
| --- | --- |
| [Shape clearance amendment](shape-clearance-amendment-proposal.md) | [Shape clearance always-on](shape-clearance-always-on-proposal.md) |
| [Shared-track amendment](shared-track-amendment-proposal.md) | [Second shared-track amendment](shared-track-amendment-2-proposal.md) and [Shape clearance always-on](shape-clearance-always-on-proposal.md) |

## Closed, withdrawn, and diagnostic-only proposals

| Document | Disposition |
| --- | --- |
| [Express London adoption screen](express-london-adoption-screen-proposal.md) | Screen failed; D adoption stopped. Retained as the `cmd/compare screen` CLI specification. |
| [Distant berth target](distant-berth-target-proposal.md) | Withdrawn (unsafe). |
| [Station pod limit](station-pod-limit-proposal.md) | Closed without build. |
| [Individual limits amendment](individual-limits-amendment-proposal.md) | Closed with no amendment. |
| [Debris refusal](debris-refusal-proposal.md) | Decided: no change. |
| [Pickup swap state](pickup-swap-state-proposal.md) | Decided: not now (unbuilt). |
| [Positioning under load](loaded-positioning-proposal.md) | Pilots only; stopped with D adoption. |
