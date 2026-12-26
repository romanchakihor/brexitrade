<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { exportCrmCustomersToExcel } from '$lib/excel.js';
	import { showToast } from '$lib/stores/toast.js';
	import { formatDateTimeUA, formatUAH, getOrderStatusStyle } from '$lib/utils.js';

	let {
		customers = [],
		canViewCosts = true,
		highlightCustomerId = null,
		onClearHighlight,
		onRefresh
	} = $props();

	let search = $state('');
	let segment = $state('all');
	let sortBy = $state('ltv_desc');

	let noteDrafts = $state({});
	let savedNoteBadges = $state({});

	let addModalOpen = $state(false);
	let newFullName = $state('');
	let newPhone = $state('');
	let newDelivery = $state('');
	let newNotes = $state('');

	let deleteConfirmCust = $state(null);

	$effect(() => {
		const map = {};
		customers.forEach((c) => {
			map[c.id] = c.notes || '';
		});
		noteDrafts = map;
	});

	$effect(() => {
		if (highlightCustomerId) {
			search = '';
			segment = 'all';
			setTimeout(() => {
				document
					.getElementById('crmCard_' + highlightCustomerId)
					?.scrollIntoView({ behavior: 'smooth', block: 'center' });
			}, 80);
		}
	});

	let kpis = $derived.by(() => {
		const totalCustomers = customers.length;
		const repeatCount = customers.filter((c) => c.ordersCount >= 2).length;
		const repeatPct = totalCustomers > 0 ? Math.round((repeatCount / totalCustomers) * 100) : 0;
		const totalLtv = customers.reduce((s, c) => s + (Number(c.totalLtv) || 0), 0);
		const totalNetProfit = customers.reduce((s, c) => s + (Number(c.totalNetProfit) || 0), 0);
		const totalActiveOrders = customers.reduce((s, c) => s + (Number(c.ordersCount) || 0), 0);
		const avgCheck = totalActiveOrders > 0 ? Math.round(totalLtv / totalActiveOrders) : 0;
		const avgClientLtv = totalCustomers > 0 ? Math.round(totalLtv / totalCustomers) : 0;
		return {
			totalCustomers,
			repeatCount,
			repeatPct,
			totalLtv,
			totalNetProfit,
			avgCheck,
			avgClientLtv
		};
	});

	let filteredProfiles = $derived.by(() => {
		let list = customers.filter((cust) => {
			if (segment === 'repeat' && cust.ordersCount < 2) return false;
			if (segment === 'vip' && cust.totalLtv < 40000) return false;
			if (segment === 'with_notes' && !String(cust.notes || '').trim()) return false;

			if (search) {
				const q = search.toLowerCase();
				const digitsQ = q.replace(/\D/g, '');
				const phoneMatch =
					digitsQ.length >= 3 && String(cust.phone || '').replace(/\D/g, '').includes(digitsQ);
				const textHay =
					`${cust.fullName} ${cust.phone} ${cust.notes || ''} ${cust.preferredDelivery || ''} ${cust.purchasedItemsSearchIndex || ''}`.toLowerCase();
				if (!phoneMatch && !textHay.includes(q)) return false;
			}
			return true;
		});

		if (sortBy === 'ltv_desc') {
			list = [...list].sort((a, b) => b.totalLtv - a.totalLtv);
		} else if (sortBy === 'orders_desc') {
			list = [...list].sort((a, b) => b.ordersCount - a.ordersCount || b.totalLtv - a.totalLtv);
		} else if (sortBy === 'recent') {
			list = [...list].sort(
				(a, b) => new Date(b.lastOrderDate || 0).getTime() - new Date(a.lastOrderDate || 0).getTime()
			);
		}
		return list;
	});

	async function handleSaveNote(cust) {
		try {
			await api.updateCustomerNote(cust.id, noteDrafts[cust.id] || '');
			savedNoteBadges = { ...savedNoteBadges, [cust.id]: true };
			setTimeout(() => {
				savedNoteBadges = { ...savedNoteBadges, [cust.id]: false };
			}, 2500);
			showToast(`Нотатку для клієнта «${cust.fullName}» збережено!`);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка збереження нотатки', 'error');
		}
	}

	async function handleAddCustomer(e) {
		e.preventDefault();
		if (!newFullName.trim() || !newPhone.trim()) return;
		try {
			await api.createCustomer({
				fullName: newFullName.trim(),
				phone: newPhone.trim(),
				preferredDelivery: newDelivery.trim() || 'Нова Пошта',
				notes: newNotes.trim()
			});
			addModalOpen = false;
			showToast(`Покупця «${newFullName.trim()}» додано в CRM!`);
			newFullName = '';
			newPhone = '';
			newDelivery = '';
			newNotes = '';
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка додавання покупця', 'error');
		}
	}

	async function confirmDeleteCustomer() {
		if (!deleteConfirmCust) return;
		try {
			await api.deleteCustomer(deleteConfirmCust.id);
			deleteConfirmCust = null;
			showToast('Картку клієнта видалено з CRM');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення клієнта', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				👥 База покупців (CRM) та історія покупок
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Автоматичне запамʼятовування клієнтів за телефоном та прізвищем, аналітика LTV, нотатки
				менеджера та повна таблиця замовлень
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2.5">
			<button
				type="button"
				onclick={() => (addModalOpen = true)}
				class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold transition"
			>
				<span>➕ Додати покупця</span>
			</button>
			<button
				type="button"
				onclick={() => {
					exportCrmCustomersToExcel(customers, canViewCosts);
					showToast(`Експортовано базу покупців CRM (${customers.length} клієнтів) у Excel!`);
				}}
				class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-extrabold shadow-md shadow-emerald-600/20 transition"
			>
				<span>📥 Експорт бази покупців в Excel (.xlsx)</span>
			</button>
		</div>
	</div>

	<!-- Верхня панель аналітики CRM -->
	<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500">Всього покупців у CRM</div>
			<div class="text-2xl font-extrabold text-slate-900 mt-1">{kpis.totalCustomers}</div>
			<div class="text-[11px] text-slate-400 mt-0.5">Унікальні профілі клієнтів</div>
		</div>
		<div class="bg-white rounded-2xl border border-blue-200 p-4 shadow-sm bg-blue-50/30">
			<div class="text-xs font-semibold text-blue-900">Постійних клієнтів (2+ покупки)</div>
			<div class="text-2xl font-extrabold text-blue-700 mt-1">{kpis.repeatCount}</div>
			<div class="text-[11px] text-blue-700 mt-0.5">Частка повторних: {kpis.repeatPct}%</div>
		</div>
		<div class="bg-white rounded-2xl border border-emerald-200 p-4 shadow-sm bg-emerald-50/40">
			<div class="text-xs font-semibold text-emerald-900">Загальний виторг бази (LTV)</div>
			<div class="text-2xl font-extrabold text-emerald-700 mt-1">{formatUAH(kpis.totalLtv)}</div>
			{#if canViewCosts}
				<div class="text-[11px] text-emerald-800 font-bold mt-0.5">
					🔒 Чистий прибуток: +{formatUAH(kpis.totalNetProfit)}
				</div>
			{:else}
				<div class="text-[11px] text-emerald-700 mt-0.5">Сумарні покупки клієнтів</div>
			{/if}
		</div>
		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500">Середній чек / Середній LTV</div>
			<div class="text-2xl font-extrabold text-slate-900 mt-1">{formatUAH(kpis.avgCheck)}</div>
			<div class="text-[11px] text-slate-500 mt-0.5">
				Сер. LTV на клієнта: <strong>{formatUAH(kpis.avgClientLtv)}</strong>
			</div>
		</div>
	</div>

	<!-- Пошук та сегменти -->
	<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm space-y-3">
		<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
			<div class="relative flex-1">
				<span class="text-slate-400 absolute left-3 top-2.5">
					<Icon name="search" class="w-4 h-4" />
				</span>
				<input
					type="text"
					value={search}
					oninput={(e) => {
						search = e.currentTarget.value;
						onClearHighlight?.();
					}}
					placeholder="Пошук за ПІБ, телефоном або назвою / SKU раніше купленого товару (напр. BT-LAP-001, Cisco, Dyson)..."
					class="w-full pl-9 pr-3 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
				/>
			</div>

			<select
				bind:value={sortBy}
				class="px-3 py-2 rounded-xl border border-slate-300 bg-white text-xs font-bold text-slate-700"
			>
				<option value="ltv_desc">Сортувати: За сумою LTV ↓</option>
				<option value="orders_desc">Сортувати: За кількістю покупок ↓</option>
				<option value="recent">Сортувати: Нещодавні покупки ↓</option>
			</select>
		</div>

		<div class="flex flex-wrap items-center gap-2 text-xs">
			{#each [{ id: 'all', label: `Усі покупці (${customers.length})` }, { id: 'repeat', label: `🔁 Постійні 2+ покупки (${kpis.repeatCount})` }, { id: 'vip', label: '💎 VIP клієнти (LTV 40 000+ грн)' }, { id: 'with_notes', label: '📝 З нотатками менеджера' }] as seg}
				<button
					type="button"
					onclick={() => {
						segment = seg.id;
						onClearHighlight?.();
					}}
					class="px-3 py-1.5 rounded-xl font-bold border transition {segment === seg.id
						? 'bg-slate-900 text-white border-slate-900'
						: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
				>
					{seg.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Картки клієнтів CRM -->
	<div class="space-y-5">
		{#if filteredProfiles.length === 0}
			<div class="bg-white rounded-2xl border border-slate-200 p-10 text-center text-xs text-slate-500">
				За вашим запитом клієнтів у CRM не знайдено.
			</div>
		{:else}
			{#each filteredProfiles as cust (cust.id)}
				{@const isHighlighted = highlightCustomerId === cust.id}
				<div
					id="crmCard_{cust.id}"
					class="bg-white rounded-2xl border-2 {isHighlighted
						? 'border-emerald-500 ring-4 ring-emerald-500/15'
						: 'border-slate-200'} shadow-sm overflow-hidden transition"
				>
					<div
						class="p-5 bg-slate-50/70 border-b border-slate-200 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
					>
						<div class="space-y-1.5">
							<div class="flex flex-wrap items-center gap-2">
								<h3 class="text-base sm:text-lg font-extrabold text-slate-900">{cust.fullName}</h3>
								{#if cust.ordersCount >= 2}
									<span
										class="px-2.5 py-0.5 rounded-full bg-blue-600 text-white text-[11px] font-extrabold"
									>
										🔁 Постійний клієнт ({cust.ordersCount} покупки)
									</span>
								{:else}
									<span
										class="px-2.5 py-0.5 rounded-full bg-slate-200 text-slate-800 text-[11px] font-bold"
									>
										Покупок: {cust.ordersCount}
									</span>
								{/if}
								{#if cust.totalLtv >= 40000}
									<span
										class="px-2.5 py-0.5 rounded-full bg-amber-400/90 text-slate-950 text-[11px] font-extrabold"
									>
										💎 VIP B2B
									</span>
								{/if}
							</div>
							<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-600">
								<span class="font-extrabold text-emerald-700">📞 {cust.phone}</span>
								<span>🚚 {cust.preferredDelivery}</span>
								<span>💳 {cust.preferredPayment}</span>
								{#if cust.lastOrderDate}
									<span>
										🕒 Остання покупка: <strong>{formatDateTimeUA(cust.lastOrderDate)}</strong>
									</span>
								{/if}
							</div>
						</div>

						<div class="flex flex-wrap items-center gap-3">
							<div class="px-3.5 py-2 rounded-xl bg-white border border-slate-200 text-right">
								<div class="text-[10px] uppercase font-bold text-slate-400">Сума покупок (LTV)</div>
								<div class="text-base font-extrabold text-slate-900">
									{formatUAH(cust.totalLtv)}
								</div>
							</div>
							<div class="px-3.5 py-2 rounded-xl bg-white border border-slate-200 text-right">
								<div class="text-[10px] uppercase font-bold text-slate-400">Середній чек</div>
								<div class="text-base font-extrabold text-blue-700">{formatUAH(cust.avgCheck)}</div>
							</div>
							{#if canViewCosts}
								<div class="px-3.5 py-2 rounded-xl bg-emerald-50 border border-emerald-200 text-right">
									<div class="text-[10px] uppercase font-bold text-emerald-700">
										🔒 Чистий прибуток
									</div>
									<div class="text-base font-extrabold text-emerald-700">
										+{formatUAH(cust.totalNetProfit)}
									</div>
								</div>
							{/if}
							<button
								type="button"
								onclick={() => (deleteConfirmCust = cust)}
								class="p-2 rounded-xl bg-white hover:bg-rose-600 border border-slate-200 text-slate-400 hover:text-white transition"
								title="Видалити картку клієнта"
							>
								🗑️
							</button>
						</div>
					</div>

					<!-- Швидка нотатка менеджера -->
					<div
						class="px-5 py-3.5 bg-amber-50/40 border-b border-slate-200 flex flex-col sm:flex-row sm:items-center gap-2.5"
					>
						<label class="text-xs font-extrabold text-amber-950 shrink-0" for="note_{cust.id}">
							📝 Нотатка менеджера:
						</label>
						<input
							id="note_{cust.id}"
							type="text"
							value={noteDrafts[cust.id] ?? ''}
							oninput={(e) => (noteDrafts = { ...noteDrafts, [cust.id]: e.currentTarget.value })}
							placeholder="Додайте примітку про клієнта, знижку, ЄДРПОУ, побажання..."
							class="flex-1 px-3.5 py-2 rounded-xl border border-amber-300 bg-white text-xs focus:outline-none focus:border-emerald-500"
						/>
						<div class="flex items-center gap-2 shrink-0">
							{#if savedNoteBadges[cust.id]}
								<span class="text-[11px] font-extrabold text-emerald-700">Збережено ✓</span>
							{/if}
							<button
								type="button"
								onclick={() => handleSaveNote(cust)}
								class="px-3.5 py-2 rounded-xl bg-slate-900 hover:bg-emerald-600 text-white text-xs font-bold transition"
							>
								💾 Зберегти нотатку
							</button>
						</div>
					</div>

					<!-- Повна таблиця історії покупок -->
					<div class="p-5">
						<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400 mb-2.5">
							📦 Повна історія покупок клієнта ({(cust.ordersHistory || []).length})
						</div>
						{#if !cust.ordersHistory || cust.ordersHistory.length === 0}
							<div class="text-xs text-slate-400 italic">
								Замовлень за цим профілем ще не зафіксовано.
							</div>
						{:else}
							<div class="overflow-x-auto rounded-xl border border-slate-200">
								<table class="w-full text-left border-collapse text-xs">
									<thead>
										<tr class="bg-slate-100 text-slate-600 text-[10px] uppercase">
											<th class="py-2.5 px-3">№ Замовлення / Дата</th>
											<th class="py-2.5 px-3">Статус</th>
											<th class="py-2.5 px-3">Придбані товари, SKU та Апгрейди</th>
											<th class="py-2.5 px-3">Доставка / ТТН</th>
											<th class="py-2.5 px-3 text-right"
												>{canViewCosts ? 'Сума / 🔒 Прибуток' : 'Сума замовлення'}</th
											>
										</tr>
									</thead>
									<tbody class="divide-y divide-slate-200">
										{#each cust.ordersHistory as hOrd (hOrd.id)}
											<tr class="hover:bg-slate-50/80">
												<td class="py-2.5 px-3 whitespace-nowrap">
													<div class="font-mono font-extrabold text-slate-900">{hOrd.id}</div>
													<div class="text-[11px] text-slate-500">
														{formatDateTimeUA(hOrd.createdAt)}
													</div>
												</td>
												<td class="py-2.5 px-3 whitespace-nowrap">
													<span
														class="px-2 py-0.5 rounded-full border text-[10px] font-extrabold {getOrderStatusStyle(
															hOrd.status
														)}">{hOrd.status}</span
													>
												</td>
												<td class="py-2.5 px-3 space-y-1">
													{#each hOrd.items || [] as it}
														<div class="leading-snug">
															<span class="font-mono font-bold text-slate-800">[{it.sku}]</span>
															<span class="font-semibold text-slate-900"> {it.name} </span>
															<span class="font-bold text-emerald-700">× {it.qty} шт.</span>
															{#if Array.isArray(it.selectedUpgrades) && it.selectedUpgrades.length > 0}
																<div class="text-[11px] text-amber-800 font-semibold">
																	{it.selectedUpgrades.map((u) => '+ ' + u.label).join('; ')}
																</div>
															{/if}
														</div>
													{/each}
												</td>
												<td class="py-2.5 px-3 text-[11px] text-slate-600">
													<div>{hOrd.deliveryMethod}: {hOrd.deliveryDetails || '—'}</div>
													{#if hOrd.ttnAndNote}
														<div class="font-bold text-slate-800 mt-0.5">{hOrd.ttnAndNote}</div>
													{/if}
												</td>
												<td class="py-2.5 px-3 text-right whitespace-nowrap">
													<div class="font-extrabold text-slate-900">
														{formatUAH(hOrd.totalAmount)}
													</div>
													{#if canViewCosts}
														<div class="text-[11px] font-bold text-emerald-700">
															+{formatUAH(hOrd.totalProfit || 0)}
														</div>
													{/if}
												</td>
											</tr>
										{/each}
									</tbody>
								</table>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		{/if}
	</div>
</div>

{#if addModalOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) addModalOpen = false;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={handleAddCustomer}
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-slate-900">➕ Додати нового покупця в базу CRM</h4>
			<div>
				<label class="block font-bold text-slate-700 mb-1" for="ncName">ПІБ покупця *</label>
				<input
					id="ncName"
					type="text"
					required
					bind:value={newFullName}
					placeholder="Петренко Василь Ігорович"
					class="w-full px-3 py-2 rounded-xl border border-slate-300 font-semibold"
				/>
			</div>
			<div>
				<label class="block font-bold text-slate-700 mb-1" for="ncPhone">Номер телефону *</label>
				<input
					id="ncPhone"
					type="tel"
					required
					bind:value={newPhone}
					placeholder="+380671112233"
					class="w-full px-3 py-2 rounded-xl border border-slate-300 font-semibold"
				/>
			</div>
			<div>
				<label class="block font-bold text-slate-700 mb-1" for="ncDeliv"
					>Бажана доставка / місто</label
				>
				<input
					id="ncDeliv"
					type="text"
					bind:value={newDelivery}
					placeholder="Нова Пошта (м. Тернопіль, Відділення №5)"
					class="w-full px-3 py-2 rounded-xl border border-slate-300"
				/>
			</div>
			<div>
				<label class="block font-bold text-slate-700 mb-1" for="ncNotes">Нотатка менеджера</label>
				<textarea
					id="ncNotes"
					rows="2"
					bind:value={newNotes}
					placeholder="Системний адміністратор, цікавиться серверами..."
					class="w-full px-3 py-2 rounded-xl border border-slate-300"
				></textarea>
			</div>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (addModalOpen = false)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="submit"
					class="px-4 py-2 rounded-xl bg-emerald-600 font-extrabold text-white"
				>
					Зберегти в CRM
				</button>
			</div>
		</form>
	</div>
{/if}

{#if deleteConfirmCust}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteConfirmCust = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-rose-600">🗑️ Видалити картку клієнта з CRM?</h4>
			<p class="text-slate-600">
				Клієнт: <strong>{deleteConfirmCust.fullName}</strong> ({deleteConfirmCust.phone}).
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteConfirmCust = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDeleteCustomer}
					class="px-4 py-2 rounded-xl bg-rose-600 font-extrabold text-white"
				>
					Видалити
				</button>
			</div>
		</div>
	</div>
{/if}
