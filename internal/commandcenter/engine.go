package commandcenter

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	AssetBattery      = "battery"
	AssetFlexibleLoad = "flexible-load"
)

var (
	ErrInvalidPlan = errors.New("invalid demand-response plan input")
	ErrDuplicateID = errors.New("duplicate dispatch asset ID")
	ErrUnknownKind = errors.New("unknown dispatch asset kind")
)

type SiteSnapshot struct {
	SiteID           string
	WindowMinutes    int
	ForecastDemandKW float64
	TargetDemandKW   float64
}

// DispatchAsset describes a controllable resource; the planner never sends commands.
type DispatchAsset struct {
	ID                 string
	Kind               string
	DispatchCostPerKWh float64
	MaxPowerKW         float64
	EnergyCapacityKWh  float64
	StateOfChargePct   float64
	ReserveSOCPercent  float64
	MaxCurtailmentKW   float64
}

type Recommendation struct {
	AssetID    string
	Kind       string
	DispatchKW float64
	EnergyKWh  float64
}

type DemandResponsePlan struct {
	SiteID               string
	WindowMinutes        int
	ForecastDemandKW     float64
	TargetDemandKW       float64
	RequestedReductionKW float64
	PlannedReductionKW   float64
	RemainingReductionKW float64
	ProjectedDemandKW    float64
	Recommendations      []Recommendation
}

// PlanDemandResponse creates an offline, cost-ordered peak-reduction plan.
func PlanDemandResponse(snapshot SiteSnapshot, assets []DispatchAsset) (DemandResponsePlan, error) {
	if snapshot.SiteID == "" || strings.TrimSpace(snapshot.SiteID) != snapshot.SiteID {
		return DemandResponsePlan{}, fmt.Errorf("%w: site ID must be non-empty and have no surrounding whitespace", ErrInvalidPlan)
	}
	if snapshot.WindowMinutes < 1 || snapshot.WindowMinutes > 24*60 {
		return DemandResponsePlan{}, fmt.Errorf("%w: window must be between 1 and 1440 minutes", ErrInvalidPlan)
	}
	if !finite(snapshot.ForecastDemandKW) || snapshot.ForecastDemandKW < 0 ||
		!finite(snapshot.TargetDemandKW) || snapshot.TargetDemandKW < 0 {
		return DemandResponsePlan{}, fmt.Errorf("%w: demand values must be finite and non-negative", ErrInvalidPlan)
	}

	seen := make(map[string]struct{}, len(assets))
	candidates := make([]candidate, 0, len(assets))
	for _, asset := range assets {
		if err := validateAsset(asset); err != nil {
			return DemandResponsePlan{}, err
		}
		if _, exists := seen[asset.ID]; exists {
			return DemandResponsePlan{}, fmt.Errorf("%w: %q", ErrDuplicateID, asset.ID)
		}
		seen[asset.ID] = struct{}{}
		capacityKW, err := availableDispatchKW(asset, snapshot.WindowMinutes)
		if err != nil {
			return DemandResponsePlan{}, err
		}
		if capacityKW > 0 {
			candidates = append(candidates, candidate{asset: asset, capacityKW: capacityKW})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].asset.DispatchCostPerKWh == candidates[j].asset.DispatchCostPerKWh {
			return candidates[i].asset.ID < candidates[j].asset.ID
		}
		return candidates[i].asset.DispatchCostPerKWh < candidates[j].asset.DispatchCostPerKWh
	})

	requested := math.Max(0, snapshot.ForecastDemandKW-snapshot.TargetDemandKW)
	remaining := requested
	plan := DemandResponsePlan{
		SiteID:               snapshot.SiteID,
		WindowMinutes:        snapshot.WindowMinutes,
		ForecastDemandKW:     snapshot.ForecastDemandKW,
		TargetDemandKW:       snapshot.TargetDemandKW,
		RequestedReductionKW: requested,
		Recommendations:      make([]Recommendation, 0, len(candidates)),
	}
	windowHours := float64(snapshot.WindowMinutes) / 60
	for _, item := range candidates {
		if remaining <= 0 {
			break
		}
		dispatchKW := math.Min(item.capacityKW, remaining)
		energyKWh := dispatchKW * windowHours
		if !finite(energyKWh) {
			return DemandResponsePlan{}, fmt.Errorf("%w: planned energy overflows for asset %q", ErrInvalidPlan, item.asset.ID)
		}
		plan.Recommendations = append(plan.Recommendations, Recommendation{
			AssetID:    item.asset.ID,
			Kind:       item.asset.Kind,
			DispatchKW: dispatchKW,
			EnergyKWh:  energyKWh,
		})
		remaining -= dispatchKW
		if remaining < 0 {
			remaining = 0
		}
	}

	plan.RemainingReductionKW = remaining
	plan.PlannedReductionKW = requested - remaining
	plan.ProjectedDemandKW = snapshot.ForecastDemandKW - plan.PlannedReductionKW
	return plan, nil
}

type candidate struct {
	asset      DispatchAsset
	capacityKW float64
}

func validateAsset(asset DispatchAsset) error {
	if asset.ID == "" || strings.TrimSpace(asset.ID) != asset.ID {
		return fmt.Errorf("%w: asset ID must be non-empty and have no surrounding whitespace", ErrInvalidPlan)
	}
	if !finite(asset.DispatchCostPerKWh) || asset.DispatchCostPerKWh < 0 {
		return fmt.Errorf("%w: asset %q cost must be finite and non-negative", ErrInvalidPlan, asset.ID)
	}

	switch asset.Kind {
	case AssetBattery:
		if !finite(asset.MaxPowerKW) || asset.MaxPowerKW <= 0 ||
			!finite(asset.EnergyCapacityKWh) || asset.EnergyCapacityKWh <= 0 ||
			!finite(asset.StateOfChargePct) || asset.StateOfChargePct < 0 || asset.StateOfChargePct > 100 ||
			!finite(asset.ReserveSOCPercent) || asset.ReserveSOCPercent < 0 ||
			asset.ReserveSOCPercent > asset.StateOfChargePct {
			return fmt.Errorf("%w: battery %q has invalid power, capacity, state of charge, or reserve", ErrInvalidPlan, asset.ID)
		}
	case AssetFlexibleLoad:
		if !finite(asset.MaxCurtailmentKW) || asset.MaxCurtailmentKW <= 0 {
			return fmt.Errorf("%w: flexible load %q curtailment must be finite and positive", ErrInvalidPlan, asset.ID)
		}
	default:
		return fmt.Errorf("%w: asset %q has kind %q", ErrUnknownKind, asset.ID, asset.Kind)
	}
	return nil
}

func availableDispatchKW(asset DispatchAsset, windowMinutes int) (float64, error) {
	if asset.Kind == AssetFlexibleLoad {
		return asset.MaxCurtailmentKW, nil
	}

	usableEnergyKWh := asset.EnergyCapacityKWh * (asset.StateOfChargePct - asset.ReserveSOCPercent) / 100
	windowHours := float64(windowMinutes) / 60
	energyLimitedKW := usableEnergyKWh / windowHours
	capacityKW := math.Min(asset.MaxPowerKW, energyLimitedKW)
	if !finite(capacityKW) || capacityKW < 0 {
		return 0, fmt.Errorf("%w: battery %q dispatch capacity is invalid", ErrInvalidPlan, asset.ID)
	}
	return capacityKW, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
