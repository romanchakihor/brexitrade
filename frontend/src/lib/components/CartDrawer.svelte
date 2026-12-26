<script>
	import Icon from './Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import { formatUAH } from '$lib/utils.js';

	let {
		open = false,
		cartSummary = { totalItems: 0, totalSum: 0, totalSavings: 0, detailedItems: [] },
		onClose,
		onUpdateQty,
		onRemoveItem,
		onOrderCompleted
	} = $props();

	let customerName = $state('');
	let customerPhone = $state('');
	let deliveryMethod = $state('Нова Пошта');
	let deliveryDetails = $state('');
	let paymentMethod = $state('Післяплата');
	let comment = $state('');
	let submitting = $state(false);
	let orderSuccessData = $state(null);

	$effect(() => {
		if (!open) {
			orderSuccessData = null;
		}
	});

	async function handleCheckoutSubmit(e) {
		e.preventDefault();
		if (cartSummary.detailedItems.length === 0) {
			showToast('Ваш кошик порожній!', 'error');
			return;
		}
		if (!customerName.trim() || !customerPhone.trim() || !deliveryDetails.trim()) {
			showToast('Будь ласка, заповніть ПІБ, телефон та реквізити доставки.', 'error');
			return;
		}

		submitting = true;
		try {
			const created = await api.submitPublicOrder({
				customerName: customerName.trim(),
				customerPhone: customerPhone.trim(),
				deliveryMethod,
				deliveryDetails: deliveryDetails.trim(),
				paymentMethod,
				comment: comment.trim(),
				items: cartSummary.detailedItems.map((it) => ({
					productId: it.productId,
					qty: it.qty,
					selectedUpgradeIds: it.selectedUpgradeIds || []
				}))
			});
			orderSuccessData = created;
			customerName = '';
			customerPhone = '';
			deliveryDetails = '';
			comment = '';
			showToast(`Замовлення ${created.id} оформлено та синхронізовано з CRM!`);
			await onOrderCompleted?.(created);
		} catch (err) {
			showToast(err.message || 'Помилка оформлення замовлення', 'error');
		} finally {
			submitting = false;
		}
	}
</script>

{#if open}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) onClose?.();
		}}
		class="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex justify-end"
	>
		<div class="bg-white w-full max-w-md h-full shadow-2xl flex flex-col">
			<div
				class="px-5 py-4 bg-slate-900 text-white flex items-center justify-between border-b border-slate-800"
			>
				<div class="flex items-center gap-2.5">
					<Icon name="shopping-cart" class="w-5 h-5 text-emerald-400" />
					<h3 class="font-extrabold text-base">Ваш кошик</h3>
					<span
						class="px-2 py-0.5 rounded-full bg-emerald-500 text-slate-950 font-extrabold text-xs"
						>{cartSummary.totalItems}</span
					>
				</div>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white transition"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<div class="flex-1 overflow-y-auto p-5 space-y-4">
				{#if orderSuccessData}
					<div
						class="rounded-2xl bg-emerald-50 border-2 border-emerald-500/40 p-6 text-center space-y-4 my-4"
					>
						<div
							class="w-14 h-14 rounded-2xl bg-emerald-600 text-white flex items-center justify-center mx-auto shadow-lg"
						>
							<Icon name="check-check" class="w-8 h-8" />
						</div>
						<div class="space-y-1">
							<span
								class="px-2.5 py-1 rounded-full bg-emerald-200/70 text-emerald-900 text-xs font-extrabold"
								>Замовлення прийнято!</span
							>
							<h4 class="text-xl font-extrabold text-slate-900 pt-1">
								Номер: {orderSuccessData.id}
							</h4>
							<p class="text-xs text-slate-600 leading-relaxed">
								Дякуємо, <strong>{orderSuccessData.customerName}</strong>! Менеджер «БРЕКЗІТ ТРЕЙД»
								зв'яжеться з вами за номером <strong>{orderSuccessData.customerPhone}</strong> для підтвердження
								відправки.
							</p>
						</div>
						<div
							class="text-left rounded-xl bg-white p-3.5 border border-emerald-200 text-xs space-y-1 text-slate-700"
						>
							<div>
								<strong>Доставка:</strong>
								{orderSuccessData.deliveryMethod} ({orderSuccessData.deliveryDetails})
							</div>
							<div><strong>Оплата:</strong> {orderSuccessData.paymentMethod}</div>
							<div>
								<strong>Сума до сплати:</strong>
								<span class="font-extrabold text-emerald-700"
									>{formatUAH(orderSuccessData.totalAmount)}</span
								>
							</div>
						</div>
						<button
							type="button"
							onclick={() => onClose?.()}
							class="w-full py-3 rounded-xl bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs transition"
						>
							Продовжити покупки
						</button>
					</div>
				{:else if cartSummary.detailedItems.length === 0}
					<div class="text-center py-14 space-y-3">
						<div
							class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto"
						>
							<Icon name="shopping-bag" class="w-7 h-7" />
						</div>
						<h4 class="font-bold text-slate-900 text-base">Ваш кошик порожній</h4>
						<p class="text-xs text-slate-500 max-w-xs mx-auto">
							Оберіть ноутбук, сервер, мережевий свіч або побутову техніку у каталозі та налаштуйте
							потрібні опції.
						</p>
					</div>
				{:else}
					<div class="space-y-3">
						<div class="text-xs font-bold uppercase tracking-wider text-slate-400">
							Обрані товари ({cartSummary.totalItems} од.)
						</div>
						{#each cartSummary.detailedItems as item (item.cartKey)}
							<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-200 space-y-2.5">
								<div class="flex items-start justify-between gap-2">
									<div>
										<div class="text-[10px] font-mono text-slate-400">
											SKU: {item.product.sku} • {item.pricing.tierLabel}
										</div>
										<h5 class="font-bold text-xs text-slate-900 leading-snug mt-0.5">
											{item.product.name}
										</h5>
									</div>
									<button
										type="button"
										onclick={() => onRemoveItem?.(item.cartKey)}
										class="text-slate-400 hover:text-rose-600 p-1"
										title="Видалити"
									>
										<Icon name="trash-2" class="w-4 h-4" />
									</button>
								</div>

								{#if item.pricing.chosenUpgrades.length > 0}
									<div class="flex flex-wrap gap-1">
										{#each item.pricing.chosenUpgrades as u}
											<span
												class="px-2 py-0.5 rounded-md bg-amber-100/80 text-amber-900 text-[10px] font-semibold"
											>
												+ {u.label} ({formatUAH(u.price)})
											</span>
										{/each}
									</div>
								{/if}

								<div class="flex items-center justify-between pt-1">
									<div class="inline-flex items-center rounded-lg bg-white border border-slate-200">
										<button
											type="button"
											onclick={() => onUpdateQty?.(item.cartKey, -1)}
											class="px-2.5 py-1 text-xs font-bold hover:bg-slate-100">−</button
										>
										<span class="px-2.5 py-1 text-xs font-extrabold">{item.qty} шт.</span>
										<button
											type="button"
											onclick={() => onUpdateQty?.(item.cartKey, 1)}
											class="px-2.5 py-1 text-xs font-bold hover:bg-slate-100">+</button
										>
									</div>
									<div class="text-right">
										<div class="text-[10px] text-slate-500">
											{formatUAH(item.pricing.finalUnitWithUpgrades)} / шт.
										</div>
										<div class="text-sm font-extrabold text-slate-900">
											{formatUAH(item.pricing.lineTotal)}
										</div>
									</div>
								</div>
							</div>
						{/each}
					</div>

					<!-- КОРОТКА ФОРМА ОФОРМЛЕННЯ ПОКУПКИ -->
					<form
						onsubmit={handleCheckoutSubmit}
						class="rounded-2xl bg-white border-2 border-emerald-500/30 p-4 space-y-3.5 shadow-sm"
					>
						<div class="flex items-center gap-2 border-b border-slate-100 pb-2.5">
							<Icon name="clipboard-check" class="w-4 h-4 text-emerald-600" />
							<h4 class="font-extrabold text-sm text-slate-900">Оформлення замовлення</h4>
						</div>

						<div>
							<label class="block text-xs font-bold text-slate-700 mb-1" for="coName"
								>Прізвище, Ім'я, по Батькові (ПІБ) *</label
							>
							<input
								id="coName"
								type="text"
								required
								bind:value={customerName}
								placeholder="Наприклад: Коваленко Сергій Володимирович"
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
							/>
						</div>

						<div>
							<label class="block text-xs font-bold text-slate-700 mb-1" for="coPhone"
								>Номер телефону *</label
							>
							<input
								id="coPhone"
								type="tel"
								required
								bind:value={customerPhone}
								placeholder="+380671234567"
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
							/>
						</div>

						<div>
							<div class="block text-xs font-bold text-slate-700 mb-1">Спосіб доставки *</div>
							<div class="grid grid-cols-2 gap-2">
								{#each ['Нова Пошта', 'Укрпошта', 'Самовивіз зі складу', 'Інше'] as dm}
									<label
										class="flex items-center justify-center gap-1.5 p-2 rounded-xl border cursor-pointer text-xs font-semibold transition {deliveryMethod ===
										dm
											? 'border-emerald-500 bg-emerald-50 text-emerald-950'
											: 'border-slate-200 bg-white text-slate-700'}"
									>
										<input
											type="radio"
											name="deliveryMethod"
											value={dm}
											bind:group={deliveryMethod}
											class="accent-emerald-600"
										/>
										<span>{dm}</span>
									</label>
								{/each}
							</div>
						</div>

						<div>
							<label class="block text-xs font-bold text-slate-700 mb-1" for="coAddr"
								>Місто та № відділення / адреса доставки *</label
							>
							<input
								id="coAddr"
								type="text"
								required
								bind:value={deliveryDetails}
								placeholder="м. Львів, Відділення №12 (або самовивіз / кур'єр)"
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
							/>
						</div>

						<div>
							<label class="block text-xs font-bold text-slate-700 mb-1" for="coPay"
								>Спосіб оплати *</label
							>
							<select
								id="coPay"
								bind:value={paymentMethod}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold bg-white focus:outline-none focus:border-emerald-500"
							>
								<option value="Післяплата">Післяплата (оплата при отриманні)</option>
								<option value="По банківському переказу"
									>По банківському переказу (рахунок IBAN / ФОП / ТОВ)</option
								>
								<option value="Інше">Інше (узгодити з менеджером)</option>
							</select>
						</div>

						<div>
							<label class="block text-xs font-bold text-slate-700 mb-1" for="coComment"
								>Коментар до замовлення (необов'язково)</label
							>
							<input
								id="coComment"
								type="text"
								bind:value={comment}
								placeholder="Наприклад: реквізити ЄДРПОУ для рахунку або побажання"
								class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
							/>
						</div>

						<button
							type="submit"
							disabled={submitting}
							class="w-full py-3.5 rounded-xl bg-emerald-500 hover:bg-emerald-400 disabled:opacity-60 text-slate-950 font-extrabold text-sm shadow-lg shadow-emerald-500/20 transition flex items-center justify-center gap-2"
						>
							<Icon name="check-circle-2" class="w-4 h-4" />
							{submitting
								? 'Оформлення...'
								: `Підтвердити замовлення на ${formatUAH(cartSummary.totalSum)}`}
						</button>
					</form>
				{/if}
			</div>

			{#if !orderSuccessData}
				<div class="p-4 bg-slate-50 border-t border-slate-200">
					{#if cartSummary.detailedItems.length === 0}
						<button
							type="button"
							onclick={() => onClose?.()}
							class="w-full py-3 rounded-xl bg-slate-900 text-white font-bold text-xs"
						>
							Перейти до каталогу
						</button>
					{:else}
						<div class="flex items-center justify-between text-xs">
							<span class="text-slate-500">Разом до сплати:</span>
							<div class="text-right">
								<span class="text-lg font-extrabold text-slate-900"
									>{formatUAH(cartSummary.totalSum)}</span
								>
								{#if cartSummary.totalSavings > 0}
									<div class="text-[11px] text-emerald-600 font-semibold">
										Економія B2B/акцій: {formatUAH(cartSummary.totalSavings)}
									</div>
								{/if}
							</div>
						</div>
					{/if}
				</div>
			{/if}
		</div>
	</div>
{/if}
