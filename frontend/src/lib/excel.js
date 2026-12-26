import * as XLSX from 'xlsx';
import { calculateProductPricing, formatDateTimeUA, getProductFullUnitCost } from './utils.js';

export function serializeProductsForExcel(productsList, categories, canViewCosts = true) {
	return productsList.map((p) => {
		const catObj = categories.find((c) => c.id === p.categoryId);
		const fullCost = getProductFullUnitCost(p);
		const salePrice = calculateProductPricing(p, 1, []).retailDiscountedUnit;
		const unitProfit = salePrice - fullCost;
		const upgradesStr = (p.upgrades || []).map((u) => `${u.label}:${u.price}`).join(' | ');
		const passportStr = (p.testingPassport || []).join(' | ');
		const urlImagesStr = (p.images || [])
			.filter((img) => !String(img).startsWith('data:'))
			.join(' | ');

		const baseRow = {
			SKU: p.sku,
			'Штрих-код': p.barcode || '',
			'QR-код': p.qrCode || '',
			'Назва товару': p.name,
			Категорія: catObj ? catObj.name : 'Ноутбуки',
			Підкатегорія: p.subcategory || '',
			Стан: p.condition || 'Вживаний',
			'Залишок (шт)': Number(p.stock) || 0,
			'Роздрібна ціна (грн)': Number(p.price) || 0,
			'Знижка (%)': Number(p.discountPercent) || 0,
			'Ціна зі знижкою (грн)': salePrice,
			'Опт від 5 шт (грн)': Number(p.wholesalePrice) || 0
		};

		if (canViewCosts) {
			Object.assign(baseRow, {
				'Ціна закупки (грн)': Number(p.purchasePrice) || 0,
				'Доставка/Перевезення (грн)': Number(p.shippingCost) || 0,
				'Ремонт/Інші витрати (грн)': Number(p.repairCost) || 0,
				'Коментар витрат': p.expenseNote || '',
				'Повна собівартість (грн)': fullCost,
				'Чистий прибуток з 1 шт (грн)': unitProfit
			});
		}

		Object.assign(baseRow, {
			'Короткі характеристики': p.shortSpecs || '',
			Опис: p.description || '',
			'Паспорт тестування': passportStr,
			'Апгрейди (Назва:Ціна через |)': upgradesStr,
			'Фото URL (через |)': urlImagesStr
		});

		return baseRow;
	});
}

export function downloadRowsAsExcelFile(rows, fileName, sheetName = 'База товарів BREXITRADE') {
	const worksheet = XLSX.utils.json_to_sheet(rows);
	worksheet['!cols'] = [
		{ wch: 16 },
		{ wch: 18 },
		{ wch: 22 },
		{ wch: 46 },
		{ wch: 22 },
		{ wch: 24 },
		{ wch: 12 },
		{ wch: 12 },
		{ wch: 18 },
		{ wch: 12 },
		{ wch: 18 },
		{ wch: 18 },
		{ wch: 18 },
		{ wch: 20 },
		{ wch: 20 },
		{ wch: 28 },
		{ wch: 20 },
		{ wch: 22 },
		{ wch: 38 },
		{ wch: 42 },
		{ wch: 38 },
		{ wch: 42 },
		{ wch: 38 }
	];
	const workbook = XLSX.utils.book_new();
	XLSX.utils.book_append_sheet(workbook, worksheet, sheetName);
	XLSX.writeFile(workbook, fileName);
}

export function downloadExcelTemplate() {
	const sampleRows = [
		{
			SKU: 'BT-LAP-7420',
			'Штрих-код': '5397184567890',
			'QR-код': 'BT-QR-LAP-7420',
			'Назва товару': 'Ноутбук Dell Latitude 7420 14" FHD IPS (i7-1185G7 / 16GB / 512GB NVMe)',
			Категорія: 'Ноутбуки',
			Підкатегорія: 'Бізнес-ноутбуки',
			Стан: 'Вживаний',
			'Залишок (шт)': 8,
			'Роздрібна ціна (грн)': 19800,
			'Знижка (%)': 5,
			'Опт від 5 шт (грн)': 17200,
			'Ціна закупки (грн)': 12600,
			'Доставка/Перевезення (грн)': 750,
			'Ремонт/Інші витрати (грн)': 350,
			'Коментар витрат': 'Чистка, тест АКБ',
			'Короткі характеристики': 'Core i7-1185G7 • 16GB • 512GB SSD • Карбоновий корпус',
			Опис: 'Преміальний ультрабук із лізингу UK у відмінному стані.',
			'Паспорт тестування': 'Батарея 90% | S.M.A.R.T. диска OK | Гарантія 6 міс.',
			'Апгрейди (Назва:Ціна через |)':
				'Лазерне гравіювання клавіатури:300 | Перехідник UK-EU:150',
			'Фото URL (через |)':
				'https://images.unsplash.com/photo-1588872657578-7efd1f1555ed?auto=format&fit=crop&w=900&q=80'
		}
	];
	downloadRowsAsExcelFile(sampleRows, 'BREXITRADE_Import_Template.xlsx', 'Шаблон Імпорту');
}

function parseExcelRow(row) {
	const getField = (...keys) => {
		for (const k of keys) {
			if (row[k] !== undefined && row[k] !== null && String(row[k]).trim() !== '') {
				return row[k];
			}
		}
		return '';
	};

	const sku = String(getField('SKU', 'Артикул', 'sku', 'Артикул (SKU)')).trim();
	const name = String(getField('Назва товару', 'Назва', 'name', 'Товар')).trim();
	if (!sku || !name) return null;

	const barcode = String(getField('Штрих-код', 'Штрихкод', 'Barcode', 'barcode', 'EAN') || '').trim();
	const qrCode = String(getField('QR-код', 'QR', 'qrCode', 'qr_code') || '').trim();

	const categoryName = String(getField('Категорія', 'category') || 'Ноутбуки').trim();
	const subcategory = String(getField('Підкатегорія', 'subcategory') || 'Загальне').trim();

	const price = Number(getField('Роздрібна ціна (грн)', 'Ціна', 'price')) || 0;
	const discountPercent = Math.min(
		90,
		Math.max(0, Number(getField('Знижка (%)', 'discount')) || 0)
	);
	const wholesaleRaw = Number(getField('Опт від 5 шт (грн)', 'Опт', 'wholesalePrice')) || 0;
	const wholesalePrice =
		wholesaleRaw > 0 ? wholesaleRaw : Math.round(price * (1 - discountPercent / 100) * 0.9);

	const passportRaw = String(getField('Паспорт тестування', 'passport') || '');
	const testingPassport = passportRaw
		? passportRaw
				.split('|')
				.map((s) => s.trim())
				.filter(Boolean)
		: ['Перевірено сервісом БРЕКЗІТ ТРЕЙД', 'Гарантія 6 міс.'];

	const upgradesRaw = String(getField('Апгрейди (Назва:Ціна через |)', 'Апгрейди') || '');
	const upgrades = upgradesRaw
		? upgradesRaw
				.split('|')
				.map((chunk, i) => {
					const parts = chunk.split(':');
					const label = (parts[0] || '').trim();
					const upgPrice = Number((parts[1] || '0').trim()) || 0;
					return label ? { id: `upg-imp-${Date.now()}-${i}`, label, price: upgPrice } : null;
				})
				.filter(Boolean)
		: [];

	const photosRaw = String(getField('Фото URL (через |)', 'Фото URL', 'images') || '');
	const images = photosRaw
		? photosRaw
				.split('|')
				.map((s) => s.trim())
				.filter(Boolean)
		: [];

	return {
		sku,
		barcode,
		qrCode,
		name,
		categoryName,
		subcategory,
		condition:
			String(getField('Стан', 'condition') || 'Вживаний').trim() === 'Новий'
				? 'Новий'
				: 'Вживаний',
		stock: Math.max(0, Number(getField('Залишок (шт)', 'Залишок', 'stock')) || 0),
		price,
		discountPercent,
		wholesalePrice,
		purchasePrice: Math.max(
			0,
			Number(getField('Ціна закупки (грн)', 'Закупка', 'purchasePrice')) || 0
		),
		shippingCost: Math.max(
			0,
			Number(getField('Доставка/Перевезення (грн)', 'Доставка', 'shippingCost')) || 0
		),
		repairCost: Math.max(
			0,
			Number(getField('Ремонт/Інші витрати (грн)', 'Ремонт', 'repairCost')) || 0
		),
		expenseNote: String(getField('Коментар витрат', 'expenseNote') || '').trim(),
		shortSpecs: String(getField('Короткі характеристики', 'shortSpecs') || '').trim(),
		description: String(getField('Опис', 'description') || '').trim(),
		testingPassport,
		upgrades,
		images
	};
}

export function parseExcelFileForImport(file, existingProducts) {
	return new Promise((resolve, reject) => {
		const reader = new FileReader();
		reader.onload = (e) => {
			try {
				const data = new Uint8Array(/** @type {ArrayBuffer} */ (e.target?.result));
				const workbook = XLSX.read(data, { type: 'array' });
				const firstSheet = workbook.Sheets[workbook.SheetNames[0]];
				const jsonRows = XLSX.utils.sheet_to_json(firstSheet, { defval: '' });

				if (!jsonRows.length) {
					reject(new Error('Файл Excel порожній або не містить рядків даних'));
					return;
				}

				const newItems = [];
				const duplicateItems = [];

				jsonRows.forEach((row) => {
					const parsed = parseExcelRow(row);
					if (!parsed) return;
					const existing = existingProducts.find(
						(p) => String(p.sku || '').trim().toLowerCase() === parsed.sku.toLowerCase()
					);
					if (existing) {
						duplicateItems.push({ parsed, existing });
					} else {
						newItems.push(parsed);
					}
				});

				if (newItems.length === 0 && duplicateItems.length === 0) {
					reject(
						new Error(
							'Не знайдено коректних колонок "SKU" та "Назва товару". Скористайтеся шаблоном Excel!'
						)
					);
					return;
				}

				resolve({ fileName: file.name, newItems, duplicateItems });
			} catch {
				reject(new Error('Не вдалося прочитати файл Excel. Перевірте формат .xlsx або .csv'));
			}
		};
		reader.onerror = () => reject(new Error('Помилка читання файлу'));
		reader.readAsArrayBuffer(file);
	});
}

export function exportOrdersToExcel(orders, canViewCosts = true) {
	const rows = orders.map((o) => {
		const base = {
			'Номер замовлення': o.id,
			'Дата та час': formatDateTimeUA(o.createdAt),
			Статус: o.status,
			'ПІБ покупця': o.customerName,
			Телефон: o.customerPhone,
			'Спосіб доставки': o.deliveryMethod,
			'Адреса / Відділення': o.deliveryDetails || '',
			'Спосіб оплати': o.paymentMethod,
			'Товари та апгрейди': (o.items || [])
				.map(
					(it) =>
						`[${it.sku}] ${it.name} x${it.qty} (${(it.selectedUpgrades || []).map((u) => u.label).join(', ') || 'база'})`
				)
				.join(' | '),
			'Сума замовлення (грн)': Number(o.totalAmount) || 0
		};
		if (canViewCosts) {
			Object.assign(base, {
				'Собівартість (грн)': Number(o.totalCost) || 0,
				'Чистий прибуток (грн)': Number(o.totalProfit) || 0
			});
		}
		Object.assign(base, {
			'ТТН / Примітка': o.ttnAndNote || '',
			'Коментар клієнта': o.comment || ''
		});
		return base;
	});
	const dateStr = new Date().toISOString().slice(0, 10);
	downloadRowsAsExcelFile(rows, `BREXITRADE_Orders_${dateStr}.xlsx`, 'Замовлення');
}

export function exportCrmCustomersToExcel(profiles, canViewCosts = true) {
	const rows = profiles.map((c) => {
		const base = {
			'ПІБ покупця': c.fullName,
			Телефон: c.phone,
			'Кількість замовлень': c.ordersCount,
			'Статус лояльності': c.ordersCount >= 2 ? 'Постійний клієнт' : 'Новий клієнт',
			'Загальна сума покупок LTV (грн)': c.totalLtv,
			'Середній чек (грн)': c.avgCheck
		};
		if (canViewCosts) {
			base['Чистий прибуток від клієнта (грн)'] = c.totalNetProfit;
		}
		Object.assign(base, {
			'Остання покупка': c.lastOrderDate ? formatDateTimeUA(c.lastOrderDate) : '—',
			'Доставка за замовчуванням': c.preferredDelivery,
			'Спосіб оплати': c.preferredPayment,
			'Нотатка менеджера': c.notes || '',
			'Куплені товари (історія SKU)': (c.ordersHistory || [])
				.flatMap((o) => (o.items || []).map((i) => `[${i.sku}] ${i.name} x${i.qty}`))
				.join(' | ')
		});
		return base;
	});
	const dateStr = new Date().toISOString().slice(0, 10);
	downloadRowsAsExcelFile(rows, `BREXITRADE_CRM_Customers_${dateStr}.xlsx`, 'База покупців CRM');
}

export function exportAnalyticsReportToExcel(rep) {
	const itemRows = (rep.allProductsStats || []).map((r) => ({
		SKU: r.sku,
		'Назва товару': r.name,
		Категорія: r.categoryName,
		'Залишок на складі (шт)': r.stock,
		'Ціна закупки 1 шт (грн)': r.unitPurchasePrice,
		'Ціна доставки 1 шт (грн)': r.unitShippingCost,
		'Інші витрати / Ремонт 1 шт (грн)': r.unitRepairCost,
		'Повна собівартість 1 шт (грн)': r.unitFullBaseCost,
		'Ціна вітрини 1 шт (грн)': r.unitRetailPrice,
		'Прибуток з 1 шт (грн)': r.unitExpectedProfit,
		'Продано за період (шт)': r.soldQty,
		'Виторг за період (грн)': r.periodRevenue,
		'Сумарні витрати за період (грн)': r.periodTotalExpenses,
		'Реальний чистий прибуток за період (грн)': r.periodNetProfit,
		'Примітка витрат': r.expenseNote
	}));

	const summaryRows = [
		{ Показник: 'Період звіту', Значення: rep.bounds?.label || '' },
		{ Показник: 'Кількість замовлень за період', Значення: rep.ordersCount },
		{ Показник: 'Продано одиниць товару (шт)', Значення: rep.totalUnitsSold },
		{ Показник: 'Загальний виторг магазину (грн)', Значення: rep.totalRevenue },
		{ Показник: 'Витрати на закупку проданого (грн)', Значення: rep.totalPurchaseExpense },
		{ Показник: 'Витрати на доставку/перевезення (грн)', Значення: rep.totalShippingExpense },
		{
			Показник: 'Інші витрати: ремонт + апгрейди (грн)',
			Значення: (rep.totalRepairExpense || 0) + (rep.totalUpgradesExpense || 0)
		},
		{ Показник: 'Повні сумарні витрати за період (грн)', Значення: rep.totalExpenses },
		{ Показник: 'РЕАЛЬНИЙ ЧИСТИЙ ПРИБУТОК ЗА ПЕРІОД (грн)', Значення: rep.totalNetProfit },
		{ Показник: 'Маржинальність виторгу (%)', Значення: (rep.profitMarginPct || 0) + '%' }
	];

	const wb = XLSX.utils.book_new();
	const wsSummary = XLSX.utils.json_to_sheet(summaryRows);
	wsSummary['!cols'] = [{ wch: 44 }, { wch: 32 }];
	const wsItems = XLSX.utils.json_to_sheet(itemRows);
	wsItems['!cols'] = [
		{ wch: 15 },
		{ wch: 46 },
		{ wch: 22 },
		{ wch: 16 },
		{ wch: 20 },
		{ wch: 20 },
		{ wch: 24 },
		{ wch: 22 },
		{ wch: 20 },
		{ wch: 18 },
		{ wch: 20 },
		{ wch: 22 },
		{ wch: 24 },
		{ wch: 28 },
		{ wch: 30 }
	];

	XLSX.utils.book_append_sheet(wb, wsSummary, 'Зведення за період');
	XLSX.utils.book_append_sheet(wb, wsItems, 'Прибуток по позиціях');

	const dateStr = new Date().toISOString().slice(0, 10);
	XLSX.writeFile(wb, `BREXITRADE_Financial_Report_${dateStr}.xlsx`);
}
