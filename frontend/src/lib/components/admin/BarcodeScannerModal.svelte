<script>
	import { onDestroy } from 'svelte';
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import { calculateProductPricing, createFallbackSvg, formatUAH } from '$lib/utils.js';

	let {
		open = false,
		mode = 'warehouse', // 'warehouse' | 'picker'
		pickerTarget = 'barcode', // 'barcode' | 'qrCode'
		onClose,
		onCodePicked,
		onCreateProductWithCode,
		onEditProduct,
		onFilterByCode,
		onStockChanged
	} = $props();

	const SCANNER_REGION_ID = 'brexitradeQrBarcodeReaderRegion';

	let manualCode = $state('');
	let cameraActive = $state(false);
	let cameraStarting = $state(false);
	let cameraError = $state('');
	let lastScannedCode = $state('');
	let lastScannedIsQR = $state(false);
	let lastFormatLabel = $state('');

	let lookupLoading = $state(false);
	let matchedProducts = $state([]);
	let lookupDone = $state(false);

	let manualInputEl = $state(null);
	let imageFileInputEl = $state(null);
	let html5QrInstance = null;

	$effect(() => {
		if (open) {
			manualCode = '';
			cameraError = '';
			lastScannedCode = '';
			lastScannedIsQR = pickerTarget === 'qrCode';
			lastFormatLabel = '';
			matchedProducts = [];
			lookupDone = false;
			setTimeout(() => manualInputEl?.focus(), 60);
		} else {
			stopCamera();
		}
	});

	onDestroy(() => {
		stopCamera();
	});

	async function stopCamera() {
		if (html5QrInstance) {
			try {
				if (cameraActive) {
					await html5QrInstance.stop();
				}
				html5QrInstance.clear();
			} catch {
				// ignore stop errors
			}
			html5QrInstance = null;
		}
		cameraActive = false;
		cameraStarting = false;
	}

	async function startCamera() {
		cameraError = '';
		cameraStarting = true;
		try {
			await stopCamera();
			const mod = await import('html5-qrcode');
			const Html5Qrcode = mod.Html5Qrcode;
			html5QrInstance = new Html5Qrcode(SCANNER_REGION_ID);

			await html5QrInstance.start(
				{ facingMode: 'environment' },
				{
					fps: 10,
					qrbox: { width: 250, height: 160 }
				},
				(decodedText, decodedResult) => {
					const fmtName = decodedResult?.result?.format?.formatName || '';
					handleDetectedCode(decodedText, fmtName);
				},
				() => {
					// frame without code
				}
			);
			cameraActive = true;
		} catch (err) {
			cameraError =
				'Камера недоступна або доступ до неї не надано у браузері. Ви можете сканувати USB-сканером, ввести код вручну або завантажити фото штрих/QR-коду.';
		} finally {
			cameraStarting = false;
		}
	}

	async function handleScanImageFile(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (!file) return;
		cameraError = '';

		try {
			await stopCamera();
			const mod = await import('html5-qrcode');
			const Html5Qrcode = mod.Html5Qrcode;
			const fileScanner = new Html5Qrcode(SCANNER_REGION_ID);
			const result = await fileScanner.scanFileV2(file, false);
			fileScanner.clear();
			const fmtName = result?.result?.format?.formatName || '';
			await handleDetectedCode(result.decodedText, fmtName);
		} catch {
			showToast('Не вдалося розпізнати QR-код або штрих-код на обраному зображенні.', 'error');
		}
	}

	async function handleDetectedCode(rawCode, formatName = '') {
		const code = String(rawCode || '').trim();
		if (!code) return;

		await stopCamera();

		const upperFmt = String(formatName || '').toUpperCase();
		const isQR =
			upperFmt.includes('QR') ||
			(!upperFmt && (code.startsWith('http://') || code.startsWith('https://') || pickerTarget === 'qrCode'));

		lastScannedCode = code;
		lastScannedIsQR = isQR;
		lastFormatLabel = upperFmt || (isQR ? 'QR_CODE' : 'BARCODE');
		manualCode = code;

		if (mode === 'picker') {
			showToast(`Код відскановано: ${code}`);
			onCodePicked?.({ code, isQR, formatName: lastFormatLabel });
			onClose?.();
			return;
		}

		await performLookup(code);
	}

	async function performLookup(codeToSearch) {
		const code = String(codeToSearch || '').trim();
		if (!code) return;
		lookupLoading = true;
		lookupDone = false;
		try {
			const res = await api.lookupProductByCode(code);
			matchedProducts = res.matches || [];
			lookupDone = true;
		} catch (err) {
			showToast(err.message || 'Помилка пошуку за кодом', 'error');
		} finally {
			lookupLoading = false;
		}
	}

	async function handleManualSubmit(e) {
		e.preventDefault();
		const code = manualCode.trim();
		if (!code) return;
		await handleDetectedCode(code, pickerTarget === 'qrCode' ? 'QR_CODE' : '');
	}

	async function handleQuickStockDelta(prod, delta) {
		try {
			const updated = await api.adjustProductStock(prod.id, { delta });
			matchedProducts = matchedProducts.map((p) => (p.id === updated.id ? updated : p));
			showToast(
				`Залишок «${updated.sku}» оновлено: ${updated.stock} шт. (${delta > 0 ? '+' + delta : delta})`
			);
			await onStockChanged?.();
		} catch (err) {
			showToast(err.message || 'Помилка зміни залишку', 'error');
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
		class="fixed inset-0 z-[70] bg-slate-950/80 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-xl overflow-hidden border border-slate-200 flex flex-col max-h-[92vh]"
		>
			<div class="px-5 py-4 bg-slate-900 text-white flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-emerald-500/20 border border-emerald-500/40 text-emerald-400 flex items-center justify-center"
					>
						<Icon name="qr-code" class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-extrabold text-sm">
							{mode === 'picker'
								? pickerTarget === 'qrCode'
									? 'Сканування QR-коду для картки товару'
									: 'Сканування штрих-коду для картки товару'
								: 'Сканер складу: QR-коди та Штрих-коди'}
						</h3>
						<p class="text-[11px] text-slate-400">
							Камера, фото етикетки або USB / Bluetooth лазерний сканер
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<div class="p-5 overflow-y-auto space-y-4 text-xs">
				<!-- 1. Поле для USB/Bluetooth сканера або ручного вводу -->
				<form onsubmit={handleManualSubmit} class="space-y-1.5">
					<label class="block font-extrabold text-slate-800" for="scannerWedgeInput">
						🔫 Піднесіть USB/Bluetooth-сканер або введіть штрих-код / QR-код / SKU:
					</label>
					<div class="flex gap-2">
						<input
							bind:this={manualInputEl}
							id="scannerWedgeInput"
							type="text"
							bind:value={manualCode}
							placeholder="Відскануйте або введіть код та натисніть Enter..."
							class="flex-1 px-3.5 py-2.5 rounded-xl border-2 border-emerald-500/60 font-mono font-bold text-xs focus:outline-none focus:border-emerald-600"
						/>
						<button
							type="submit"
							class="px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-extrabold shrink-0 transition"
						>
							{mode === 'picker' ? 'Записати код' : 'Знайти'}
						</button>
					</div>
				</form>

				<!-- 2. Камера та сканування з фото -->
				<div class="grid sm:grid-cols-2 gap-2.5">
					{#if !cameraActive}
						<button
							type="button"
							disabled={cameraStarting}
							onclick={startCamera}
							class="py-2.5 px-4 rounded-xl bg-slate-900 hover:bg-slate-800 disabled:opacity-60 text-white font-bold flex items-center justify-center gap-2 transition"
						>
							<Icon name="camera" class="w-4 h-4 text-emerald-400" />
							{cameraStarting ? 'Запуск камери...' : 'Увімкнути камеру сканера'}
						</button>
					{:else}
						<button
							type="button"
							onclick={stopCamera}
							class="py-2.5 px-4 rounded-xl bg-rose-600 hover:bg-rose-500 text-white font-bold flex items-center justify-center gap-2 transition"
						>
							<Icon name="x" class="w-4 h-4" />
							Зупинити камеру
						</button>
					{/if}

					<button
						type="button"
						onclick={() => imageFileInputEl?.click()}
						class="py-2.5 px-4 rounded-xl bg-slate-100 hover:bg-slate-200 border border-slate-300 text-slate-800 font-bold flex items-center justify-center gap-2 transition"
					>
						<Icon name="image" class="w-4 h-4 text-blue-600" />
						Сканувати з фото / файлу
					</button>
					<input
						bind:this={imageFileInputEl}
						type="file"
						accept="image/*"
						onchange={handleScanImageFile}
						class="hidden"
					/>
				</div>

				<!-- Контейнер відеопотоку html5-qrcode -->
				<div
					id={SCANNER_REGION_ID}
					class="{cameraActive
						? 'block'
						: 'hidden'} rounded-2xl overflow-hidden border-2 border-emerald-500 bg-slate-950 min-h-[220px]"
				></div>

				{#if cameraError}
					<div class="p-3 rounded-xl bg-amber-50 border border-amber-300 text-amber-950 leading-relaxed">
						⚠️ {cameraError}
					</div>
				{/if}

				<!-- 3. Результат пошуку на складі (у режимі warehouse) -->
				{#if mode === 'warehouse' && lookupLoading}
					<div class="p-6 text-center text-slate-500">Пошук коду у базі PostgreSQL...</div>
				{:else if mode === 'warehouse' && lookupDone}
					<div class="space-y-3 pt-2 border-t border-slate-200">
						<div class="flex items-center justify-between">
							<span class="font-extrabold text-slate-900">
								Відсканований код:
								<span class="font-mono px-2 py-0.5 rounded bg-slate-100 border border-slate-300"
									>{lastScannedCode}</span
								>
							</span>
							{#if lastFormatLabel}
								<span class="px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 text-[10px] font-extrabold">
									{lastFormatLabel}
								</span>
							{/if}
						</div>

						{#if matchedProducts.length > 0}
							<div class="space-y-2.5">
								<div class="text-emerald-700 font-extrabold">
									✅ Знайдено в базі товарів: {matchedProducts.length}
								</div>
								{#each matchedProducts as prod (prod.id)}
									{@const fb = createFallbackSvg(prod.sku)}
									{@const img = Array.isArray(prod.images) && prod.images[0] ? prod.images[0] : fb}
									{@const salePrice = calculateProductPricing(prod, 1, []).retailDiscountedUnit}
									<div
										class="p-3.5 rounded-2xl bg-emerald-50/60 border-2 border-emerald-400/60 space-y-3"
									>
										<div class="flex items-start gap-3">
											<img
												src={img}
												alt=""
												onerror={(e) => {
													e.currentTarget.src = fb;
												}}
												class="w-16 h-14 rounded-xl object-cover border border-slate-200 bg-white shrink-0"
											/>
											<div class="flex-1 min-w-0">
												<div class="flex flex-wrap items-center gap-1.5">
													<span
														class="font-mono font-extrabold px-1.5 py-0.5 rounded bg-slate-900 text-white text-[11px]"
														>SKU: {prod.sku}</span
													>
													{#if prod.barcode}
														<span
															class="font-mono px-1.5 py-0.5 rounded bg-blue-100 text-blue-900 text-[10px] font-bold"
															>Штрих-код: {prod.barcode}</span
														>
													{/if}
													{#if prod.qrCode}
														<span
															class="font-mono px-1.5 py-0.5 rounded bg-purple-100 text-purple-900 text-[10px] font-bold"
															>QR: {prod.qrCode}</span
														>
													{/if}
												</div>
												<div class="font-extrabold text-sm text-slate-900 mt-1 leading-snug">
													{prod.name}
												</div>
												<div class="text-slate-600 mt-0.5">
													Ціна вітрини: <strong>{formatUAH(salePrice)}</strong> • На складі:
													<strong class="text-emerald-700">{prod.stock} шт.</strong>
												</div>
											</div>
										</div>

										<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-emerald-200/70">
											<div class="flex items-center gap-1.5">
												<span class="text-[11px] font-bold text-slate-600">Швидкий склад:</span>
												<button
													type="button"
													onclick={() => handleQuickStockDelta(prod, -1)}
													class="px-2.5 py-1.5 rounded-lg bg-white hover:bg-rose-50 border border-slate-300 font-extrabold text-rose-700"
												>
													−1 шт.
												</button>
												<button
													type="button"
													onclick={() => handleQuickStockDelta(prod, 1)}
													class="px-2.5 py-1.5 rounded-lg bg-white hover:bg-emerald-100 border border-emerald-400 font-extrabold text-emerald-800"
												>
													+1 шт.
												</button>
											</div>

											<div class="flex items-center gap-1.5">
												<button
													type="button"
													onclick={() => {
														onFilterByCode?.(lastScannedCode);
														onClose?.();
													}}
													class="px-3 py-1.5 rounded-lg bg-white border border-slate-300 hover:bg-slate-100 font-bold text-slate-700"
												>
													🔍 У таблиці
												</button>
												<button
													type="button"
													onclick={() => {
														onEditProduct?.(prod);
														onClose?.();
													}}
													class="px-3 py-1.5 rounded-lg bg-slate-900 hover:bg-emerald-600 text-white font-bold transition"
												>
													✏️ Редагувати товар
												</button>
											</div>
										</div>
									</div>
								{/each}
							</div>
						{:else}
							<div class="p-4 rounded-2xl bg-amber-50 border-2 border-amber-300 space-y-3">
								<div class="font-extrabold text-amber-950">
									🆕 Товар із кодом «{lastScannedCode}» ще не зареєстрований у базі.
								</div>
								<p class="text-slate-600 leading-relaxed">
									Ви можете одразу створити нову позицію товару з автоматичним записом цього коду в
									базу даних:
								</p>
								<div class="grid sm:grid-cols-2 gap-2">
									<button
										type="button"
										onclick={() => {
											onCreateProductWithCode?.({ barcode: lastScannedCode, qrCode: '' });
											onClose?.();
										}}
										class="py-2.5 px-3 rounded-xl font-extrabold text-xs transition flex items-center justify-center gap-1.5 {!lastScannedIsQR
											? 'bg-emerald-600 hover:bg-emerald-500 text-white shadow'
											: 'bg-white border border-slate-300 text-slate-800 hover:bg-slate-100'}"
									>
										<Icon name="barcode" class="w-4 h-4" />
										➕ Новий товар (як Штрих-код)
									</button>
									<button
										type="button"
										onclick={() => {
											onCreateProductWithCode?.({ barcode: '', qrCode: lastScannedCode });
											onClose?.();
										}}
										class="py-2.5 px-3 rounded-xl font-extrabold text-xs transition flex items-center justify-center gap-1.5 {lastScannedIsQR
											? 'bg-emerald-600 hover:bg-emerald-500 text-white shadow'
											: 'bg-white border border-slate-300 text-slate-800 hover:bg-slate-100'}"
									>
										<Icon name="qr-code" class="w-4 h-4" />
										➕ Новий товар (як QR-код)
									</button>
								</div>
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
