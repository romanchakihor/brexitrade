package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

const (
	PermProductsManage   = "products_manage"
	PermCostsView        = "costs_view"
	PermCategoriesManage = "categories_manage"
	PermOrdersManage     = "orders_manage"
	PermCRMManage        = "crm_manage"
	PermDesignManage     = "design_manage"
	PermAnalyticsView    = "analytics_view"
	PermUsersManage      = "users_manage"
	PermHomeShareManage  = "homeshare_manage"
)

func AllPermissions() StringSlice {
	return StringSlice{
		PermProductsManage,
		PermCostsView,
		PermCategoriesManage,
		PermOrdersManage,
		PermCRMManage,
		PermDesignManage,
		PermAnalyticsView,
		PermUsersManage,
		PermHomeShareManage,
	}
}

func SanitizePermissions(perms []string) StringSlice {
	allowed := map[string]bool{
		PermProductsManage:   true,
		PermCostsView:        true,
		PermCategoriesManage: true,
		PermOrdersManage:     true,
		PermCRMManage:        true,
		PermDesignManage:     true,
		PermAnalyticsView:    true,
		PermUsersManage:      true,
		PermHomeShareManage:  true,
	}
	seen := make(map[string]bool, len(perms))
	out := make(StringSlice, 0, len(perms))
	for _, p := range perms {
		if allowed[p] && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

type AdminUser struct {
	ID           string      `db:"id" json:"id"`
	Username     string      `db:"username" json:"username"`
	DisplayName  string      `db:"display_name" json:"displayName"`
	RoleLabel    string      `db:"role_label" json:"roleLabel"`
	PasswordHash string      `db:"password_hash" json:"-"`
	Permissions  StringSlice `db:"permissions" json:"permissions"`
	IsActive     bool        `db:"is_active" json:"isActive"`
	LastLoginAt  *time.Time  `db:"last_login_at" json:"lastLoginAt"`
	CreatedAt    time.Time   `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time   `db:"updated_at" json:"updatedAt"`
}

func (u AdminUser) HasPermission(perm string) bool {
	for _, p := range u.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

func JSRound(val float64) int {
	return int(math.Floor(val + 0.5))
}

// StringSlice maps PostgreSQL JSONB array of strings <-> []string.
type StringSlice []string

func (s *StringSlice) Scan(src any) error {
	if src == nil {
		*s = []string{}
		return nil
	}
	bytes, ok := src.([]byte)
	if !ok {
		return errors.New("StringSlice: expected []byte")
	}
	var out []string
	if err := json.Unmarshal(bytes, &out); err != nil {
		return err
	}
	if out == nil {
		out = []string{}
	}
	*s = out
	return nil
}

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

type UpgradeOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Price int    `json:"price"`
}

type UpgradeSlice []UpgradeOption

func (s *UpgradeSlice) Scan(src any) error {
	if src == nil {
		*s = []UpgradeOption{}
		return nil
	}
	bytes, ok := src.([]byte)
	if !ok {
		return errors.New("UpgradeSlice: expected []byte")
	}
	var out []UpgradeOption
	if err := json.Unmarshal(bytes, &out); err != nil {
		return err
	}
	if out == nil {
		out = []UpgradeOption{}
	}
	*s = out
	return nil
}

func (s UpgradeSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

type SelectedUpgrade struct {
	Label string `json:"label"`
	Price int    `json:"price"`
}

type SelectedUpgradeSlice []SelectedUpgrade

func (s *SelectedUpgradeSlice) Scan(src any) error {
	if src == nil {
		*s = []SelectedUpgrade{}
		return nil
	}
	bytes, ok := src.([]byte)
	if !ok {
		return errors.New("SelectedUpgradeSlice: expected []byte")
	}
	var out []SelectedUpgrade
	if err := json.Unmarshal(bytes, &out); err != nil {
		return err
	}
	if out == nil {
		out = []SelectedUpgrade{}
	}
	*s = out
	return nil
}

func (s SelectedUpgradeSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

type ContactPhoneItem struct {
	Phone string `json:"phone"`
	Label string `json:"label"`
}

type ContactPhoneSlice []ContactPhoneItem

func (s *ContactPhoneSlice) Scan(src any) error {
	if src == nil {
		*s = []ContactPhoneItem{}
		return nil
	}
	bytes, ok := src.([]byte)
	if !ok {
		return errors.New("ContactPhoneSlice: expected []byte")
	}
	var out []ContactPhoneItem
	if err := json.Unmarshal(bytes, &out); err != nil {
		var rawStrings []string
		if err2 := json.Unmarshal(bytes, &rawStrings); err2 == nil {
			out = make([]ContactPhoneItem, 0, len(rawStrings))
			for _, ph := range rawStrings {
				if strings.TrimSpace(ph) != "" {
					out = append(out, ContactPhoneItem{Phone: strings.TrimSpace(ph)})
				}
			}
			*s = out
			return nil
		}
		return err
	}
	if out == nil {
		out = []ContactPhoneItem{}
	}
	*s = out
	return nil
}

func (s ContactPhoneSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

type FosterFeatureItem struct {
	Title string `json:"title"`
	Desc  string `json:"desc"`
}

type FosterFeatureSlice []FosterFeatureItem

func (s *FosterFeatureSlice) Scan(src any) error {
	if src == nil {
		*s = []FosterFeatureItem{}
		return nil
	}
	bytes, ok := src.([]byte)
	if !ok {
		return errors.New("FosterFeatureSlice: expected []byte")
	}
	var out []FosterFeatureItem
	if err := json.Unmarshal(bytes, &out); err != nil {
		return err
	}
	if out == nil {
		out = []FosterFeatureItem{}
	}
	*s = out
	return nil
}

func (s FosterFeatureSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

type SiteDesign struct {
	ID                 int                `db:"id" json:"-"`
	HeroBadge          string             `db:"hero_badge" json:"heroBadge"`
	HeroTitle          string             `db:"hero_title" json:"heroTitle"`
	HeroSubtitle       string             `db:"hero_subtitle" json:"heroSubtitle"`
	CompanyAbout       string             `db:"company_about" json:"companyAbout"`
	CatalogTitle       string             `db:"catalog_title" json:"catalogTitle"`
	ContactPhone       string             `db:"contact_phone" json:"contactPhone"`
	ContactPhones      ContactPhoneSlice  `db:"contact_phones" json:"contactPhones"`
	ContactEmail       string             `db:"contact_email" json:"contactEmail"`
	ContactAddress     string             `db:"contact_address" json:"contactAddress"`
	FosterEnabled      bool               `db:"foster_enabled" json:"fosterEnabled"`
	FosterNavLabel     string             `db:"foster_nav_label" json:"fosterNavLabel"`
	FosterBadge        string             `db:"foster_badge" json:"fosterBadge"`
	FosterTitle        string             `db:"foster_title" json:"fosterTitle"`
	FosterSubtitle     string             `db:"foster_subtitle" json:"fosterSubtitle"`
	FosterButtonText   string             `db:"foster_button_text" json:"fosterButtonText"`
	FosterFeatures     FosterFeatureSlice `db:"foster_features" json:"fosterFeatures"`
	FontFamily         string             `db:"font_family" json:"fontFamily"`
	BaseFontSize       string             `db:"base_font_size" json:"baseFontSize"`
	HeroTitleScale     string             `db:"hero_title_scale" json:"heroTitleScale"`
	HeroBgImage        string             `db:"hero_bg_image" json:"heroBgImage"`
	HeroOverlayOpacity float64            `db:"hero_overlay_opacity" json:"heroOverlayOpacity"`
	AccentTheme        string             `db:"accent_theme" json:"accentTheme"`
	StoreBgTheme       string             `db:"store_bg_theme" json:"storeBgTheme"`
	UpdatedAt          time.Time          `db:"updated_at" json:"-"`
}

func DefaultFosterFeatures() FosterFeatureSlice {
	return FosterFeatureSlice{
		{Title: "+1°C / -21°C", Desc: "Середньотемпературні та морозильні шафи EcoPro G2"},
		{Title: "AISI 304", Desc: "Харчова нержавіюча сталь та стандарт GN 2/1 і GN 1/1"},
		{Title: "24 год тест", Desc: "Перевірка тиску R290, відтайки та нові ущільнювачі дверей"},
		{Title: "Опт HoReCa", Desc: "Спецціни від 3 та 5 одиниць для мереж і ресторанів"},
	}
}

func DefaultSiteDesign() SiteDesign {
	return SiteDesign{
		ID:           1,
		HeroBadge:    "Прямі поставки з Великої Британії та ЄС • Склад в Україні",
		HeroTitle:    "Професійна IT-техніка, сервери та побутові прилади з Британії і Європи",
		HeroSubtitle: "Компанія «БРЕКЗІТ ТРЕЙД» — прямі поставки вживаної (пост-лізингової) та нової техніки з Великої Британії та Європи (Dell, ThinkPad, HP, Cisco, MikroTik, DeLonghi, Dyson, Foster). Кожен пристрій проходить інженерний стрес-тест і отримує Паспорт тестування та гарантію.",
		CompanyAbout: "«БРЕКЗІТ ТРЕЙД» спеціалізується на прямому імпорті пост-лізингового парку IT-обладнання та промислового холодильного устаткування великих британських і європейських компаній, а також продажу нового мережевого устаткування. У нашому сервісному центрі кожен ноутбук, сервер, PoE-комутатор, холодильник Foster чи кавомашина проходить повну діагностику, чистку та тестування під навантаженням.",
		CatalogTitle: "Каталог обладнання та техніки",
		ContactPhone: "+38 (067) 555-24-80",
		ContactPhones: ContactPhoneSlice{
			{Phone: "+38 (067) 555-24-80", Label: "Відділ продажів"},
		},
		ContactEmail:       "sales@brexitrade.ua",
		ContactAddress:     "Україна, м. Львів / Київська кільцева, логістичний хаб «БРЕКЗІТ ТРЕЙД»",
		FosterEnabled:      true,
		FosterNavLabel:     "Foster UK",
		FosterBadge:        "FOSTER REFRIGERATOR • MADE IN BRITAIN (KING'S LYNN, UK)",
		FosterTitle:        "Промислові холодильники та морозильні шафи FOSTER",
		FosterSubtitle:     "Прямий імпорт професійного холодильного обладнання Foster EcoPro G2 з Великої Британії для ресторанів, супермаркетів, пекарень, dark kitchen та харчових виробництв. Харчова нержавіюча сталь AISI 304, стандарт Gastronorm GN 2/1 та GN 1/1, екологічний холодоагент R290 та робота в гарячих цехах до +43°C.",
		FosterButtonText:   "Відкрити всі моделі Foster у каталозі",
		FosterFeatures:     DefaultFosterFeatures(),
		FontFamily:         "Inter",
		BaseFontSize:       "16",
		HeroTitleScale:     "normal",
		HeroBgImage:        "https://images.unsplash.com/photo-1558494949-ef010cbdcc31?auto=format&fit=crop&w=1600&q=80",
		HeroOverlayOpacity: 0.84,
		AccentTheme:        "emerald",
		StoreBgTheme:       "slate",
	}
}

func NormalizeSiteDesign(d *SiteDesign) {
	def := DefaultSiteDesign()
	if strings.TrimSpace(d.HeroTitle) == "" {
		d.HeroTitle = def.HeroTitle
	}
	if strings.TrimSpace(d.FontFamily) == "" {
		d.FontFamily = def.FontFamily
	}
	if strings.TrimSpace(d.BaseFontSize) == "" {
		d.BaseFontSize = def.BaseFontSize
	}
	if strings.TrimSpace(d.HeroTitleScale) == "" {
		d.HeroTitleScale = def.HeroTitleScale
	}
	if strings.TrimSpace(d.AccentTheme) == "" {
		d.AccentTheme = def.AccentTheme
	}
	if strings.TrimSpace(d.StoreBgTheme) == "" {
		d.StoreBgTheme = def.StoreBgTheme
	}
	if d.HeroOverlayOpacity < 0.1 || d.HeroOverlayOpacity > 1.0 {
		d.HeroOverlayOpacity = 0.84
	}

	// Clean & sync multiple phone numbers <-> primary ContactPhone
	cleanedPhones := make(ContactPhoneSlice, 0, len(d.ContactPhones))
	for _, item := range d.ContactPhones {
		ph := strings.TrimSpace(item.Phone)
		if ph != "" {
			cleanedPhones = append(cleanedPhones, ContactPhoneItem{
				Phone: ph,
				Label: strings.TrimSpace(item.Label),
			})
		}
	}
	if len(cleanedPhones) == 0 {
		primary := strings.TrimSpace(d.ContactPhone)
		if primary == "" {
			primary = def.ContactPhone
		}
		cleanedPhones = ContactPhoneSlice{{Phone: primary, Label: ""}}
	}
	d.ContactPhones = cleanedPhones
	d.ContactPhone = cleanedPhones[0].Phone

	// Backfill Foster defaults if omitted (e.g. older backup payloads)
	isLegacyPayload := !d.FosterEnabled &&
		strings.TrimSpace(d.FosterTitle) == "" &&
		strings.TrimSpace(d.FosterBadge) == "" &&
		strings.TrimSpace(d.FosterNavLabel) == ""
	if isLegacyPayload {
		d.FosterEnabled = true
	}
	if strings.TrimSpace(d.FosterNavLabel) == "" {
		d.FosterNavLabel = def.FosterNavLabel
	}
	if strings.TrimSpace(d.FosterBadge) == "" {
		d.FosterBadge = def.FosterBadge
	}
	if strings.TrimSpace(d.FosterTitle) == "" {
		d.FosterTitle = def.FosterTitle
	}
	if strings.TrimSpace(d.FosterSubtitle) == "" {
		d.FosterSubtitle = def.FosterSubtitle
	}
	if strings.TrimSpace(d.FosterButtonText) == "" {
		d.FosterButtonText = def.FosterButtonText
	}

	cleanedFeatures := make(FosterFeatureSlice, 0, len(d.FosterFeatures))
	for _, f := range d.FosterFeatures {
		t := strings.TrimSpace(f.Title)
		desc := strings.TrimSpace(f.Desc)
		if t != "" || desc != "" {
			cleanedFeatures = append(cleanedFeatures, FosterFeatureItem{Title: t, Desc: desc})
		}
	}
	if len(cleanedFeatures) == 0 {
		cleanedFeatures = DefaultFosterFeatures()
	}
	d.FosterFeatures = cleanedFeatures
}

type Category struct {
	ID            string      `db:"id" json:"id"`
	Name          string      `db:"name" json:"name"`
	Icon          string      `db:"icon" json:"icon"`
	Subcategories StringSlice `db:"subcategories" json:"subcategories"`
	SortOrder     int         `db:"sort_order" json:"sortOrder"`
	CreatedAt     time.Time   `db:"created_at" json:"-"`
}

type Product struct {
	ID              string       `db:"id" json:"id"`
	SKU             string       `db:"sku" json:"sku"`
	Barcode         string       `db:"barcode" json:"barcode"`
	QRCode          string       `db:"qr_code" json:"qrCode"`
	Name            string       `db:"name" json:"name"`
	CategoryID      string       `db:"category_id" json:"categoryId"`
	Subcategory     string       `db:"subcategory" json:"subcategory"`
	Condition       string       `db:"condition" json:"condition"`
	Price           int          `db:"price" json:"price"`
	DiscountPercent int          `db:"discount_percent" json:"discountPercent"`
	WholesalePrice  int          `db:"wholesale_price" json:"wholesalePrice"`
	PurchasePrice   int          `db:"purchase_price" json:"purchasePrice"`
	ShippingCost    int          `db:"shipping_cost" json:"shippingCost"`
	RepairCost      int          `db:"repair_cost" json:"repairCost"`
	ExpenseNote     string       `db:"expense_note" json:"expenseNote"`
	Stock           int          `db:"stock" json:"stock"`
	ShortSpecs      string       `db:"short_specs" json:"shortSpecs"`
	Description     string       `db:"description" json:"description"`
	Images          StringSlice  `db:"images" json:"images"`
	TestingPassport StringSlice  `db:"testing_passport" json:"testingPassport"`
	Upgrades        UpgradeSlice `db:"upgrades" json:"upgrades"`
	SortOrder       int          `db:"sort_order" json:"sortOrder"`
	CreatedAt       time.Time    `db:"created_at" json:"createdAt"`
	UpdatedAt       time.Time    `db:"updated_at" json:"updatedAt"`
}

func (p Product) WithoutCosts() Product {
	p.PurchasePrice = 0
	p.ShippingCost = 0
	p.RepairCost = 0
	p.ExpenseNote = ""
	return p
}

// PublicProduct omits internal cost & expense fields for storefront visitors.
type PublicProduct struct {
	ID              string       `json:"id"`
	SKU             string       `json:"sku"`
	Barcode         string       `json:"barcode,omitempty"`
	QRCode          string       `json:"qrCode,omitempty"`
	Name            string       `json:"name"`
	CategoryID      string       `json:"categoryId"`
	Subcategory     string       `json:"subcategory"`
	Condition       string       `json:"condition"`
	Price           int          `json:"price"`
	DiscountPercent int          `json:"discountPercent"`
	WholesalePrice  int          `json:"wholesalePrice"`
	Stock           int          `json:"stock"`
	ShortSpecs      string       `json:"shortSpecs"`
	Description     string       `json:"description"`
	Images          StringSlice  `json:"images"`
	TestingPassport StringSlice  `json:"testingPassport"`
	Upgrades        UpgradeSlice `json:"upgrades"`
	SortOrder       int          `json:"sortOrder"`
}

func (p Product) ToPublic() PublicProduct {
	imgs := p.Images
	if imgs == nil {
		imgs = StringSlice{}
	}
	tp := p.TestingPassport
	if tp == nil {
		tp = StringSlice{}
	}
	upgs := p.Upgrades
	if upgs == nil {
		upgs = UpgradeSlice{}
	}
	return PublicProduct{
		ID:              p.ID,
		SKU:             p.SKU,
		Barcode:         p.Barcode,
		QRCode:          p.QRCode,
		Name:            p.Name,
		CategoryID:      p.CategoryID,
		Subcategory:     p.Subcategory,
		Condition:       p.Condition,
		Price:           p.Price,
		DiscountPercent: p.DiscountPercent,
		WholesalePrice:  p.WholesalePrice,
		Stock:           p.Stock,
		ShortSpecs:      p.ShortSpecs,
		Description:     p.Description,
		Images:          imgs,
		TestingPassport: tp,
		Upgrades:        upgs,
		SortOrder:       p.SortOrder,
	}
}

func (p Product) FullUnitCost() int {
	return p.PurchasePrice + p.ShippingCost + p.RepairCost
}

type PricingResult struct {
	BaseRawPrice          int
	DiscountPct           int
	RetailDiscountedUnit  int
	Tier3Unit             int
	Tier5Unit             int
	ActiveTier            int
	TierLabel             string
	ActiveDeviceUnit      int
	ChosenUpgrades        []SelectedUpgrade
	UpgradesSumPerUnit    int
	FinalUnitWithUpgrades int
	LineTotal             int
	TotalSavings          int
}

func CalculateProductPricing(p Product, qty int, selectedUpgradeIDs []string) PricingResult {
	if qty < 1 {
		qty = 1
	}
	baseRaw := p.Price
	if baseRaw < 0 {
		baseRaw = 0
	}
	disc := p.DiscountPercent
	if disc < 0 {
		disc = 0
	}
	if disc > 90 {
		disc = 90
	}

	retailDiscounted := JSRound(float64(baseRaw) * (1.0 - float64(disc)/100.0))
	tier3 := JSRound(float64(retailDiscounted) * 0.95)
	configuredWholesale := p.WholesalePrice
	if configuredWholesale <= 0 {
		configuredWholesale = JSRound(float64(retailDiscounted) * 0.88)
	}
	tier5 := configuredWholesale
	if tier3 < tier5 {
		tier5 = tier3
	}

	activeUnit := retailDiscounted
	activeTier := 1
	tierLabel := "Стандартна ціна (1–2 шт.)"
	if disc > 0 {
		tierLabel = "Акція -" + itoa(disc) + "%"
	}

	if qty >= 5 {
		activeUnit = tier5
		activeTier = 5
		tierLabel = "Оптова ціна B2B (від 5 шт.)"
	} else if qty >= 3 {
		activeUnit = tier3
		activeTier = 3
		tierLabel = "Корпоративна знижка -5% (3–4 шт.)"
	}

	idSet := make(map[string]bool, len(selectedUpgradeIDs))
	for _, id := range selectedUpgradeIDs {
		idSet[id] = true
	}

	chosen := make([]SelectedUpgrade, 0)
	upgradesSum := 0
	for _, u := range p.Upgrades {
		if idSet[u.ID] {
			chosen = append(chosen, SelectedUpgrade{Label: u.Label, Price: u.Price})
			upgradesSum += u.Price
		}
	}

	finalUnit := activeUnit + upgradesSum
	lineTotal := finalUnit * qty
	fullBaseTotal := (baseRaw + upgradesSum) * qty
	savings := fullBaseTotal - lineTotal
	if savings < 0 {
		savings = 0
	}

	return PricingResult{
		BaseRawPrice:          baseRaw,
		DiscountPct:           disc,
		RetailDiscountedUnit:  retailDiscounted,
		Tier3Unit:             tier3,
		Tier5Unit:             tier5,
		ActiveTier:            activeTier,
		TierLabel:             tierLabel,
		ActiveDeviceUnit:      activeUnit,
		ChosenUpgrades:        chosen,
		UpgradesSumPerUnit:    upgradesSum,
		FinalUnitWithUpgrades: finalUnit,
		LineTotal:             lineTotal,
		TotalSavings:          savings,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

type OrderItem struct {
	ID                    int64                `db:"id" json:"id,omitempty"`
	OrderID               string               `db:"order_id" json:"-"`
	ProductID             string               `db:"product_id" json:"productId"`
	SKU                   string               `db:"sku" json:"sku"`
	Name                  string               `db:"name" json:"name"`
	Qty                   int                  `db:"qty" json:"qty"`
	TierLabel             string               `db:"tier_label" json:"tierLabel"`
	UnitPriceWithUpgrades int                  `db:"unit_price_with_upgrades" json:"unitPriceWithUpgrades"`
	UnitPurchasePrice     int                  `db:"unit_purchase_price" json:"unitPurchasePrice"`
	UnitShippingCost      int                  `db:"unit_shipping_cost" json:"unitShippingCost"`
	UnitRepairCost        int                  `db:"unit_repair_cost" json:"unitRepairCost"`
	UnitUpgradesCost      int                  `db:"unit_upgrades_cost" json:"unitUpgradesCost"`
	UnitCost              int                  `db:"unit_cost" json:"unitCost"`
	SelectedUpgrades      SelectedUpgradeSlice `db:"selected_upgrades" json:"selectedUpgrades"`
}

func (oi OrderItem) WithoutCosts() OrderItem {
	oi.UnitPurchasePrice = 0
	oi.UnitShippingCost = 0
	oi.UnitRepairCost = 0
	oi.UnitUpgradesCost = 0
	oi.UnitCost = 0
	return oi
}

type PreviousOrderMatch struct {
	Order     OrderSummary `json:"order"`
	MatchType string       `json:"matchType"`
}

type OrderSummary struct {
	ID              string      `json:"id"`
	CreatedAt       time.Time   `json:"createdAt"`
	Status          string      `json:"status"`
	CustomerName    string      `json:"customerName"`
	CustomerPhone   string      `json:"customerPhone"`
	DeliveryMethod  string      `json:"deliveryMethod"`
	DeliveryDetails string      `json:"deliveryDetails"`
	PaymentMethod   string      `json:"paymentMethod"`
	TTNAndNote      string      `json:"ttnAndNote"`
	TotalAmount     int         `json:"totalAmount"`
	TotalCost       int         `json:"totalCost"`
	TotalProfit     int         `json:"totalProfit"`
	Items           []OrderItem `json:"items"`
}

type Order struct {
	ID              string               `db:"id" json:"id"`
	CreatedAt       time.Time            `db:"created_at" json:"createdAt"`
	Status          string               `db:"status" json:"status"`
	CustomerName    string               `db:"customer_name" json:"customerName"`
	CustomerPhone   string               `db:"customer_phone" json:"customerPhone"`
	DeliveryMethod  string               `db:"delivery_method" json:"deliveryMethod"`
	DeliveryDetails string               `db:"delivery_details" json:"deliveryDetails"`
	PaymentMethod   string               `db:"payment_method" json:"paymentMethod"`
	Comment         string               `db:"comment" json:"comment"`
	TTNAndNote      string               `db:"ttn_and_note" json:"ttnAndNote"`
	TotalAmount     int                  `db:"total_amount" json:"totalAmount"`
	TotalCost       int                  `db:"total_cost" json:"totalCost"`
	TotalProfit     int                  `db:"total_profit" json:"totalProfit"`
	Items           []OrderItem          `json:"items"`
	PreviousOrders  []PreviousOrderMatch `json:"previousOrders,omitempty"`
}

func (o Order) WithoutCosts() Order {
	o.TotalCost = 0
	o.TotalProfit = 0
	if len(o.Items) > 0 {
		items := make([]OrderItem, len(o.Items))
		for i, it := range o.Items {
			items[i] = it.WithoutCosts()
		}
		o.Items = items
	}
	if len(o.PreviousOrders) > 0 {
		prev := make([]PreviousOrderMatch, len(o.PreviousOrders))
		for i, po := range o.PreviousOrders {
			po.Order.TotalCost = 0
			po.Order.TotalProfit = 0
			if len(po.Order.Items) > 0 {
				pItems := make([]OrderItem, len(po.Order.Items))
				for j, it := range po.Order.Items {
					pItems[j] = it.WithoutCosts()
				}
				po.Order.Items = pItems
			}
			prev[i] = po
		}
		o.PreviousOrders = prev
	}
	return o
}

// PublicOrder is returned on public order submission without internal cost/profit fields.
type PublicOrderItem struct {
	ProductID             string               `json:"productId"`
	SKU                   string               `json:"sku"`
	Name                  string               `json:"name"`
	Qty                   int                  `json:"qty"`
	TierLabel             string               `json:"tierLabel"`
	UnitPriceWithUpgrades int                  `json:"unitPriceWithUpgrades"`
	SelectedUpgrades      SelectedUpgradeSlice `json:"selectedUpgrades"`
}

type PublicOrder struct {
	ID              string            `json:"id"`
	CreatedAt       time.Time         `json:"createdAt"`
	Status          string            `json:"status"`
	CustomerName    string            `json:"customerName"`
	CustomerPhone   string            `json:"customerPhone"`
	DeliveryMethod  string            `json:"deliveryMethod"`
	DeliveryDetails string            `json:"deliveryDetails"`
	PaymentMethod   string            `json:"paymentMethod"`
	Comment         string            `json:"comment"`
	TotalAmount     int               `json:"totalAmount"`
	Items           []PublicOrderItem `json:"items"`
}

type Customer struct {
	ID                string    `db:"id" json:"id"`
	FullName          string    `db:"full_name" json:"fullName"`
	Phone             string    `db:"phone" json:"phone"`
	PreferredDelivery string    `db:"preferred_delivery" json:"preferredDelivery"`
	PreferredPayment  string    `db:"preferred_payment" json:"preferredPayment"`
	Notes             string    `db:"notes" json:"notes"`
	CreatedAt         time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt         time.Time `db:"updated_at" json:"updatedAt"`
}

type CustomerOrderHistory struct {
	OrderSummary
	MatchType string `json:"matchType"`
}

type EnrichedCustomerProfile struct {
	ID                        string                 `json:"id"`
	FullName                  string                 `json:"fullName"`
	Phone                     string                 `json:"phone"`
	PreferredDelivery         string                 `json:"preferredDelivery"`
	PreferredPayment          string                 `json:"preferredPayment"`
	Notes                     string                 `json:"notes"`
	OrdersCount               int                    `json:"ordersCount"`
	AllOrdersCount            int                    `json:"allOrdersCount"`
	TotalLtv                  int                    `json:"totalLtv"`
	TotalNetProfit            int                    `json:"totalNetProfit"`
	AvgCheck                  int                    `json:"avgCheck"`
	LastOrderDate             *time.Time             `json:"lastOrderDate"`
	OrdersHistory             []CustomerOrderHistory `json:"ordersHistory"`
	PurchasedItemsSearchIndex string                 `json:"purchasedItemsSearchIndex"`
}

func (c EnrichedCustomerProfile) WithoutCosts() EnrichedCustomerProfile {
	c.TotalNetProfit = 0
	if len(c.OrdersHistory) > 0 {
		hist := make([]CustomerOrderHistory, len(c.OrdersHistory))
		for i, h := range c.OrdersHistory {
			h.TotalCost = 0
			h.TotalProfit = 0
			if len(h.Items) > 0 {
				its := make([]OrderItem, len(h.Items))
				for j, it := range h.Items {
					its[j] = it.WithoutCosts()
				}
				h.Items = its
			}
			hist[i] = h
		}
		c.OrdersHistory = hist
	}
	return c
}
