# eco-energy-command-center

An offline demand-response planning library for energy operators. Given a site's forecast peak, a target demand cap, and available flexible resources, it produces a cost-ordered peak-reduction plan while preserving battery state-of-charge reserves.

## What it does

- Computes the kW reduction required to meet a site demand target.
- Dispatches flexible loads and batteries in ascending cost per kWh, breaking ties by asset ID.
- Limits battery dispatch by both inverter power and energy available above the reserve state of charge for the planning window.
- Reports planned and unmet reduction, projected demand, and per-asset kW/kWh recommendations.
- Makes recommendations only; it does not issue equipment commands or connect to live systems.

## Run the synthetic scenario

Requires Go 1.25 or newer:

```powershell
go run ./cmd/demo
```

The demo reduces a synthetic 1,120 kW campus forecast to a 1,000 kW target using a chiller load and a battery.

## Use the planner

```go
plan, err := commandcenter.PlanDemandResponse(
    commandcenter.SiteSnapshot{
        SiteID: "north-campus", WindowMinutes: 60,
        ForecastDemandKW: 1120, TargetDemandKW: 1000,
    },
    []commandcenter.DispatchAsset{
        {
            ID: "chiller-bank", Kind: commandcenter.AssetFlexibleLoad,
            DispatchCostPerKWh: 0.04, MaxCurtailmentKW: 45,
        },
        {
            ID: "battery-1", Kind: commandcenter.AssetBattery,
            DispatchCostPerKWh: 0.12, MaxPowerKW: 100,
            EnergyCapacityKWh: 300, StateOfChargePct: 80, ReserveSOCPercent: 20,
        },
    },
)
```

The returned plan is a deterministic offline estimate, not a safety-certified control strategy. Validate asset telemetry, contractual costs, ramp limits, grid rules, and operator approval before implementing any real dispatch.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

See [architecture](docs/architecture.md) for dispatch constraints and the [interactive demand-response planner](docs/index.html) for a synthetic scenario.
