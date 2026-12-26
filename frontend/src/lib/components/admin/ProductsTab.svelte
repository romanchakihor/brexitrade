<script>
	import Icon from '../Icon.svelte';
	import ProductFormModal from './ProductFormModal.svelte';
	import ExcelImportModal from './ExcelImportModal.svelte';
	import BarcodeScannerModal from './BarcodeScannerModal.svelte';
	import { api } from '$lib/api.js';
	import {
		downloadExcelTemplate,
		downloadRowsAsExcelFile,
		parseExcelFileForImport,
		serializeProductsForExcel
	} from '$lib/excel.js';
	import { showToast } from '$lib/stores/toast.js';
	import {
		calculateProductPricing,
		createFallbackSvg,
		formatUAH,
		getProductFullUnitCost
	} from '$lib/utils.js';

	let {
		products = [],
		categories = [],
		canViewCosts = true,
		canManageUsers = false,
		onRefresh,
		onOpenQuickDiscount,
		onOpenBackupRestore,
		onQuickBackupDownload
	} = $props();

	let search = $state('');
	let categoryId = $state('all');
	let subcategory = $state('all');
	let condition = $state('all');
	let stockStatus = $state('all');

	let selectedIds = $state([]);
	let bulkDiscountVal = $state('');

	let formModalOpen = $state(false);
	let editingProduct = $state(null);
	let initialCodes = $state(null);
	let scannerModalOpen = $state(false);

	let excelFileInput = $state(null);
	let pendingExcelReport = $state(null);
	let importingExcel = $state(false);

	let deleteConfirmProduct = $state(null);

	let filtered = $derived.by(() => {
		return products.filter((p) => {
			if (categoryId !== 'all' && p.categoryId !== categoryId) return false;
			if (subcategory !== 'all' && p.subcategory !== subcategory) return false;
			if (condition !== 'all' && p.condition !== condition) return false;
			if (stockStatus === 'instock' && (Number(p.stock) || 0) <= 0) return false;
			if (stockStatus === 'outofstock' && (Number(p.stock) || 0) > 0) return false;
			if (search) {
				const q = search.toLowerCase();
				const catName = (categories.find((c) => c.id === p.categoryId)?.name || '').toLowerCase();
				const hay =
					`${p.sku} ${p.barcode || ''} ${p.qrCode || ''} ${p.name} ${p.subcategory || ''} ${catName} ${p.shortSpecs || ''}`.toLowerCase();
				if (!hay.includes(q)) return false;
			}
			return true;
		});
	});

	let selectedCatObj = $derived(categories.find((c) => c.id === categoryId) || null);
	let subcatOptions = $derived(
		selectedCatObj && Array.isArray(selectedCatObj.subcategories)
			? selectedCatObj.subcategories
			: []
	);

	let kpis = $derived.by(() => {
		let totalUnits = 0;
		let totalInvested = 0;
		let expectedRevenue = 0;
		products.forEach((p) => {
			const st = Math.max(0, Number(p.stock) || 0);
			const unitCost = getProductFullUnitCost(p);
			const saleUnit = calculateProductPricing(p, 1, []).retailDiscountedUnit;
			totalUnits += st;
			totalInvested += unitCost * st;
			expectedRevenue += saleUnit * st;
		});
		const expectedNetProfit = expectedRevenue - totalInvested;
		const roi = totalInvested > 0 ? Math.round((expectedNetProfit / totalInvested) * 100) : 0;
		return {
			totalPositions: products.length,
			totalUnits,
			totalInvested,
			expectedRevenue,
			expectedNetProfit,
			roi
		};
	});

	let allFilteredSelected = $derived(
		filtered.length > 0 && filtered.every((p) => selectedIds.includes(p.id))
	);

	let partialExportLabel = $derived(
		selectedIds.length > 0
			? `обрано галочками: ${selectedIds.length}`
			: `відфільтровано: ${filtered.length}`
	);

	function toggleSingle(id, checked) {
		if (checked) {
			if (!selectedIds.includes(id)) selectedIds = [...selectedIds, id];
		} else {
			selectedIds = selectedIds.filter((x) => x !== id);
		}
	}

	function toggleSelectAllFiltered(checked) {
		const fIds = filtered.map((p) => p.id);
		if (checked) {
			const merged = new Set([...selectedIds, ...fIds]);
			selectedIds = Array.from(merged);
		} else {
			const fSet = new Set(fIds);
			selectedIds = selectedIds.filter((id) => !fSet.has(id));
		}
	}

	async function handleBulkDiscount(forcedPct = null) {
		if (selectedIds.length === 0) {
			showToast('Спочатку відмітьте галочками товари у таблиці!', 'error');
			return;
		}
		let pct = forcedPct;
		if (pct === null) {
			if (bulkDiscountVal === '' || bulkDiscountVal === null) {
				showToast('Введіть відсоток знижки (0–90%)', 'error');
				return;
			}
			pct = Number(bulkDiscountVal);
		}
		pct = Math.min(90, Math.max(0, Math.round(Number(pct) || 0)));

		try {
			const res = await api.applyBulkDiscount(selectedIds, pct);
			showToast(
				pct > 0
					? `Знижку -${pct}% встановлено для ${res.updatedCount} товарів!`
					: `Знижку скинуто для ${res.updatedCount} товарів.`
			);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка групової знижки', 'error');
		}
	}

	function exportAllExcel() {
		const rows = serializeProductsForExcel(products, categories, canViewCosts);
		const dateStr = new Date().toISOString().slice(0, 10);
		downloadRowsAsExcelFile(rows, `BREXITRADE_Full_Base_${dateStr}.xlsx`);
		showToast(`Експортовано всю базу (${rows.length} товарів) у Excel!`);
	}

	function exportPartialExcel() {
		const target =
			selectedIds.length > 0
				? products.filter((p) => selectedIds.includes(p.id))
				: filtered;
		if (target.length === 0) {
			showToast('Немає товарів для часткового експорту', 'error');
			return;
		}
		const rows = serializeProductsForExcel(target, categories, canViewCosts);
		const dateStr = new Date().toISOString().slice(0, 10);
		downloadRowsAsExcelFile(rows, `BREXITRADE_Partial_${rows.length}items_${dateStr}.xlsx`);
		showToast(`Експортовано частину бази (${rows.length} поз.) у Excel!`);
	}

	async function handleExcelFileChange(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (!file) return;
		try {
			pendingExcelReport = await parseExcelFileForImport(file, products);
		} catch (err) {
			showToast(err.message || 'Не вдалося прочитати Excel', 'error');
		}
	}

	async function finalizeExcelImport(mode) {
		if (!pendingExcelReport) return;
		importingExcel = true;
		try {
			const allItems = [
				...pendingExcelReport.newItems,
				...pendingExcelReport.duplicateItems.map((d) => d.parsed)
			];
			const res = await api.importProducts(mode, allItems);
			pendingExcelReport = null;
			showToast(
				`Імпорт Excel завершено! Додано нових: ${res.addedCount}, оновлено: ${res.updatedCount}.`
			);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка імпорту Excel', 'error');
		} finally {
			importingExcel = false;
		}
	}

	async function confirmDeleteProduct() {
		if (!deleteConfirmProduct) return;
		try {
			await api.deleteProduct(deleteConfirmProduct.id);
			selectedIds = selectedIds.filter((id) => id !== deleteConfirmProduct.id);
			deleteConfirmProduct = null;
			showToast('Товар видалено з бази');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення товару', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				📦 {canViewCosts ? 'База товарів, Склад та Собівартість' : 'База товарів та Склад'}
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				{canViewCosts
					? 'Повний облік закупки, доставки, ремонту, QR/штрих-кодів, акційних знижок, B2B прайсу та обмін з Excel (.xlsx)'
					: 'Управління товарами, залишками складу, скануванням QR/штрих-кодів, B2B прайсом та обмін з Excel (.xlsx)'}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2.5">
			<button
				type="button"
				onclick={() => (scannerModalOpen = true)}
				class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-extrabold shadow-md transition"
			>
				<Icon name="qr-code" class="w-4 h-4 text-emerald-400" />
				Сканер QR / Штрих-коду
			</button>
			{#if canManageUsers}
				<button
					type="button"
					onclick={() => onQuickBackupDownload?.()}
					class="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-white hover:bg-emerald-50 border border-slate-300 hover:border-emerald-400 text-slate-800 text-xs font-bold transition"
					title="Скачати повну резервну копію бази даних (.json)"
				>
					<Icon name="download" class="w-4 h-4 text-emerald-600" />
					Резервна копія бази
				</button>
				<button
					type="button"
					onclick={() => onOpenBackupRestore?.()}
					class="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-white hover:bg-blue-50 border border-slate-300 hover:border-blue-400 text-slate-800 text-xs font-bold transition"
					title="Відновити базу даних із файлу резервної копії"
				>
					<Icon name="database" class="w-4 h-4 text-blue-600" />
					Відновити базу
				</button>
			{/if}
			<button
				type="button"
				onclick={() => {
					initialCodes = null;
					editingProduct = null;
					formModalOpen = true;
				}}
				class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs sm:text-sm font-extrabold shadow-lg shadow-emerald-600/20 transition"
			>
				<Icon name="plus-circle" class="w-4 h-4" />
				Додати новий товар
			</button>
		</div>
	</div>

	<!-- KPI Картки фінансів складу -->
	<div class="grid sm:grid-cols-2 {canViewCosts ? 'lg:grid-cols-4' : 'lg:grid-cols-2'} gap-4">
		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500 flex items-center justify-between">
				<span>Всього позицій / Одиниць</span>
				<Icon name="boxes" class="w-4 h-4 text-slate-700" />
			</div>
			<div class="text-2xl font-extrabold text-slate-900 mt-1.5">
				{kpis.totalPositions}
				<span class="text-sm font-bold text-slate-500">({kpis.totalUnits} шт.)</span>
			</div>
			<div class="text-[11px] text-slate-400 mt-1">Активний асортимент магазину</div>
		</div>

		{#if canViewCosts}
			<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
				<div class="text-xs font-semibold text-slate-500 flex items-center justify-between">
					<span>Вкладено у склад (Собівартість)</span>
					<Icon name="lock" class="w-4 h-4 text-amber-600" />
				</div>
				<div class="text-2xl font-extrabold text-slate-900 mt-1.5">
					{formatUAH(kpis.totalInvested)}
				</div>
				<div class="text-[11px] text-amber-700 font-medium mt-1">Закупка + Перевезення + Ремонт</div>
			</div>
		{/if}

		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500 flex items-center justify-between">
				<span>Очікуваний виторг складу</span>
				<Icon name="wallet" class="w-4 h-4 text-blue-600" />
			</div>
			<div class="text-2xl font-extrabold text-blue-700 mt-1.5">
				{formatUAH(kpis.expectedRevenue)}
			</div>
			<div class="text-[11px] text-slate-500 mt-1">За поточними цінами зі знижками</div>
		</div>

		{#if canViewCosts}
			<div
				class="bg-white rounded-2xl border border-emerald-200 p-4 shadow-sm bg-gradient-to-br from-white to-emerald-50/50"
			>
				<div class="text-xs font-semibold text-emerald-800 flex items-center justify-between">
					<span>Очікуваний чистий прибуток</span>
					<Icon name="trending-up" class="w-4 h-4 text-emerald-600" />
				</div>
				<div
					class="text-2xl font-extrabold {kpis.expectedNetProfit >= 0
						? 'text-emerald-600'
						: 'text-rose-600'} mt-1.5"
				>
					{kpis.expectedNetProfit >= 0 ? '+' : ''}{formatUAH(kpis.expectedNetProfit)}
				</div>
				<div class="text-[11px] text-emerald-700 font-medium mt-1">
					Середня рентабельність: {kpis.roi}%
				</div>
			</div>
		{/if}
	</div>

	<!-- БЛОК EXCEL -->
	<div
		class="bg-slate-900 text-white rounded-2xl p-4 sm:p-5 shadow-md border border-slate-800 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
	>
		<div class="flex items-start gap-3">
			<div
				class="w-10 h-10 rounded-xl bg-emerald-500/20 border border-emerald-500/30 text-emerald-400 flex items-center justify-center shrink-0"
			>
				<Icon name="file-spreadsheet" class="w-5 h-5" />
			</div>
			<div>
				<h3 class="font-bold text-sm text-white">
					Імпорт та Експорт бази товарів у Excel (.xlsx)
				</h3>
				<p class="text-xs text-slate-400 mt-0.5">
					Експортуйте всю базу або відфільтровану/обрану частину разом із полями закупки, доставки
					й ремонту, або завантажуйте накладні з Excel.
				</p>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<button
				type="button"
				onclick={exportAllExcel}
				class="px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold transition flex items-center gap-1.5"
			>
				<span>📥 Експорт всієї бази в Excel (.xlsx)</span>
				<span class="px-1.5 py-0.5 rounded bg-black/25 text-[10px]">{products.length}</span>
			</button>

			<button
				type="button"
				onclick={exportPartialExcel}
				class="px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-xs font-bold transition flex items-center gap-1.5"
			>
				<span>📤 Експорт частини бази ({partialExportLabel})</span>
			</button>

			<button
				type="button"
				onclick={() => {
					downloadExcelTemplate();
					showToast('Шаблон Excel завантажено!');
				}}
				class="px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-slate-200 text-xs font-semibold transition"
			>
				📄 Шаблон Excel
			</button>

			<button
				type="button"
				onclick={() => excelFileInput?.click()}
				class="px-3.5 py-2 rounded-xl bg-amber-500 hover:bg-amber-400 text-slate-950 text-xs font-extrabold transition"
			>
				📂 Імпорт з Excel (.xlsx / .csv)
			</button>
			<input
				bind:this={excelFileInput}
				type="file"
				accept=".xlsx,.xls,.csv"
				onchange={handleExcelFileChange}
				class="hidden"
			/>
		</div>
	</div>

	<!-- ПАНЕЛЬ ФІЛЬТРІВ ТА ГРУПОВИХ ЗНИЖОК -->
	<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm space-y-3.5">
		<div class="grid sm:grid-cols-2 lg:grid-cols-5 gap-3">
			<div class="relative lg:col-span-2">
				<span class="text-slate-400 absolute left-3 top-2.5">
					<Icon name="search" class="w-4 h-4" />
				</span>
				<input
					type="text"
					bind:value={search}
					placeholder="Пошук за Артикулом (SKU), Штрих-кодом, QR-кодом, назвою..."
					class="w-full pl-9 pr-3 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
				/>
			</div>

			<select
				value={categoryId}
				onchange={(e) => {
					categoryId = e.currentTarget.value;
					subcategory = 'all';
				}}
				class="px-3 py-2 rounded-xl border border-slate-300 text-xs font-semibold bg-white focus:outline-none focus:border-emerald-500"
			>
				<option value="all">Усі категорії</option>
				{#each categories as c (c.id)}
					<option value={c.id}>{c.name}</option>
				{/each}
			</select>

			<select
				bind:value={subcategory}
				disabled={categoryId === 'all'}
				class="px-3 py-2 rounded-xl border border-slate-300 text-xs font-semibold bg-white focus:outline-none focus:border-emerald-500 disabled:opacity-50"
			>
				<option value="all">Усі підкатегорії</option>
				{#each subcatOptions as sub}
					<option value={sub}>{sub}</option>
				{/each}
			</select>

			<div class="grid grid-cols-2 gap-2">
				<select
					bind:value={condition}
					class="px-2.5 py-2 rounded-xl border border-slate-300 text-xs font-semibold bg-white focus:outline-none focus:border-emerald-500"
				>
					<option value="all">Стан: Усі</option>
					<option value="Вживаний">Вживані</option>
					<option value="Новий">Нові</option>
				</select>

				<select
					bind:value={stockStatus}
					class="px-2.5 py-2 rounded-xl border border-slate-300 text-xs font-semibold bg-white focus:outline-none focus:border-emerald-500"
				>
					<option value="all">Склад: Усі</option>
					<option value="instock">В наявності</option>
					<option value="outofstock">Немає (0)</option>
				</select>
			</div>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-100 text-xs">
			<div class="flex flex-wrap items-center gap-3">
				<label class="inline-flex items-center gap-2 font-bold text-slate-700 cursor-pointer">
					<input
						type="checkbox"
						checked={allFilteredSelected}
						onchange={(e) => toggleSelectAllFiltered(e.currentTarget.checked)}
						class="w-4 h-4 rounded accent-emerald-600"
					/>
					<span>Обрати всі відфільтровані ({filtered.length})</span>
				</label>
				{#if selectedIds.length > 0}
					<span class="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-900 font-extrabold">
						Вибрано галочками: {selectedIds.length} поз.
					</span>
					<button
						type="button"
						onclick={() => (selectedIds = [])}
						class="text-slate-500 hover:text-slate-800 underline"
					>
						Зняти вибір
					</button>
				{:else}
					<span class="text-slate-400"
						>Поставте галочки для групової знижки або часткового експорту</span
					>
				{/if}
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<span class="font-bold text-slate-700">🏷️ Групова знижка для обраних:</span>
				<input
					type="number"
					min="0"
					max="90"
					bind:value={bulkDiscountVal}
					placeholder="%"
					class="w-16 px-2.5 py-1.5 rounded-lg border border-slate-300 text-center font-bold text-xs"
				/>
				<button
					type="button"
					onclick={() => handleBulkDiscount(null)}
					class="px-3 py-1.5 rounded-lg bg-rose-600 hover:bg-rose-500 text-white font-bold transition"
				>
					Застосувати %
				</button>
				<button
					type="button"
					onclick={() => handleBulkDiscount(0)}
					class="px-3 py-1.5 rounded-lg bg-slate-200 hover:bg-slate-300 text-slate-800 font-semibold transition"
				>
					Скинути (0%)
				</button>
			</div>
		</div>
	</div>

	<!-- ТАБЛИЦЯ БАЗИ ТОВАРІВ -->
	<div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
		<div class="overflow-x-auto">
			<table class="w-full text-left border-collapse text-xs">
				<thead>
					<tr class="bg-slate-900 text-slate-200 uppercase text-[10px] tracking-wider">
						<th class="py-3.5 px-3 w-9 text-center">✓</th>
						<th class="py-3.5 px-3">Фото</th>
						<th class="py-3.5 px-3">SKU / Коди / Назва / Категорія</th>
						<th class="py-3.5 px-3 text-center">Залишок</th>
						{#if canViewCosts}
							<th class="py-3.5 px-3 bg-amber-950/40 text-amber-200"
								>🔒 Собівартість (Тільки Адмін)</th
							>
						{/if}
						<th class="py-3.5 px-3">Ціна вітрини & Опт B2B</th>
						{#if canViewCosts}
							<th class="py-3.5 px-3">Чистий прибуток (1 шт.)</th>
						{/if}
						<th class="py-3.5 px-3 text-right">Дії</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-200">
					{#if filtered.length === 0}
						<tr>
							<td colspan={canViewCosts ? 8 : 6} class="py-10 text-center text-slate-500">
								За вказаними фільтрами товарів не знайдено.
							</td>
						</tr>
					{:else}
						{#each filtered as p (p.id)}
							{@const catObj = categories.find((c) => c.id === p.categoryId)}
							{@const fallbackImg = createFallbackSvg(p.sku)}
							{@const imgUrl = Array.isArray(p.images) && p.images[0] ? p.images[0] : fallbackImg}
							{@const purchase = Number(p.purchasePrice) || 0}
							{@const shipping = Number(p.shippingCost) || 0}
							{@const repair = Number(p.repairCost) || 0}
							{@const fullUnitCost = purchase + shipping + repair}
							{@const pricing = calculateProductPricing(p, 1, [])}
							{@const netProfitUnit = pricing.retailDiscountedUnit - fullUnitCost}
							{@const marginPct =
								fullUnitCost > 0 ? Math.round((netProfitUnit / fullUnitCost) * 100) : 100}
							{@const isSelected = selectedIds.includes(p.id)}

							<tr class="hover:bg-slate-50/90 transition {isSelected ? 'bg-emerald-50/40' : ''}">
								<td class="py-3 px-3 text-center align-middle">
									<input
										type="checkbox"
										checked={isSelected}
										onchange={(e) => toggleSingle(p.id, e.currentTarget.checked)}
										class="w-4 h-4 rounded accent-emerald-600 cursor-pointer"
									/>
								</td>
								<td class="py-3 px-3 align-middle">
									<img
										src={imgUrl}
										alt=""
										onerror={(e) => {
											e.currentTarget.src = fallbackImg;
										}}
										class="w-14 h-11 rounded-lg object-cover border border-slate-200 bg-slate-100"
									/>
								</td>
								<td class="py-3 px-3 align-middle max-w-xs">
									<div class="flex flex-wrap items-center gap-1.5 mb-0.5">
										<span
											class="font-mono font-extrabold text-[11px] px-1.5 py-0.5 rounded bg-slate-100 text-slate-800 border border-slate-200"
											>{p.sku}</span
										>
										<span
											class="px-1.5 py-0.5 rounded text-[10px] font-bold {p.condition === 'Новий'
												? 'bg-blue-100 text-blue-800'
												: 'bg-slate-800 text-emerald-300'}">{p.condition}</span
										>
										{#if p.barcode}
											<span
												class="font-mono px-1.5 py-0.5 rounded bg-blue-50 text-blue-900 border border-blue-200 text-[10px] font-bold"
												title="Штрих-код"
												>Штрих: {p.barcode}</span
											>
										{/if}
										{#if p.qrCode}
											<span
												class="font-mono px-1.5 py-0.5 rounded bg-purple-50 text-purple-900 border border-purple-200 text-[10px] font-bold"
												title="QR-код"
												>QR: {p.qrCode}</span
											>
										{/if}
									</div>
									<div class="font-bold text-slate-900 leading-snug line-clamp-2">{p.name}</div>
									<div class="text-[11px] text-slate-500 mt-0.5">
										{catObj ? catObj.name : 'Без категорії'} → {p.subcategory || '—'}
									</div>
								</td>
								<td class="py-3 px-3 text-center align-middle">
									<span
										class="inline-flex items-center px-2.5 py-1 rounded-lg font-extrabold text-xs {Number(
											p.stock
										) > 3
											? 'bg-emerald-100 text-emerald-800'
											: Number(p.stock) > 0
												? 'bg-amber-100 text-amber-800'
												: 'bg-rose-100 text-rose-800'}"
									>
										{Number(p.stock) || 0} шт.
									</span>
								</td>
								{#if canViewCosts}
									<td class="py-3 px-3 align-middle bg-amber-50/50">
										<div class="font-extrabold text-slate-900 text-xs">{formatUAH(fullUnitCost)}</div>
										<div class="text-[10px] text-slate-600 leading-tight mt-0.5 space-y-0.5">
											<div>Закупка: <strong>{formatUAH(purchase)}</strong></div>
											<div>
												Доставка: <strong>{formatUAH(shipping)}</strong> | Ремонт:
												<strong>{formatUAH(repair)}</strong>
											</div>
											{#if p.expenseNote}
												<div
													class="text-amber-800 italic truncate max-w-[190px]"
													title={p.expenseNote}
												>
													«{p.expenseNote}»
												</div>
											{/if}
										</div>
									</td>
								{/if}
								<td class="py-3 px-3 align-middle whitespace-nowrap">
									{#if pricing.discountPct > 0}
										<div class="flex items-center gap-1.5">
											<span class="text-[11px] text-slate-400 line-through"
												>{formatUAH(pricing.baseRawPrice)}</span
											>
											<span
												class="px-1.5 py-0.5 rounded bg-rose-600 text-white text-[10px] font-extrabold"
												>-{pricing.discountPct}%</span
											>
										</div>
									{/if}
									<div class="font-extrabold text-sm text-slate-900">
										{formatUAH(pricing.retailDiscountedUnit)}
									</div>
									<div class="text-[10px] text-blue-700 font-semibold mt-0.5">
										Опт B2B (5+): {formatUAH(pricing.tier5Unit)}
									</div>
								</td>
								{#if canViewCosts}
									<td class="py-3 px-3 align-middle whitespace-nowrap">
										<div
											class="inline-flex flex-col px-2.5 py-1.5 rounded-xl border {netProfitUnit >= 0
												? 'bg-emerald-50 border-emerald-200 text-emerald-800'
												: 'bg-rose-50 border-rose-200 text-rose-800'}"
										>
											<span class="font-extrabold text-xs"
												>{netProfitUnit >= 0 ? '+' : ''}{formatUAH(netProfitUnit)}</span
											>
											<span class="text-[10px] font-semibold">Маржа: {marginPct}%</span>
										</div>
									</td>
								{/if}
								<td class="py-3 px-3 align-middle text-right whitespace-nowrap">
									<div class="inline-flex items-center gap-1">
										<button
											type="button"
											onclick={() => {
												initialCodes = null;
												editingProduct = p;
												formModalOpen = true;
											}}
											class="px-2.5 py-1.5 rounded-lg bg-slate-900 hover:bg-emerald-600 text-white font-bold text-[11px] transition"
										>
											✏️ Редагувати
										</button>
										<button
											type="button"
											onclick={() => onOpenQuickDiscount?.(p)}
											class="px-2 py-1.5 rounded-lg bg-amber-100 hover:bg-amber-200 text-amber-900 font-bold text-[11px] transition"
											title="Швидка знижка %"
										>
											🏷️ %
										</button>
										<button
											type="button"
											onclick={() => (deleteConfirmProduct = p)}
											class="px-2 py-1.5 rounded-lg bg-rose-50 hover:bg-rose-600 text-rose-600 hover:text-white font-bold text-[11px] transition"
											title="Видалити товар"
										>
											🗑️
										</button>
									</div>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
	</div>
</div>

<ProductFormModal
	open={formModalOpen}
	{editingProduct}
	{initialCodes}
	{canViewCosts}
	{categories}
	{products}
	onClose={() => {
		formModalOpen = false;
		initialCodes = null;
	}}
	onSaved={onRefresh}
	onSwitchProduct={(dup) => {
		initialCodes = null;
		editingProduct = dup;
	}}
/>

<BarcodeScannerModal
	open={scannerModalOpen}
	mode="warehouse"
	onClose={() => (scannerModalOpen = false)}
	onCreateProductWithCode={(codes) => {
		editingProduct = null;
		initialCodes = codes;
		formModalOpen = true;
	}}
	onEditProduct={(prod) => {
		initialCodes = null;
		editingProduct = prod;
		formModalOpen = true;
	}}
	onFilterByCode={(code) => {
		search = code;
	}}
	onStockChanged={onRefresh}
/>

<ExcelImportModal
	report={pendingExcelReport}
	loading={importingExcel}
	onClose={() => (pendingExcelReport = null)}
	onFinalize={finalizeExcelImport}
/>

{#if deleteConfirmProduct}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteConfirmProduct = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3">
			<h4 class="font-extrabold text-sm text-rose-600">🗑️ Видалити товар із бази?</h4>
			<p class="text-xs text-slate-700">
				Ви дійсно бажаєте видалити <strong>{deleteConfirmProduct.name}</strong> (SKU:
				<span class="font-mono">{deleteConfirmProduct.sku}</span>)?
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteConfirmProduct = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 text-xs font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDeleteProduct}
					class="px-4 py-2 rounded-xl bg-rose-600 text-xs font-bold text-white"
				>
					Видалити назавжди
				</button>
			</div>
		</div>
	</div>
{/if}
