<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { exportOrdersToExcel } from '$lib/excel.js';
	import { showToast } from '$lib/stores/toast.js';
	import { formatDateTimeUA, formatUAH, getOrderStatusStyle } from '$lib/utils.js';

	let {
		orders = [],
		canViewCosts = true,
		canOpenCrm = true,
		onRefresh,
		onOpenCustomerInCrm
	} = $props();

	let search = $state('');
	let statusFilter = $state('all');
	let repeatOnly = $state(false);
	let ttnDrafts = $state({});
	let deleteConfirmOrder = $state(null);

	$effect(() => {
		const map = {};
		orders.forEach((o) => {
			map[o.id] = o.ttnAndNote || '';
		});
		ttnDrafts = map;
	});

	let kpis = $derived.by(() => {
		const total = orders.length;
		const newAndProc = orders.filter(
			(o) => o.status === 'Нове' || o.status === 'Нове замовлення' || o.status === 'В обробці'
		).length;
		const repeatCount = orders.filter((o) => (o.previousOrders || []).length > 0).length;
		const activeRevenue = orders
			.filter((o) => o.status !== 'Скасовано')
			.reduce((s, o) => s + (Number(o.totalAmount) || 0), 0);
		const activeNetProfit = orders
			.filter((o) => o.status !== 'Скасовано')
			.reduce((s, o) => s + (Number(o.totalProfit) || 0), 0);
		return { total, newAndProc, repeatCount, activeRevenue, activeNetProfit };
	});

	let filteredOrders = $derived.by(() => {
		return orders.filter((ord) => {
			if (statusFilter !== 'all' && ord.status !== statusFilter) return false;
			const prev = ord.previousOrders || [];
			if (repeatOnly && prev.length === 0) return false;
			if (search) {
				const q = search.toLowerCase();
				const itemsText = (ord.items || [])
					.map((i) => `${i.sku} ${i.name}`)
					.join(' ')
					.toLowerCase();
				const hay =
					`${ord.id} ${ord.customerName} ${ord.customerPhone} ${ord.deliveryDetails || ''} ${ord.ttnAndNote || ''} ${itemsText}`.toLowerCase();
				if (!hay.includes(q)) return false;
			}
			return true;
		});
	});

	async function handleStatusChange(orderId, newStatus) {
		try {
			await api.updateOrderStatus(orderId, newStatus);
			showToast(`Статус замовлення ${orderId} змінено на «${newStatus}»`);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка зміни статусу', 'error');
		}
	}

	async function handleSaveTTN(orderId) {
		try {
			await api.updateOrderTTN(orderId, ttnDrafts[orderId] || '');
			showToast(`ТТН / примітку для ${orderId} збережено!`);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка збереження ТТН', 'error');
		}
	}

	async function confirmDeleteOrder() {
		if (!deleteConfirmOrder) return;
		try {
			await api.deleteOrder(deleteConfirmOrder.id);
			deleteConfirmOrder = null;
			showToast('Замовлення видалено');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення замовлення', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				🛒 Замовлення покупців та миттєва історія клієнта
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Система автоматично звіряє телефон і ПІБ покупця та одразу показує всі його попередні
				покупки без жодних зайвих кліків
			</p>
		</div>
		<button
			type="button"
			onclick={() => {
				exportOrdersToExcel(orders, canViewCosts);
				showToast(`Експортовано ${orders.length} замовлень у Excel!`);
			}}
			class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-extrabold shadow-md shadow-emerald-600/20 transition"
		>
			<span>📥 Експорт замовлень в Excel (.xlsx)</span>
		</button>
	</div>

	<!-- KPI панель замовлень -->
	<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500">Всього замовлень у базі</div>
			<div class="text-2xl font-extrabold text-slate-900 mt-1">{kpis.total}</div>
			<div class="text-[11px] text-slate-400 mt-0.5">Усі оформлені замовлення</div>
		</div>
		<div class="bg-white rounded-2xl border border-rose-200 p-4 shadow-sm bg-rose-50/30">
			<div class="text-xs font-semibold text-rose-800">Нові та в обробці</div>
			<div class="text-2xl font-extrabold text-rose-600 mt-1">{kpis.newAndProc}</div>
			<div class="text-[11px] text-rose-700 mt-0.5">Потребують уваги менеджера</div>
		</div>
		<div class="bg-white rounded-2xl border border-blue-200 p-4 shadow-sm bg-blue-50/30">
			<div class="text-xs font-semibold text-blue-900">Від постійних покупців</div>
			<div class="text-2xl font-extrabold text-blue-700 mt-1">{kpis.repeatCount}</div>
			<div class="text-[11px] text-blue-700 mt-0.5">Мають попередні замовлення в CRM</div>
		</div>
		<div class="bg-white rounded-2xl border border-emerald-200 p-4 shadow-sm bg-emerald-50/40">
			<div class="text-xs font-semibold text-emerald-900">
				{canViewCosts ? 'Виторг / 🔒 Чистий прибуток' : 'Активний виторг замовлень'}
			</div>
			<div class="text-lg font-extrabold text-slate-900 mt-1">{formatUAH(kpis.activeRevenue)}</div>
			{#if canViewCosts}
				<div class="text-xs font-extrabold text-emerald-700 mt-0.5">
					Прибуток: +{formatUAH(kpis.activeNetProfit)}
				</div>
			{:else}
				<div class="text-[11px] text-emerald-700 mt-0.5">Сума без скасованих замовлень</div>
			{/if}
		</div>
	</div>

	<!-- Панель пошуку та фільтрів замовлень -->
	<div
		class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm flex flex-col lg:flex-row lg:items-center justify-between gap-3"
	>
		<div class="relative flex-1">
			<span class="text-slate-400 absolute left-3 top-2.5">
				<Icon name="search" class="w-4 h-4" />
			</span>
			<input
				type="text"
				bind:value={search}
				placeholder="Пошук за № замовлення, ПІБ, телефоном, SKU або назвою товару..."
				class="w-full pl-9 pr-3 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
			/>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<select
				bind:value={statusFilter}
				class="px-3 py-2 rounded-xl border border-slate-300 bg-white text-xs font-bold text-slate-700"
			>
				<option value="all">Статус: Усі замовлення</option>
				<option value="Нове">Нове</option>
				<option value="В обробці">В обробці</option>
				<option value="Відправлено">Відправлено</option>
				<option value="Виконано">Виконано</option>
				<option value="Скасовано">Скасовано</option>
			</select>

			<button
				type="button"
				onclick={() => (repeatOnly = !repeatOnly)}
				class="px-3.5 py-2 rounded-xl border text-xs font-extrabold transition {repeatOnly
					? 'bg-blue-600 text-white border-blue-600 shadow-sm'
					: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
			>
				🔁 Тільки постійні клієнти
			</button>
		</div>
	</div>

	<!-- Список карток замовлень -->
	<div class="space-y-4">
		{#if filteredOrders.length === 0}
			<div class="bg-white rounded-2xl border border-slate-200 p-10 text-center text-xs text-slate-500">
				За обраними критеріями замовлень не знайдено.
			</div>
		{:else}
			{#each filteredOrders as ord (ord.id)}
				{@const prevOrders = ord.previousOrders || []}
				{@const prevSpentSum = prevOrders
					.filter((po) => po.order.status !== 'Скасовано')
					.reduce((s, po) => s + (Number(po.order.totalAmount) || 0), 0)}

				<div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
					<div
						class="px-5 py-3.5 bg-slate-900 text-white flex flex-wrap items-center justify-between gap-3"
					>
						<div class="flex flex-wrap items-center gap-2.5">
							<span class="font-mono font-extrabold text-sm text-emerald-400">{ord.id}</span>
							<span class="text-xs text-slate-400">від {formatDateTimeUA(ord.createdAt)}</span>
							<span
								class="px-2.5 py-0.5 rounded-full border text-[11px] font-extrabold {getOrderStatusStyle(
									ord.status
								)}"
							>
								{ord.status}
							</span>
							{#if prevOrders.length > 0}
								<span
									class="px-2.5 py-0.5 rounded-full bg-blue-500/20 border border-blue-400/40 text-blue-200 text-[11px] font-bold"
								>
									🔁 Постійний клієнт (ще {prevOrders.length} замовл.)
								</span>
							{:else}
								<span
									class="px-2 py-0.5 rounded-full bg-slate-800 text-slate-300 text-[10px] font-semibold"
								>
									🆕 Перше замовлення
								</span>
							{/if}
						</div>

						<div class="flex flex-wrap items-center gap-2">
							<select
								value={ord.status}
								onchange={(e) => handleStatusChange(ord.id, e.currentTarget.value)}
								class="px-2.5 py-1.5 rounded-lg bg-slate-800 border border-slate-700 text-white text-xs font-bold focus:outline-none focus:border-emerald-400"
							>
								{#each ['Нове', 'В обробці', 'Відправлено', 'Виконано', 'Скасовано'] as st}
									<option value={st}>Статус: {st}</option>
								{/each}
							</select>

							{#if canOpenCrm}
								<button
									type="button"
									onclick={() => onOpenCustomerInCrm?.(ord)}
									class="px-3 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white text-xs font-bold transition"
								>
									👤 Картка в CRM
								</button>
							{/if}

							<button
								type="button"
								onclick={() => (deleteConfirmOrder = ord)}
								class="px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-rose-600 text-slate-300 hover:text-white text-xs font-bold transition"
								title="Видалити замовлення"
							>
								🗑️
							</button>
						</div>
					</div>

					<div class="p-5 space-y-4">
						<div class="grid lg:grid-cols-12 gap-5">
							<div
								class="lg:col-span-5 rounded-xl bg-slate-50 border border-slate-200 p-4 space-y-2 text-xs"
							>
								<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">
									Покупець та доставка
								</div>
								<div class="text-sm font-extrabold text-slate-900">{ord.customerName}</div>
								<div class="flex items-center gap-2 font-bold text-emerald-700">
									<span>📞 {ord.customerPhone}</span>
								</div>
								<div class="text-slate-700 pt-1">
									<strong>Доставка:</strong>
									{ord.deliveryMethod} — {ord.deliveryDetails || '—'}
								</div>
								<div class="text-slate-700">
									<strong>Оплата:</strong>
									{ord.paymentMethod}
								</div>
								{#if ord.comment}
									<div
										class="p-2.5 rounded-lg bg-amber-50 border border-amber-200 text-amber-950 text-[11px]"
									>
										<strong>Коментар покупця:</strong>
										{ord.comment}
									</div>
								{/if}

								<div class="pt-2 flex gap-2">
									<input
										type="text"
										value={ttnDrafts[ord.id] ?? ''}
										oninput={(e) =>
											(ttnDrafts = { ...ttnDrafts, [ord.id]: e.currentTarget.value })}
										placeholder="Номер ТТН або службова примітка..."
										class="flex-1 px-3 py-1.5 rounded-lg border border-slate-300 bg-white text-xs"
									/>
									<button
										type="button"
										onclick={() => handleSaveTTN(ord.id)}
										class="px-3 py-1.5 rounded-lg bg-slate-900 hover:bg-emerald-600 text-white font-bold text-[11px] transition shrink-0"
									>
										💾 ТТН
									</button>
								</div>
							</div>

							<div
								class="lg:col-span-7 flex flex-col justify-between rounded-xl border border-slate-200 p-4 space-y-3"
							>
								<div class="space-y-2">
									<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">
										Товари у цьому замовленні
									</div>
									{#each ord.items || [] as it}
										<div
											class="p-2.5 rounded-xl bg-slate-50 border border-slate-200/80 flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs"
										>
											<div class="space-y-1">
												<div>
													<span
														class="font-mono font-extrabold px-1.5 py-0.5 rounded bg-slate-200 text-slate-800 text-[11px]"
														>{it.sku}</span
													>
													<span class="font-bold text-slate-900 ml-1">{it.name}</span>
												</div>
												<div class="text-[11px] text-slate-500">
													Тариф: {it.tierLabel || 'Стандарт'}
												</div>
												{#if Array.isArray(it.selectedUpgrades) && it.selectedUpgrades.length > 0}
													<div class="flex flex-wrap gap-1">
														{#each it.selectedUpgrades as u}
															<span
																class="px-2 py-0.5 rounded bg-amber-100 text-amber-900 text-[10px] font-bold"
															>
																+ {u.label} (+{formatUAH(u.price)})
															</span>
														{/each}
													</div>
												{/if}
											</div>
											<div class="text-right shrink-0">
												<div class="font-bold text-slate-700">
													{Number(it.qty) || 1} шт. × {formatUAH(it.unitPriceWithUpgrades)}
												</div>
												<div class="font-extrabold text-slate-900 text-sm">
													{formatUAH(
														(Number(it.qty) || 1) * (Number(it.unitPriceWithUpgrades) || 0)
													)}
												</div>
											</div>
										</div>
									{/each}
								</div>

								<div
									class="pt-3 border-t border-slate-200 flex flex-wrap items-center justify-between gap-3 text-xs"
								>
									{#if canViewCosts}
										<div
											class="px-3 py-1.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-950 font-semibold"
										>
											🔒 Собівартість: <strong>{formatUAH(ord.totalCost || 0)}</strong> • Чистий прибуток:
											<strong class="text-emerald-700">+{formatUAH(ord.totalProfit || 0)}</strong>
										</div>
									{/if}
									<div class="text-right ml-auto">
										<span class="text-slate-500 mr-1.5">Сума замовлення:</span>
										<span class="text-lg font-extrabold text-slate-900"
											>{formatUAH(ord.totalAmount)}</span
										>
									</div>
								</div>
							</div>
						</div>

						<!-- МИТТЄВИЙ АВТОМАТИЧНИЙ БЛОК ПОПЕРЕДНІХ ПОКУПОК ЦЬОГО КЛІЄНТА -->
						{#if prevOrders.length > 0}
							<div class="rounded-2xl bg-blue-50/70 border-2 border-blue-300/80 p-4 space-y-3">
								<div class="flex flex-wrap items-center justify-between gap-2">
									<div class="font-extrabold text-xs sm:text-sm text-blue-950 flex items-center gap-2">
										<span>📦 Раніше цей покупець оформлював (купував) товари:</span>
										<span class="px-2 py-0.5 rounded-md bg-blue-600 text-white text-[11px]">
											{prevOrders.length} замовл. на суму {formatUAH(prevSpentSum)}
										</span>
									</div>
									<span class="text-[11px] font-bold text-blue-800"
										>{prevOrders[0].matchType}</span
									>
								</div>

								<div class="grid md:grid-cols-2 gap-2.5">
									{#each prevOrders as po (po.order.id)}
										<div
											class="rounded-xl bg-white border border-blue-200 p-3 space-y-1.5 text-xs shadow-sm"
										>
											<div class="flex flex-wrap items-center justify-between gap-1.5">
												<div>
													<span class="font-mono font-extrabold text-slate-900"
														>{po.order.id}</span
													>
													<span class="text-[11px] text-slate-500 ml-1"
														>{formatDateTimeUA(po.order.createdAt)}</span
													>
												</div>
												<div class="flex items-center gap-1.5">
													<span
														class="px-2 py-0.5 rounded-full border text-[10px] font-extrabold {getOrderStatusStyle(
															po.order.status
														)}">{po.order.status}</span
													>
													<span class="font-extrabold text-emerald-700"
														>{formatUAH(po.order.totalAmount)}</span
													>
												</div>
											</div>
											<div class="space-y-1 pt-1 border-t border-slate-100">
												{#each po.order.items || [] as pit}
													<div class="text-[11px] text-slate-700 leading-snug">
														<span class="font-mono font-bold text-slate-900">[{pit.sku}]</span>
														{pit.name} — <strong>{pit.qty} шт.</strong>
														{#if Array.isArray(pit.selectedUpgrades) && pit.selectedUpgrades.length > 0}
															<span class="text-amber-800 font-semibold">
																({pit.selectedUpgrades.map((u) => '+ ' + u.label).join(', ')})
															</span>
														{/if}
													</div>
												{/each}
											</div>
										</div>
									{/each}
								</div>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		{/if}
	</div>
</div>

{#if deleteConfirmOrder}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteConfirmOrder = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-rose-600">
				🗑️ Видалити замовлення {deleteConfirmOrder.id}?
			</h4>
			<p class="text-slate-600">
				Покупець: <strong>{deleteConfirmOrder.customerName}</strong> ({formatUAH(
					deleteConfirmOrder.totalAmount
				)}). Картка клієнта в CRM залишиться.
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteConfirmOrder = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDeleteOrder}
					class="px-4 py-2 rounded-xl bg-rose-600 font-extrabold text-white"
				>
					Видалити
				</button>
			</div>
		</div>
	</div>
{/if}
