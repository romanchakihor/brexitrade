package models

import "testing"

func TestCalculateProductPricing(t *testing.T) {
	prod := Product{
		Price:           16200,
		DiscountPercent: 5,
		WholesalePrice:  14100,
		Upgrades: UpgradeSlice{
			{ID: "upg-ram16", Label: "+16 ГБ ОЗП", Price: 1100},
			{ID: "upg-laser", Label: "Гравіювання", Price: 300},
		},
	}

	// Qty 1: retail discounted = round(16200 * 0.95) = 15390
	p1 := CalculateProductPricing(prod, 1, nil)
	if p1.RetailDiscountedUnit != 15390 || p1.ActiveTier != 1 || p1.LineTotal != 15390 {
		t.Fatalf("unexpected tier 1 pricing: %+v", p1)
	}

	// Qty 3 with upgrades (+1400): tier3Unit = round(15390 * 0.95) = 14621; finalUnit = 16021; total = 48063
	p3 := CalculateProductPricing(prod, 3, []string{"upg-ram16", "upg-laser"})
	if p3.Tier3Unit != 14621 || p3.FinalUnitWithUpgrades != 16021 || p3.LineTotal != 48063 {
		t.Fatalf("unexpected tier 3 pricing: %+v", p3)
	}

	// Qty 5 without upgrades: tier5Unit = 14100; total = 70500
	p5 := CalculateProductPricing(prod, 5, nil)
	if p5.ActiveTier != 5 || p5.ActiveDeviceUnit != 14100 || p5.LineTotal != 70500 {
		t.Fatalf("unexpected tier 5 pricing: %+v", p5)
	}
}
