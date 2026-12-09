package commandcenter

import (
	"errors"
	"math"
	"testing"
)

func TestPlanDemandResponseUsesLowCostResourcesAndBatteryReserve(t *testing.T) {
	plan, err := PlanDemandResponse(
		SiteSnapshot{SiteID: "north-campus", WindowMinutes: 60, ForecastDemandKW: 1120, TargetDemandKW: 1000},
		[]DispatchAsset{
			{ID: "battery-1", Kind: AssetBattery, DispatchCostPerKWh: 0.12, MaxPowerKW: 100, EnergyCapacityKWh: 300, StateOfChargePct: 80, ReserveSOCPercent: 20},
			{ID: "chiller-bank", Kind: AssetFlexibleLoad, DispatchCostPerKWh: 0.04, MaxCurtailmentKW: 45},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RequestedReductionKW != 120 || plan.PlannedReductionKW != 120 ||
		plan.RemainingReductionKW != 0 || plan.ProjectedDemandKW != 1000 {
		t.Fatalf("unexpected demand-response totals: %#v", plan)
	}
	if len(plan.Recommendations) != 2 {
		t.Fatalf("recommendation count = %d, want 2", len(plan.Recommendations))
	}
	if plan.Recommendations[0].AssetID != "chiller-bank" ||
		plan.Recommendations[0].DispatchKW != 45 || plan.Recommendations[0].EnergyKWh != 45 {
		t.Fatalf("flexible load should be dispatched first: %#v", plan.Recommendations[0])
	}
	if plan.Recommendations[1].AssetID != "battery-1" ||
		plan.Recommendations[1].DispatchKW != 75 || plan.Recommendations[1].EnergyKWh != 75 {
		t.Fatalf("unexpected battery recommendation: %#v", plan.Recommendations[1])
	}
}

func TestPlanDemandResponseLimitsBatteryByEnergyAndPreservesReserve(t *testing.T) {
	plan, err := PlanDemandResponse(
		SiteSnapshot{SiteID: "microgrid", WindowMinutes: 60, ForecastDemandKW: 80, TargetDemandKW: 40},
		[]DispatchAsset{{
			ID: "battery", Kind: AssetBattery, DispatchCostPerKWh: 0.01,
			MaxPowerKW: 100, EnergyCapacityKWh: 100, StateOfChargePct: 50, ReserveSOCPercent: 20,
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Recommendations) != 1 || plan.Recommendations[0].DispatchKW != 30 {
		t.Fatalf("battery should only dispatch 30 kW above reserve: %#v", plan)
	}
	if plan.RemainingReductionKW != 10 || plan.ProjectedDemandKW != 50 {
		t.Fatalf("unexpected residual peak: %#v", plan)
	}
}

func TestPlanDemandResponseReturnsEmptyPlanWhenBelowTarget(t *testing.T) {
	plan, err := PlanDemandResponse(
		SiteSnapshot{SiteID: "campus", WindowMinutes: 15, ForecastDemandKW: 40, TargetDemandKW: 50},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RequestedReductionKW != 0 || plan.ProjectedDemandKW != 40 || len(plan.Recommendations) != 0 {
		t.Fatalf("unexpected no-op plan: %#v", plan)
	}
}

func TestPlanDemandResponseRejectsInvalidInputs(t *testing.T) {
	snapshot := SiteSnapshot{SiteID: "campus", WindowMinutes: 60, ForecastDemandKW: 100, TargetDemandKW: 80}
	cases := []struct {
		name     string
		snapshot SiteSnapshot
		assets   []DispatchAsset
		wantErr  error
	}{
		{
			name:     "invalid forecast",
			snapshot: SiteSnapshot{SiteID: "campus", WindowMinutes: 60, ForecastDemandKW: math.NaN()},
			wantErr:  ErrInvalidPlan,
		},
		{
			name:     "unknown kind",
			snapshot: snapshot,
			assets:   []DispatchAsset{{ID: "relay", Kind: "unknown", DispatchCostPerKWh: 0}},
			wantErr:  ErrUnknownKind,
		},
		{
			name:     "duplicate IDs",
			snapshot: snapshot,
			assets: []DispatchAsset{
				{ID: "load", Kind: AssetFlexibleLoad, DispatchCostPerKWh: 0.1, MaxCurtailmentKW: 10},
				{ID: "load", Kind: AssetFlexibleLoad, DispatchCostPerKWh: 0.2, MaxCurtailmentKW: 10},
			},
			wantErr: ErrDuplicateID,
		},
		{
			name:     "battery reserve above state of charge",
			snapshot: snapshot,
			assets: []DispatchAsset{{
				ID: "battery", Kind: AssetBattery, DispatchCostPerKWh: 0.1,
				MaxPowerKW: 20, EnergyCapacityKWh: 50, StateOfChargePct: 30, ReserveSOCPercent: 40,
			}},
			wantErr: ErrInvalidPlan,
		},
		{
			name:     "negative load curtailment",
			snapshot: snapshot,
			assets:   []DispatchAsset{{ID: "load", Kind: AssetFlexibleLoad, DispatchCostPerKWh: 0.1, MaxCurtailmentKW: -1}},
			wantErr:  ErrInvalidPlan,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := PlanDemandResponse(testCase.snapshot, testCase.assets)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("PlanDemandResponse() error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestPlanDemandResponseRejectsOverflowingPlannedEnergy(t *testing.T) {
	_, err := PlanDemandResponse(
		SiteSnapshot{SiteID: "large-site", WindowMinutes: 1440, ForecastDemandKW: math.MaxFloat64, TargetDemandKW: 0},
		[]DispatchAsset{{ID: "load", Kind: AssetFlexibleLoad, DispatchCostPerKWh: 0, MaxCurtailmentKW: math.MaxFloat64}},
	)
	if !errors.Is(err, ErrInvalidPlan) {
		t.Fatalf("PlanDemandResponse() error = %v, want overflow validation error", err)
	}
}
