<script>
	import Icon from '../Icon.svelte';
	import BarcodeScannerModal from './BarcodeScannerModal.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import {
		createFallbackSvg,
		formatUAH,
		getProductFullUnitCost,
		resizeImageFileToDataUrl
	} from '$lib/utils.js';

	let {
		open = false,
		editingProduct = null,
		initialCodes = null,
		canViewCosts = true,
		categories = [],
		products = [],
		onClose,
		onSaved,
		onSwitchProduct
	} = $props();

	let draft = $state(null);
	let photoUrlInput = $state('');
	let newPassportInput = $state('');
	let newUpgradeLabel = $state('');
	let newUpgradePrice = $state('');
	let saving = $state(false);
	let pickerScannerOpen = $state(false);
	let pickerTarget = $state('barcode');

	const passportPresets = [
		'Батарея 85%+',
		'S.M.A.R.T. диска OK',
		'Всі порти PoE перевірені',
		'Гарантія 6 міс.',
		'Стрес-тест FurMark/AIDA64 OK',
		'Гарантія 12 міс.'
	];

	const upgradePacks = {
		laptop: [
			{ label: '+16 ГБ ОЗП (разом 32 ГБ DDR4)', price: 1100 },
			{ label: 'Замінити SSD на 1 ТБ NVMe', price: 2100 },
			{ label: 'Лазерне гравіювання української клавіатури', price: 300 },
			{ label: 'Кабель/перехідник з британської вилки UK на розетку EU', price: 150 }
		],
		server: [
			{ label: '+64 ГБ DDR4 ECC Reg серверної памʼяті', price: 3200 },
			{ label: 'Додати 2x 960 ГБ Enterprise SSD у кошиках', price: 6400 },
			{ label: 'Комплект телескопічних рейок у стійку 19"', price: 2400 },
			{ label: '2x Кабелі живлення C13 під розетку EU', price: 300 }
		],
		appliance: [
			{ label: 'Перехідник з британської вилки UK на розетку EU (16A із заземленням)', price: 160 }
		],
		foster: [
			{ label: 'Додати 2 полиці GN 2/1 з нержавіючої сталі + направляючі', price: 2400 },
			{ label: 'Комплект посилених промислових коліс із стопорами', price: 1850 },
			{ label: 'Промисловий силовий кабель/перехідник UK → EU (16A із заземленням)', price: 350 }
		]
	};

	$effect(() => {
		if (open) {
			const defaultCat = categories[0] || {
				id: 'cat-default',
				name: 'Інше',
				subcategories: ['Загальне']
			};
			if (editingProduct) {
				draft = JSON.parse(JSON.stringify(editingProduct));
				draft.barcode = draft.barcode || '';
				draft.qrCode = draft.qrCode || '';
				if (!Array.isArray(draft.images)) draft.images = [];
				if (!Array.isArray(draft.testingPassport)) draft.testingPassport = [];
				if (!Array.isArray(draft.upgrades)) draft.upgrades = [];
			} else {
				draft = {
					id: null,
					sku: 'BT-' + Math.floor(1000 + Math.random() * 9000),
					barcode: initialCodes?.barcode || '',
					qrCode: initialCodes?.qrCode || '',
					name: '',
					categoryId: defaultCat.id,
					subcategory: defaultCat.subcategories?.[0] || '',
					condition: 'Вживаний',
					stock: 5,
					shortSpecs: '',
					description: '',
					price: 12000,
					discountPercent: 0,
					wholesalePrice: 10800,
					purchasePrice: canViewCosts ? 8000 : 0,
					shippingCost: canViewCosts ? 600 : 0,
					repairCost: canViewCosts ? 300 : 0,
					expenseNote: '',
					images: [],
					testingPassport: ['Гарантія 6 міс.'],
					upgrades: []
				};
			}
			photoUrlInput = '';
			newPassportInput = '';
			newUpgradeLabel = '';
			newUpgradePrice = '';
		}
	});

	let duplicateProduct = $derived.by(() => {
		if (!draft || !draft.sku) return null;
		const norm = draft.sku.trim().toLowerCase();
		if (!norm) return null;
		return (
			products.find(
				(p) => p.id !== draft.id && String(p.sku || '').trim().toLowerCase() === norm
			) || null
		);
	});

	let selectedCategoryObj = $derived(
		draft ? categories.find((c) => c.id === draft.categoryId) || categories[0] : null
	);
	let subcats = $derived(
		selectedCategoryObj && Array.isArray(selectedCategoryObj.subcategories)
			? selectedCategoryObj.subcategories
			: []
	);

	let fullCost = $derived(draft ? getProductFullUnitCost(draft) : 0);
	let clampedDisc = $derived(
		draft ? Math.min(90, Math.max(0, Number(draft.discountPercent) || 0)) : 0
	);
	let finalSalePrice = $derived(
		draft ? Math.round((Number(draft.price) || 0) * (1 - clampedDisc / 100)) : 0
	);
	let netProfit = $derived(finalSalePrice - fullCost);
	let marginPct = $derived(fullCost > 0 ? Math.round((netProfit / fullCost) * 100) : 100);

	function handleCategoryChange(e) {
		const newCatId = e.currentTarget.value;
		draft.categoryId = newCatId;
		const catObj = categories.find((c) => c.id === newCatId);
		draft.subcategory = catObj?.subcategories?.[0] || '';
	}

	async function handlePhotoUpload(e) {
		const files = Array.from(e.currentTarget.files || []);
		if (!files.length || !draft) return;
		for (const file of files) {
			try {
				const dataUrl = await resizeImageFileToDataUrl(file, 720, 0.72);
				draft.images = [...draft.images, dataUrl];
			} catch {
				showToast('Помилка обробки зображення ' + file.name, 'error');
			}
		}
		e.currentTarget.value = '';
		showToast(`Додано фото: ${files.length} шт. (оптимізовано Canvas 720px)`);
	}

	function addPhotoByUrl() {
		if (!photoUrlInput.trim() || !draft) return;
		draft.images = [...draft.images, photoUrlInput.trim()];
		photoUrlInput = '';
	}

	function makePhotoPrimary(idx) {
		if (!draft || idx <= 0) return;
		const copy = [...draft.images];
		const [chosen] = copy.splice(idx, 1);
		copy.unshift(chosen);
		draft.images = copy;
	}

	function removePhoto(idx) {
		draft.images = draft.images.filter((_, i) => i !== idx);
	}

	function addPassportBadge(preset = null) {
		const text = (preset ?? newPassportInput).trim();
		if (!text || !draft) return;
		if (!draft.testingPassport.includes(text)) {
			draft.testingPassport = [...draft.testingPassport, text];
		}
		if (!preset) newPassportInput = '';
	}

	function removePassportBadge(idx) {
		draft.testingPassport = draft.testingPassport.filter((_, i) => i !== idx);
	}

	function addUpgradeOption() {
		if (!newUpgradeLabel.trim() || !draft) {
			showToast('Введіть назву опції апгрейду', 'error');
			return;
		}
		draft.upgrades = [
			...draft.upgrades,
			{
				id: 'upg-' + Date.now() + '-' + Math.floor(Math.random() * 999),
				label: newUpgradeLabel.trim(),
				price: Math.max(0, Number(newUpgradePrice) || 0)
			}
		];
		newUpgradeLabel = '';
		newUpgradePrice = '';
	}

	function addPresetPack(packType) {
		const items = upgradePacks[packType] || [];
		const next = [...draft.upgrades];
		items.forEach((item) => {
			if (!next.some((u) => u.label === item.label)) {
				next.push({
					id: 'upg-' + Date.now() + '-' + Math.floor(Math.random() * 9999),
					label: item.label,
					price: item.price
				});
			}
		});
		draft.upgrades = next;
	}

	function removeUpgrade(idx) {
		draft.upgrades = draft.upgrades.filter((_, i) => i !== idx);
	}

	async function handleSave(e) {
		e.preventDefault();
		if (!draft.sku.trim() || !draft.name.trim()) {
			showToast('Заповніть обовʼязкові поля SKU та Назву товару', 'error');
			return;
		}
		if (duplicateProduct) {
			showToast(
				`Артикул SKU "${draft.sku}" вже зайнятий товаром "${duplicateProduct.name}"! Змініть артикул.`,
				'error'
			);
			return;
		}

		saving = true;
		try {
			const payload = {
				...draft,
				sku: draft.sku.trim(),
				barcode: String(draft.barcode || '').trim(),
				qrCode: String(draft.qrCode || '').trim(),
				name: draft.name.trim(),
				price: Number(draft.price) || 0,
				discountPercent: Math.min(90, Math.max(0, Math.round(Number(draft.discountPercent) || 0))),
				wholesalePrice: Number(draft.wholesalePrice) || 0,
				purchasePrice: Number(draft.purchasePrice) || 0,
				shippingCost: Number(draft.shippingCost) || 0,
				repairCost: Number(draft.repairCost) || 0,
				stock: Number(draft.stock) || 0
			};

			if (draft.id) {
				await api.updateProduct(draft.id, payload);
				showToast(`Товар ${payload.sku} успішно оновлено!`);
			} else {
				await api.createProduct(payload);
				showToast(`Новий товар ${payload.sku} додано до бази!`);
			}
			await onSaved?.();
			onClose?.();
		} catch (err) {
			showToast(err.message || 'Помилка збереження товару', 'error');
		} finally {
			saving = false;
		}
	}
</script>

{#if open && draft}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) onClose?.();
		}}
		class="fixed inset-0 z-[55] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-3 sm:p-5"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-4xl max-h-[92vh] flex flex-col overflow-hidden border border-slate-200"
		>
			<div class="px-6 py-4 bg-slate-900 text-white flex items-center justify-between">
				<h3 class="font-extrabold text-sm sm:text-base">
					{draft.id
						? `✏️ Редагування товару: ${draft.sku}`
						: '➕ Додати новий товар до бази магазину'}
				</h3>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<div class="p-5 sm:p-6 overflow-y-auto flex-1">
				<form onsubmit={handleSave} class="space-y-6">
					<!-- 1. ОСНОВНА ІНФОРМАЦІЯ ТА ПЕРЕВІРКА SKU -->
					<div class="grid sm:grid-cols-12 gap-4">
						<div class="sm:col-span-4">
							<label class="block text-xs font-extrabold text-slate-800 mb-1" for="pfSku"
								>Артикул (SKU) *</label
							>
							<input
								id="pfSku"
								type="text"
								required
								bind:value={draft.sku}
								placeholder="BT-LAP-5520"
								class={duplicateProduct
									? 'w-full px-3.5 py-2.5 rounded-xl border-2 border-rose-500 bg-rose-50 text-xs font-mono font-bold text-rose-900 focus:outline-none'
									: 'w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:border-emerald-500'}
							/>
						</div>

						<div class="sm:col-span-8">
							<label class="block text-xs font-extrabold text-slate-800 mb-1" for="pfName"
								>Назва товару *</label
							>
							<input
								id="pfName"
								type="text"
								required
								bind:value={draft.name}
								placeholder="Наприклад: Ноутбук Dell Latitude 5520 15.6 FHD IPS (i5-1145G7 / 16GB / 256GB)"
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold focus:outline-none focus:border-emerald-500"
							/>
						</div>

						{#if duplicateProduct}
							<div
								class="sm:col-span-12 p-3.5 rounded-xl bg-rose-100 border-2 border-rose-400 text-rose-950 text-xs leading-relaxed"
							>
								<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
									<span>
										⚠️ <strong>Увага!</strong> Артикул (SKU) «<strong>{draft.sku.trim()}</strong>»
										вже існує в базі (товар: «<strong>{duplicateProduct.name}</strong>»). Змініть SKU
										або відкрийте існуючий товар для редагування!
									</span>
									<button
										type="button"
										onclick={() => onSwitchProduct?.(duplicateProduct)}
										class="shrink-0 px-3 py-1.5 rounded-lg bg-rose-700 hover:bg-rose-800 text-white font-bold text-[11px]"
									>
										Відкрити цей товар
									</button>
								</div>
							</div>
						{/if}

						<!-- Штрих-код та QR-код (необов'язкові поля, підтримують сканування) -->
						<div class="sm:col-span-6">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfBarcode">
								Штрих-код (EAN / Code-128 / UPC — необов'язково)
							</label>
							<div class="flex gap-1.5">
								<input
									id="pfBarcode"
									type="text"
									bind:value={draft.barcode}
									placeholder="Відскануйте або залиште порожнім..."
									class="flex-1 px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-mono font-bold focus:outline-none focus:border-emerald-500"
								/>
								<button
									type="button"
									onclick={() => {
										pickerTarget = 'barcode';
										pickerScannerOpen = true;
									}}
									class="px-3 py-2 rounded-xl bg-slate-900 hover:bg-emerald-600 text-white text-[11px] font-extrabold shrink-0 flex items-center gap-1 transition"
									title="Відсканувати штрих-код камерою або з фото"
								>
									<Icon name="barcode" class="w-3.5 h-3.5" />
									<span>Сканувати</span>
								</button>
							</div>
						</div>

						<div class="sm:col-span-6">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfQrCode">
								QR-код товару (необов'язково)
							</label>
							<div class="flex gap-1.5">
								<input
									id="pfQrCode"
									type="text"
									bind:value={draft.qrCode}
									placeholder="Відскануйте QR або залиште порожнім..."
									class="flex-1 px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-mono font-bold focus:outline-none focus:border-emerald-500"
								/>
								<button
									type="button"
									onclick={() => {
										pickerTarget = 'qrCode';
										pickerScannerOpen = true;
									}}
									class="px-3 py-2 rounded-xl bg-slate-900 hover:bg-emerald-600 text-white text-[11px] font-extrabold shrink-0 flex items-center gap-1 transition"
									title="Відсканувати QR-код камерою або з фото"
								>
									<Icon name="qr-code" class="w-3.5 h-3.5" />
									<span>Сканувати</span>
								</button>
							</div>
						</div>

						<div class="sm:col-span-4">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfCat"
								>Категорія *</label
							>
							<select
								id="pfCat"
								value={draft.categoryId}
								onchange={handleCategoryChange}
								class="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold bg-white"
							>
								{#each categories as c (c.id)}
									<option value={c.id}>{c.name}</option>
								{/each}
							</select>
						</div>

						<div class="sm:col-span-4">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfSub"
								>Підкатегорія</label
							>
							<select
								id="pfSub"
								bind:value={draft.subcategory}
								class="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold bg-white"
							>
								{#if subcats.length > 0}
									{#each subcats as s}
										<option value={s}>{s}</option>
									{/each}
								{:else}
									<option value="">Загальна</option>
								{/if}
							</select>
						</div>

						<div class="sm:col-span-2">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfCond">Стан</label>
							<select
								id="pfCond"
								bind:value={draft.condition}
								class="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold bg-white"
							>
								<option value="Вживаний">Вживаний</option>
								<option value="Новий">Новий</option>
							</select>
						</div>

						<div class="sm:col-span-2">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfStock"
								>Залишок (шт.)</label
							>
							<input
								id="pfStock"
								type="number"
								min="0"
								bind:value={draft.stock}
								class="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-bold"
							/>
						</div>

						<div class="sm:col-span-12">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfSpecs">
								Короткі технічні характеристики (відображаються на картці)
							</label>
							<input
								id="pfSpecs"
								type="text"
								bind:value={draft.shortSpecs}
								placeholder="Intel Core i5-1145G7 • 16 ГБ DDR4 • 256 ГБ NVMe • 15.6 FHD IPS • Win 11 Pro"
								class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs"
							/>
						</div>

						<div class="sm:col-span-12">
							<label class="block text-xs font-bold text-slate-700 mb-1" for="pfDesc"
								>Детальний опис товару</label
							>
							<textarea
								id="pfDesc"
								rows="2"
								bind:value={draft.description}
								placeholder="Походження техніки, особливості моделі, комплектація..."
								class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs"
							></textarea>
						</div>
					</div>

					<!-- 2. ЦІНОУТВОРЕННЯ ДЛЯ ВІТРИНИ -->
					<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 space-y-3">
						<h4
							class="font-extrabold text-xs uppercase tracking-wider text-slate-800 flex items-center gap-1.5"
						>
							<Icon name="tag" class="w-4 h-4 text-emerald-600" />
							Ціноутворення для вітрини магазину та B2B
						</h4>
						<div class="grid sm:grid-cols-4 gap-3">
							<div>
								<label class="block text-[11px] font-bold text-slate-600 mb-1" for="pfPrice">
									Базова роздрібна ціна (грн) *
								</label>
								<input
									id="pfPrice"
									type="number"
									min="0"
									required
									bind:value={draft.price}
									class="w-full px-3 py-2 rounded-xl border border-slate-300 text-xs font-extrabold"
								/>
							</div>
							<div>
								<label class="block text-[11px] font-bold text-slate-600 mb-1" for="pfDisc">
									Акційна знижка (%)
								</label>
								<input
									id="pfDisc"
									type="number"
									min="0"
									max="90"
									bind:value={draft.discountPercent}
									class="w-full px-3 py-2 rounded-xl border border-slate-300 text-xs font-extrabold text-rose-600"
								/>
							</div>
							<div>
								<div class="block text-[11px] font-bold text-slate-600 mb-1">
									Фінальна ціна на вітрині
								</div>
								<div
									class="px-3 py-2 rounded-xl bg-emerald-100/80 border border-emerald-300 text-xs font-extrabold text-emerald-950"
								>
									{formatUAH(finalSalePrice)}
								</div>
							</div>
							<div>
								<label class="block text-[11px] font-bold text-blue-700 mb-1" for="pfWh">
									Оптова ціна B2B від 5 шт. (грн)
								</label>
								<input
									id="pfWh"
									type="number"
									min="0"
									bind:value={draft.wholesalePrice}
									class="w-full px-3 py-2 rounded-xl border border-blue-300 bg-blue-50/40 text-xs font-extrabold text-blue-900"
								/>
							</div>
						</div>
					</div>

					<!-- 3. ЗАКРИТИЙ БЛОК АДМІНІСТРАТОРА: СОБІВАРТІСТЬ -->
					{#if canViewCosts}
					<div class="rounded-2xl bg-amber-50/70 border-2 border-amber-400/60 p-4 space-y-4">
						<div class="flex items-center justify-between">
							<h4
								class="font-extrabold text-xs uppercase tracking-wider text-amber-950 flex items-center gap-1.5"
							>
								<Icon name="lock" class="w-4 h-4 text-amber-700" />
								🔒 Внутрішня собівартість та витрати (бачить ТІЛЬКИ адміністратор)
							</h4>
							<span
								class="px-2 py-0.5 rounded bg-amber-200 text-amber-900 text-[10px] font-bold"
								>ПРИХОВАНО ВІД ПОКУПЦІВ</span
							>
						</div>

						<div class="grid sm:grid-cols-3 gap-3">
							<div>
								<label class="block text-[11px] font-bold text-slate-700 mb-1" for="pfPur">
									Ціна закупки товару (грн)
								</label>
								<input
									id="pfPur"
									type="number"
									min="0"
									bind:value={draft.purchasePrice}
									class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs font-bold"
								/>
							</div>
							<div>
								<label class="block text-[11px] font-bold text-slate-700 mb-1" for="pfShip">
									Перевезення / доставка з UK/ЄС (грн)
								</label>
								<input
									id="pfShip"
									type="number"
									min="0"
									bind:value={draft.shippingCost}
									class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs font-bold"
								/>
							</div>
							<div>
								<label class="block text-[11px] font-bold text-slate-700 mb-1" for="pfRep">
									Ремонт, ТО, комплектуючі (грн)
								</label>
								<input
									id="pfRep"
									type="number"
									min="0"
									bind:value={draft.repairCost}
									class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs font-bold"
								/>
							</div>
						</div>

						<div>
							<label class="block text-[11px] font-bold text-slate-700 mb-1" for="pfExpNote">
								Коментар до витрат (для внутрішнього обліку сервісу)
							</label>
							<input
								id="pfExpNote"
								type="text"
								bind:value={draft.expenseNote}
								placeholder="Наприклад: заміна термопасти MX-6, новий блок живлення, ущільнювачі..."
								class="w-full px-3.5 py-2 rounded-xl border border-amber-300 bg-white text-xs"
							/>
						</div>

						<div
							class="rounded-xl bg-slate-900 text-white p-3.5 flex flex-wrap items-center justify-between gap-3 text-xs"
						>
							<div>
								<span class="text-slate-400">Повна собівартість:</span>
								<strong class="ml-1 text-amber-300 text-sm">{formatUAH(fullCost)}</strong>
							</div>
							<div class="text-slate-500">→</div>
							<div>
								<span class="text-slate-400">Ціна продажу зі знижкою:</span>
								<strong class="ml-1 text-white text-sm">{formatUAH(finalSalePrice)}</strong>
							</div>
							<div class="text-slate-500">→</div>
							<div>
								<span class="text-slate-400">Реальний чистий прибуток з 1 шт.:</span>
								<span
									class="ml-1 text-base font-extrabold {netProfit >= 0
										? 'text-emerald-400'
										: 'text-rose-400'}"
								>
									{netProfit >= 0 ? '+' : ''}{formatUAH(netProfit)} ({marginPct}%)
								</span>
							</div>
						</div>
					</div>
					{/if}

					<!-- 4. ФОТОГРАФІЇ ТОВАРУ -->
					<div class="rounded-2xl bg-white border border-slate-200 p-4 space-y-3">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h4
								class="font-extrabold text-xs uppercase tracking-wider text-slate-800 flex items-center gap-1.5"
							>
								<Icon name="image" class="w-4 h-4 text-emerald-600" />
								Фотографії товару ({draft.images.length})
							</h4>
							<span class="text-[11px] text-slate-500"
								>Автоматичне стиснення до 720px JPEG для швидкої роботи бази</span
							>
						</div>

						<div class="grid sm:grid-cols-12 gap-2.5">
							<label
								class="sm:col-span-5 flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-emerald-50 hover:bg-emerald-100 border-2 border-dashed border-emerald-400 text-emerald-900 text-xs font-bold cursor-pointer transition"
							>
								<Icon name="upload" class="w-4 h-4" />
								<span>Завантажити фото з ПК / Телефону</span>
								<input
									type="file"
									accept="image/*"
									multiple
									onchange={handlePhotoUpload}
									class="hidden"
								/>
							</label>

							<div class="sm:col-span-7 flex gap-2">
								<input
									type="url"
									bind:value={photoUrlInput}
									placeholder="Або вставте пряме посилання URL на фото (https://...)"
									class="flex-1 px-3 py-2 rounded-xl border border-slate-300 text-xs"
								/>
								<button
									type="button"
									onclick={addPhotoByUrl}
									class="px-3.5 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-white text-xs font-bold shrink-0"
								>
									Додати URL
								</button>
							</div>
						</div>

						{#if draft.images.length > 0}
							<div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-2">
								{#each draft.images as img, idx}
									{@const fb = createFallbackSvg(draft.sku)}
									<div
										class="relative group rounded-xl border-2 {idx === 0
											? 'border-emerald-500'
											: 'border-slate-200'} overflow-hidden bg-slate-100 aspect-[4/3]"
									>
										<img
											src={img}
											alt=""
											onerror={(e) => {
												e.currentTarget.src = fb;
											}}
											class="w-full h-full object-cover"
										/>
										{#if idx === 0}
											<span
												class="absolute top-1.5 left-1.5 px-2 py-0.5 rounded bg-emerald-600 text-white text-[10px] font-extrabold"
												>Головне</span
											>
										{:else}
											<button
												type="button"
												onclick={() => makePhotoPrimary(idx)}
												class="absolute top-1.5 left-1.5 px-2 py-0.5 rounded bg-slate-900/80 hover:bg-emerald-600 text-white text-[10px] font-bold"
											>
												Зробити головним
											</button>
										{/if}
										<button
											type="button"
											onclick={() => removePhoto(idx)}
											class="absolute top-1.5 right-1.5 w-6 h-6 rounded-lg bg-rose-600 text-white text-xs font-bold flex items-center justify-center"
										>
											✕
										</button>
									</div>
								{/each}
							</div>
						{:else}
							<p class="text-xs text-slate-400 italic">
								Фото ще не додано — на вітрині буде показано фірмову SVG-заставку з артикулом SKU.
							</p>
						{/if}
					</div>

					<!-- 5. РЕДАКТОР ПАСПОРТА ТЕСТУВАННЯ -->
					<div class="rounded-2xl bg-emerald-50/50 border border-emerald-200 p-4 space-y-3">
						<h4
							class="font-extrabold text-xs uppercase tracking-wider text-emerald-950 flex items-center gap-1.5"
						>
							<Icon name="shield-check" class="w-4 h-4 text-emerald-600" />
							Паспорт тестування пристрою (зелені бейджі довіри)
						</h4>

						<div class="flex flex-wrap gap-1.5">
							{#each passportPresets as tpl}
								<button
									type="button"
									onclick={() => addPassportBadge(tpl)}
									class="px-2.5 py-1 rounded-lg bg-white hover:bg-emerald-100 border border-emerald-300 text-emerald-900 text-[11px] font-semibold transition"
								>
									+ {tpl}
								</button>
							{/each}
						</div>

						<div class="flex gap-2">
							<input
								type="text"
								bind:value={newPassportInput}
								placeholder="Власний пункт тестування (напр. Замінено термопасту Arctic MX-6)"
								class="flex-1 px-3 py-2 rounded-xl border border-emerald-300 text-xs bg-white"
							/>
							<button
								type="button"
								onclick={() => addPassportBadge()}
								class="px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold"
							>
								Додати
							</button>
						</div>

						<div class="flex flex-wrap gap-2">
							{#each draft.testingPassport as b, idx}
								<span
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-white border border-emerald-300 text-xs font-bold text-emerald-900 shadow-sm"
								>
									<span>✅ {b}</span>
									<button
										type="button"
										onclick={() => removePassportBadge(idx)}
										class="text-rose-500 hover:text-rose-700 font-extrabold ml-1">✕</button
									>
								</span>
							{/each}
						</div>
					</div>

					<!-- 6. РЕДАКТОР КОНФІГУРАТОРА АПГРЕЙДУ -->
					<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 space-y-3">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h4
								class="font-extrabold text-xs uppercase tracking-wider text-slate-800 flex items-center gap-1.5"
							>
								<Icon name="wrench" class="w-4 h-4 text-amber-600" />
								Опції Конфігуратора (Апгрейд у картці товару)
							</h4>
							<div class="flex flex-wrap gap-1.5">
								<button
									type="button"
									onclick={() => addPresetPack('laptop')}
									class="px-2.5 py-1 rounded-lg bg-amber-100 hover:bg-amber-200 text-amber-900 text-[11px] font-bold"
								>
									+ Набір для Ноутбука/ПК
								</button>
								<button
									type="button"
									onclick={() => addPresetPack('server')}
									class="px-2.5 py-1 rounded-lg bg-blue-100 hover:bg-blue-200 text-blue-900 text-[11px] font-bold"
								>
									+ Набір для Сервера
								</button>
								<button
									type="button"
									onclick={() => addPresetPack('foster')}
									class="px-2.5 py-1 rounded-lg bg-cyan-100 hover:bg-cyan-200 text-cyan-950 text-[11px] font-bold"
								>
									+ Набір для Холодильника Foster
								</button>
								<button
									type="button"
									onclick={() => addPresetPack('appliance')}
									class="px-2.5 py-1 rounded-lg bg-slate-200 hover:bg-slate-300 text-slate-800 text-[11px] font-bold"
								>
									+ Перехідник UK→EU
								</button>
							</div>
						</div>

						<div class="grid sm:grid-cols-12 gap-2">
							<input
								type="text"
								bind:value={newUpgradeLabel}
								placeholder="Назва опції (напр. +16 ГБ ОЗП DDR4)"
								class="sm:col-span-8 px-3 py-2 rounded-xl border border-slate-300 text-xs bg-white"
							/>
							<input
								type="number"
								min="0"
								bind:value={newUpgradePrice}
								placeholder="Ціна, грн"
								class="sm:col-span-2 px-3 py-2 rounded-xl border border-slate-300 text-xs font-bold bg-white"
							/>
							<button
								type="button"
								onclick={addUpgradeOption}
								class="sm:col-span-2 px-3 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold"
							>
								Додати опцію
							</button>
						</div>

						<div class="space-y-1.5">
							{#if draft.upgrades.length === 0}
								<p class="text-xs text-slate-400 italic">
									Опцій апгрейду немає (товар продається у базовій комплектації).
								</p>
							{:else}
								{#each draft.upgrades as u, idx}
									<div
										class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-white border border-slate-200 text-xs"
									>
										<span class="font-semibold text-slate-800">{u.label}</span>
										<div class="flex items-center gap-3">
											<span class="font-extrabold text-emerald-700">+{formatUAH(u.price)}</span>
											<button
												type="button"
												onclick={() => removeUpgrade(idx)}
												class="text-rose-500 hover:text-rose-700 font-bold">Видалити</button
											>
										</div>
									</div>
								{/each}
							{/if}
						</div>
					</div>

					<div class="flex flex-wrap items-center justify-end gap-3 pt-3 border-t border-slate-200">
						<button
							type="button"
							onclick={() => onClose?.()}
							class="px-5 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-bold"
						>
							Скасувати
						</button>
						<button
							type="submit"
							disabled={saving}
							class="px-6 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white text-xs sm:text-sm font-extrabold shadow-lg shadow-emerald-600/20"
						>
							{saving ? 'Збереження...' : '💾 Зберегти товар у базі'}
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
{/if}

<BarcodeScannerModal
	open={pickerScannerOpen}
	mode="picker"
	{pickerTarget}
	onClose={() => (pickerScannerOpen = false)}
	onCodePicked={({ code }) => {
		if (!draft) return;
		if (pickerTarget === 'qrCode') {
			draft.qrCode = code;
		} else {
			draft.barcode = code;
		}
	}}
/>
