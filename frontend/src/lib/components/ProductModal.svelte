<script>
	import Icon from './Icon.svelte';
	import { calculateProductPricing, createFallbackSvg, formatUAH } from '$lib/utils.js';

	let { product = null, onClose, onAddToCart } = $props();

	let activeImageIdx = $state(0);
	let qty = $state(1);
	let selectedUpgradeIds = $state([]);

	$effect(() => {
		if (product) {
			activeImageIdx = 0;
			qty = 1;
			selectedUpgradeIds = [];
		}
	});

	let fallbackImg = $derived(product ? createFallbackSvg(product.sku) : '');
	let images = $derived(
		product && Array.isArray(product.images) && product.images.length > 0
			? product.images
			: [fallbackImg]
	);
	let currentImg = $derived(images[activeImageIdx] || images[0]);
	let passportList = $derived(
		product && Array.isArray(product.testingPassport) ? product.testingPassport : []
	);
	let upgradesList = $derived(product && Array.isArray(product.upgrades) ? product.upgrades : []);
	let pricing = $derived(
		product ? calculateProductPricing(product, qty, selectedUpgradeIds) : null
	);

	function setQuantity(nextVal) {
		const maxStock = product && product.stock > 0 ? product.stock : 99;
		qty = Math.max(1, Math.min(maxStock, Number(nextVal) || 1));
	}

	function toggleUpgrade(id) {
		if (selectedUpgradeIds.includes(id)) {
			selectedUpgradeIds = selectedUpgradeIds.filter((x) => x !== id);
		} else {
			selectedUpgradeIds = [...selectedUpgradeIds, id];
		}
	}
</script>

{#if product && pricing}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) onClose?.();
		}}
		class="fixed inset-0 z-50 bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-3 sm:p-5"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-5xl overflow-hidden border border-slate-200"
		>
			<!-- Верхня панель модалки -->
			<div class="px-5 sm:px-7 py-4 bg-slate-900 text-white flex items-center justify-between gap-4">
				<div class="flex flex-wrap items-center gap-2 text-xs">
					<span
						class="px-2.5 py-0.5 rounded-md font-bold {product.condition === 'Новий'
							? 'bg-blue-600 text-white'
							: 'bg-emerald-500/20 text-emerald-300 border border-emerald-500/30'}"
					>
						{product.condition}
					</span>
					<span class="text-slate-400 font-mono"
						>Артикул SKU: <strong class="text-white">{product.sku}</strong></span
					>
					<span class="hidden sm:inline text-slate-600">•</span>
					<span class="text-emerald-400 font-semibold">В наявності: {product.stock} шт.</span>
				</div>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white transition"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<!-- Основна сітка картки товару -->
			<div class="p-5 sm:p-7 grid lg:grid-cols-12 gap-7 max-h-[85vh] overflow-y-auto">
				<!-- ЛІВА КОЛОНКА: ФОТОГАЛЕРЕЯ + ПАСПОРТ ТЕСТУВАННЯ ПРИСТРОЮ -->
				<div class="lg:col-span-5 space-y-4">
					<div
						class="relative aspect-[4/3] rounded-2xl bg-slate-100 border border-slate-200 overflow-hidden"
					>
						<img
							src={currentImg}
							alt={product.name}
							onerror={(e) => {
								e.currentTarget.src = fallbackImg;
							}}
							class="w-full h-full object-cover"
						/>
						{#if pricing.discountPct > 0}
							<span
								class="absolute top-3 left-3 px-3 py-1 rounded-xl bg-rose-600 text-white text-xs font-extrabold shadow"
								>Знижка -{pricing.discountPct}%</span
							>
						{/if}
					</div>

					{#if images.length > 1}
						<div class="flex items-center gap-2.5 overflow-x-auto pb-1">
							{#each images as imgUrl, idx}
								<button
									type="button"
									onclick={() => (activeImageIdx = idx)}
									class="w-16 h-16 rounded-xl overflow-hidden border-2 shrink-0 transition {idx ===
									activeImageIdx
										? 'border-emerald-500 shadow'
										: 'border-slate-200 opacity-70 hover:opacity-100'}"
								>
									<img
										src={imgUrl}
										alt=""
										onerror={(e) => {
											e.currentTarget.src = fallbackImg;
										}}
										class="w-full h-full object-cover"
									/>
								</button>
							{/each}
						</div>
					{/if}

					{#if passportList.length > 0}
						<div
							class="rounded-2xl bg-emerald-50/90 border-2 border-emerald-500/30 p-4 space-y-3"
						>
							<div class="flex items-center justify-between">
								<div class="flex items-center gap-2">
									<div
										class="w-7 h-7 rounded-lg bg-emerald-600 text-white flex items-center justify-center"
									>
										<Icon name="shield-check" class="w-4 h-4" />
									</div>
									<div>
										<h4 class="font-extrabold text-xs text-emerald-950 uppercase tracking-wide">
											Паспорт тестування пристрою
										</h4>
										<p class="text-[11px] text-emerald-700">
											Інженерний контроль якості БРЕКЗІТ ТРЕЙД
										</p>
									</div>
								</div>
								<span
									class="px-2 py-0.5 rounded-md bg-emerald-600 text-white text-[10px] font-bold"
									>ПЕРЕВІРЕНО</span
								>
							</div>

							<div class="grid grid-cols-1 gap-1.5">
								{#each passportList as badge}
									<div
										class="flex items-center gap-2 px-3 py-2 rounded-xl bg-white border border-emerald-200/90 text-xs font-semibold text-emerald-900 shadow-sm"
									>
										<span class="text-emerald-600 font-bold">✅</span>
										<span>{badge}</span>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 space-y-2">
						<h4 class="font-bold text-xs text-slate-900 uppercase tracking-wider">
							Характеристики та опис
						</h4>
						<p class="text-xs font-semibold text-slate-700">{product.shortSpecs || ''}</p>
						<p class="text-xs text-slate-600 leading-relaxed">{product.description || ''}</p>
					</div>
				</div>

				<!-- ПРАВА КОЛОНКА: ОПТОВА ШКАЛА B2B + КОНФІГУРАТОР АПГРЕЙДУ + КУПІВЛЯ -->
				<div class="lg:col-span-7 flex flex-col justify-between space-y-5">
					<div class="space-y-5">
						<div>
							<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900 leading-snug">
								{product.name}
							</h2>
						</div>

						<!-- ШКАЛА ОПТОВИХ ЦІН B2B ВІД КІЛЬКОСТІ -->
						<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 space-y-3">
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-extrabold text-slate-900 flex items-center gap-1.5">
									<Icon name="layers" class="w-4 h-4 text-blue-600" />
									Оптові ціни (B2B прайс) від кількості:
								</span>
								<span class="text-[11px] font-semibold text-blue-700"
									>Натисніть для швидкого вибору</span
								>
							</div>

							<div class="grid grid-cols-3 gap-2.5">
								<button
									type="button"
									onclick={() => setQuantity(1)}
									class="p-3 rounded-xl border-2 text-left transition {pricing.activeTier === 1
										? 'border-emerald-500 bg-white shadow-sm'
										: 'border-slate-200 bg-white/60 hover:border-slate-300'}"
								>
									<div class="text-[11px] font-bold text-slate-500">1–2 шт.</div>
									<div class="text-sm sm:text-base font-extrabold text-slate-900 mt-0.5">
										{formatUAH(pricing.retailDiscountedUnit)}
									</div>
									<div class="text-[10px] text-slate-500 mt-0.5">Стандарт / Акція</div>
								</button>

								<button
									type="button"
									onclick={() => setQuantity(3)}
									class="p-3 rounded-xl border-2 text-left transition relative {pricing.activeTier ===
									3
										? 'border-emerald-500 bg-emerald-50/40 shadow-sm'
										: 'border-slate-200 bg-white/60 hover:border-slate-300'}"
								>
									<span
										class="inline-block px-1.5 py-0.5 rounded bg-blue-100 text-blue-800 text-[10px] font-extrabold mb-0.5"
										>-5% ОФІС</span
									>
									<div class="text-[11px] font-bold text-slate-600">від 3 шт.</div>
									<div class="text-sm sm:text-base font-extrabold text-blue-700 mt-0.5">
										{formatUAH(pricing.tier3Unit)}
									</div>
									<div class="text-[10px] text-slate-500 mt-0.5">за одиницю</div>
								</button>

								<button
									type="button"
									onclick={() => setQuantity(5)}
									class="p-3 rounded-xl border-2 text-left transition relative {pricing.activeTier ===
									5
										? 'border-emerald-500 bg-emerald-50/60 shadow-sm'
										: 'border-slate-200 bg-white/60 hover:border-slate-300'}"
								>
									<span
										class="inline-block px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800 text-[10px] font-extrabold mb-0.5"
										>ОПТ B2B</span
									>
									<div class="text-[11px] font-bold text-slate-600">від 5 шт.</div>
									<div class="text-sm sm:text-base font-extrabold text-emerald-700 mt-0.5">
										{formatUAH(pricing.tier5Unit)}
									</div>
									<div class="text-[10px] text-slate-500 mt-0.5">спецпрайс</div>
								</button>
							</div>
						</div>

						<!-- КОНФІГУРАТОР (АПГРЕЙД) ПЕРЕД ПОКУПКОЮ -->
						{#if upgradesList.length > 0}
							<div class="rounded-2xl border-2 border-amber-400/50 bg-amber-50/40 p-4 space-y-3">
								<div class="flex items-center gap-2">
									<div
										class="w-7 h-7 rounded-lg bg-amber-500 text-slate-950 flex items-center justify-center"
									>
										<Icon name="wrench" class="w-4 h-4" />
									</div>
									<div>
										<h4 class="font-extrabold text-xs sm:text-sm text-slate-900">
											Конфігуратор (Апгрейд перед покупкою)
										</h4>
										<p class="text-[11px] text-slate-600">
											Наші інженери встановлять обрані комплектуючі перед відправкою
										</p>
									</div>
								</div>

								<div class="space-y-2">
									{#each upgradesList as upg (upg.id)}
										{@const isChecked = selectedUpgradeIds.includes(upg.id)}
										<label
											class="flex items-center justify-between gap-3 p-3 rounded-xl border cursor-pointer transition {isChecked
												? 'bg-white border-emerald-500 shadow-sm ring-1 ring-emerald-500/30'
												: 'bg-white/80 border-slate-200 hover:border-slate-300'}"
										>
											<div class="flex items-center gap-3">
												<input
													type="checkbox"
													checked={isChecked}
													onchange={() => toggleUpgrade(upg.id)}
													class="w-4 h-4 rounded accent-emerald-600"
												/>
												<span class="text-xs sm:text-sm font-semibold text-slate-800"
													>{upg.label}</span
												>
											</div>
											<span class="text-xs font-extrabold text-emerald-700 whitespace-nowrap"
												>+{formatUAH(upg.price)}</span
											>
										</label>
									{/each}
								</div>
							</div>
						{/if}
					</div>

					<!-- ПІДСУМКОВИЙ БЛОК ЦІНИ, КІЛЬКОСТІ ТА КНОПКИ КУПІВЛІ -->
					<div class="rounded-2xl bg-slate-900 text-white p-5 space-y-4 shadow-xl">
						<div class="flex flex-wrap items-center justify-between gap-4">
							<div>
								<div class="text-[11px] text-slate-400 mb-1">Кількість одиниць:</div>
								<div
									class="inline-flex items-center rounded-xl bg-slate-800 border border-slate-700 p-1"
								>
									<button
										type="button"
										onclick={() => setQuantity(qty - 1)}
										class="w-8 h-8 rounded-lg hover:bg-slate-700 font-bold text-base flex items-center justify-center"
										>−</button
									>
									<input
										type="number"
										min="1"
										max={product.stock || 99}
										value={qty}
										onchange={(e) => setQuantity(e.currentTarget.value)}
										class="w-12 bg-transparent text-center font-extrabold text-sm focus:outline-none"
									/>
									<button
										type="button"
										onclick={() => setQuantity(qty + 1)}
										class="w-8 h-8 rounded-lg hover:bg-slate-700 font-bold text-base flex items-center justify-center"
										>+</button
									>
								</div>
							</div>

							<div class="text-right ml-auto">
								<div class="text-xs text-emerald-400 font-semibold">{pricing.tierLabel}</div>
								{#if pricing.upgradesSumPerUnit > 0}
									<div class="text-[11px] text-slate-300">
										База {formatUAH(pricing.activeDeviceUnit)} + Апгрейд {formatUAH(
											pricing.upgradesSumPerUnit
										)} / шт.
									</div>
								{:else}
									<div class="text-[11px] text-slate-400">
										{formatUAH(pricing.finalUnitWithUpgrades)} за 1 шт.
									</div>
								{/if}
								<div class="text-2xl sm:text-3xl font-extrabold text-white mt-0.5">
									{formatUAH(pricing.lineTotal)}
								</div>
								{#if pricing.totalSavings > 0}
									<div class="text-[11px] text-amber-300 font-semibold">
										Ваша вигода: {formatUAH(pricing.totalSavings)}
									</div>
								{/if}
							</div>
						</div>

						<div class="grid sm:grid-cols-2 gap-3 pt-1">
							<button
								type="button"
								onclick={() => onAddToCart?.(product, qty, selectedUpgradeIds, false)}
								class="w-full py-3.5 px-4 rounded-xl bg-slate-800 hover:bg-slate-700 border border-slate-600 text-white font-bold text-xs sm:text-sm flex items-center justify-center gap-2 transition"
							>
								<Icon name="shopping-cart" class="w-4 h-4 text-emerald-400" />
								Додати в кошик
							</button>
							<button
								type="button"
								onclick={() => onAddToCart?.(product, qty, selectedUpgradeIds, true)}
								class="w-full py-3.5 px-4 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-extrabold text-xs sm:text-sm flex items-center justify-center gap-2 transition shadow-lg shadow-emerald-500/20"
							>
								<Icon name="zap" class="w-4 h-4" />
								Купити зараз
							</button>
						</div>
					</div>
				</div>
			</div>
		</div>
	</div>
{/if}
