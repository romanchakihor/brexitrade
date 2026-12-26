<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import { formatDateTimeUA } from '$lib/utils.js';

	let {
		open = false,
		currentCounts = { categories: 0, products: 0, orders: 0, customers: 0 },
		onClose,
		onRestored
	} = $props();

	let downloading = $state(false);
	let restoring = $state(false);
	let fileInputEl = $state(null);
	let selectedFileName = $state('');
	let parsedBackup = $state(null);
	let parseError = $state('');

	$effect(() => {
		if (open) {
			selectedFileName = '';
			parsedBackup = null;
			parseError = '';
		}
	});

	async function handleDownloadBackup() {
		downloading = true;
		try {
			const res = await api.exportDatabaseBackup();
			showToast(`Резервну копію бази збережено у файл ${res.fileName}!`);
		} catch (err) {
			showToast(err.message || 'Не вдалося створити резервну копію бази', 'error');
		} finally {
			downloading = false;
		}
	}

	async function handleFileSelected(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (!file) return;

		parseError = '';
		parsedBackup = null;
		selectedFileName = file.name;

		try {
			const text = await file.text();
			const json = JSON.parse(text);
			if (!json || json.format !== 'brexitrade-db-backup' || !json.data) {
				parseError =
					'Обраний файл не є резервною копією бази даних BREXITRADE (відсутній маркер brexitrade-db-backup).';
				return;
			}
			if (!Array.isArray(json.data.categories) || json.data.categories.length === 0) {
				parseError = 'Файл резервної копії пошкоджений або не містить жодної категорії товарів.';
				return;
			}
			parsedBackup = json;
		} catch {
			parseError = 'Не вдалося прочитати JSON-файл. Перевірте, що ви обрали коректний .json бекап.';
		}
	}

	async function handleConfirmRestore() {
		if (!parsedBackup) return;
		restoring = true;
		try {
			const res = await api.restoreDatabaseBackup(parsedBackup);
			const c = res?.counts || {};
			showToast(
				`Базу даних успішно відновлено! Товарів: ${c.products ?? 0}, Замовлень: ${c.orders ?? 0}, Клієнтів: ${c.customers ?? 0}.`
			);
			await onRestored?.();
			onClose?.();
		} catch (err) {
			showToast(err.message || 'Помилка відновлення бази даних', 'error');
		} finally {
			restoring = false;
		}
	}
</script>

{#if open}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget && !restoring) onClose?.();
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-2xl overflow-hidden border border-slate-200 flex flex-col max-h-[90vh]"
		>
			<div class="px-6 py-4 bg-slate-900 text-white flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-emerald-500/20 border border-emerald-500/40 text-emerald-400 flex items-center justify-center"
					>
						<Icon name="database" class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-extrabold text-sm sm:text-base">
							Резервне копіювання та відновлення бази даних
						</h3>
						<p class="text-[11px] text-slate-400">
							Повний знімок PostgreSQL (товари, собівартість, категорії, замовлення, CRM та дизайн)
						</p>
					</div>
				</div>
				<button
					type="button"
					disabled={restoring}
					onclick={() => onClose?.()}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<div class="p-6 overflow-y-auto space-y-6 text-xs">
				<!-- 1. СТВОРЕННЯ РЕЗЕРВНОЇ КОПІЇ -->
				<div class="rounded-2xl bg-emerald-50/70 border-2 border-emerald-400/50 p-5 space-y-4">
					<div class="flex items-start justify-between gap-3">
						<div>
							<h4 class="font-extrabold text-sm text-emerald-950 flex items-center gap-2">
								<Icon name="download" class="w-4 h-4 text-emerald-600" />
								1. Створити резервну копію поточної бази даних
							</h4>
							<p class="text-slate-600 mt-1 leading-relaxed">
								Зберігає повну копію всіх таблиць PostgreSQL у JSON-файл на ваш комп'ютер, включно із
								закритими полями закупки/ремонту, фотографіями, історією замовлень, нотатками CRM та
								налаштуваннями головної сторінки.
							</p>
						</div>
					</div>

					<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
						<div class="p-2.5 rounded-xl bg-white border border-emerald-200 text-center">
							<div class="text-[10px] font-bold uppercase text-slate-400">Категорії</div>
							<div class="text-base font-extrabold text-slate-900">{currentCounts.categories}</div>
						</div>
						<div class="p-2.5 rounded-xl bg-white border border-emerald-200 text-center">
							<div class="text-[10px] font-bold uppercase text-slate-400">Товари</div>
							<div class="text-base font-extrabold text-slate-900">{currentCounts.products}</div>
						</div>
						<div class="p-2.5 rounded-xl bg-white border border-emerald-200 text-center">
							<div class="text-[10px] font-bold uppercase text-slate-400">Замовлення</div>
							<div class="text-base font-extrabold text-slate-900">{currentCounts.orders}</div>
						</div>
						<div class="p-2.5 rounded-xl bg-white border border-emerald-200 text-center">
							<div class="text-[10px] font-bold uppercase text-slate-400">Клієнти CRM</div>
							<div class="text-base font-extrabold text-slate-900">{currentCounts.customers}</div>
						</div>
					</div>

					<button
						type="button"
						disabled={downloading}
						onclick={handleDownloadBackup}
						class="w-full py-3 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-extrabold text-xs sm:text-sm shadow-md shadow-emerald-600/20 transition flex items-center justify-center gap-2"
					>
						<Icon name="download" class="w-4 h-4" />
						{downloading
							? 'Формування резервної копії...'
							: '💾 Скачати резервну копію бази даних (.json)'}
					</button>
				</div>

				<!-- 2. ВІДНОВЛЕННЯ БАЗИ З РЕЗЕРВНОЇ КОПІЇ -->
				<div class="rounded-2xl bg-slate-50 border-2 border-slate-200 p-5 space-y-4">
					<div>
						<h4 class="font-extrabold text-sm text-slate-900 flex items-center gap-2">
							<Icon name="upload-cloud" class="w-4 h-4 text-blue-600" />
							2. Відновити базу даних із файлу резервної копії
						</h4>
						<p class="text-slate-600 mt-1 leading-relaxed">
							Оберіть раніше збережений файл резервної копії <span class="font-mono">.json</span>.
							Відновлення виконується в атомарній транзакції PostgreSQL: у разі будь-якої помилки
							поточні дані залишаться неушкодженими.
						</p>
					</div>

					<div>
						<button
							type="button"
							disabled={restoring}
							onclick={() => fileInputEl?.click()}
							class="w-full py-3 px-4 rounded-xl bg-white hover:bg-blue-50 border-2 border-dashed border-blue-400 text-blue-900 font-extrabold text-xs transition flex items-center justify-center gap-2"
						>
							<Icon name="upload" class="w-4 h-4 text-blue-600" />
							<span>
								{selectedFileName
									? `Обрано файл: ${selectedFileName} (натисніть, щоб змінити)`
									: '📂 Обрати файл резервної копії (.json) з компʼютера'}
							</span>
						</button>
						<input
							bind:this={fileInputEl}
							type="file"
							accept=".json,application/json"
							onchange={handleFileSelected}
							class="hidden"
						/>
					</div>

					{#if parseError}
						<div class="p-3.5 rounded-xl bg-rose-50 border border-rose-300 text-rose-900 font-semibold">
							⚠️ {parseError}
						</div>
					{/if}

					{#if parsedBackup}
						{@const bData = parsedBackup.data || {}}
						{@const bCounts = {
							categories: bData.categories?.length ?? 0,
							products: bData.products?.length ?? 0,
							orders: bData.orders?.length ?? 0,
							customers: bData.customers?.length ?? 0
						}}
						<div class="rounded-2xl bg-amber-50/90 border-2 border-amber-400 p-4 space-y-3">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<div class="font-extrabold text-amber-950">
									📋 Перевірка вмісту резервної копії перед відновленням:
								</div>
								<span class="px-2.5 py-0.5 rounded-md bg-amber-200 text-amber-950 font-bold text-[11px]">
									Створено: {formatDateTimeUA(parsedBackup.createdAt)}
								</span>
							</div>

							<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
								<div class="p-2 rounded-xl bg-white border border-amber-200 text-center">
									<div class="text-[10px] font-bold text-slate-500">Категорій</div>
									<div class="text-sm font-extrabold text-slate-900">{bCounts.categories}</div>
								</div>
								<div class="p-2 rounded-xl bg-white border border-amber-200 text-center">
									<div class="text-[10px] font-bold text-slate-500">Товарів</div>
									<div class="text-sm font-extrabold text-slate-900">{bCounts.products}</div>
								</div>
								<div class="p-2 rounded-xl bg-white border border-amber-200 text-center">
									<div class="text-[10px] font-bold text-slate-500">Замовлень</div>
									<div class="text-sm font-extrabold text-slate-900">{bCounts.orders}</div>
								</div>
								<div class="p-2 rounded-xl bg-white border border-amber-200 text-center">
									<div class="text-[10px] font-bold text-slate-500">Клієнтів CRM</div>
									<div class="text-sm font-extrabold text-slate-900">{bCounts.customers}</div>
								</div>
							</div>

							<p class="text-[11px] text-amber-950 leading-relaxed">
								⚠️ <strong>Увага:</strong> Підтвердження замінить поточні записи в базі даних даними з
								обраного файлу резервної копії. Рекомендуємо за потреби спочатку скачати копію
								поточного стану вище.
							</p>

							<div class="flex flex-wrap justify-end gap-2.5 pt-1">
								<button
									type="button"
									disabled={restoring}
									onclick={() => {
										parsedBackup = null;
										selectedFileName = '';
									}}
									class="px-4 py-2.5 rounded-xl bg-white hover:bg-slate-100 border border-slate-300 text-slate-700 font-bold"
								>
									Скасувати вибір
								</button>
								<button
									type="button"
									disabled={restoring}
									onclick={handleConfirmRestore}
									class="px-5 py-2.5 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-60 text-white font-extrabold shadow-md transition"
								>
									{restoring ? 'Відновлення бази...' : '🔄 Підтвердити та відновити базу'}
								</button>
							</div>
						</div>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
