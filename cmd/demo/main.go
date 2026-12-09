package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-energy-command-center/internal/commandcenter"
)

func main() {
	plan, err := commandcenter.PlanDemandResponse(
		commandcenter.SiteSnapshot{
			SiteID: "north-campus", WindowMinutes: 60,
			ForecastDemandKW: 1120, TargetDemandKW: 1000,
		},
		[]commandcenter.DispatchAsset{
			{ID: "chiller-bank", Kind: commandcenter.AssetFlexibleLoad, DispatchCostPerKWh: 0.04, MaxCurtailmentKW: 45},
			{ID: "battery-1", Kind: commandcenter.AssetBattery, DispatchCostPerKWh: 0.12, MaxPowerKW: 100, EnergyCapacityKWh: 300, StateOfChargePct: 80, ReserveSOCPercent: 20},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf(
		"%s: forecast %.0f kW, target %.0f kW, planned reduction %.0f kW, projected %.0f kW\n",
		plan.SiteID, plan.ForecastDemandKW, plan.TargetDemandKW,
		plan.PlannedReductionKW, plan.ProjectedDemandKW,
	)
	for _, recommendation := range plan.Recommendations {
		fmt.Printf(
			"  %s (%s): dispatch %.0f kW for %.0f kWh\n",
			recommendation.AssetID, recommendation.Kind,
			recommendation.DispatchKW, recommendation.EnergyKWh,
		)
	}
	if plan.RemainingReductionKW > 0 {
		fmt.Printf("  Warning: %.0f kW still above the target\n", plan.RemainingReductionKW)
	}
}
