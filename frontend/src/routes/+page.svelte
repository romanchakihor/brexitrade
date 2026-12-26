<script>
	import { onMount } from 'svelte';
	import Storefront from '$lib/components/Storefront.svelte';
	import ProductModal from '$lib/components/ProductModal.svelte';
	import CartDrawer from '$lib/components/CartDrawer.svelte';
	import AdminPinModal from '$lib/components/AdminPinModal.svelte';
	import AdminCabinet from '$lib/components/admin/AdminCabinet.svelte';
	import { api, getAdminToken, setAdminToken } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';
	import {
		DEFAULT_SITE_DESIGN,
		STORE_BG_THEMES,
		calculateProductPricing
	} from '$lib/utils.js';

	const CART_STORAGE_KEY = 'brexitrade_store_v4_cart';

	let { data } = $props();

	let siteDesign = $state({ ...DEFAULT_SITE_DESIGN });
	let categories = $state([]);
	let products = $state([]);

	$effect(() => {
		if (data) {
			siteDesign = { ...DEFAULT_SITE_DESIGN, ...(data.siteDesign || {}) };
			categories = data.categories || [];
			products = data.products || [];
		}
	});

	let cart = $state([]);
	let activeModalProduct = $state(null);
	let cartDrawerOpen = $state(false);
	let pinModalOpen = $state(false);
	let inAdminCabinet = $state(false);

	async function refreshStorefront() {
		try {
			const fresh = await api.getStorefront();
			siteDesign = { ...DEFAULT_SITE_DESIGN, ...(fresh.siteDesign || {}) };
			categories = fresh.categories || [];
			products = fresh.products || [];
		} catch {
			// ignore transient errors
		}
	}

	onMount(() => {
		try {
			const rawCart = localStorage.getItem(CART_STORAGE_KEY);
			if (rawCart) {
				cart = JSON.parse(rawCart);
			}
		} catch {
			cart = [];
		}
		if (products.length === 0) {
			refreshStorefront();
		}
	});

	function persistCart(nextCart) {
		cart = nextCart;
		try {
			localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(cart));
		} catch {
			// ignore
		}
	}

	$effect(() => {
		if (typeof document !== 'undefined') {
			const d = { ...DEFAULT_SITE_DESIGN, ...(siteDesign || {}) };
			document.body.style.fontFamily = `'${d.fontFamily || 'Inter'}', sans-serif`;
			document.documentElement.style.fontSize = (Number(d.baseFontSize) || 16) + 'px';
			const bgInfo = STORE_BG_THEMES[d.storeBgTheme] || STORE_BG_THEMES.slate;
			document.body.style.backgroundColor = inAdminCabinet ? '#f1f5f9' : bgInfo.bg;
		}
	});

	let cartSummary = $derived.by(() => {
		let totalItems = 0;
		let totalSum = 0;
		let totalSavings = 0;
		const detailedItems = [];

		cart.forEach((item) => {
			const product = products.find((p) => p.id === item.productId);
			if (!product) return;
			const pricing = calculateProductPricing(product, item.qty, item.selectedUpgradeIds || []);
			totalItems += item.qty;
			totalSum += pricing.lineTotal;
			totalSavings += pricing.totalSavings;
			detailedItems.push({
				...item,
				product,
				pricing
			});
		});

		return { totalItems, totalSum, totalSavings, detailedItems };
	});

	function handleAddToCart(product, qty, selectedUpgradeIds, openCheckoutImmediately) {
		const sortedUpgKey = [...selectedUpgradeIds].sort().join('|');
		const cartKey = `${product.id}::${sortedUpgKey}`;
		const maxStock = product.stock > 0 ? product.stock : 99;

		const next = [...cart];
		const existingIdx = next.findIndex((i) => i.cartKey === cartKey);
		if (existingIdx >= 0) {
			next[existingIdx] = {
				...next[existingIdx],
				qty: Math.min(maxStock, next[existingIdx].qty + qty)
			};
		} else {
			next.push({
				cartKey,
				productId: product.id,
				qty,
				selectedUpgradeIds: [...selectedUpgradeIds]
			});
		}

		persistCart(next);
		activeModalProduct = null;

		if (openCheckoutImmediately) {
			cartDrawerOpen = true;
		} else {
			showToast(`«${product.name}» додано до кошика!`);
		}
	}

	function handleUpdateCartQty(cartKey, delta) {
		const idx = cart.findIndex((i) => i.cartKey === cartKey);
		if (idx === -1) return;
		const item = cart[idx];
		const product = products.find((p) => p.id === item.productId);
		const maxStock = product && product.stock > 0 ? product.stock : 99;
		const nextQty = item.qty + delta;

		if (nextQty <= 0) {
			persistCart(cart.filter((i) => i.cartKey !== cartKey));
		} else {
			const copy = [...cart];
			copy[idx] = { ...item, qty: Math.min(maxStock, nextQty) };
			persistCart(copy);
		}
	}

	function handleRemoveCartItem(cartKey) {
		persistCart(cart.filter((i) => i.cartKey !== cartKey));
	}

	async function handleOrderCompleted() {
		persistCart([]);
		await refreshStorefront();
	}

	async function handleSecretAdminTrigger() {
		const existingToken = getAdminToken();
		if (existingToken) {
			try {
				await api.verifyAdmin();
				inAdminCabinet = true;
				window.scrollTo({ top: 0, behavior: 'smooth' });
				return;
			} catch {
				setAdminToken(null);
			}
		}
		pinModalOpen = true;
	}
</script>

{#if inAdminCabinet}
	<AdminCabinet
		onExitAdmin={(forceLogout) => {
			if (forceLogout) setAdminToken(null);
			inAdminCabinet = false;
			refreshStorefront();
		}}
		onStorefrontSync={refreshStorefront}
	/>
{:else}
	<Storefront
		{siteDesign}
		{categories}
		{products}
		{cartSummary}
		onOpenProduct={(prod) => (activeModalProduct = prod)}
		onOpenCart={() => (cartDrawerOpen = true)}
		onSecretAdminTrigger={handleSecretAdminTrigger}
	/>
{/if}

<ProductModal
	product={activeModalProduct}
	onClose={() => (activeModalProduct = null)}
	onAddToCart={handleAddToCart}
/>

<CartDrawer
	open={cartDrawerOpen}
	{cartSummary}
	onClose={() => (cartDrawerOpen = false)}
	onUpdateQty={handleUpdateCartQty}
	onRemoveItem={handleRemoveCartItem}
	onOrderCompleted={handleOrderCompleted}
/>

<AdminPinModal
	open={pinModalOpen}
	onClose={() => (pinModalOpen = false)}
	onAuthenticated={() => {
		pinModalOpen = false;
		inAdminCabinet = true;
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}}
/>
