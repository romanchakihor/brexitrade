<script>
	import Icon from '../Icon.svelte';
	import ProductsTab from './ProductsTab.svelte';
	import CategoriesTab from './CategoriesTab.svelte';
	import OrdersTab from './OrdersTab.svelte';
	import CrmTab from './CrmTab.svelte';
	import DesignTab from './DesignTab.svelte';
	import AnalyticsTab from './AnalyticsTab.svelte';
	import UsersTab from './UsersTab.svelte';
	import BackupRestoreModal from './BackupRestoreModal.svelte';
	import ChangePasswordModal from './ChangePasswordModal.svelte';
	import { api } from '$lib/api.js';
	import { PERMISSIONS, hasPerm } from '$lib/permissions.js';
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

	let currentUser = $state(null);
	let siteDesign = $state({ ...DEFAULT_SITE_DESIGN });
	let categories = $state([]);
	let products = $state([]);
	let orders = $state([]);
	let customers = $state([]);
	let users = $state([]);
	let homeShare = $state(null);
	let homeShareModalOpen = $state(false);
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
	let changePassModalOpen = $state(false);

	let canProducts = $derived(hasPerm(currentUser, PERMISSIONS.PRODUCTS_MANAGE));
	let canCosts = $derived(hasPerm(currentUser, PERMISSIONS.COSTS_VIEW));
	let canCategories = $derived(hasPerm(currentUser, PERMISSIONS.CATEGORIES_MANAGE));
	let canOrders = $derived(hasPerm(currentUser, PERMISSIONS.ORDERS_MANAGE));
	let canCrm = $derived(hasPerm(currentUser, PERMISSIONS.CRM_MANAGE));
	let canDesign = $derived(hasPerm(currentUser, PERMISSIONS.DESIGN_MANAGE));
	let canAnalytics = $derived(hasPerm(currentUser, PERMISSIONS.ANALYTICS_VIEW));
	let canUsers = $derived(hasPerm(currentUser, PERMISSIONS.USERS_MANAGE));

	let allowedTabs = $derived.by(() => {
		const list = [];
		if (canProducts) list.push('products');
		if (canCategories) list.push('categories');
		if (canOrders) list.push('orders');
		if (canCrm) list.push('crm');
		if (canDesign) list.push('design');
		if (canAnalytics) list.push('analytics');
		if (canUsers) list.push('users');
		return list;
	});

	$effect(() => {
		if (!loading && currentUser && allowedTabs.length > 0 && !allowedTabs.includes(activeTab)) {
			activeTab = allowedTabs[0];
		}
	});

	let newOrdersCount = $derived(
		orders.filter(
			(o) => o.status === 'Нове' || o.status === 'Нове замовлення' || o.status === 'В обробці'
		).length
	);

	async function loadBootstrap() {
		try {
			const data = await api.getAdminBootstrap();
			currentUser = data.currentUser || null;
			siteDesign = data.siteDesign || { ...DEFAULT_SITE_DESIGN };
			categories = data.categories || [];
			products = data.products || [];
			orders = data.orders || [];
			customers = data.customers || [];
			users = data.users || [];
			homeShare = data.homeShare || null;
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
		if (!canCosts) {
			showToast('У вас немає доступу до редагування внутрішньої собівартості', 'error');
			return;
		}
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
		if (!canCrm) return;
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

	async function handleLogout() {
		await api.logoutAdmin();
		showToast('Ви вийшли з облікового запису адміністратора');
		onExitAdmin?.(true);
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
					<div class="flex flex-wrap items-center gap-2">
						<span class="font-bold text-base">Кабінет Адміністратора</span>
						<span
							class="px-2 py-0.5 rounded-md bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 text-[11px] font-semibold"
							>ERP / CRM</span
						>
						{#if currentUser}
							<span
								class="px-2.5 py-0.5 rounded-full bg-slate-800 border border-slate-700 text-xs font-bold text-slate-200"
							>
								👤 {currentUser.displayName || currentUser.username}
								<span class="text-emerald-400 font-mono text-[11px]">(@{currentUser.username})</span>
								• <span class="text-blue-300">{currentUser.roleLabel || 'Адмін'}</span>
							</span>
						{/if}
					</div>
					<p class="text-xs text-slate-400">
						БРЕКЗІТ ТРЕЙД — Управління базою товарів, фінансами та клієнтами
					</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (homeShareModalOpen = true)}
					class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-cyan-600/20 hover:bg-cyan-600/35 border border-cyan-400/40 text-xs font-bold text-cyan-200 transition"
					title="Спільна домашня папка Wi-Fi (для телефонів та ноутбуків)"
				>
					<Icon name="folder" class="w-3.5 h-3.5 text-cyan-300" />
					Домашня папка (Wi-Fi)
				</button>

				<button
					type="button"
					onclick={() => (changePassModalOpen = true)}
					class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-bold text-slate-200 transition"
					title="Змінити власний пароль"
				>
					<Icon name="key" class="w-3.5 h-3.5 text-amber-400" />
					Пароль
				</button>

				{#if canUsers}
					<button
						type="button"
						onclick={() => (backupModalOpen = true)}
						class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-emerald-600/20 hover:bg-emerald-600/30 border border-emerald-500/40 text-xs font-bold text-emerald-300 transition"
					>
						<Icon name="database" class="w-4 h-4 text-emerald-400" />
						Бекап / Відновлення бази
					</button>
				{/if}

				<button
					type="button"
					onclick={() => onExitAdmin?.(false)}
					class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-semibold text-white transition"
				>
					<Icon name="store" class="w-4 h-4 text-emerald-400" />
					Повернутися в магазин
				</button>

				<button
					type="button"
					onclick={handleLogout}
					class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-rose-950/60 hover:bg-rose-600 border border-rose-500/40 text-xs font-bold text-rose-200 hover:text-white transition"
					title="Завершити сесію та вийти з акаунта"
				>
					<Icon name="log-out" class="w-3.5 h-3.5" />
					Вийти
				</button>
			</div>
		</div>

		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 overflow-x-auto">
			<div
				class="flex items-center gap-1.5 border-t border-slate-800 pt-2.5 pb-2.5 text-xs font-semibold whitespace-nowrap"
			>
				{#if canProducts}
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
				{/if}

				{#if canCategories}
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
				{/if}

				{#if canOrders}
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
				{/if}

				{#if canCrm}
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
				{/if}

				{#if canDesign}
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
				{/if}

				{#if canAnalytics}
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
				{/if}

				{#if canUsers}
					<button
						type="button"
						onclick={() => (activeTab = 'users')}
						class="px-3.5 py-2 rounded-lg transition flex items-center gap-1.5 {activeTab ===
						'users'
							? 'bg-emerald-600 text-white shadow-sm'
							: 'text-slate-300 hover:bg-slate-800'}"
					>
						<span>🛡️ Користувачі та Доступи</span>
						<span
							class="px-1.5 py-0.5 rounded-full bg-purple-500 text-white text-[10px] font-extrabold"
							>{users.length}</span
						>
					</button>
				{/if}
			</div>
		</div>
	</header>

	<div class="max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-8 flex-1">
		{#if loading}
			<div class="bg-white rounded-2xl border border-slate-200 p-12 text-center text-xs text-slate-500">
				Завантаження ERP / CRM бази даних...
			</div>
		{:else if activeTab === 'products' && canProducts}
			<ProductsTab
				{products}
				{categories}
				canViewCosts={canCosts}
				canManageUsers={canUsers}
				onRefresh={loadBootstrap}
				onOpenQuickDiscount={openQuickDiscount}
				onOpenBackupRestore={() => (backupModalOpen = true)}
				onQuickBackupDownload={handleQuickBackupDownload}
			/>
		{:else if activeTab === 'categories' && canCategories}
			<CategoriesTab {categories} {products} onRefresh={loadBootstrap} />
		{:else if activeTab === 'orders' && canOrders}
			<OrdersTab
				{orders}
				canViewCosts={canCosts}
				canOpenCrm={canCrm}
				onRefresh={loadBootstrap}
				onOpenCustomerInCrm={handleOpenCustomerInCrm}
			/>
		{:else if activeTab === 'crm' && canCrm}
			<CrmTab
				{customers}
				canViewCosts={canCosts}
				{highlightCustomerId}
				onClearHighlight={() => (highlightCustomerId = null)}
				onRefresh={loadBootstrap}
			/>
		{:else if activeTab === 'design' && canDesign}
			<DesignTab
				{siteDesign}
				onDesignSaved={async () => {
					await loadBootstrap();
				}}
				onExitAdmin={() => onExitAdmin?.(false)}
			/>
		{:else if activeTab === 'analytics' && canAnalytics}
			<AnalyticsTab
				{products}
				{orders}
				onOpenQuickDiscount={openQuickDiscount}
				onOpenQuickCosts={openQuickCosts}
			/>
		{:else if activeTab === 'users' && canUsers}
			<UsersTab {users} {currentUser} onRefresh={loadBootstrap} />
		{:else}
			<div class="bg-white rounded-2xl border border-slate-200 p-10 text-center text-xs text-slate-600">
				Ваш обліковий запис не має призначених розділів. Зверніться до головного адміністратора.
			</div>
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
					Базова ціна: {formatUAH(quickDiscountProd.price)}{#if canCosts}
						{' '}| Собівартість: {formatUAH(getProductFullUnitCost(quickDiscountProd))}{/if}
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

{#if quickCostsProd && canCosts}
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

{#if canUsers}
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
{/if}

<ChangePasswordModal
	open={changePassModalOpen}
	{currentUser}
	onClose={() => (changePassModalOpen = false)}
/>

{#if homeShareModalOpen}
	{@const lanIp = homeShare?.lanIp || '192.168.X.X'}
	{@const webUrl = homeShare?.webUrl || `http://${lanIp}:${homeShare?.webPort || '8088'}`}
	{@const smbWin = homeShare?.smbWin || `\\\\${lanIp}\\HomeShare`}
	{@const smbUnix = homeShare?.smbUnix || `smb://${lanIp}/HomeShare`}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) homeShareModalOpen = false;
		}}
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-lg overflow-hidden border border-slate-200 text-xs"
		>
			<div class="px-5 py-4 bg-slate-900 text-white flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-cyan-500/20 border border-cyan-400/40 text-cyan-300 flex items-center justify-center"
					>
						<Icon name="folder" class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-extrabold text-sm">📂 Домашня спільна папка (Wi-Fi / LAN)</h3>
						<p class="text-[11px] text-slate-400">
							Доступна лише пристроям, підключеним до вашої домашньої мережі
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (homeShareModalOpen = false)}
					class="text-slate-400 hover:text-white font-bold text-sm"
				>
					✕
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div class="p-3.5 rounded-2xl bg-emerald-50 border border-emerald-200 space-y-2">
					<div class="font-extrabold text-emerald-950 text-xs">
						📱 1. З мобільного телефона (Android / iPhone) або будь-якого браузера:
					</div>
					<p class="text-slate-600 leading-relaxed">
						Підключіться до домашнього Wi-Fi та відкрийте у браузері телефона або ноутбука:
					</p>
					<div class="flex flex-wrap items-center gap-2">
						<code
							class="px-3 py-2 rounded-xl bg-slate-900 text-emerald-400 font-mono font-bold text-xs select-all"
							>{webUrl}</code
						>
						{#if homeShare?.enabled}
							<a
								href={webUrl}
								target="_blank"
								rel="noopener noreferrer"
								class="px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-extrabold transition"
							>
								Відкрити папку ↗
							</a>
						{/if}
					</div>
				</div>

				<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200 space-y-1.5">
					<div class="font-extrabold text-slate-900 text-xs">
						💻 2. Як мережева папка у Провіднику на ноутбуці (Windows 10 / 11):
					</div>
					<p class="text-slate-600">Вставте в адресний рядок Провідника Windows і натисніть Enter:</p>
					<code
						class="inline-block px-3 py-1.5 rounded-xl bg-slate-900 text-cyan-300 font-mono font-bold text-xs select-all"
						>{smbWin}</code
					>
					<div class="text-[11px] text-slate-500 pt-0.5">
						Якщо Windows 11 запитає логін і пароль мережі — введіть логін:
						<strong class="text-slate-800">home</strong> та пароль:
						<strong class="text-slate-800">home</strong> (і поставте галочку «Запам'ятати»).
					</div>
				</div>

				<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200 space-y-1.5">
					<div class="font-extrabold text-slate-900 text-xs">
						🍏 3. У додатку «Файли» на iPhone / iPad, macOS Finder або Android SMB:
					</div>
					<p class="text-slate-600">
						Оберіть «Під'єднатися до сервера» та введіть адресу:
					</p>
					<code
						class="inline-block px-3 py-1.5 rounded-xl bg-slate-900 text-cyan-300 font-mono font-bold text-xs select-all"
						>{smbUnix}</code
					>
					<div class="text-[11px] text-slate-500 pt-0.5">
						Тип входу: <strong>Гість (Guest)</strong> або користувач <strong>home</strong> / пароль
						<strong>home</strong>.
					</div>
				</div>

				<div class="flex justify-end pt-1">
					<button
						type="button"
						onclick={() => (homeShareModalOpen = false)}
						class="px-5 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white font-bold"
					>
						Закрити
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}
