<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import {
		ACCENT_THEMES,
		DEFAULT_SITE_DESIGN,
		HERO_BG_PRESETS,
		STORE_BG_THEMES,
		resizeImageFileToDataUrl
	} from '$lib/utils.js';

	let { siteDesign = DEFAULT_SITE_DESIGN, onDesignSaved, onExitAdmin } = $props();

	let draft = $state({ ...DEFAULT_SITE_DESIGN });
	let resetConfirmOpen = $state(false);
	let saving = $state(false);

	$effect(() => {
		draft = { ...DEFAULT_SITE_DESIGN, ...(siteDesign || {}) };
	});

	let activeAccent = $derived(ACCENT_THEMES[draft.accentTheme] || ACCENT_THEMES.emerald);
	let overlayPct = $derived(
		Math.round(
			(draft.heroOverlayOpacity !== undefined ? Number(draft.heroOverlayOpacity) : 0.84) * 100
		)
	);

	async function handleHeroBgUpload(e) {
		const file = e.currentTarget.files?.[0];
		e.currentTarget.value = '';
		if (!file) return;
		try {
			const compressedUrl = await resizeImageFileToDataUrl(file, 1360, 0.76);
			draft.heroBgImage = compressedUrl;
			showToast(
				'Фоновий малюнок завантажено та оптимізовано! Натисніть «Зберегти зміни дизайну».'
			);
		} catch {
			showToast('Не вдалося обробити зображення фону', 'error');
		}
	}

	async function saveSettings(openStoreAfter = false) {
		saving = true;
		try {
			const saved = await api.saveDesign(draft);
			showToast('Дизайн головної сторінки та магазину успішно збережено!');
			await onDesignSaved?.(saved);
			if (openStoreAfter) {
				onExitAdmin?.();
			}
		} catch (err) {
			showToast(err.message || 'Помилка збереження дизайну', 'error');
		} finally {
			saving = false;
		}
	}

	async function confirmResetDesign() {
		try {
			const def = await api.resetDesign();
			draft = { ...DEFAULT_SITE_DESIGN, ...def };
			resetConfirmOpen = false;
			showToast('Стандартний дизайн головної сторінки відновлено!');
			await onDesignSaved?.(def);
		} catch (err) {
			showToast(err.message || 'Помилка скидання дизайну', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				🎨 Конструктор головної сторінки та дизайну магазину
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Редагуйте заголовки, опис компанії, шрифт, розмір букв, кольорову тему та фоновий малюнок із
				живим переглядом
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2.5">
			<button
				type="button"
				onclick={() => (resetConfirmOpen = true)}
				class="px-3.5 py-2.5 rounded-xl bg-white hover:bg-slate-50 border border-slate-300 text-slate-700 text-xs font-bold transition"
			>
				↺ Стандартний дизайн
			</button>
			<button
				type="button"
				disabled={saving}
				onclick={() => saveSettings(false)}
				class="px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white text-xs sm:text-sm font-extrabold shadow-lg shadow-emerald-600/20 transition"
			>
				💾 Зберегти зміни дизайну
			</button>
			<button
				type="button"
				disabled={saving}
				onclick={() => saveSettings(true)}
				class="px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 disabled:opacity-60 text-white text-xs font-bold transition"
			>
				👁️ Зберегти та відкрити сайт
			</button>
		</div>
	</div>

	<!-- ЖИВЕ ІНТЕРАКТИВНЕ ПРЕВ'Ю -->
	<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm space-y-3">
		<div class="flex flex-wrap items-center justify-between gap-2 text-xs">
			<span class="font-extrabold text-slate-800 flex items-center gap-1.5">
				<Icon name="monitor-play" class="w-4 h-4 text-emerald-600" />
				Живий попередній перегляд першого екрану (Hero-банер та типографіка):
			</span>
			<span class="text-slate-500 font-medium">
				Шрифт: <strong>{draft.fontFamily}</strong> • Розмір букв:
				<strong>{draft.baseFontSize}px</strong> • Тема: <strong>{activeAccent.name}</strong>
			</span>
		</div>

		<div
			style="font-family: '{draft.fontFamily}', sans-serif; font-size: {Number(
				draft.baseFontSize
			) || 16}px;"
			class="relative rounded-2xl overflow-hidden bg-slate-900 text-white border border-slate-800 min-h-[270px] flex items-center"
		>
			<div
				style="background-image: {draft.heroBgImage
					? `url('${draft.heroBgImage}')`
					: 'radial-gradient(circle at 20% 20%, #1e293b 0%, #0b132b 70%)'};"
				class="absolute inset-0 bg-cover bg-center transition-all duration-300"
			></div>
			<div
				style="opacity: {draft.heroBgImage ? Number(draft.heroOverlayOpacity ?? 0.84) : 0.45};"
				class="absolute inset-0 bg-slate-950 transition-opacity duration-200"
			></div>

			<div class="relative z-10 p-6 sm:p-8 grid lg:grid-cols-12 gap-6 items-center w-full">
				<div class="lg:col-span-7 space-y-3">
					<div
						style="background:{activeAccent.softBg}; border-color:{activeAccent.softBorder}; color:{activeAccent.lightText};"
						class="inline-flex items-center gap-2 px-3 py-1 rounded-full border text-xs font-semibold"
					>
						<span class="w-2 h-2 rounded-full bg-current"></span>
						<span>{draft.heroBadge}</span>
					</div>
					<h3
						class="{draft.heroTitleScale === 'compact'
							? 'text-xl sm:text-2xl'
							: draft.heroTitleScale === 'large'
								? 'text-3xl sm:text-4xl'
								: 'text-2xl sm:text-3xl'} font-extrabold leading-tight text-white"
					>
						{draft.heroTitle}
					</h3>
					<p class="text-xs sm:text-sm text-slate-300 leading-relaxed max-w-2xl">
						{draft.heroSubtitle}
					</p>
					<div class="pt-1">
						<span
							style="background:{activeAccent.primary}; color:{activeAccent.darkText};"
							class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl font-extrabold text-xs shadow"
						>
							Перейти до каталогу →
						</span>
					</div>
				</div>

				<div
					class="lg:col-span-5 rounded-xl bg-slate-900/85 border border-slate-700/80 p-4 backdrop-blur-sm"
				>
					<div class="text-xs font-bold text-white mb-1.5">Чому обирають BREXITRADE</div>
					<p class="text-xs text-slate-300 leading-relaxed">{draft.companyAbout}</p>
				</div>
			</div>
		</div>
	</div>

	<div class="grid lg:grid-cols-12 gap-6">
		<!-- ЛІВА КОЛОНКА: ТЕКСТИ -->
		<div class="lg:col-span-7 bg-white rounded-2xl border border-slate-200 p-5 shadow-sm space-y-4">
			<h3
				class="font-extrabold text-sm text-slate-900 flex items-center gap-2 border-b border-slate-100 pb-3"
			>
				<Icon name="file-text" class="w-4 h-4 text-emerald-600" />
				1. Редагування текстів головної сторінки та магазину
			</h3>

			<div>
				<label class="block text-xs font-bold text-slate-700 mb-1" for="dsBadge">
					Верхній бейдж над заголовком
				</label>
				<input
					id="dsBadge"
					type="text"
					bind:value={draft.heroBadge}
					class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs font-semibold focus:outline-none focus:border-emerald-500"
				/>
			</div>

			<div>
				<label class="block text-xs font-bold text-slate-700 mb-1" for="dsTitle">
					Головний заголовок сайту (H1) *
				</label>
				<textarea
					id="dsTitle"
					rows="2"
					bind:value={draft.heroTitle}
					class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs sm:text-sm font-extrabold text-slate-900 focus:outline-none focus:border-emerald-500"
				></textarea>
			</div>

			<div>
				<label class="block text-xs font-bold text-slate-700 mb-1" for="dsSub">
					Підзаголовок під головним заголовком
				</label>
				<textarea
					id="dsSub"
					rows="3"
					bind:value={draft.heroSubtitle}
					class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs leading-relaxed focus:outline-none focus:border-emerald-500"
				></textarea>
			</div>

			<div>
				<label class="block text-xs font-bold text-slate-700 mb-1" for="dsAbout">
					Текст блоку «Про компанію БРЕКЗІТ ТРЕЙД»
				</label>
				<textarea
					id="dsAbout"
					rows="4"
					bind:value={draft.companyAbout}
					class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs leading-relaxed focus:outline-none focus:border-emerald-500"
				></textarea>
			</div>

			<div class="grid sm:grid-cols-2 gap-3 pt-2 border-t border-slate-100">
				<div class="sm:col-span-2">
					<label class="block text-xs font-bold text-slate-700 mb-1" for="dsCatTitle">
						Заголовок розділу інтернет-магазину
					</label>
					<input
						id="dsCatTitle"
						type="text"
						bind:value={draft.catalogTitle}
						class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs font-bold focus:outline-none focus:border-emerald-500"
					/>
				</div>

				<div>
					<label class="block text-xs font-bold text-slate-700 mb-1" for="dsPhone">
						Контактний телефон (шапка і футер)
					</label>
					<input
						id="dsPhone"
						type="text"
						bind:value={draft.contactPhone}
						class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs font-semibold focus:outline-none focus:border-emerald-500"
					/>
				</div>

				<div>
					<label class="block text-xs font-bold text-slate-700 mb-1" for="dsEmail">
						Email відділу продажів
					</label>
					<input
						id="dsEmail"
						type="email"
						bind:value={draft.contactEmail}
						class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs font-semibold focus:outline-none focus:border-emerald-500"
					/>
				</div>

				<div class="sm:col-span-2">
					<label class="block text-xs font-bold text-slate-700 mb-1" for="dsAddr">
						Адреса складу / логістичного хабу у футері
					</label>
					<input
						id="dsAddr"
						type="text"
						bind:value={draft.contactAddress}
						class="w-full px-3.5 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
					/>
				</div>
			</div>
		</div>

		<!-- ПРАВА КОЛОНКА: ШРИФТ, КОЛЬОРИ, ФОН -->
		<div class="lg:col-span-5 space-y-5">
			<div class="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm space-y-4">
				<h3
					class="font-extrabold text-sm text-slate-900 flex items-center gap-2 border-b border-slate-100 pb-3"
				>
					<Icon name="type" class="w-4 h-4 text-blue-600" />
					2. Шрифт сайту та розмір букв
				</h3>

				<div>
					<div class="block text-xs font-bold text-slate-700 mb-1.5">
						Основний шрифт сайту та магазину:
					</div>
					<div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
						{#each ['Inter', 'Montserrat', 'Roboto', 'Manrope', 'Rubik'] as font}
							<button
								type="button"
								onclick={() => (draft.fontFamily = font)}
								style="font-family: '{font}', sans-serif;"
								class="px-3 py-2.5 rounded-xl border text-xs font-bold transition text-left {draft.fontFamily ===
								font
									? 'border-emerald-600 bg-emerald-50 text-emerald-950 ring-2 ring-emerald-500/20'
									: 'border-slate-200 bg-slate-50 text-slate-700 hover:bg-slate-100'}"
							>
								<div>{font}</div>
								<div class="text-[10px] font-normal text-slate-500">Абвг 123</div>
							</button>
						{/each}
					</div>
				</div>

				<div>
					<div class="flex items-center justify-between text-xs mb-1">
						<span class="font-bold text-slate-700">Базовий розмір букв (шрифту):</span>
						<span class="px-2 py-0.5 rounded-md bg-slate-900 text-white font-extrabold"
							>{draft.baseFontSize} px</span
						>
					</div>
					<input
						type="range"
						min="14"
						max="19"
						step="1"
						value={Number(draft.baseFontSize) || 16}
						oninput={(e) => (draft.baseFontSize = String(e.currentTarget.value))}
						class="w-full accent-emerald-600 cursor-pointer"
					/>
					<div class="flex justify-between gap-1.5 mt-2">
						{#each ['14', '16', '17', '18'] as sz}
							<button
								type="button"
								onclick={() => (draft.baseFontSize = sz)}
								class="flex-1 py-1.5 px-2 rounded-lg border text-[11px] font-bold transition {String(
									draft.baseFontSize
								) === sz
									? 'bg-slate-900 text-white border-slate-900'
									: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
							>
								{sz}px
							</button>
						{/each}
					</div>
				</div>

				<div>
					<div class="block text-xs font-bold text-slate-700 mb-1.5">
						Розмір головного заголовка банера:
					</div>
					<div class="grid grid-cols-3 gap-2 text-xs">
						{#each [{ id: 'compact', label: 'Компактний' }, { id: 'normal', label: 'Стандартний' }, { id: 'large', label: 'Великий' }] as sc}
							<button
								type="button"
								onclick={() => (draft.heroTitleScale = sc.id)}
								class="py-2 px-2.5 rounded-xl border font-bold transition {(draft.heroTitleScale ||
									'normal') === sc.id
									? 'border-emerald-600 bg-emerald-50 text-emerald-900'
									: 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'}"
							>
								{sc.label}
							</button>
						{/each}
					</div>
				</div>
			</div>

			<div class="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm space-y-4">
				<h3
					class="font-extrabold text-sm text-slate-900 flex items-center gap-2 border-b border-slate-100 pb-3"
				>
					<Icon name="palette" class="w-4 h-4 text-amber-600" />
					3. Кольорова схема головної сторінки та вітрини
				</h3>

				<div>
					<div class="block text-xs font-bold text-slate-700 mb-1.5">
						Акцентний колір кнопок і бейджів:
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
						{#each Object.entries(ACCENT_THEMES) as [key, th]}
							<button
								type="button"
								onclick={() => (draft.accentTheme = key)}
								class="flex items-center gap-2.5 px-3 py-2 rounded-xl border text-xs font-bold transition text-left {(draft.accentTheme ||
									'emerald') === key
									? 'border-slate-900 bg-slate-900 text-white shadow-sm'
									: 'border-slate-200 bg-slate-50 text-slate-800 hover:bg-slate-100'}"
							>
								<span
									style="background:{th.primary};"
									class="w-4 h-4 rounded-full shrink-0 border border-white/50"
								></span>
								<span class="truncate">{th.name}</span>
							</button>
						{/each}
					</div>
				</div>

				<div>
					<div class="block text-xs font-bold text-slate-700 mb-1.5">
						Відтінок фону вітрини магазину:
					</div>
					<div class="grid grid-cols-2 gap-2">
						{#each Object.entries(STORE_BG_THEMES) as [key, bgObj]}
							<button
								type="button"
								onclick={() => (draft.storeBgTheme = key)}
								class="flex items-center gap-2 px-3 py-2 rounded-xl border text-xs font-bold transition {(draft.storeBgTheme ||
									'slate') === key
									? 'border-emerald-600 bg-emerald-50 text-emerald-950'
									: 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'}"
							>
								<span
									style="background:{bgObj.bg};"
									class="w-4 h-4 rounded border border-slate-300 shrink-0"
								></span>
								<span class="truncate">{bgObj.name}</span>
							</button>
						{/each}
					</div>
				</div>
			</div>

			<div class="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm space-y-4">
				<h3
					class="font-extrabold text-sm text-slate-900 flex items-center gap-2 border-b border-slate-100 pb-3"
				>
					<Icon name="image" class="w-4 h-4 text-emerald-600" />
					4. Фоновий малюнок головної сторінки
				</h3>

				<label
					class="flex items-center justify-center gap-2 px-4 py-3 rounded-xl bg-emerald-50 hover:bg-emerald-100 border-2 border-dashed border-emerald-400 text-emerald-950 text-xs font-extrabold cursor-pointer transition"
				>
					<Icon name="upload-cloud" class="w-4 h-4" />
					<span>Завантажити власний фоновий малюнок з ПК / Телефону</span>
					<input type="file" accept="image/*" onchange={handleHeroBgUpload} class="hidden" />
				</label>

				<div>
					<label class="block text-[11px] font-bold text-slate-600 mb-1" for="dsBgUrl">
						Або вставте URL-посилання на фонове зображення:
					</label>
					<input
						id="dsBgUrl"
						type="text"
						value={draft.heroBgImage && !String(draft.heroBgImage).startsWith('data:')
							? draft.heroBgImage
							: ''}
						oninput={(e) => (draft.heroBgImage = e.currentTarget.value)}
						placeholder="https://images.unsplash.com/..."
						class="w-full px-3 py-2 rounded-xl border border-slate-300 text-xs focus:outline-none focus:border-emerald-500"
					/>
					{#if String(draft.heroBgImage || '').startsWith('data:')}
						<div class="flex items-center justify-between text-[11px] text-emerald-700 font-bold mt-1">
							<span>✓ Встановлено завантажене з пристрою фото</span>
							<button
								type="button"
								onclick={() => (draft.heroBgImage = '')}
								class="text-rose-600 underline"
							>
								Прибрати фото
							</button>
						</div>
					{/if}
				</div>

				<div>
					<div class="text-[11px] font-bold text-slate-600 mb-1.5">
						Готові тематичні фони в 1 клік:
					</div>
					<div class="flex flex-wrap gap-1.5">
						{#each HERO_BG_PRESETS as pr}
							<button
								type="button"
								onclick={() => (draft.heroBgImage = pr.url)}
								class="px-2.5 py-1.5 rounded-lg border text-[11px] font-bold transition {draft.heroBgImage ===
								pr.url
									? 'bg-slate-900 text-white border-slate-900'
									: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
							>
								{pr.label}
							</button>
						{/each}
					</div>
				</div>

				<div>
					<div class="flex items-center justify-between text-xs mb-1">
						<span class="font-bold text-slate-700"
							>Затемнення фонового малюнка (читабельність тексту):</span
						>
						<span class="font-extrabold text-slate-900">{overlayPct}%</span>
					</div>
					<input
						type="range"
						min="0.30"
						max="0.95"
						step="0.02"
						value={Number(draft.heroOverlayOpacity ?? 0.84)}
						oninput={(e) => (draft.heroOverlayOpacity = Number(e.currentTarget.value))}
						class="w-full accent-emerald-600 cursor-pointer"
					/>
				</div>
			</div>
		</div>
	</div>
</div>

{#if resetConfirmOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) resetConfirmOpen = false;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-slate-900">
				↺ Відновити стандартний дизайн BREXITRADE?
			</h4>
			<p class="text-slate-600">
				Тексти головної сторінки, шрифт (Inter 16px), смарагдову тему та фоновий малюнок буде
				повернуто до заводських налаштувань. Товари, замовлення та CRM залишаться без змін.
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (resetConfirmOpen = false)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmResetDesign}
					class="px-4 py-2 rounded-xl bg-emerald-600 font-extrabold text-white"
				>
					Відновити дизайн
				</button>
			</div>
		</div>
	</div>
{/if}
