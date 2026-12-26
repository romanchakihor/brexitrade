<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { exportAnalyticsReportToExcel } from '$lib/excel.js';
	import { showToast } from '$lib/stores/toast.js';
	import { createFallbackSvg, formatUAH, toLocalYmdString } from '$lib/utils.js';

	let { products = [], orders = [], onOpenQuickDiscount, onOpenQuickCosts } = $props();

	const initFrom = new Date();
	initFrom.setDate(initFrom.getDate() - 30);

	let period = $state('month');
	let dateFrom = $state(toLocalYmdString(initFrom));
	let dateTo = $state(toLocalYmdString(new Date()));
	let statusScope = $state('active');
	let productSearch = $state('');
	let productSort = $state('sold_desc');

	let report = $state(null);
	let loading = $state(false);

	async function loadReport() {
		loading = true;
		try {
			report = await api.getAnalytics({ period, dateFrom, dateTo, statusScope });
		} catch (err) {
			showToast(err.message || 'Не вдалося завантажити аналітику', 'error');
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		// Re-fetch when filter params or underlying data change
		void period;
		void dateFrom;
		void dateTo;
		void statusScope;
		void products.length;
		void orders.length;
		loadReport();
	});

	function selectPreset(presetId) {
		period = presetId;
		const now = new Date();
		if (presetId === 'today') {
			dateFrom = toLocalYmdString(now);
			dateTo = toLocalYmdString(now);
		} else if (presetId === 'week') {
			const d = new Date();
			d.setDate(d.getDate() - 7);
			dateFrom = toLocalYmdString(d);
			dateTo = toLocalYmdString(now);
		} else if (presetId === 'month') {
			const d = new Date();
			d.setDate(d.getDate() - 30);
			dateFrom = toLocalYmdString(d);
			dateTo = toLocalYmdString(now);
		} else if (presetId === 'quarter') {
			const d = new Date();
			d.setDate(d.getDate() - 90);
			dateFrom = toLocalYmdString(d);
			dateTo = toLocalYmdString(now);
		}
	}

	let tableRows = $derived.by(() => {
		if (!report?.allProductsStats) return [];
		let rows = report.allProductsStats.filter((item) => {
			if (!productSearch) return true;
			const q = productSearch.toLowerCase();
			return `${item.sku} ${item.name} ${item.categoryName}`.toLowerCase().includes(q);
		});

		if (productSort === 'sold_desc') {
			rows = [...rows].sort(
				(a, b) => b.soldQty - a.soldQty || b.periodNetProfit - a.periodNetProfit
			);
		} else if (productSort === 'sold_asc') {
			rows = [...rows].sort((a, b) => a.soldQty - b.soldQty || b.stock - a.stock);
		} else if (productSort === 'profit_desc') {
			rows = [...rows].sort((a, b) => b.periodNetProfit - a.periodNetProfit);
		} else if (productSort === 'unit_profit_desc') {
			rows = [...rows].sort((a, b) => b.unitExpectedProfit - a.unitExpectedProfit);
		}
		return rows;
	});

	let topLeader = $derived(report?.mostSoldList?.[0] || null);
	let maxSoldUnits = $derived(topLeader ? Math.max(1, topLeader.soldQty) : 1);
	let maxDailyRev = $derived(
		report?.dailySeries?.length > 0
			? Math.max(1, ...report.dailySeries.map((d) => d.revenue))
			: 1
	);

	function openQuickDiscountById(productId) {
		const p = products.find((x) => x.id === productId);
		if (p) onOpenQuickDiscount?.(p);
	}

	function openQuickCostsById(productId) {
		const p = products.find((x) => x.id === productId);
		if (p) onOpenQuickCosts?.(p);
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				📊 Статистика продажів, Витрат та Реального Прибутку
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Аналіз проданих одиниць за тиждень, місяць чи обраний період, лідери й аутсайдери попиту та
				чистий прибуток по кожній позиції
			</p>
		</div>
		<button
			type="button"
			disabled={!report}
			onclick={() => {
				if (report) {
					exportAnalyticsReportToExcel(report);
					showToast('Фінансовий звіт за період експортовано у Excel (.xlsx)!');
				}
			}}
			class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white text-xs font-extrabold shadow-md shadow-emerald-600/20 transition"
		>
			<span>📥 Експорт фінансового звіту в Excel (.xlsx)</span>
		</button>
	</div>

	<!-- ПАНЕЛЬ ВИБОРУ ПЕРІОДУ -->
	<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm space-y-3.5">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex flex-wrap items-center gap-1.5">
				{#each [{ id: 'today', label: 'Сьогодні' }, { id: 'week', label: 'За тиждень (7 днів)' }, { id: 'month', label: 'За місяць (30 днів)' }, { id: 'quarter', label: 'За 90 днів' }, { id: 'all', label: 'За весь час' }, { id: 'custom', label: '📅 Певний період (Від — До)' }] as p}
					<button
						type="button"
						onclick={() => selectPreset(p.id)}
						class="px-3.5 py-2 rounded-xl text-xs font-extrabold transition border {period === p.id
							? 'bg-slate-900 text-white border-slate-900 shadow-sm'
							: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
					>
						{p.label}
					</button>
				{/each}
			</div>

			<select
				bind:value={statusScope}
				class="px-3 py-2 rounded-xl border border-slate-300 bg-white text-xs font-bold text-slate-700 focus:outline-none focus:border-emerald-500"
			>
				<option value="active">Враховувати: Усі активні замовлення (без Скасованих)</option>
				<option value="shipped_done">Враховувати: Тільки Відправлені та Виконані</option>
				<option value="done_only">Враховувати: Тільки Виконані</option>
			</select>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-3 pt-2.5 border-t border-slate-100 text-xs">
			<div class="flex flex-wrap items-center gap-2">
				<span class="font-bold text-slate-700">Точний інтервал дат:</span>
				<div class="inline-flex items-center gap-1.5">
					<span class="text-slate-500">Від:</span>
					<input
						type="date"
						value={dateFrom}
						onchange={(e) => {
							dateFrom = e.currentTarget.value;
							period = 'custom';
						}}
						class="px-2.5 py-1.5 rounded-lg border border-slate-300 font-semibold text-xs"
					/>
				</div>
				<div class="inline-flex items-center gap-1.5">
					<span class="text-slate-500">До:</span>
					<input
						type="date"
						value={dateTo}
						onchange={(e) => {
							dateTo = e.currentTarget.value;
							period = 'custom';
						}}
						class="px-2.5 py-1.5 rounded-lg border border-slate-300 font-semibold text-xs"
					/>
				</div>
			</div>

			{#if report}
				<div class="px-3 py-1.5 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-900 font-bold">
					Активний звіт: {report.bounds?.label}
				</div>
			{/if}
		</div>
	</div>

	{#if report}
		<!-- 4 ГОЛОВНІ ФІНАНСОВІ KPI -->
		<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
				<div class="text-xs font-semibold text-slate-500 flex items-center justify-between">
					<span>Продано товару за період</span>
					<Icon name="package-check" class="w-4 h-4 text-slate-800" />
				</div>
				<div class="text-2xl font-extrabold text-slate-900 mt-1.5">
					{report.totalUnitsSold} шт.
				</div>
				<div class="text-[11px] text-slate-500 mt-1">
					Оформлено замовлень: <strong class="text-slate-800">{report.ordersCount}</strong>
				</div>
			</div>

			<div class="bg-white rounded-2xl border border-blue-200 p-4 shadow-sm bg-blue-50/30">
				<div class="text-xs font-semibold text-blue-900 flex items-center justify-between">
					<span>Загальний виторг (Оборот)</span>
					<Icon name="wallet" class="w-4 h-4 text-blue-600" />
				</div>
				<div class="text-2xl font-extrabold text-blue-700 mt-1.5">
					{formatUAH(report.totalRevenue)}
				</div>
				<div class="text-[11px] text-slate-600 mt-1">
					Середній чек замовлення: <strong class="text-slate-900"
						>{formatUAH(report.avgOrderCheck)}</strong
					>
				</div>
			</div>

			<div class="bg-white rounded-2xl border border-amber-200 p-4 shadow-sm bg-amber-50/40">
				<div class="text-xs font-semibold text-amber-950 flex items-center justify-between">
					<span>🔒 Витрати по проданих товарах</span>
					<Icon name="receipt" class="w-4 h-4 text-amber-700" />
				</div>
				<div class="text-2xl font-extrabold text-slate-900 mt-1.5">
					{formatUAH(report.totalExpenses)}
				</div>
				<div class="text-[10px] text-amber-900 font-semibold mt-1 leading-snug">
					Закупка: {formatUAH(report.totalPurchaseExpense)} • Дост.: {formatUAH(
						report.totalShippingExpense
					)} • Ремонт/Апгр.: {formatUAH(
						(report.totalRepairExpense || 0) + (report.totalUpgradesExpense || 0)
					)}
				</div>
			</div>

			<div
				class="bg-white rounded-2xl border-2 border-emerald-400/70 p-4 shadow-sm bg-gradient-to-br from-white to-emerald-50"
			>
				<div class="text-xs font-extrabold text-emerald-900 flex items-center justify-between">
					<span>🔒 Реальний чистий прибуток</span>
					<Icon name="trending-up" class="w-4 h-4 text-emerald-600" />
				</div>
				<div
					class="text-2xl font-extrabold {report.totalNetProfit >= 0
						? 'text-emerald-600'
						: 'text-rose-600'} mt-1.5"
				>
					{report.totalNetProfit >= 0 ? '+' : ''}{formatUAH(report.totalNetProfit)}
				</div>
				<div class="text-[11px] text-emerald-800 font-bold mt-1">
					Маржа з виторгу: {report.profitMarginPct}% • Націнка ROI: {report.roiPct}%
				</div>
			</div>
		</div>

		<!-- ГРАФІК ДИНАМІКИ ПРОДАЖІВ -->
		<div class="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div>
					<h3 class="font-extrabold text-sm text-slate-900">
						📈 Динаміка виторгу та реального чистого прибутку за період
					</h3>
					<p class="text-[11px] text-slate-500">
						Кожен стовпчик показує денний оборот, собівартість і чистий заробіток магазину
					</p>
				</div>
				<div class="flex items-center gap-4 text-xs font-bold">
					<span class="inline-flex items-center gap-1.5"
						><span class="w-3 h-3 rounded bg-blue-500"></span> Виторг</span
					>
					<span class="inline-flex items-center gap-1.5"
						><span class="w-3 h-3 rounded bg-emerald-500"></span> Чистий прибуток</span
					>
				</div>
			</div>

			{#if !report.dailySeries || report.dailySeries.length === 0}
				<div class="py-8 text-center text-xs text-slate-400 italic">
					За обраний інтервал дат продажів не зафіксовано. Спробуйте обрати «За тиждень», «За місяць»
					або «За весь час».
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each report.dailySeries as day (day.dayKey)}
						{@const revWidth = Math.max(4, Math.round((day.revenue / maxDailyRev) * 100))}
						{@const profWidth =
							day.profit > 0 ? Math.max(3, Math.round((day.profit / maxDailyRev) * 100)) : 0}
						<div class="grid grid-cols-12 gap-3 items-center text-xs">
							<div class="col-span-3 sm:col-span-2 font-mono font-bold text-slate-700">
								{day.dayLabel}
								<span class="text-[10px] font-sans text-slate-400 block"
									>{day.units} шт. ({day.ordersCount} зам.)</span
								>
							</div>
							<div class="col-span-6 sm:col-span-7 space-y-1">
								<div class="w-full bg-slate-100 rounded-full h-2.5 overflow-hidden">
									<div style="width:{revWidth}%;" class="bg-blue-500 h-full rounded-full"></div>
								</div>
								<div class="w-full bg-slate-100 rounded-full h-2.5 overflow-hidden">
									<div style="width:{profWidth}%;" class="bg-emerald-500 h-full rounded-full"></div>
								</div>
							</div>
							<div class="col-span-3 text-right whitespace-nowrap">
								<div class="font-bold text-slate-900">{formatUAH(day.revenue)}</div>
								<div class="text-[11px] font-extrabold text-emerald-600">
									+{formatUAH(day.profit)}
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<!-- ПОРІВНЯННЯ: НАЙБІЛЬШЕ ТА НАЙМЕНШЕ -->
		<div class="grid lg:grid-cols-2 gap-6">
			<div class="bg-white rounded-2xl border-2 border-emerald-500/40 p-5 shadow-sm space-y-4">
				<div class="flex items-center justify-between border-b border-slate-100 pb-3">
					<div>
						<h3 class="font-extrabold text-sm sm:text-base text-slate-900">
							🏆 Продано найбільше (Лідери попиту)
						</h3>
						<p class="text-[11px] text-slate-500">
							Топ товарів за кількістю проданих одиниць у вибраному періоді
						</p>
					</div>
					<span class="px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-900 text-[11px] font-extrabold"
						>ТОП ХІТИ</span
					>
				</div>

				{#if !report.mostSoldList || report.mostSoldList.length === 0}
					<div class="py-8 text-center text-xs text-slate-400">
						За цей період ще немає проданих позицій.
					</div>
				{:else}
					{#if topLeader}
						{@const topFb = createFallbackSvg(topLeader.sku)}
						<div
							class="p-3.5 rounded-2xl bg-emerald-50/80 border border-emerald-300 flex items-center gap-3.5"
						>
							<img
								src={topLeader.image || topFb}
								alt=""
								onerror={(e) => {
									e.currentTarget.src = topFb;
								}}
								class="w-16 h-14 rounded-xl object-cover border border-emerald-300 shrink-0 bg-white"
							/>
							<div class="flex-1 min-w-0">
								<div class="flex items-center gap-1.5">
									<span
										class="px-2 py-0.5 rounded bg-emerald-600 text-white text-[10px] font-extrabold"
										>№1 ЛІДЕР ПРОДАЖІВ</span
									>
									<span class="font-mono text-[11px] font-bold text-slate-600"
										>{topLeader.sku}</span
									>
								</div>
								<div class="font-extrabold text-xs sm:text-sm text-slate-900 truncate mt-0.5">
									{topLeader.name}
								</div>
								<div class="text-[11px] text-emerald-900 font-bold mt-0.5">
									Продано: <strong>{topLeader.soldQty} шт.</strong> • Виторг: {formatUAH(
										topLeader.periodRevenue
									)} • Прибуток:
									<strong class="text-emerald-700"
										>+{formatUAH(topLeader.periodNetProfit)}</strong
									>
								</div>
							</div>
						</div>
					{/if}

					<div class="space-y-2.5">
						{#each report.mostSoldList.slice(0, 5) as item, idx}
							{@const barW = Math.max(8, Math.round((item.soldQty / maxSoldUnits) * 100))}
							{@const sharePct =
								report.totalUnitsSold > 0
									? Math.round((item.soldQty / report.totalUnitsSold) * 100)
									: 0}
							<div class="p-2.5 rounded-xl bg-slate-50 border border-slate-200/80 space-y-1.5 text-xs">
								<div class="flex items-center justify-between gap-2">
									<div class="truncate font-bold text-slate-800">
										<span class="text-emerald-600 font-extrabold mr-1">#{idx + 1}</span>
										<span class="font-mono text-[11px] text-slate-500 mr-1">[{item.sku}]</span>
										{item.name}
									</div>
									<span class="shrink-0 font-extrabold text-slate-900"
										>{item.soldQty} шт.
										<span class="text-[10px] text-slate-400">({sharePct}%)</span></span
									>
								</div>
								<div class="flex items-center gap-3">
									<div class="flex-1 bg-slate-200 rounded-full h-2 overflow-hidden">
										<div style="width:{barW}%;" class="bg-emerald-500 h-full rounded-full"></div>
									</div>
									<span class="text-[11px] font-extrabold text-emerald-700 shrink-0"
										>+{formatUAH(item.periodNetProfit)}</span
									>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<div class="bg-white rounded-2xl border-2 border-amber-400/50 p-5 shadow-sm space-y-4">
				<div class="flex items-center justify-between border-b border-slate-100 pb-3">
					<div>
						<h3 class="font-extrabold text-sm sm:text-base text-slate-900">
							📉 Продано найменше (Потребують уваги / Акції)
						</h3>
						<p class="text-[11px] text-slate-500">
							Позиції з найменшою кількістю продажів (включно з 0 шт.) за обраний період
						</p>
					</div>
					<span class="px-2.5 py-1 rounded-lg bg-amber-100 text-amber-900 text-[11px] font-extrabold"
						>АНАЛІЗ СКЛАДУ</span
					>
				</div>

				<div class="space-y-2.5">
					{#each (report.leastSoldList || []).slice(0, 6) as item}
						{@const frozenCapital = item.unitFullBaseCost * item.stock}
						<div
							class="p-3 rounded-xl border {item.soldQty === 0
								? 'bg-rose-50/40 border-rose-200'
								: 'bg-slate-50 border-slate-200'} flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 text-xs"
						>
							<div class="min-w-0">
								<div class="flex items-center gap-1.5">
									<span
										class="px-2 py-0.5 rounded font-extrabold text-[10px] {item.soldQty === 0
											? 'bg-rose-600 text-white'
											: 'bg-amber-200 text-amber-950'}"
									>
										Продано: {item.soldQty} шт.
									</span>
									<span class="font-mono font-bold text-[11px] text-slate-500">{item.sku}</span>
									<span class="text-[11px] text-slate-500"
										>• Залишок: <strong>{item.stock} шт.</strong></span
									>
								</div>
								<div class="font-bold text-slate-900 truncate mt-1">{item.name}</div>
								<div class="text-[11px] text-slate-500">
									Собівартість 1 шт.: <strong>{formatUAH(item.unitFullBaseCost)}</strong> • Заморожено
									у складі: <strong>{formatUAH(frozenCapital)}</strong>
								</div>
							</div>

							{#if item.productId}
								<div class="flex items-center gap-1.5 shrink-0">
									<button
										type="button"
										onclick={() => openQuickDiscountById(item.productId)}
										class="px-2.5 py-1.5 rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 font-extrabold text-[11px] transition"
										title="Зробити акційну знижку для стимулювання продажів"
									>
										🏷️ Знижка %
									</button>
									<button
										type="button"
										onclick={() => openQuickCostsById(item.productId)}
										class="px-2.5 py-1.5 rounded-lg bg-slate-900 hover:bg-slate-700 text-white font-bold text-[11px] transition"
									>
										✏️ Витрати
									</button>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- ДЕТАЛЬНА ТАБЛИЦЯ ПО КОЖНІЙ ПОЗИЦІЇ -->
		<div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
			<div
				class="p-4 sm:p-5 border-b border-slate-200 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
			>
				<div>
					<h3 class="font-extrabold text-sm sm:text-base text-slate-900">
						🔒 Фінансова таблиця витрат та реального прибутку по кожній позиції товару
					</h3>
					<p class="text-xs text-slate-500 mt-0.5">
						Поля закупки, доставки та ремонту бачить тільки адміністратор. Натисніть «✏️ Витрати»,
						щоб миттєво змінити собівартість будь-якої позиції.
					</p>
				</div>

				<div class="flex flex-wrap items-center gap-2.5">
					<input
						type="text"
						bind:value={productSearch}
						placeholder="Фільтр за SKU або назвою..."
						class="px-3 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
					/>
					<select
						bind:value={productSort}
						class="px-3 py-2 rounded-xl border border-slate-300 bg-white text-xs font-bold text-slate-700 focus:outline-none focus:border-emerald-500"
					>
						<option value="sold_desc">Сортувати: Продано найбільше ↓</option>
						<option value="sold_asc">Сортувати: Продано найменше ↑</option>
						<option value="profit_desc">Сортувати: Найбільший прибуток за період ↓</option>
						<option value="unit_profit_desc">Сортувати: Прибуток на 1 одиниці ↓</option>
					</select>
				</div>
			</div>

			<div class="overflow-x-auto">
				<table class="w-full text-left border-collapse text-xs">
					<thead>
						<tr class="bg-slate-900 text-slate-200 uppercase text-[10px] tracking-wider">
							<th class="py-3.5 px-3">SKU / Позиція товару</th>
							<th class="py-3.5 px-3 bg-amber-950/40 text-amber-200 text-right"
								>🔒 Закупка (1 шт.)</th
							>
							<th class="py-3.5 px-3 bg-amber-950/40 text-amber-200 text-right"
								>🔒 Доставка (1 шт.)</th
							>
							<th class="py-3.5 px-3 bg-amber-950/40 text-amber-200 text-right"
								>🔒 Інші витрати / Ремонт</th
							>
							<th class="py-3.5 px-3 text-right">Ціна вітрини / Маржа 1 шт.</th>
							<th class="py-3.5 px-3 text-center">Продано за період</th>
							<th class="py-3.5 px-3 text-right">Виторг за період</th>
							<th class="py-3.5 px-3 text-right">Витрати за період</th>
							<th class="py-3.5 px-3 text-right bg-emerald-950/50 text-emerald-200"
								>Реальний прибуток</th
							>
							<th class="py-3.5 px-3 text-right">Витрати</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-200">
						{#each tableRows as row (row.sku)}
							{@const rowMarginPct =
								row.periodRevenue > 0
									? Math.round((row.periodNetProfit / row.periodRevenue) * 100)
									: 0}
							<tr class="hover:bg-slate-50/90 transition">
								<td class="py-3 px-3 max-w-[260px]">
									<div class="flex items-center gap-1.5">
										<span
											class="font-mono font-extrabold text-[11px] px-1.5 py-0.5 rounded bg-slate-100 border border-slate-200 text-slate-800"
											>{row.sku}</span
										>
										<span class="text-[11px] text-slate-500"
											>Склад: <strong>{row.stock} шт.</strong></span
										>
									</div>
									<div class="font-bold text-slate-900 line-clamp-2 mt-0.5">{row.name}</div>
									{#if row.expenseNote}
										<div
											class="text-[10px] text-amber-800 italic truncate"
											title={row.expenseNote}
										>
											Витрати: {row.expenseNote}
										</div>
									{/if}
								</td>
								<td class="py-3 px-3 text-right font-bold text-slate-800 bg-amber-50/40 whitespace-nowrap">
									{formatUAH(row.unitPurchasePrice)}
								</td>
								<td class="py-3 px-3 text-right font-semibold text-slate-700 bg-amber-50/40 whitespace-nowrap">
									{formatUAH(row.unitShippingCost)}
								</td>
								<td class="py-3 px-3 text-right font-semibold text-slate-700 bg-amber-50/40 whitespace-nowrap">
									<div>{formatUAH(row.unitRepairCost)}</div>
									<div class="text-[10px] text-amber-900 font-bold">
										Разом: {formatUAH(row.unitFullBaseCost)}
									</div>
								</td>
								<td class="py-3 px-3 text-right whitespace-nowrap">
									<div class="font-extrabold text-slate-900">
										{formatUAH(row.unitRetailPrice)}
									</div>
									<div
										class="text-[10px] font-bold {row.unitExpectedProfit >= 0
											? 'text-emerald-700'
											: 'text-rose-600'}"
									>
										{row.unitExpectedProfit >= 0 ? '+' : ''}{formatUAH(row.unitExpectedProfit)} / шт.
									</div>
								</td>
								<td class="py-3 px-3 text-center whitespace-nowrap">
									<span
										class="px-2.5 py-1 rounded-lg font-extrabold text-xs {row.soldQty > 0
											? 'bg-blue-100 text-blue-900'
											: 'bg-slate-100 text-slate-400'}"
									>
										{row.soldQty} шт.
									</span>
								</td>
								<td class="py-3 px-3 text-right font-bold text-slate-900 whitespace-nowrap">
									{formatUAH(row.periodRevenue)}
								</td>
								<td class="py-3 px-3 text-right font-semibold text-slate-600 whitespace-nowrap">
									{formatUAH(row.periodTotalExpenses)}
								</td>
								<td class="py-3 px-3 text-right bg-emerald-50/40 whitespace-nowrap">
									<div
										class="font-extrabold text-sm {row.soldQty === 0
											? 'text-slate-400'
											: row.periodNetProfit >= 0
												? 'text-emerald-700'
												: 'text-rose-600'}"
									>
										{row.periodNetProfit > 0 ? '+' : ''}{formatUAH(row.periodNetProfit)}
									</div>
									{#if row.soldQty > 0}
										<div class="text-[10px] font-bold text-emerald-800">
											Маржа: {rowMarginPct}%
										</div>
									{/if}
								</td>
								<td class="py-3 px-3 text-right whitespace-nowrap">
									{#if row.productId && row.inCatalog}
										<button
											type="button"
											onclick={() => openQuickCostsById(row.productId)}
											class="px-2.5 py-1.5 rounded-lg bg-slate-900 hover:bg-emerald-600 text-white font-bold text-[11px] transition"
										>
											✏️ Витрати
										</button>
									{:else}
										—
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
					<tfoot>
						<tr class="bg-slate-900 text-white font-extrabold text-xs">
							<td class="py-3.5 px-3" colspan="5">
								ЗАГАЛОМ ПО МАГАЗИНУ ЗА ОБРАНИЙ ПЕРІОД ({report.bounds?.label}):
							</td>
							<td class="py-3.5 px-3 text-center text-emerald-400 text-sm">
								{report.totalUnitsSold} шт.
							</td>
							<td class="py-3.5 px-3 text-right text-blue-300 text-sm">
								{formatUAH(report.totalRevenue)}
							</td>
							<td class="py-3.5 px-3 text-right text-amber-300 text-sm">
								{formatUAH(report.totalExpenses)}
							</td>
							<td class="py-3.5 px-3 text-right text-emerald-400 text-base">
								+{formatUAH(report.totalNetProfit)}
							</td>
							<td class="py-3.5 px-3"></td>
						</tr>
					</tfoot>
				</table>
			</div>
		</div>
	{:else if loading}
		<div class="bg-white rounded-2xl border border-slate-200 p-10 text-center text-xs text-slate-500">
			Завантаження фінансового звіту...
		</div>
	{/if}
</div>
