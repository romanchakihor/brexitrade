<script>
	import Icon from './Icon.svelte';
	import {
		ACCENT_THEMES,
		DEFAULT_SITE_DESIGN,
		STORE_BG_THEMES,
		calculateProductPricing,
		createFallbackSvg,
		formatUAH,
		normalizePhone
	} from '$lib/utils.js';

	let {
		siteDesign = DEFAULT_SITE_DESIGN,
		categories = [],
		products = [],
		cartSummary = { totalItems: 0, totalSum: 0 },
		onOpenProduct,
		onOpenCart,
		onSecretAdminTrigger
	} = $props();

	let categoryId = $state('all');
	let subcategory = $state('all');
	let condition = $state('all');
	let discountOnly = $state(false);
	let searchQuery = $state('');
	let searchInputVal = $state('');
	let sortBy = $state('popular');
	let mobileNavOpen = $state(false);

	let secretClickTimestamps = [];

	let d = $derived({ ...DEFAULT_SITE_DESIGN, ...(siteDesign || {}) });
	let theme = $derived(ACCENT_THEMES[d.accentTheme] || ACCENT_THEMES.emerald);
	let bgInfo = $derived(STORE_BG_THEMES[d.storeBgTheme] || STORE_BG_THEMES.slate);
	let cleanTelHref = $derived('tel:' + normalizePhone(d.contactPhone || '+380675552480'));

	let heroTitleClass = $derived(
		d.heroTitleScale === 'compact'
			? 'text-2xl sm:text-3xl lg:text-4xl font-extrabold tracking-tight leading-tight text-white'
			: d.heroTitleScale === 'large'
				? 'text-4xl sm:text-5xl lg:text-6xl font-extrabold tracking-tight leading-tight text-white'
				: 'text-3xl sm:text-4xl lg:text-5xl font-extrabold tracking-tight leading-tight text-white'
	);

	let activeCat = $derived(categories.find((c) => c.id === categoryId) || null);
	let fosterCategory = $derived(
		categories.find(
			(c) => c.id === 'cat-foster' || String(c.name || '').toLowerCase().includes('foster')
		) || null
	);
	let fosterProducts = $derived(
		products.filter(
			(p) =>
				p.categoryId === (fosterCategory?.id || 'cat-foster') ||
				String(p.name || '').toLowerCase().includes('foster')
		)
	);

	let filteredProducts = $derived.by(() => {
		let list = products.filter((p) => {
			if (categoryId !== 'all' && p.categoryId !== categoryId) return false;
			if (subcategory !== 'all' && p.subcategory !== subcategory) return false;
			if (condition !== 'all' && p.condition !== condition) return false;
			if (discountOnly && (Number(p.discountPercent) || 0) <= 0) return false;
			if (searchQuery) {
				const q = searchQuery.toLowerCase();
				const hay =
					`${p.name} ${p.sku} ${p.barcode || ''} ${p.qrCode || ''} ${p.shortSpecs || ''} ${p.subcategory || ''}`.toLowerCase();
				if (!hay.includes(q)) return false;
			}
			return true;
		});

		if (sortBy === 'price_asc') {
			list = [...list].sort(
				(a, b) =>
					calculateProductPricing(a, 1).retailDiscountedUnit -
					calculateProductPricing(b, 1).retailDiscountedUnit
			);
		} else if (sortBy === 'price_desc') {
			list = [...list].sort(
				(a, b) =>
					calculateProductPricing(b, 1).retailDiscountedUnit -
					calculateProductPricing(a, 1).retailDiscountedUnit
			);
		} else if (sortBy === 'discount') {
			list = [...list].sort(
				(a, b) => (Number(b.discountPercent) || 0) - (Number(a.discountPercent) || 0)
			);
		} else if (sortBy === 'newest') {
			list = [...list].reverse();
		}

		return list;
	});

	function selectCategoryFilter(catId, sub = 'all') {
		categoryId = catId;
		subcategory = sub;
	}

	function resetCatalogFilters() {
		categoryId = 'all';
		subcategory = 'all';
		condition = 'all';
		discountOnly = false;
		searchQuery = '';
		searchInputVal = '';
		sortBy = 'popular';
	}

	function checkSecretSearch(val) {
		const cleaned = String(val || '')
			.trim()
			.toLowerCase();
		if (cleaned === '/admin' || cleaned === 'admin') {
			searchInputVal = '';
			searchQuery = '';
			onSecretAdminTrigger?.();
			return true;
		}
		return false;
	}

	function handleSearchInput(e) {
		const val = e.currentTarget.value;
		searchInputVal = val;
		if (checkSecretSearch(val)) return;
		searchQuery = val.trim();
	}

	function handleSearchSubmit(e) {
		e.preventDefault();
		if (checkSecretSearch(searchInputVal)) return;
		searchQuery = searchInputVal.trim();
		document.getElementById('catalogSection')?.scrollIntoView({ behavior: 'smooth' });
	}

	function handleSecretCopyrightClick() {
		const now = Date.now();
		secretClickTimestamps = secretClickTimestamps.filter((ts) => now - ts <= 1500);
		secretClickTimestamps.push(now);
		if (secretClickTimestamps.length >= 3) {
			secretClickTimestamps = [];
			onSecretAdminTrigger?.();
		}
	}
</script>

<div id="storefrontView" class="flex-1 flex flex-col" style="background-color: {bgInfo.bg};">
	<!-- Верхня інформаційна панель B2B/B2C -->
	<div class="bg-slate-950 text-slate-300 text-xs border-b border-slate-800">
		<div
			class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-2 flex flex-wrap items-center justify-between gap-2"
		>
			<div class="flex items-center gap-4 flex-wrap">
				<span class="inline-flex items-center gap-1.5 text-emerald-400 font-medium">
					<Icon name="shield-check" class="w-3.5 h-3.5" />
					Прямий імпорт із Великої Британії (UK) та ЄС
				</span>
				<span class="hidden md:inline text-slate-600">|</span>
				<span class="hidden md:inline-flex items-center gap-1.5">
					<Icon name="building-2" class="w-3.5 h-3.5 text-slate-400" />
					Роздріб та B2B опт для офісів і системних адміністраторів
				</span>
			</div>
			<div class="flex items-center gap-4 ml-auto">
				<a href={cleanTelHref} class="hover:text-white transition flex items-center gap-1">
					<Icon name="phone-call" class="w-3.5 h-3.5 text-emerald-400" />
					<span>{d.contactPhone}</span>
				</a>
				<span class="hidden sm:inline text-slate-500">Пн–Сб: 09:00–19:00</span>
			</div>
		</div>
	</div>

	<!-- ГОЛОВНА НАВІГАЦІЯ (ЖОДНОЇ КНОПКИ АДМІНА НЕМАЄ) -->
	<header
		class="sticky top-0 z-40 bg-slate-900/95 backdrop-blur-md text-white shadow-lg border-b border-slate-800"
	>
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-3.5">
			<div class="flex flex-wrap lg:flex-nowrap items-center justify-between gap-3 lg:gap-6">
				<!-- Логотип компанії -->
				<a
					href="#top"
					onclick={(e) => {
						e.preventDefault();
						resetCatalogFilters();
						window.scrollTo({ top: 0, behavior: 'smooth' });
					}}
					class="flex items-center gap-3 group shrink-0"
				>
					<div
						class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-400 to-teal-600 flex items-center justify-center shadow-md shadow-emerald-500/20 group-hover:scale-105 transition"
					>
						<span class="font-extrabold text-slate-950 text-lg tracking-tighter">BT</span>
					</div>
					<div>
						<div class="flex items-center gap-1.5">
							<span class="font-extrabold text-lg tracking-tight text-white">BREXITRADE</span>
							<span
								class="text-[10px] font-bold uppercase px-1.5 py-0.5 rounded bg-emerald-500/20 text-emerald-300 border border-emerald-500/30"
								>UK • UA</span
							>
						</div>
						<p class="text-[11px] text-slate-400 leading-none">ТОВ «БРЕКЗІТ ТРЕЙД»</p>
					</div>
				</a>

				<!-- Поле пошуку товарів (Секретний спосіб №1: /admin або admin) -->
				<form
					onsubmit={handleSearchSubmit}
					class="order-3 lg:order-2 w-full lg:max-w-md xl:max-w-lg relative"
				>
					<div class="relative flex items-center">
						<span class="text-slate-400 absolute left-3.5 pointer-events-none">
							<Icon name="search" class="w-4 h-4" />
						</span>
						<input
							type="text"
							value={searchInputVal}
							oninput={handleSearchInput}
							placeholder="Пошук ноутбуків, серверів, холодильників Foster, SKU, штрих-коду..."
							autocomplete="off"
							class="w-full pl-10 pr-24 py-2.5 rounded-xl bg-slate-800/90 border border-slate-700 text-sm text-white placeholder-slate-400 focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/30 transition"
						/>
						<button
							type="submit"
							style="background-color: {theme.hover};"
							class="absolute right-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-white transition opacity-95 hover:opacity-100"
						>
							Знайти
						</button>
					</div>
				</form>

				<!-- Навігаційні посилання + Кошик -->
				<div class="order-2 lg:order-3 flex items-center gap-2 sm:gap-5 shrink-0">
					<nav class="hidden xl:flex items-center gap-5 text-sm font-medium text-slate-300">
						<a href="#aboutSection" class="hover:text-emerald-400 transition">Про компанію</a>
						<a
							href="#fosterSection"
							class="inline-flex items-center gap-1 text-cyan-300 hover:text-cyan-200 font-bold transition"
						>
							<Icon name="snowflake" class="w-3.5 h-3.5" />
							<span>Foster UK</span>
						</a>
						<a href="#catalogSection" class="hover:text-emerald-400 transition">Каталог</a>
						<a href="#b2bSection" class="hover:text-emerald-400 transition">Опт B2B</a>
						<a href="#testingSection" class="hover:text-emerald-400 transition">Гарантія</a>
						<a href="#contactsSection" class="hover:text-emerald-400 transition">Контакти</a>
					</nav>

					<!-- Кнопка Кошика -->
					<button
						type="button"
						onclick={() => onOpenCart?.()}
						class="relative flex items-center gap-2.5 bg-slate-800 hover:bg-slate-700 border border-slate-700 px-3.5 py-2 rounded-xl transition group"
						aria-label="Відкрити кошик"
					>
						<div class="relative">
							<Icon
								name="shopping-cart"
								class="w-5 h-5 text-emerald-400 group-hover:scale-110 transition"
							/>
							<span
								style="background-color: {theme.primary}; color: {theme.darkText};"
								class="absolute -top-2 -right-2.5 min-w-[20px] h-5 px-1 rounded-full font-bold text-[11px] flex items-center justify-center"
							>
								{cartSummary.totalItems}
							</span>
						</div>
						<div class="text-left hidden sm:block pl-1">
							<div class="text-[10px] text-slate-400 leading-none">Кошик</div>
							<div class="text-xs font-bold text-white leading-tight mt-0.5">
								{formatUAH(cartSummary.totalSum)}
							</div>
						</div>
					</button>

					<!-- Мобільне меню -->
					<button
						type="button"
						onclick={() => (mobileNavOpen = !mobileNavOpen)}
						class="xl:hidden p-2 rounded-xl bg-slate-800 border border-slate-700 text-slate-300 hover:text-white"
						aria-label="Меню"
					>
						<Icon name="menu" class="w-5 h-5" />
					</button>
				</div>
			</div>

			{#if mobileNavOpen}
				<nav
					class="xl:hidden pt-3 pb-1 mt-3 border-t border-slate-800 flex flex-wrap gap-x-5 gap-y-2 text-sm text-slate-300"
				>
					<a
						href="#aboutSection"
						onclick={() => (mobileNavOpen = false)}
						class="hover:text-emerald-400 py-1">Про компанію</a
					>
					<a
						href="#fosterSection"
						onclick={() => (mobileNavOpen = false)}
						class="text-cyan-300 hover:text-cyan-200 font-bold py-1 flex items-center gap-1"
					>
						<Icon name="snowflake" class="w-3.5 h-3.5" />
						<span>Холодильники Foster UK</span>
					</a>
					<a
						href="#catalogSection"
						onclick={() => (mobileNavOpen = false)}
						class="hover:text-emerald-400 py-1">Каталог магазину</a
					>
					<a
						href="#b2bSection"
						onclick={() => (mobileNavOpen = false)}
						class="hover:text-emerald-400 py-1">Опт B2B</a
					>
					<a
						href="#testingSection"
						onclick={() => (mobileNavOpen = false)}
						class="hover:text-emerald-400 py-1">Гарантія та тестування</a
					>
					<a
						href="#contactsSection"
						onclick={() => (mobileNavOpen = false)}
						class="hover:text-emerald-400 py-1">Контакти</a
					>
				</nav>
			{/if}
		</div>
	</header>

	<!-- HERO СЕКЦІЯ -->
	<section id="heroSection" class="relative overflow-hidden bg-slate-900 text-white">
		<div
			class="absolute inset-0 bg-cover bg-center transition-all duration-500"
			style="background-image: {d.heroBgImage
				? `url('${d.heroBgImage}')`
				: 'radial-gradient(circle at 20% 20%, #1e293b 0%, #0b132b 70%)'};"
		></div>
		<div
			class="absolute inset-0 bg-slate-950 transition-opacity duration-300"
			style="opacity: {d.heroBgImage ? Number(d.heroOverlayOpacity ?? 0.84) : 0.45};"
		></div>

		<div class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 sm:py-20 lg:py-24">
			<div class="grid lg:grid-cols-12 gap-10 items-center">
				<div class="lg:col-span-7 space-y-6">
					<div
						style="background-color: {theme.softBg}; border-color: {theme.softBorder}; color: {theme.lightText};"
						class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full border text-xs font-semibold"
					>
						<span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
						<span>{d.heroBadge}</span>
					</div>

					<h1 class={heroTitleClass}>{d.heroTitle}</h1>

					<p class="text-base sm:text-lg text-slate-300 max-w-2xl leading-relaxed">
						{d.heroSubtitle}
					</p>

					<div class="flex flex-wrap items-center gap-3.5 pt-2">
						<a
							href="#catalogSection"
							style="background-color: {theme.primary}; color: {theme.darkText};"
							class="inline-flex items-center gap-2 px-6 py-3.5 rounded-xl font-bold text-sm shadow-lg transition hover:opacity-95"
						>
							<Icon name="shopping-bag" class="w-4 h-4" />
							Перейти до каталогу
						</a>
						<a
							href="#b2bSection"
							class="inline-flex items-center gap-2 px-5 py-3.5 rounded-xl bg-white/10 hover:bg-white/15 border border-white/15 text-white font-semibold text-sm backdrop-blur-sm transition"
						>
							<Icon name="layers" class="w-4 h-4 text-emerald-400" />
							Умови B2B та Оптові ціни
						</a>
					</div>

					<!-- Ключові переваги під Hero -->
					<div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-4">
						<div class="p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-sm">
							<div class="text-emerald-400 font-extrabold text-xl">100%</div>
							<div class="text-xs text-slate-300 mt-0.5">Інженерний тест + Паспорт</div>
						</div>
						<div class="p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-sm">
							<div class="text-emerald-400 font-extrabold text-xl">-5% / ОПТ</div>
							<div class="text-xs text-slate-300 mt-0.5">Авто-знижка від 3 та 5 шт.</div>
						</div>
						<div class="p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-sm">
							<div class="text-emerald-400 font-extrabold text-xl">Апгрейд</div>
							<div class="text-xs text-slate-300 mt-0.5">ОЗП, SSD, гравіювання UA</div>
						</div>
						<div class="p-3 rounded-xl bg-white/5 border border-white/10 backdrop-blur-sm">
							<div class="text-emerald-400 font-extrabold text-xl">6–12 міс.</div>
							<div class="text-xs text-slate-300 mt-0.5">Реальна гарантія сервісу</div>
						</div>
					</div>
				</div>

				<!-- Інфо-картка "Про БРЕКЗІТ ТРЕЙД" справа -->
				<div id="aboutSection" class="lg:col-span-5">
					<div
						class="rounded-2xl bg-slate-900/85 border border-slate-700/80 p-6 sm:p-7 backdrop-blur-md shadow-2xl space-y-5"
					>
						<div class="flex items-center justify-between border-b border-slate-800 pb-4">
							<div class="flex items-center gap-3">
								<div
									class="w-11 h-11 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center text-emerald-400"
								>
									<Icon name="cpu" class="w-6 h-6" />
								</div>
								<div>
									<h2 class="font-bold text-white text-base">Чому обирають BREXITRADE</h2>
									<p class="text-xs text-slate-400">Корпоративний імпорт без посередників</p>
								</div>
							</div>
							<span
								class="px-2.5 py-1 rounded-lg bg-slate-800 text-emerald-400 text-xs font-semibold"
								>B2B & B2C</span
							>
						</div>

						<p class="text-sm text-slate-300 leading-relaxed">{d.companyAbout}</p>

						<div class="space-y-2.5 text-xs text-slate-200">
							<div class="flex items-start gap-2.5 p-2.5 rounded-xl bg-slate-800/70">
								<Icon name="sliders" class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
								<span
									><strong>Конфігуратор у 1 клік:</strong> додамо +16/32 ГБ RAM, новий SSD 1 ТБ, зробимо
									лазерне гравіювання клавіатури та укомплектуємо перехідником UK→EU перед відправкою.</span
								>
							</div>
							<div class="flex items-start gap-2.5 p-2.5 rounded-xl bg-slate-800/70">
								<Icon name="check-circle-2" class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
								<span
									><strong>Прозорий стан пристрою:</strong> реальні показники здоров'я батареї, S.M.A.R.T.
									накопичувача та тесту всіх портів PoE прямо в картці товару.</span
								>
							</div>
						</div>
					</div>
				</div>
			</div>
		</div>
	</section>

	<!-- ІНФОРМАЦІЙНА СТРІЧКА: ОПТ B2B ТА ПАСПОРТ ТЕСТУВАННЯ -->
	<section id="b2bSection" class="bg-white border-b border-slate-200">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
			<div class="grid md:grid-cols-3 gap-5" id="testingSection">
				<div class="flex items-start gap-4 p-4 rounded-2xl bg-slate-50 border border-slate-200/80">
					<div
						class="w-11 h-11 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0"
					>
						<Icon name="badge-check" class="w-6 h-6" />
					</div>
					<div>
						<h3 class="font-bold text-slate-900 text-sm">Паспорт тестування (Trust Badges)</h3>
						<p class="text-xs text-slate-600 mt-1 leading-relaxed">
							Жодних «котів у мішку»: фіксуємо залишок АКБ у %, стан S.M.A.R.T. дисків, перевірку
							PoE+ портів і надаємо гарантію до 12 міс.
						</p>
					</div>
				</div>

				<div class="flex items-start gap-4 p-4 rounded-2xl bg-slate-50 border border-slate-200/80">
					<div
						class="w-11 h-11 rounded-xl bg-blue-100 text-blue-700 flex items-center justify-center shrink-0"
					>
						<Icon name="trending-down" class="w-6 h-6" />
					</div>
					<div>
						<h3 class="font-bold text-slate-900 text-sm">Автоматичний B2B прайс від кількості</h3>
						<p class="text-xs text-slate-600 mt-1 leading-relaxed">
							Купуєте в офіс? Від <strong>3 шт.</strong> діє автоматична знижка
							<strong>-5%</strong>, а від <strong>5 шт.</strong> вмикається спеціальна
							<strong>оптова ціна B2B</strong>.
						</p>
					</div>
				</div>

				<div class="flex items-start gap-4 p-4 rounded-2xl bg-slate-50 border border-slate-200/80">
					<div
						class="w-11 h-11 rounded-xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0"
					>
						<Icon name="wrench" class="w-6 h-6" />
					</div>
					<div>
						<h3 class="font-bold text-slate-900 text-sm">Індивідуальний Апгрейд під задачі</h3>
						<p class="text-xs text-slate-600 mt-1 leading-relaxed">
							Обирайте потрібний обсяг ОЗП, SSD, кабелі живлення UK→EU або гравіювання клавіатури
							прямо у картці товару перед покупкою.
						</p>
					</div>
				</div>
			</div>
		</div>
	</section>

	<!-- СПЕЦІАЛЬНИЙ РОЗДІЛ: ПРОМИСЛОВІ ХОЛОДИЛЬНИКИ FOSTER (UK) -->
	<section
		id="fosterSection"
		class="relative overflow-hidden bg-gradient-to-br from-slate-950 via-slate-900 to-cyan-950 text-white border-b border-cyan-900/60"
	>
		<div
			class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 sm:py-14 space-y-8"
		>
			<div class="grid lg:grid-cols-12 gap-8 items-center">
				<div class="lg:col-span-7 space-y-4">
					<div
						class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-cyan-500/15 border border-cyan-400/30 text-cyan-300 text-xs font-extrabold tracking-wide"
					>
						<Icon name="snowflake" class="w-4 h-4 text-cyan-300" />
						<span>FOSTER REFRIGERATOR • MADE IN BRITAIN (KING'S LYNN, UK)</span>
					</div>

					<h2 class="text-2xl sm:text-3xl lg:text-4xl font-extrabold tracking-tight leading-tight">
						Промислові холодильники та морозильні шафи <span class="text-cyan-300">FOSTER</span>
					</h2>

					<p class="text-sm sm:text-base text-slate-300 leading-relaxed max-w-2xl">
						Прямий імпорт професійного холодильного обладнання <strong>Foster EcoPro G2</strong> з
						Великої Британії для ресторанів, супермаркетів, пекарень, dark kitchen та харчових
						виробництв. Харчова нержавіюча сталь <strong>AISI 304</strong>, стандарт
						<strong>Gastronorm GN 2/1 та GN 1/1</strong>, екологічний холодоагент
						<strong>R290</strong> та робота в гарячих цехах до <strong>+43°C</strong>.
					</p>

					<div class="flex flex-wrap items-center gap-2.5 pt-1">
						<button
							type="button"
							onclick={() => {
								selectCategoryFilter(fosterCategory?.id || 'cat-foster', 'all');
								document.getElementById('catalogSection')?.scrollIntoView({ behavior: 'smooth' });
							}}
							class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-cyan-400 hover:bg-cyan-300 text-slate-950 font-extrabold text-xs sm:text-sm shadow-lg shadow-cyan-500/20 transition"
						>
							<Icon name="snowflake" class="w-4 h-4" />
							<span>Відкрити всі моделі Foster у каталозі ({fosterProducts.length})</span>
						</button>

						{#each fosterCategory?.subcategories || ['Холодильні шафи Foster EcoPro', 'Морозильні шафи Foster', 'Холодильні столи Гастронорм'] as fSub}
							<button
								type="button"
								onclick={() => {
									selectCategoryFilter(fosterCategory?.id || 'cat-foster', fSub);
									document.getElementById('catalogSection')?.scrollIntoView({ behavior: 'smooth' });
								}}
								class="px-3.5 py-2.5 rounded-xl bg-white/10 hover:bg-white/15 border border-white/15 text-xs font-bold text-cyan-100 transition"
							>
								{fSub}
							</button>
						{/each}
					</div>
				</div>

				<div class="lg:col-span-5 grid grid-cols-2 gap-3">
					<div class="p-4 rounded-2xl bg-white/5 border border-cyan-400/20 backdrop-blur-sm">
						<div class="text-cyan-300 font-extrabold text-lg sm:text-xl">+1°C / -21°C</div>
						<div class="text-xs text-slate-300 mt-1 leading-snug">
							Середньотемпературні та морозильні шафи EcoPro G2
						</div>
					</div>
					<div class="p-4 rounded-2xl bg-white/5 border border-cyan-400/20 backdrop-blur-sm">
						<div class="text-cyan-300 font-extrabold text-lg sm:text-xl">AISI 304</div>
						<div class="text-xs text-slate-300 mt-1 leading-snug">
							Харчова нержавіюча сталь та стандарт GN 2/1 і GN 1/1
						</div>
					</div>
					<div class="p-4 rounded-2xl bg-white/5 border border-cyan-400/20 backdrop-blur-sm">
						<div class="text-cyan-300 font-extrabold text-lg sm:text-xl">24 год тест</div>
						<div class="text-xs text-slate-300 mt-1 leading-snug">
							Перевірка тиску R290, відтайки та нові ущільнювачі дверей
						</div>
					</div>
					<div class="p-4 rounded-2xl bg-white/5 border border-cyan-400/20 backdrop-blur-sm">
						<div class="text-cyan-300 font-extrabold text-lg sm:text-xl">Опт HoReCa</div>
						<div class="text-xs text-slate-300 mt-1 leading-snug">
							Спецціни від 3 та 5 одиниць для мереж і ресторанів
						</div>
					</div>
				</div>
			</div>

			{#if fosterProducts.length > 0}
				<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4 pt-2">
					{#each fosterProducts.slice(0, 4) as fp (fp.id)}
						{@const fpPricing = calculateProductPricing(fp, 1, [])}
						{@const fpFallback = createFallbackSvg(fp.sku)}
						{@const fpImg = Array.isArray(fp.images) && fp.images[0] ? fp.images[0] : fpFallback}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							onclick={() => onOpenProduct?.(fp)}
							class="group rounded-2xl bg-slate-900/90 hover:bg-slate-900 border border-cyan-500/25 hover:border-cyan-400 p-3.5 flex flex-col justify-between gap-3 cursor-pointer transition shadow-lg"
						>
							<div class="space-y-2.5">
								<div class="relative aspect-[16/10] rounded-xl overflow-hidden bg-slate-800">
									<img
										src={fpImg}
										alt={fp.name}
										onerror={(e) => {
											e.currentTarget.src = fpFallback;
										}}
										class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
									/>
									<span
										class="absolute top-2 left-2 px-2 py-0.5 rounded-md bg-cyan-400 text-slate-950 text-[10px] font-extrabold"
									>
										FOSTER • UK
									</span>
									{#if fpPricing.discountPct > 0}
										<span
											class="absolute top-2 right-2 px-2 py-0.5 rounded-md bg-rose-600 text-white text-[10px] font-extrabold"
										>
											-{fpPricing.discountPct}%
										</span>
									{/if}
								</div>

								<div>
									<div class="flex items-center justify-between text-[11px] text-slate-400">
										<span class="font-mono">{fp.sku}</span>
										<span class="text-cyan-300 font-semibold">
											{fp.stock > 0 ? `В наявності (${fp.stock})` : 'Під замовлення'}
										</span>
									</div>
									<h3 class="font-bold text-xs sm:text-sm text-white group-hover:text-cyan-300 transition line-clamp-2 mt-1 leading-snug">
										{fp.name}
									</h3>
									<p class="text-[11px] text-slate-400 line-clamp-2 mt-1 leading-relaxed">
										{fp.shortSpecs || ''}
									</p>
								</div>
							</div>

							<div class="pt-2.5 border-t border-slate-800 flex items-end justify-between gap-2">
								<div>
									{#if fpPricing.discountPct > 0}
										<div class="text-[10px] text-slate-500 line-through">
											{formatUAH(fpPricing.baseRawPrice)}
										</div>
									{/if}
									<div class="text-base font-extrabold text-white leading-none">
										{formatUAH(fpPricing.retailDiscountedUnit)}
									</div>
									<div class="text-[10px] text-cyan-300 font-semibold mt-0.5">
										Опт B2B: {formatUAH(fpPricing.tier5Unit)}
									</div>
								</div>
								<span
									class="px-2.5 py-1.5 rounded-lg bg-cyan-500/20 group-hover:bg-cyan-400 text-cyan-200 group-hover:text-slate-950 text-[11px] font-extrabold transition"
								>
									Детальніше →
								</span>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</section>

	<!-- ГОЛОВНИЙ КАТАЛОГ ІНТЕРНЕТ-МАГАЗИНУ -->
	<main id="catalogSection" class="max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-10 flex-1">
		<div class="flex flex-col md:flex-row md:items-end justify-between gap-4 mb-6">
			<div>
				<span
					style="color: {theme.hover};"
					class="text-xs font-extrabold uppercase tracking-wider">Інтернет-магазин BREXITRADE</span
				>
				<h2 class="text-2xl sm:text-3xl font-extrabold text-slate-900 mt-0.5">
					{d.catalogTitle}
				</h2>
			</div>

			<div class="flex flex-wrap items-center gap-2.5">
				<div class="inline-flex flex-wrap p-1 rounded-xl bg-slate-200/80 text-xs font-semibold gap-0.5">
					{#each [{ key: 'all', label: 'Усі' }, { key: 'Вживаний', label: 'Вживані' }, { key: 'Новий', label: 'Нові' }] as cBtn}
						<button
							type="button"
							onclick={() => (condition = cBtn.key)}
							class="px-3 py-1.5 rounded-lg transition {condition === cBtn.key
								? 'bg-white text-slate-900 shadow-sm'
								: 'text-slate-600 hover:text-slate-900'}"
						>
							{cBtn.label}
						</button>
					{/each}
				</div>

				<button
					type="button"
					onclick={() => (discountOnly = !discountOnly)}
					class="px-3 py-2 rounded-xl border text-xs font-bold transition flex items-center gap-1.5 {discountOnly
						? 'border-rose-600 bg-rose-600 text-white shadow-sm'
						: 'border-slate-200 bg-white text-slate-700 hover:border-rose-400'}"
				>
					<span>🔥 Акційні зі знижкою</span>
				</button>

				<select
					bind:value={sortBy}
					class="px-3.5 py-2 rounded-xl bg-white border border-slate-200 text-xs font-semibold text-slate-700 focus:outline-none focus:border-emerald-500"
				>
					<option value="popular">За популярністю</option>
					<option value="price_asc">Від дешевших до дорожчих</option>
					<option value="price_desc">Від дорожчих до дешевших</option>
					<option value="newest">Спочатку новинки</option>
					<option value="discount">За розміром знижки</option>
				</select>
			</div>
		</div>

		<!-- Швидка панель категорій та підкатегорій (pills) над каталогом -->
		<div class="mb-6 space-y-2.5">
			<div class="flex items-center gap-2 overflow-x-auto pb-1">
				<button
					type="button"
					onclick={() => selectCategoryFilter('all', 'all')}
					class="px-3.5 py-2 rounded-xl text-xs font-bold whitespace-nowrap transition border {categoryId ===
					'all'
						? 'bg-slate-900 text-white border-slate-900 shadow-sm'
						: 'bg-white text-slate-700 border-slate-200 hover:border-emerald-400'}"
				>
					Усі категорії ({products.length})
				</button>
				{#each categories as c (c.id)}
					{@const cnt = products.filter((p) => p.categoryId === c.id).length}
					{@const isAct = categoryId === c.id}
					<button
						type="button"
						onclick={() => selectCategoryFilter(c.id, 'all')}
						class="px-3.5 py-2 rounded-xl text-xs font-bold whitespace-nowrap transition border flex items-center gap-1.5 {isAct
							? 'bg-emerald-600 text-white border-emerald-600 shadow-sm'
							: 'bg-white text-slate-700 border-slate-200 hover:border-emerald-400'}"
					>
						<Icon name={c.icon || 'folder'} class="w-3.5 h-3.5" />
						<span>{c.name}</span>
						<span class="opacity-75 text-[11px]">({cnt})</span>
					</button>
				{/each}
			</div>

			{#if activeCat && Array.isArray(activeCat.subcategories) && activeCat.subcategories.length > 0}
				<div class="flex flex-wrap items-center gap-1.5 pl-1">
					<span class="text-[11px] font-bold text-slate-400 mr-1">Підкатегорії:</span>
					<button
						type="button"
						onclick={() => selectCategoryFilter(activeCat.id, 'all')}
						class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition {subcategory === 'all'
							? 'bg-slate-800 text-white'
							: 'bg-slate-200/80 text-slate-700 hover:bg-slate-300'}"
					>
						Усі в «{activeCat.name}»
					</button>
					{#each activeCat.subcategories as sub}
						<button
							type="button"
							onclick={() => selectCategoryFilter(activeCat.id, sub)}
							class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition {subcategory === sub
								? 'bg-emerald-600 text-white'
								: 'bg-white border border-slate-200 text-slate-700 hover:border-emerald-400'}"
						>
							{sub}
						</button>
					{/each}
				</div>
			{/if}
		</div>

		<div class="grid lg:grid-cols-12 gap-7">
			<!-- БІЧНА ПАНЕЛЬ КАТЕГОРІЙ ТА ПІДКАТЕГОРІЙ -->
			<aside class="lg:col-span-3 space-y-4">
				<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
					<div class="flex items-center justify-between mb-3">
						<h3 class="font-bold text-sm text-slate-900 flex items-center gap-2">
							<Icon name="folder-tree" class="w-4 h-4 text-emerald-600" />
							Категорії товарів
						</h3>
						<button
							type="button"
							onclick={resetCatalogFilters}
							class="text-xs text-emerald-600 hover:text-emerald-700 font-medium"
						>
							Скинути
						</button>
					</div>

					<div class="space-y-1.5">
						<button
							type="button"
							onclick={() => selectCategoryFilter('all', 'all')}
							class="w-full flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold transition {categoryId ===
							'all'
								? 'bg-emerald-600 text-white shadow-sm'
								: 'text-slate-700 hover:bg-slate-100'}"
						>
							<span class="flex items-center gap-2">
								<Icon name="grid" class="w-4 h-4" />
								Усі товари магазину
							</span>
							<span
								class="px-2 py-0.5 rounded-full text-[11px] {categoryId === 'all'
									? 'bg-white/20 text-white'
									: 'bg-slate-100 text-slate-600'}">{products.length}</span
							>
						</button>

						{#each categories as cat (cat.id)}
							{@const catCount = products.filter((p) => p.categoryId === cat.id).length}
							{@const isCatActive = categoryId === cat.id}
							<div class="pt-1">
								<button
									type="button"
									onclick={() => selectCategoryFilter(cat.id, 'all')}
									class="w-full flex items-center justify-between px-3 py-2 rounded-xl text-xs font-semibold transition {isCatActive &&
									subcategory === 'all'
										? 'bg-slate-900 text-white'
										: isCatActive
											? 'bg-emerald-50 text-emerald-800'
											: 'text-slate-700 hover:bg-slate-100'}"
								>
									<span class="flex items-center gap-2 text-left">
										<Icon name={cat.icon || 'folder'} class="w-4 h-4 shrink-0" />
										<span>{cat.name}</span>
									</span>
									<span
										class="px-2 py-0.5 rounded-full text-[11px] {isCatActive &&
										subcategory === 'all'
											? 'bg-white/20 text-white'
											: 'bg-slate-100 text-slate-600'}">{catCount}</span
									>
								</button>

								{#if Array.isArray(cat.subcategories) && cat.subcategories.length > 0}
									<div class="pl-6 pr-1 mt-1 space-y-0.5 border-l-2 border-slate-100 ml-4">
										{#each cat.subcategories as sub}
											{@const subActive = isCatActive && subcategory === sub}
											<button
												type="button"
												onclick={() => selectCategoryFilter(cat.id, sub)}
												class="w-full text-left px-2.5 py-1.5 rounded-lg text-[11px] transition flex items-center justify-between {subActive
													? 'bg-emerald-600 text-white font-semibold'
													: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100'}"
											>
												<span>{sub}</span>
											</button>
										{/each}
									</div>
								{/if}
							</div>
						{/each}
					</div>
				</div>

				<!-- Промо-блок B2B у сайдбарі -->
				<div class="rounded-2xl bg-gradient-to-br from-slate-900 to-slate-800 text-white p-5 shadow-md">
					<div
						class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md bg-emerald-500/20 text-emerald-300 text-[11px] font-bold mb-3"
					>
						<Icon name="briefcase" class="w-3.5 h-3.5" />
						Системним адміністраторам
					</div>
					<h4 class="font-bold text-sm leading-snug">Комплектуєте офіс або серверну кімнату?</h4>
					<p class="text-xs text-slate-300 mt-2 leading-relaxed">
						Обирайте від 3 або 5 одиниць прямо у картці товару — система миттєво перерахує ціну за
						оптовою шкалою B2B.
					</p>
				</div>
			</aside>

			<!-- СІТКА ТОВАРІВ -->
			<div class="lg:col-span-9">
				<div class="flex flex-wrap items-center justify-between gap-2 mb-4 text-xs text-slate-600">
					<div class="flex flex-wrap items-center gap-2">
						<span>Знайдено позицій: <strong class="text-slate-900">{filteredProducts.length}</strong></span>
						{#if activeCat}
							<span class="px-2.5 py-0.5 rounded-full bg-slate-200 text-slate-800 font-medium">
								{activeCat.name}{subcategory !== 'all' ? ' → ' + subcategory : ''}
							</span>
						{/if}
						{#if searchQuery}
							<span class="px-2.5 py-0.5 rounded-full bg-emerald-100 text-emerald-800 font-medium">
								Пошук: "{searchQuery}"
							</span>
						{/if}
					</div>
					<span class="text-[11px] text-slate-500"
						>Натисніть на товар для вибору Апгрейду та Оптової ціни B2B</span
					>
				</div>

				{#if filteredProducts.length === 0}
					<div class="bg-white rounded-2xl border border-slate-200 p-10 text-center space-y-3">
						<div
							class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-500 flex items-center justify-center mx-auto"
						>
							<Icon name="package-search" class="w-6 h-6" />
						</div>
						<h3 class="font-bold text-slate-900 text-base">За вашим запитом товарів не знайдено</h3>
						<p class="text-xs text-slate-500 max-w-md mx-auto">
							Спробуйте змінити категорію, фільтр стану або очистити пошуковий запит.
						</p>
						<button
							type="button"
							onclick={resetCatalogFilters}
							class="px-4 py-2 rounded-xl bg-emerald-600 text-white text-xs font-bold hover:bg-emerald-500 transition"
						>
							Показати весь каталог
						</button>
					</div>
				{:else}
					<div class="grid sm:grid-cols-2 xl:grid-cols-3 gap-5">
						{#each filteredProducts as p (p.id)}
							{@const pricing = calculateProductPricing(p, 1, [])}
							{@const fallbackImg = createFallbackSvg(p.sku)}
							{@const mainImg =
								Array.isArray(p.images) && p.images[0] ? p.images[0] : fallbackImg}
							{@const hasPassport =
								Array.isArray(p.testingPassport) && p.testingPassport.length > 0}
							{@const upgradesCount = Array.isArray(p.upgrades) ? p.upgrades.length : 0}

							<!-- svelte-ignore a11y_click_events_have_key_events -->
							<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
							<article
								onclick={() => onOpenProduct?.(p)}
								class="group bg-white rounded-2xl border border-slate-200 hover:border-emerald-500/60 shadow-sm hover:shadow-xl transition-all duration-200 flex flex-col overflow-hidden cursor-pointer"
							>
								<div class="relative aspect-[4/3] bg-slate-100 overflow-hidden">
									<img
										src={mainImg}
										alt={p.name}
										onerror={(e) => {
											e.currentTarget.src = fallbackImg;
										}}
										class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
									/>

									<div class="absolute top-3 left-3 flex flex-wrap gap-1.5">
										<span
											class="px-2.5 py-1 rounded-lg text-[11px] font-bold shadow-sm {p.condition ===
											'Новий'
												? 'bg-blue-600 text-white'
												: 'bg-slate-900/90 text-emerald-300 backdrop-blur-sm'}"
										>
											{p.condition === 'Новий' ? 'НОВИЙ' : 'ВЖИВАНИЙ • UK/ЄС'}
										</span>
										{#if pricing.discountPct > 0}
											<span
												class="px-2 py-1 rounded-lg bg-rose-600 text-white text-[11px] font-extrabold shadow-sm"
												>-{pricing.discountPct}%</span
											>
										{/if}
									</div>

									{#if hasPassport}
										<div
											class="absolute bottom-2.5 left-2.5 right-2.5 flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl bg-emerald-950/90 text-emerald-300 border border-emerald-500/40 backdrop-blur-sm text-[11px] font-medium"
										>
											<Icon name="shield-check" class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
											<span class="truncate">{p.testingPassport[0]}</span>
										</div>
									{/if}
								</div>

								<div class="p-4 flex-1 flex flex-col justify-between space-y-3">
									<div>
										<div class="flex items-center justify-between gap-2 text-[11px] text-slate-400 mb-1">
											<span class="font-mono">SKU: {p.sku}</span>
											<span class="text-emerald-600 font-semibold"
												>{p.stock > 0 ? `В наявності (${p.stock} шт.)` : 'Під замовлення'}</span
											>
										</div>

										<h3
											class="font-bold text-sm text-slate-900 group-hover:text-emerald-700 transition line-clamp-2 leading-snug"
										>
											{p.name}
										</h3>

										<p class="text-xs text-slate-500 mt-1.5 line-clamp-2 leading-relaxed">
											{p.shortSpecs || ''}
										</p>
									</div>

									<div class="space-y-2.5 pt-2 border-t border-slate-100">
										<div class="flex flex-wrap items-center gap-1.5">
											{#if upgradesCount > 0}
												<span
													class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-amber-50 text-amber-800 border border-amber-200/80 text-[10px] font-semibold"
												>
													<Icon name="cpu" class="w-3 h-3" />
													Конфігуратор ({upgradesCount} опції)
												</span>
											{/if}
											<span
												class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-blue-50 text-blue-700 border border-blue-200/70 text-[10px] font-semibold"
											>
												Опт B2B: {formatUAH(pricing.tier5Unit)}
											</span>
										</div>

										<div class="flex items-end justify-between gap-2">
											<div>
												{#if pricing.discountPct > 0}
													<div class="text-[11px] text-slate-400 line-through">
														{formatUAH(pricing.baseRawPrice)}
													</div>
												{/if}
												<div class="text-lg font-extrabold text-slate-900 leading-none">
													{formatUAH(pricing.retailDiscountedUnit)}
												</div>
											</div>

											<button
												type="button"
												onclick={(e) => {
													e.stopPropagation();
													onOpenProduct?.(p);
												}}
												class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-900 group-hover:bg-emerald-600 text-white text-xs font-bold transition"
											>
												<span>Налаштувати</span>
												<Icon name="arrow-right" class="w-3.5 h-3.5" />
											</button>
										</div>
									</div>
								</div>
							</article>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	</main>

	<!-- ФУТЕР САЙТУ (Секретний спосіб №2: 3 швидких кліки по © 2026 BREXITRADE) -->
	<footer id="contactsSection" class="bg-slate-950 text-slate-400 border-t border-slate-800 mt-12">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
			<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-8 pb-10 border-b border-slate-800/80">
				<div class="space-y-3">
					<div class="flex items-center gap-2.5">
						<div
							class="w-8 h-8 rounded-lg bg-emerald-500 text-slate-950 font-extrabold flex items-center justify-center text-sm"
						>
							BT
						</div>
						<span class="font-extrabold text-white text-base tracking-tight">BREXITRADE</span>
					</div>
					<p class="text-xs text-slate-400 leading-relaxed">
						ТОВ «БРЕКЗІТ ТРЕЙД» — прямий імпортер вживаної корпоративної IT-техніки, серверів,
						мережевого обладнання та побутової техніки з Великої Британії і ЄС, а також офіційний
						постачальник нових рішень.
					</p>
				</div>

				<div>
					<h4 class="text-white font-bold text-sm mb-3">Напрямки магазину</h4>
					<ul class="space-y-2 text-xs">
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter('cat-laptops')}
								class="hover:text-emerald-400 transition">Бізнес-ноутбуки та робочі станції</a
							>
						</li>
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter('cat-pc')}
								class="hover:text-emerald-400 transition">Системні блоки та Міні-ПК</a
							>
						</li>
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter('cat-servers')}
								class="hover:text-emerald-400 transition">Стоєчні сервери 1U / 2U</a
							>
						</li>
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter('cat-network')}
								class="hover:text-emerald-400 transition">Керовані свічі PoE+ та MikroTik</a
							>
						</li>
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter('cat-appliances')}
								class="hover:text-emerald-400 transition">Кавомашини та техніка з Британії</a
							>
						</li>
						<li>
							<a
								href="#catalogSection"
								onclick={() => selectCategoryFilter(fosterCategory?.id || 'cat-foster')}
								class="text-cyan-400 hover:text-cyan-300 font-semibold transition"
								>❄️ Промислові холодильники Foster (UK)</a
							>
						</li>
					</ul>
				</div>

				<div>
					<h4 class="text-white font-bold text-sm mb-3">Клієнтам та B2B</h4>
					<ul class="space-y-2 text-xs">
						<li>Паспорт інженерного тестування</li>
						<li>Конфігуратор ОЗП / SSD / Гравіювання</li>
						<li>Оптові знижки від 3 та 5 одиниць</li>
						<li>Доставка: Нова Пошта, Укрпошта, Кур'єр</li>
						<li>Оплата: Післяплата, Безготівковий рахунок</li>
					</ul>
				</div>

				<div>
					<h4 class="text-white font-bold text-sm mb-3">Контакти та склад</h4>
					<ul class="space-y-2.5 text-xs">
						<li class="flex items-start gap-2">
							<Icon name="map-pin" class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
							<span>{d.contactAddress}</span>
						</li>
						<li class="flex items-center gap-2">
							<Icon name="phone" class="w-4 h-4 text-emerald-400 shrink-0" />
							<a href={cleanTelHref} class="text-white font-semibold hover:text-emerald-400"
								>{d.contactPhone}</a
							>
						</li>
						<li class="flex items-center gap-2">
							<Icon name="mail" class="w-4 h-4 text-emerald-400 shrink-0" />
							<span>{d.contactEmail}</span>
						</li>
					</ul>
				</div>
			</div>

			<div
				class="pt-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-500"
			>
				<div>
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<span onclick={handleSecretCopyrightClick} class="no-select cursor-default"
						>© 2026 BREXITRADE</span
					>
					<span> — ТОВ «БРЕКЗІТ ТРЕЙД». Усі права захищено.</span>
				</div>
				<div class="flex items-center gap-4">
					<span>Гарантійний сервіс та підтримка B2B</span>
				</div>
			</div>
		</div>
	</footer>
</div>
