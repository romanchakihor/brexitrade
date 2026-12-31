export const DEFAULT_FOSTER_FEATURES = [
	{
		title: '+1°C / -21°C',
		desc: 'Середньотемпературні та морозильні шафи EcoPro G2'
	},
	{
		title: 'AISI 304',
		desc: 'Харчова нержавіюча сталь та стандарт GN 2/1 і GN 1/1'
	},
	{
		title: '24 год тест',
		desc: 'Перевірка тиску R290, відтайки та нові ущільнювачі дверей'
	},
	{
		title: 'Опт HoReCa',
		desc: 'Спецціни від 3 та 5 одиниць для мереж і ресторанів'
	}
];

export const DEFAULT_SITE_DESIGN = {
	heroBadge: 'Прямі поставки з Великої Британії та ЄС • Склад в Україні',
	heroTitle: 'Професійна IT-техніка, сервери та побутові прилади з Британії і Європи',
	heroSubtitle:
		'Компанія «БРЕКЗІТ ТРЕЙД» — прямі поставки вживаної (пост-лізингової) та нової техніки з Великої Британії та Європи (Dell, ThinkPad, HP, Cisco, MikroTik, DeLonghi, Dyson, Foster). Кожен пристрій проходить інженерний стрес-тест і отримує Паспорт тестування та гарантію.',
	companyAbout:
		'«БРЕКЗІТ ТРЕЙД» спеціалізується на прямому імпорті пост-лізингового парку IT-обладнання та промислового холодильного устаткування великих британських і європейських компаній, а також продажу нового мережевого устаткування. У нашому сервісному центрі кожен ноутбук, сервер, PoE-комутатор, холодильник Foster чи кавомашина проходить повну діагностику, чистку та тестування під навантаженням.',
	catalogTitle: 'Каталог обладнання та техніки',
	contactPhone: '+38 (067) 555-24-80',
	contactPhones: [{ phone: '+38 (067) 555-24-80', label: 'Відділ продажів' }],
	contactEmail: 'sales@brexitrade.ua',
	contactAddress: 'Україна, м. Львів / Київська кільцева, логістичний хаб «БРЕКЗІТ ТРЕЙД»',
	fosterEnabled: true,
	fosterNavLabel: 'Foster UK',
	fosterBadge: "FOSTER REFRIGERATOR • MADE IN BRITAIN (KING'S LYNN, UK)",
	fosterTitle: 'Промислові холодильники та морозильні шафи FOSTER',
	fosterSubtitle:
		'Прямий імпорт професійного холодильного обладнання Foster EcoPro G2 з Великої Британії для ресторанів, супермаркетів, пекарень, dark kitchen та харчових виробництв. Харчова нержавіюча сталь AISI 304, стандарт Gastronorm GN 2/1 та GN 1/1, екологічний холодоагент R290 та робота в гарячих цехах до +43°C.',
	fosterButtonText: 'Відкрити всі моделі Foster у каталозі',
	fosterFeatures: DEFAULT_FOSTER_FEATURES,
	fontFamily: 'Inter',
	baseFontSize: '16',
	heroTitleScale: 'normal',
	heroBgImage: 'https://images.unsplash.com/photo-1558494949-ef010cbdcc31?auto=format&fit=crop&w=1600&q=80',
	heroOverlayOpacity: 0.84,
	accentTheme: 'emerald',
	storeBgTheme: 'slate'
};

export const ACCENT_THEMES = {
	emerald: {
		name: 'Смарагдовий BREXITRADE',
		primary: '#10b981',
		hover: '#059669',
		darkText: '#022c22',
		softBg: 'rgba(16,185,129,0.16)',
		softBorder: 'rgba(52,211,153,0.38)',
		lightText: '#6ee7b7'
	},
	blue: {
		name: 'Королівський Синій B2B',
		primary: '#3b82f6',
		hover: '#2563eb',
		darkText: '#ffffff',
		softBg: 'rgba(59,130,246,0.18)',
		softBorder: 'rgba(96,165,250,0.42)',
		lightText: '#93c5fd'
	},
	indigo: {
		name: 'Індиго Корпоративний',
		primary: '#6366f1',
		hover: '#4f46e5',
		darkText: '#ffffff',
		softBg: 'rgba(99,102,241,0.18)',
		softBorder: 'rgba(129,140,248,0.42)',
		lightText: '#c7d2fe'
	},
	amber: {
		name: 'Бурштиновий Техно',
		primary: '#f59e0b',
		hover: '#d97706',
		darkText: '#0f172a',
		softBg: 'rgba(245,158,11,0.18)',
		softBorder: 'rgba(251,191,36,0.42)',
		lightText: '#fde68a'
	},
	rose: {
		name: 'Рубіновий Акцент',
		primary: '#f43f5e',
		hover: '#e11d48',
		darkText: '#ffffff',
		softBg: 'rgba(244,63,94,0.18)',
		softBorder: 'rgba(251,113,133,0.42)',
		lightText: '#fda4af'
	}
};

export const STORE_BG_THEMES = {
	slate: { name: 'Світлий Slate (Стандарт)', bg: '#f8fafc' },
	white: { name: 'Чистий Білий Офіс', bg: '#ffffff' },
	warm: { name: 'Теплий Європейський', bg: '#faf8f5' },
	cool: { name: 'Холодний Техно-Сірий', bg: '#eef2f6' }
};

export const HERO_BG_PRESETS = [
	{
		label: '🗄️ Дата-центр та Сервери',
		url: 'https://images.unsplash.com/photo-1558494949-ef010cbdcc31?auto=format&fit=crop&w=1600&q=80'
	},
	{
		label: '💻 Корпоративні ноутбуки (Офіс UK)',
		url: 'https://images.unsplash.com/photo-1497366216548-37526070297c?auto=format&fit=crop&w=1600&q=80'
	},
	{
		label: '🌐 Мережеві свічі та Оптика',
		url: 'https://images.unsplash.com/photo-1544197150-b99a580bb7a8?auto=format&fit=crop&w=1600&q=80'
	},
	{
		label: '⚙️ Інженерна лабораторія',
		url: 'https://images.unsplash.com/photo-1518770660439-4636190af475?auto=format&fit=crop&w=1600&q=80'
	},
	{
		label: '🌑 Без малюнка (Чистий градієнт)',
		url: ''
	}
];

export function createFallbackSvg(label) {
	const safeText = encodeURIComponent(label || 'BREXITRADE');
	return `data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" width="640" height="480" viewBox="0 0 640 480"><rect width="640" height="480" fill="%230f172a"/><rect x="24" y="24" width="592" height="432" rx="20" fill="%231e293b" stroke="%2310b981" stroke-width="2"/><text x="320" y="225" font-family="Inter,Arial,sans-serif" font-size="26" font-weight="bold" fill="%2310b981" text-anchor="middle">BREXITRADE</text><text x="320" y="265" font-family="Inter,Arial,sans-serif" font-size="16" fill="%23cbd5e1" text-anchor="middle">${safeText}</text></svg>`;
}

export function formatUAH(num) {
	const val = Math.round(Number(num) || 0);
	return val.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') + ' грн';
}

export function normalizePhone(phone) {
	return String(phone || '').replace(/[^\d+]/g, '');
}

export function getEffectiveContactPhones(design) {
	const list = Array.isArray(design?.contactPhones) ? design.contactPhones : [];
	const cleaned = list
		.map((item) => {
			if (typeof item === 'string') {
				const ph = item.trim();
				return ph ? { phone: ph, label: '', href: 'tel:' + normalizePhone(ph) } : null;
			}
			const ph = String(item?.phone || '').trim();
			const lbl = String(item?.label || '').trim();
			return ph ? { phone: ph, label: lbl, href: 'tel:' + normalizePhone(ph) } : null;
		})
		.filter(Boolean);

	if (cleaned.length > 0) return cleaned;

	const fallback = String(design?.contactPhone || DEFAULT_SITE_DESIGN.contactPhone).trim();
	return [{ phone: fallback, label: '', href: 'tel:' + normalizePhone(fallback) }];
}

export function getEffectiveFosterFeatures(design) {
	const list = Array.isArray(design?.fosterFeatures) ? design.fosterFeatures : [];
	const cleaned = list
		.map((f) => ({
			title: String(f?.title || '').trim(),
			desc: String(f?.desc || '').trim()
		}))
		.filter((f) => f.title || f.desc);
	return cleaned.length > 0 ? cleaned : DEFAULT_FOSTER_FEATURES.map((f) => ({ ...f }));
}

export function formatDateTimeUA(isoStr) {
	if (!isoStr) return '—';
	const d = new Date(isoStr);
	if (isNaN(d.getTime())) return '—';
	return (
		d.toLocaleDateString('uk-UA', { day: '2-digit', month: '2-digit', year: 'numeric' }) +
		' ' +
		d.toLocaleTimeString('uk-UA', { hour: '2-digit', minute: '2-digit' })
	);
}

export function toLocalYmdString(dateObj) {
	const y = dateObj.getFullYear();
	const m = String(dateObj.getMonth() + 1).padStart(2, '0');
	const d = String(dateObj.getDate()).padStart(2, '0');
	return `${y}-${m}-${d}`;
}

export function getOrderStatusStyle(status) {
	switch (status) {
		case 'Нове':
		case 'Нове замовлення':
			return 'bg-rose-100 text-rose-800 border-rose-300';
		case 'В обробці':
			return 'bg-amber-100 text-amber-900 border-amber-300';
		case 'Відправлено':
			return 'bg-blue-100 text-blue-800 border-blue-300';
		case 'Виконано':
			return 'bg-emerald-100 text-emerald-800 border-emerald-300';
		case 'Скасовано':
			return 'bg-slate-200 text-slate-600 border-slate-300';
		default:
			return 'bg-slate-100 text-slate-800 border-slate-200';
	}
}

export function getProductFullUnitCost(p) {
	return (Number(p?.purchasePrice) || 0) + (Number(p?.shippingCost) || 0) + (Number(p?.repairCost) || 0);
}

export function calculateProductPricing(product, qty = 1, selectedUpgradeIds = []) {
	const baseRawPrice = Number(product?.price) || 0;
	const discountPct = Math.min(90, Math.max(0, Number(product?.discountPercent) || 0));
	const retailDiscountedUnit = Math.round(baseRawPrice * (1 - discountPct / 100));

	const tier3Unit = Math.round(retailDiscountedUnit * 0.95);

	const configuredWholesale =
		Number(product?.wholesalePrice) > 0
			? Number(product.wholesalePrice)
			: Math.round(retailDiscountedUnit * 0.88);
	const tier5Unit = Math.min(tier3Unit, configuredWholesale);

	let activeDeviceUnit = retailDiscountedUnit;
	let activeTier = 1;
	let tierLabel = discountPct > 0 ? `Акція -${discountPct}%` : 'Стандартна ціна (1–2 шт.)';

	if (qty >= 5) {
		activeDeviceUnit = tier5Unit;
		activeTier = 5;
		tierLabel = 'Оптова ціна B2B (від 5 шт.)';
	} else if (qty >= 3) {
		activeDeviceUnit = tier3Unit;
		activeTier = 3;
		tierLabel = 'Корпоративна знижка -5% (3–4 шт.)';
	}

	const availableUpgrades = Array.isArray(product?.upgrades) ? product.upgrades : [];
	const chosenUpgrades = availableUpgrades.filter((u) => selectedUpgradeIds.includes(u.id));
	const upgradesSumPerUnit = chosenUpgrades.reduce((acc, u) => acc + (Number(u.price) || 0), 0);

	const finalUnitWithUpgrades = activeDeviceUnit + upgradesSumPerUnit;
	const lineTotal = finalUnitWithUpgrades * qty;

	const fullBaseLineTotal = (baseRawPrice + upgradesSumPerUnit) * qty;
	const totalSavings = Math.max(0, fullBaseLineTotal - lineTotal);

	return {
		baseRawPrice,
		discountPct,
		retailDiscountedUnit,
		tier3Unit,
		tier5Unit,
		activeTier,
		tierLabel,
		activeDeviceUnit,
		chosenUpgrades,
		upgradesSumPerUnit,
		finalUnitWithUpgrades,
		lineTotal,
		totalSavings
	};
}

export function resizeImageFileToDataUrl(file, maxWidth = 800, quality = 0.75) {
	return new Promise((resolve, reject) => {
		const reader = new FileReader();
		reader.onload = (e) => {
			const img = new Image();
			img.onload = () => {
				let width = img.width;
				let height = img.height;
				if (width > maxWidth) {
					height = Math.round((height * maxWidth) / width);
					width = maxWidth;
				}
				const canvas = document.createElement('canvas');
				canvas.width = width;
				canvas.height = height;
				const ctx = canvas.getContext('2d');
				ctx.fillStyle = '#ffffff';
				ctx.fillRect(0, 0, width, height);
				ctx.drawImage(img, 0, 0, width, height);
				resolve(canvas.toDataURL('image/jpeg', quality));
			};
			img.onerror = reject;
			img.src = /** @type {string} */ (e.target?.result);
		};
		reader.onerror = reject;
		reader.readAsDataURL(file);
	});
}

export function matchBuyerIdentity(phoneA, nameA, phoneB, nameB) {
	const getPhone9 = (raw) => {
		const d = String(raw || '').replace(/\D/g, '');
		return d.length >= 9 ? d.slice(-9) : d;
	};
	const normName = (raw) =>
		String(raw || '')
			.trim()
			.toLowerCase()
			.replace(/\s+/g, ' ');

	const pA = getPhone9(phoneA);
	const pB = getPhone9(phoneB);
	if (pA && pB && pA.length >= 9 && pA === pB) {
		return { matched: true, matchType: 'Збіг за телефоном' };
	}

	const fullA = normName(nameA);
	const fullB = normName(nameB);
	if (fullA && fullB && fullA === fullB) {
		return { matched: true, matchType: 'Збіг за ПІБ' };
	}

	const surA = fullA ? fullA.split(' ')[0] : '';
	const surB = fullB ? fullB.split(' ')[0] : '';
	if (surA && surB && surA.length >= 3 && surA === surB) {
		return { matched: true, matchType: 'Збіг за прізвищем' };
	}

	return { matched: false, matchType: null };
}
