# Architecture

## Purpose and safety boundary

`internal/commandcenter` builds deterministic peak-reduction recommendations for an energy site. It has no network client, telemetry ingestion, persistence, or equipment-control interface. `cmd/demo` uses synthetic values only. A returned plan is advisory, not a dispatch command or certified operating procedure.

## Planning flow

1. `PlanDemandResponse` validates site ID, planning-window duration (1–1440 minutes), finite non-negative demand values, and every asset.
2. The required reduction is `max(0, ForecastDemandKW - TargetDemandKW)`.
3. Flexible-load availability is its declared maximum curtailment kW.
4. Battery availability is the lesser of inverter maximum kW and usable energy above reserve divided by window hours. Usable energy is `capacity kWh * (state of charge - reserve) / 100`.
5. Candidate resources are sorted by cost per kWh, then asset ID. The planner allocates only the remaining required reduction and stops when the target is met or no resource capacity remains.
6. Results include per-asset dispatch kW and window energy kWh, total planned and residual reduction, and projected demand.

## Validation and operations

IDs must be non-empty and unique. Costs, power, capacity, state-of-charge percentages, demand, and curtailment values are validated for appropriate ranges and finite values. Unknown asset kinds, duplicate IDs, invalid battery reserves, and arithmetic overflow fail the request without returning a partial plan. Zero-cost assets are allowed. A resource with no energy above its reserve is simply unavailable.

The cost sort is a simple merit order and does not model ramp rates, minimum run times, rebound effects, network constraints, tariffs, degradation, telemetry freshness, or operational approval. Production integration must account for those constraints before using any plan.

## Components and verification

- `internal/commandcenter/engine.go`: demand-response planning and asset validation.
- `internal/commandcenter/engine_test.go`: merit order, battery energy reserve, unmet demand, no-op targets, invalid assets, and overflow cases.
- `cmd/demo/main.go`: synthetic campus peak scenario.
- `index.html`: self-contained interactive planner with no backend or external assets.
- `.github/workflows/pages.yml`: uploads `docs/` and deploys it to GitHub Pages on pushes to `main` and manual dispatch.
