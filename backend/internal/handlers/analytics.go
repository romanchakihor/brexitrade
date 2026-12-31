package handlers

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"brexitrade/backend/internal/models"
)

func (s *Server) buildAdminBootstrapPayload(ctx context.Context, me *models.AdminUser) (map[string]any, error) {
	design, err := s.getSiteDesign(ctx)
	if err != nil {
		return nil, err
	}
	cats, err := s.listCategories(ctx)
	if err != nil {
		return nil, err
	}

	canViewCosts := me != nil && me.HasPermission(models.PermCostsView)

	prods := make([]models.Product, 0)
	if me != nil && (me.HasPermission(models.PermProductsManage) || me.HasPermission(models.PermCategoriesManage) || me.HasPermission(models.PermAnalyticsView)) {
		prods, err = s.listProducts(ctx)
		if err != nil {
			return nil, err
		}
		if !canViewCosts {
			for i := range prods {
				prods[i] = prods[i].WithoutCosts()
			}
		}
	}

	orders := make([]models.Order, 0)
	newOrdersCount := 0
	if me != nil && (me.HasPermission(models.PermOrdersManage) || me.HasPermission(models.PermAnalyticsView)) {
		orders, err = s.listOrdersWithItems(ctx)
		if err != nil {
			return nil, err
		}
		for _, o := range orders {
			if o.Status == "Нове" || o.Status == "Нове замовлення" || o.Status == "В обробці" {
				newOrdersCount++
			}
		}
		if !canViewCosts {
			for i := range orders {
				orders[i] = orders[i].WithoutCosts()
			}
		}
	}

	customers := make([]models.EnrichedCustomerProfile, 0)
	if me != nil && me.HasPermission(models.PermCRMManage) {
		customers, err = s.buildEnrichedCrmProfiles(ctx)
		if err != nil {
			return nil, err
		}
		if !canViewCosts {
			for i := range customers {
				customers[i] = customers[i].WithoutCosts()
			}
		}
	}

	users := make([]models.AdminUser, 0)
	if me != nil && me.HasPermission(models.PermUsersManage) {
		users, err = s.listAdminUsers(ctx)
		if err != nil {
			return nil, err
		}
	}

	homeShare := map[string]any{
		"enabled": s.Cfg.HomeShareLanIP != "",
		"lanIp":   s.Cfg.HomeShareLanIP,
		"webPort": s.Cfg.HomeShareWebPort,
	}
	if s.Cfg.HomeShareLanIP != "" {
		homeShare["webUrl"] = fmt.Sprintf("http://%s:%s", s.Cfg.HomeShareLanIP, s.Cfg.HomeShareWebPort)
		homeShare["smbWin"] = fmt.Sprintf(`\\%s\HomeShare`, s.Cfg.HomeShareLanIP)
		homeShare["smbUnix"] = fmt.Sprintf("smb://%s/HomeShare", s.Cfg.HomeShareLanIP)
		homeShare["smbUser"] = "home"
		homeShare["smbPass"] = "home"
	}

	return map[string]any{
		"currentUser": me,
		"siteDesign":  design,
		"categories":  cats,
		"products":    prods,
		"orders":      orders,
		"customers":   customers,
		"users":       users,
		"homeShare":   homeShare,
		"badges": map[string]int{
			"newOrdersCount": newOrdersCount,
			"customersCount": len(customers),
		},
	}, nil
}

func (s *Server) HandleAdminBootstrap(w http.ResponseWriter, r *http.Request) {
	payload, err := s.buildAdminBootstrapPayload(r.Context(), currentUser(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити дані кабінету адміністратора")
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

type productAnalyticsStat struct {
	ProductID               string `json:"productId"`
	InCatalog               bool   `json:"inCatalog"`
	SKU                     string `json:"sku"`
	Name                    string `json:"name"`
	CategoryName            string `json:"categoryName"`
	Condition               string `json:"condition"`
	Stock                   int    `json:"stock"`
	Image                   string `json:"image"`
	UnitPurchasePrice       int    `json:"unitPurchasePrice"`
	UnitShippingCost        int    `json:"unitShippingCost"`
	UnitRepairCost          int    `json:"unitRepairCost"`
	ExpenseNote             string `json:"expenseNote"`
	UnitFullBaseCost        int    `json:"unitFullBaseCost"`
	UnitRetailPrice         int    `json:"unitRetailPrice"`
	UnitExpectedProfit      int    `json:"unitExpectedProfit"`
	SoldQty                 int    `json:"soldQty"`
	OrdersAppearedCount     int    `json:"ordersAppearedCount"`
	PeriodRevenue           int    `json:"periodRevenue"`
	PeriodPurchaseSum       int    `json:"periodPurchaseSum"`
	PeriodShippingSum       int    `json:"periodShippingSum"`
	PeriodRepairSum         int    `json:"periodRepairSum"`
	PeriodUpgradesCostSum   int    `json:"periodUpgradesCostSum"`
	PeriodTotalExpenses     int    `json:"periodTotalExpenses"`
	PeriodNetProfit         int    `json:"periodNetProfit"`
}

type dailyAnalyticsBucket struct {
	DayKey      string `json:"dayKey"`
	DayLabel    string `json:"dayLabel"`
	OrdersCount int    `json:"ordersCount"`
	Units       int    `json:"units"`
	Revenue     int    `json:"revenue"`
	Expenses    int    `json:"expenses"`
	Profit      int    `json:"profit"`
}

func resolveAnalyticsPeriodBounds(period, dateFrom, dateTo string, loc *time.Location) (*time.Time, *time.Time, string) {
	now := time.Now().In(loc)
	endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999000000, loc)

	switch period {
	case "today":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		return &start, &endOfToday, fmt.Sprintf("Сьогодні (%s)", start.Format("02.01.2006"))
	case "week":
		start := time.Date(now.Year(), now.Month(), now.Day()-7, 0, 0, 0, 0, loc)
		return &start, &endOfToday, "За останній тиждень (7 днів)"
	case "month":
		start := time.Date(now.Year(), now.Month(), now.Day()-30, 0, 0, 0, 0, loc)
		return &start, &endOfToday, "За останній місяць (30 днів)"
	case "quarter":
		start := time.Date(now.Year(), now.Month(), now.Day()-90, 0, 0, 0, 0, loc)
		return &start, &endOfToday, "За останні 90 днів (Квартал)"
	case "custom":
		var startPtr, endPtr *time.Time
		fromLbl := "..."
		toLbl := "..."
		if t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateFrom), loc); err == nil {
			s := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
			startPtr = &s
			fromLbl = s.Format("02.01.2006")
		}
		if t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateTo), loc); err == nil {
			e := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999000000, loc)
			endPtr = &e
			toLbl = e.Format("02.01.2006")
		}
		return startPtr, endPtr, fmt.Sprintf("Період з %s по %s", fromLbl, toLbl)
	default:
		return nil, nil, "За весь час роботи магазину"
	}
}

func (s *Server) HandleAdminGetAnalytics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	period := q.Get("period")
	if period == "" {
		period = "month"
	}
	dateFrom := q.Get("dateFrom")
	dateTo := q.Get("dateTo")
	statusScope := q.Get("statusScope")
	if statusScope == "" {
		statusScope = "active"
	}

	loc, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		loc = time.Local
	}
	startBound, endBound, boundLabel := resolveAnalyticsPeriodBounds(period, dateFrom, dateTo, loc)

	cats, err := s.listCategories(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання категорій")
		return
	}
	catNameByID := make(map[string]string, len(cats))
	for _, c := range cats {
		catNameByID[c.ID] = c.Name
	}

	prods, err := s.listProducts(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання товарів")
		return
	}
	prodByID := make(map[string]models.Product, len(prods))
	prodBySKU := make(map[string]models.Product, len(prods))

	statsOrder := make([]string, 0, len(prods))
	statsMap := make(map[string]*productAnalyticsStat, len(prods))

	for _, p := range prods {
		prodByID[p.ID] = p
		skuKey := strings.ToLower(strings.TrimSpace(p.SKU))
		prodBySKU[skuKey] = p

		catName := catNameByID[p.CategoryID]
		if catName == "" {
			catName = "Інше"
		}
		saleUnit := models.CalculateProductPricing(p, 1, nil).RetailDiscountedUnit
		baseCost := p.FullUnitCost()
		img := ""
		if len(p.Images) > 0 {
			img = p.Images[0]
		}

		statsOrder = append(statsOrder, skuKey)
		statsMap[skuKey] = &productAnalyticsStat{
			ProductID:          p.ID,
			InCatalog:          true,
			SKU:                p.SKU,
			Name:               p.Name,
			CategoryName:       catName,
			Condition:          p.Condition,
			Stock:              p.Stock,
			Image:              img,
			UnitPurchasePrice:  p.PurchasePrice,
			UnitShippingCost:   p.ShippingCost,
			UnitRepairCost:     p.RepairCost,
			ExpenseNote:        p.ExpenseNote,
			UnitFullBaseCost:   baseCost,
			UnitRetailPrice:    saleUnit,
			UnitExpectedProfit: saleUnit - baseCost,
		}
	}

	orders, err := s.listOrdersWithItems(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання замовлень")
		return
	}

	matchingOrdersCount := 0
	totalUnitsSold := 0
	totalRevenue := 0
	totalPurchaseExpense := 0
	totalShippingExpense := 0
	totalRepairExpense := 0
	totalUpgradesExpense := 0
	totalExpenses := 0

	dailyMap := make(map[string]*dailyAnalyticsBucket)

	for _, ord := range orders {
		if ord.Status == "Скасовано" {
			continue
		}
		if statusScope == "shipped_done" && ord.Status != "Відправлено" && ord.Status != "Виконано" {
			continue
		}
		if statusScope == "done_only" && ord.Status != "Виконано" {
			continue
		}

		dt := ord.CreatedAt.In(loc)
		if startBound != nil && dt.Before(*startBound) {
			continue
		}
		if endBound != nil && dt.After(*endBound) {
			continue
		}

		matchingOrdersCount++
		dayKey := dt.Format("2006-01-02")
		dayLbl := dt.Format("02.01")
		bucket, ok := dailyMap[dayKey]
		if !ok {
			bucket = &dailyAnalyticsBucket{
				DayKey:   dayKey,
				DayLabel: dayLbl,
			}
			dailyMap[dayKey] = bucket
		}
		bucket.OrdersCount++

		for _, it := range ord.Items {
			if it.Qty <= 0 {
				continue
			}
			lineRev := it.UnitPriceWithUpgrades * it.Qty
			pExp, shExp, repExp, upgExp, unitTotalExp := resolveItemUnitExpenses(it, prodByID, prodBySKU)

			linePurchase := pExp * it.Qty
			lineShipping := shExp * it.Qty
			lineRepair := repExp * it.Qty
			lineUpgCost := upgExp * it.Qty
			lineTotalCost := unitTotalExp * it.Qty
			lineProfit := lineRev - lineTotalCost

			totalUnitsSold += it.Qty
			totalRevenue += lineRev
			totalPurchaseExpense += linePurchase
			totalShippingExpense += lineShipping
			totalRepairExpense += lineRepair
			totalUpgradesExpense += lineUpgCost
			totalExpenses += lineTotalCost

			bucket.Units += it.Qty
			bucket.Revenue += lineRev
			bucket.Expenses += lineTotalCost
			bucket.Profit += lineProfit

			skuKey := strings.ToLower(strings.TrimSpace(it.SKU))
			if skuKey == "" {
				skuKey = strings.ToLower(strings.TrimSpace(it.ProductID))
			}
			if skuKey == "" {
				skuKey = "unknown"
			}

			pStat, exists := statsMap[skuKey]
			if !exists {
				skuDisp := it.SKU
				if skuDisp == "" {
					skuDisp = "АРХІВ"
				}
				nameDisp := it.Name
				if nameDisp == "" {
					nameDisp = "Архівний товар"
				}
				pStat = &productAnalyticsStat{
					ProductID:          it.ProductID,
					InCatalog:          false,
					SKU:                skuDisp,
					Name:               nameDisp,
					CategoryName:       "Архів",
					Condition:          "Вживаний",
					Stock:              0,
					Image:              "",
					UnitPurchasePrice:  pExp,
					UnitShippingCost:   shExp,
					UnitRepairCost:     repExp,
					UnitFullBaseCost:   pExp + shExp + repExp,
					UnitRetailPrice:    it.UnitPriceWithUpgrades,
					UnitExpectedProfit: it.UnitPriceWithUpgrades - unitTotalExp,
				}
				statsOrder = append(statsOrder, skuKey)
				statsMap[skuKey] = pStat
			}

			pStat.SoldQty += it.Qty
			pStat.OrdersAppearedCount++
			pStat.PeriodRevenue += lineRev
			pStat.PeriodPurchaseSum += linePurchase
			pStat.PeriodShippingSum += lineShipping
			pStat.PeriodRepairSum += lineRepair
			pStat.PeriodUpgradesCostSum += lineUpgCost
			pStat.PeriodTotalExpenses += lineTotalCost
			pStat.PeriodNetProfit += lineProfit
		}
	}

	totalNetProfit := totalRevenue - totalExpenses
	avgOrderCheck := 0
	if matchingOrdersCount > 0 {
		avgOrderCheck = models.JSRound(float64(totalRevenue) / float64(matchingOrdersCount))
	}
	profitMarginPct := 0
	if totalRevenue > 0 {
		profitMarginPct = models.JSRound((float64(totalNetProfit) / float64(totalRevenue)) * 100.0)
	}
	roiPct := 0
	if totalExpenses > 0 {
		roiPct = models.JSRound((float64(totalNetProfit) / float64(totalExpenses)) * 100.0)
	}

	allProductsStats := make([]productAnalyticsStat, 0, len(statsOrder))
	for _, k := range statsOrder {
		allProductsStats = append(allProductsStats, *statsMap[k])
	}

	mostSoldList := make([]productAnalyticsStat, 0)
	for _, st := range allProductsStats {
		if st.SoldQty > 0 {
			mostSoldList = append(mostSoldList, st)
		}
	}
	sort.Slice(mostSoldList, func(i, j int) bool {
		if mostSoldList[i].SoldQty != mostSoldList[j].SoldQty {
			return mostSoldList[i].SoldQty > mostSoldList[j].SoldQty
		}
		return mostSoldList[i].PeriodNetProfit > mostSoldList[j].PeriodNetProfit
	})

	leastSoldList := make([]productAnalyticsStat, 0)
	for _, st := range allProductsStats {
		if st.InCatalog {
			leastSoldList = append(leastSoldList, st)
		}
	}
	sort.Slice(leastSoldList, func(i, j int) bool {
		if leastSoldList[i].SoldQty != leastSoldList[j].SoldQty {
			return leastSoldList[i].SoldQty < leastSoldList[j].SoldQty
		}
		return leastSoldList[i].Stock > leastSoldList[j].Stock
	})

	dailySeries := make([]dailyAnalyticsBucket, 0, len(dailyMap))
	for _, b := range dailyMap {
		dailySeries = append(dailySeries, *b)
	}
	sort.Slice(dailySeries, func(i, j int) bool {
		return dailySeries[i].DayKey < dailySeries[j].DayKey
	})

	canViewCosts := currentUser(r) != nil && currentUser(r).HasPermission(models.PermCostsView)
	if !canViewCosts {
		totalPurchaseExpense = 0
		totalShippingExpense = 0
		totalRepairExpense = 0
		totalUpgradesExpense = 0
		totalExpenses = 0
		totalNetProfit = 0
		profitMarginPct = 0
		roiPct = 0
		for i := range allProductsStats {
			allProductsStats[i].UnitPurchasePrice = 0
			allProductsStats[i].UnitShippingCost = 0
			allProductsStats[i].UnitRepairCost = 0
			allProductsStats[i].ExpenseNote = ""
			allProductsStats[i].UnitFullBaseCost = 0
			allProductsStats[i].UnitExpectedProfit = 0
			allProductsStats[i].PeriodPurchaseSum = 0
			allProductsStats[i].PeriodShippingSum = 0
			allProductsStats[i].PeriodRepairSum = 0
			allProductsStats[i].PeriodUpgradesCostSum = 0
			allProductsStats[i].PeriodTotalExpenses = 0
			allProductsStats[i].PeriodNetProfit = 0
		}
		for i := range mostSoldList {
			mostSoldList[i].UnitPurchasePrice = 0
			mostSoldList[i].UnitShippingCost = 0
			mostSoldList[i].UnitRepairCost = 0
			mostSoldList[i].ExpenseNote = ""
			mostSoldList[i].UnitFullBaseCost = 0
			mostSoldList[i].UnitExpectedProfit = 0
			mostSoldList[i].PeriodPurchaseSum = 0
			mostSoldList[i].PeriodShippingSum = 0
			mostSoldList[i].PeriodRepairSum = 0
			mostSoldList[i].PeriodUpgradesCostSum = 0
			mostSoldList[i].PeriodTotalExpenses = 0
			mostSoldList[i].PeriodNetProfit = 0
		}
		for i := range leastSoldList {
			leastSoldList[i].UnitPurchasePrice = 0
			leastSoldList[i].UnitShippingCost = 0
			leastSoldList[i].UnitRepairCost = 0
			leastSoldList[i].ExpenseNote = ""
			leastSoldList[i].UnitFullBaseCost = 0
			leastSoldList[i].UnitExpectedProfit = 0
			leastSoldList[i].PeriodPurchaseSum = 0
			leastSoldList[i].PeriodShippingSum = 0
			leastSoldList[i].PeriodRepairSum = 0
			leastSoldList[i].PeriodUpgradesCostSum = 0
			leastSoldList[i].PeriodTotalExpenses = 0
			leastSoldList[i].PeriodNetProfit = 0
		}
		for i := range dailySeries {
			dailySeries[i].Expenses = 0
			dailySeries[i].Profit = 0
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"bounds": map[string]any{
			"label": boundLabel,
		},
		"ordersCount":          matchingOrdersCount,
		"totalUnitsSold":       totalUnitsSold,
		"totalRevenue":         totalRevenue,
		"totalPurchaseExpense": totalPurchaseExpense,
		"totalShippingExpense": totalShippingExpense,
		"totalRepairExpense":   totalRepairExpense,
		"totalUpgradesExpense": totalUpgradesExpense,
		"totalExpenses":        totalExpenses,
		"totalNetProfit":       totalNetProfit,
		"avgOrderCheck":        avgOrderCheck,
		"profitMarginPct":      profitMarginPct,
		"roiPct":               roiPct,
		"allProductsStats":     allProductsStats,
		"mostSoldList":         mostSoldList,
		"leastSoldList":        leastSoldList,
		"dailySeries":          dailySeries,
	})
}
