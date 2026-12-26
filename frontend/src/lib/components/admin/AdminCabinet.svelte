<script>
	import Icon from '../Icon.svelte';
	import ProductsTab from './ProductsTab.svelte';
	import CategoriesTab from './CategoriesTab.svelte';
	import OrdersTab from './OrdersTab.svelte';
	import CrmTab from './CrmTab.svelte';
	import DesignTab from './DesignTab.svelte';
	import AnalyticsTab from './AnalyticsTab.svelte';
	import BackupRestoreModal from './BackupRestoreModal.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import {
		DEFAULT_SITE_DESIGN,
		calculateProductPricing,
		formatUAH,
		getProductFullUnitCost,
		matchBuyerIdentity
	} from '$lib/utils.js';

	let { onExitAdmin, onStorefrontSync } = $props();

	let activeTab = $state('orders');
	let loading = $state(true);

	let siteDesign = $state({ ...DEFAULT_SITE_DESIGN });
	let categories = $state([]);
	let products = $state([]);
	let orders = $state([]);
	let customers = $state([]);
	let highlightCustomerId = $state(null);

	// Shared quick dialogs used across ProductsTab and AnalyticsTab
	let quickDiscountProd = $state(null);
	let quickDiscountVal = $state(0);

	let quickCostsProd = $state(null);
	let quickCostPurchase = $state(0);
	let quickCostShipping = $state(0);
	let quickCostRepair = $state(0);
	let quickCostNote = $state('');
	let backupModalOpen = $state(false);

	let newOrdersCount = $derived(
		orders.filter(
			(o) => o.status === 'Нове' || o.status === 'Нове замовлення' || o.status === 'В обробці'
		).length
	);

	async function loadBootstrap() {
		try {
			const data = await api.getAdminBootstrap();
			siteDesign = data.siteDesign || { ...DEFAULT_SITE_DESIGN };
			categories = data.categories || [];
			products = data.products || [];
			orders = data.orders || [];
			customers = data.customers || [];
			await onStorefrontSync?.();
		} catch (err) {
			showToast(err.message || 'Помилка завантаження даних адміністратора', 'error');
			if (err.status === 401) {
				onExitAdmin?.(true);
			}
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		loadBootstrap();
	});

	function openQuickDiscount(prod) {
		quickDiscountProd = prod;
		quickDiscountVal = Number(prod.discountPercent) || 0;
	}

	async function saveQuickDiscount(e) {
		e.preventDefault();
		if (!quickDiscountProd) return;
		const pct = Math.min(90, Math.max(0, Math.round(Number(quickDiscountVal) || 0)));
		try {
			await api.updateQuickDiscount(quickDiscountProd.id, pct);
			showToast(`Знижку для ${quickDiscountProd.sku} оновлено (${pct}%)`);
			quickDiscountProd = null;
			await loadBootstrap();
		} catch (err) {
			showToast(err.message || 'Помилка збереження знижки', 'error');
		}
	}

	function openQuickCosts(prod) {
		quickCostsProd = prod;
		quickCostPurchase = Number(prod.purchasePrice) || 0;
		quickCostShipping = Number(prod.shippingCost) || 0;
		quickCostRepair = Number(prod.repairCost) || 0;
		quickCostNote = prod.expenseNote || '';
	}

	async function saveQuickCosts(e) {
		e.preventDefault();
		if (!quickCostsProd) return;
		try {
			await api.updateQuickCosts(quickCostsProd.id, {
				purchasePrice: Math.max(0, Number(quickCostPurchase) || 0),
				shippingCost: Math.max(0, Number(quickCostShipping) || 0),
				repairCost: Math.max(0, Number(quickCostRepair) || 0),
				expenseNote: quickCostNote.trim()
			});
			showToast(`Витрати та реальний прибуток для ${quickCostsProd.sku} перераховано!`);
			quickCostsProd = null;
			await loadBootstrap();
		} catch (err) {
			showToast(err.message || 'Помилка збереження витрат', 'error');
		}
	}

	function handleOpenCustomerInCrm(ord) {
		const matched = customers.find(
			(c) => matchBuyerIdentity(c.phone, c.fullName, ord.customerPhone, ord.customerName).matched
		);
		highlightCustomerId = matched ? matched.id : null;
		activeTab = 'crm';
	}

	async function handleQuickBackupDownload() {
		try {
			const res = await api.exportDatabaseBackup();
			showToast(`Резервну копію бази збережено у файл ${res.fileName}!`);
		} catch (err) {
			showToast(err.message || 'Помилка створення резервної копії', 'error');
		}
	}
</script>

<div id="adminCabinetView" class="min-h-screen bg-slate-100 flex flex-col">
	<header class="bg-slate-900 text-white border-b border-slate-800 sticky top-0 z-40 shadow-md">
		<div
			class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5 flex flex-wrap items-center justify-between gap-4"
		>
			<div class="flex items-center gap-3">
				<div
					class="w-9 h-9 rounded-xl bg-emerald-500 text-slate-950 font-extrabold flex items-center justify-center text-sm"
				>
					BT
				</div>
				<div>
					<div class="flex items-center gap-2">
						<span class="font-bold text-base">Кабінет Адміністратора</span>
						<span
							class="px-2 py-0.5 rounded-md bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 text-[11px] font-semibold"
							>ERP / CRM</span
						>
					</div>
					<p class="text-xs text-slate-400">
						БРЕКЗІТ ТРЕЙД — Управління базою товарів, фінансами та клієнтами
					</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				<button
					type="button"
					onclick={() => (backupModalOpen = true)}
					class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-emerald-600/20 hover:bg-emerald-600/30 border border-emerald-500/40 text-xs font-bold text-emerald-300 transition"
				>
					<Icon name="database" class="w-4 h-4 text-emerald-400" />
					Бекап / Відновлення бази
				</button>
				<button
					type="button"
					onclick={() => onExitAdmin?.(false)}
					class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-white transition"
				>
					<Icon name="store" class="w-4 h-4 text-emerald-400" />
					Повернутися в магазин
				</button>
			</div>
		</div>

		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 overflow-x-auto">
			<div
				class="flex items-center gap-1.5 border-t border-slate-800 pt-2.5 pb-2.5 text-xs font-semibold whitespace-nowrap"
			>
				<button
					type="button"
					onclick={() => (activeTab = 'products')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
					'products'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>📦 База товарів та Склад ({products.length})</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'categories')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
					'categories'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>🗂️ Категорії та підкатегорії ({categories.length})</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'orders')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
					'orders'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>🛒 Замовлення</span>
					<span
						class="px-1.5 py-0.5 rounded-full text-[10px] font-extrabold {newOrdersCount > 0
							? 'bg-rose-500 text-white'
							: 'bg-slate-700 text-slate-300'}">{newOrdersCount}</span
					>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'crm')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab === 'crm'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>👥 Покупці (CRM)</span>
					<span
						class="px-1.5 py-0.5 rounded-full bg-blue-500 text-white text-[10px] font-extrabold"
						>{customers.length}</span
					>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'design')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
					'design'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>🎨 Дизайн та Головна</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'analytics')}
					class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
					'analytics'
						? 'bg-emerald-600 text-white shadow-sm'
						: 'text-slate-300 hover:bg-slate-800'}"
				>
					<span>📊 Статистика та Прибуток</span>
				</button>
			</div>
		</div>
	</header>

	<div class="max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-8 flex-1">
		{#if loading}
			<div class="bg-white rounded-2xl border border-slate-200 p-12 text-center text-xs text-slate-500">
				Завантаження ERP / CRM бази даних...
			</div>
		{:else if activeTab === 'products'}
			<ProductsTab
				{products}
				{categories}
				onRefresh={loadBootstrap}
				onOpenQuickDiscount={openQuickDiscount}
				onOpenBackupRestore={() => (backupModalOpen = true)}
				onQuickBackupDownload={handleQuickBackupDownload}
			/>
		{:else if activeTab === 'categories'}
			<CategoriesTab {categories} {products} onRefresh={loadBootstrap} />
		{:else if activeTab === 'orders'}
			<OrdersTab
				{orders}
				onRefresh={loadBootstrap}
				onOpenCustomerInCrm={handleOpenCustomerInCrm}
			/>
		{:else if activeTab === 'crm'}
			<CrmTab
				{customers}
				{highlightCustomerId}
				onClearHighlight={() => (highlightCustomerId = null)}
				onRefresh={loadBootstrap}
			/>
		{:else if activeTab === 'design'}
			<DesignTab
				{siteDesign}
				onDesignSaved={async () => {
					await loadBootstrap();
				}}
				onExitAdmin={() => onExitAdmin?.(false)}
			/>
		{:else if activeTab === 'analytics'}
			<AnalyticsTab
				{products}
				{orders}
				onOpenQuickDiscount={openQuickDiscount}
				onOpenQuickCosts={openQuickCosts}
			/>
		{/if}
	</div>
</div>

{#if quickDiscountProd}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) quickDiscountProd = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={saveQuickDiscount}
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3"
		>
			<h4 class="font-extrabold text-sm text-slate-900">🏷️ Акційна знижка на товар</h4>
			<p class="text-xs text-slate-600">
				{quickDiscountProd.name} (<span class="font-mono">{quickDiscountProd.sku}</span>)
			</p>
			<div>
				<label class="block text-xs font-bold text-slate-700 mb-1" for="qdInput">
					Знижка у відсотках (0–90%):
				</label>
				<input
					id="qdInput"
					type="number"
					min="0"
					max="90"
					bind:value={quickDiscountVal}
					class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-sm font-bold"
				/>
				<p class="text-[11px] text-slate-500 mt-1">
					Базова ціна: {formatUAH(quickDiscountProd.price)} | Собівартість: {formatUAH(
						getProductFullUnitCost(quickDiscountProd)
					)}
				</p>
			</div>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (quickDiscountProd = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 text-xs font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="submit"
					class="px-4 py-2 rounded-xl bg-emerald-600 text-xs font-bold text-white"
				>
					Зберегти знижку
				</button>
			</div>
		</form>
	</div>
{/if}

{#if quickCostsProd}
	{@const saleUnit = calculateProductPricing(quickCostsProd, 1, []).retailDiscountedUnit}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) quickCostsProd = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={saveQuickCosts}
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<div class="border-b border-slate-100 pb-2">
				<h4 class="font-extrabold text-sm text-slate-900">
					🔒 Внутрішні витрати на позицію товару
				</h4>
				<p class="text-slate-500 mt-0.5">
					<span class="font-mono font-bold text-slate-800">{quickCostsProd.sku}</span> —
					{quickCostsProd.name}
				</p>
			</div>

			<div class="grid grid-cols-3 gap-2.5">
				<div>
					<label class="block font-bold text-slate-700 mb-1" for="qcPur">Ціна закупки (грн)</label>
					<input
						id="qcPur"
						type="number"
						min="0"
						required
						bind:value={quickCostPurchase}
						class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-amber-50/40 font-extrabold"
					/>
				</div>
				<div>
					<label class="block font-bold text-slate-700 mb-1" for="qcShip">Ціна доставки (грн)</label
					>
					<input
						id="qcShip"
						type="number"
						min="0"
						required
						bind:value={quickCostShipping}
						class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-amber-50/40 font-extrabold"
					/>
				</div>
				<div>
					<label class="block font-bold text-slate-700 mb-1" for="qcRep"
						>Інші витрати / Ремонт</label
					>
					<input
						id="qcRep"
						type="number"
						min="0"
						required
						bind:value={quickCostRepair}
						class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-amber-50/40 font-extrabold"
					/>
				</div>
			</div>

			<div>
				<label class="block font-bold text-slate-700 mb-1" for="qcNote">
					Примітка до витрат (перевезення, деталі, сервіс)
				</label>
				<input
					id="qcNote"
					type="text"
					bind:value={quickCostNote}
					placeholder="Наприклад: доставка з Лондона + чистка/термопаста"
					class="w-full px-3 py-2 rounded-xl border border-slate-300"
				/>
			</div>

			<div class="p-2.5 rounded-xl bg-slate-100 text-[11px] text-slate-700">
				Поточна ціна продажу на вітрині (зі знижкою): <strong>{formatUAH(saleUnit)}</strong>
			</div>

			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (quickCostsProd = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="submit"
					class="px-4 py-2 rounded-xl bg-emerald-600 font-extrabold text-white"
				>
					💾 Оновити витрати та прибуток
				</button>
			</div>
		</form>
	</div>
{/if}

<BackupRestoreModal
	open={backupModalOpen}
	currentCounts={{
		categories: categories.length,
		products: products.length,
		orders: orders.length,
		customers: customers.length
	}}
	onClose={() => (backupModalOpen = false)}
	onRestored={loadBootstrap}
/>
