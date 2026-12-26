import { DEFAULT_SITE_DESIGN } from '$lib/utils.js';

/** @type {import('./$types').PageLoad} */
export async function load({ fetch }) {
	try {
		const res = await fetch('/api/storefront');
		if (res.ok) {
			const data = await res.json();
			return {
				siteDesign: data.siteDesign || DEFAULT_SITE_DESIGN,
				categories: data.categories || [],
				products: data.products || []
			};
		}
	} catch {
		// Fallback gracefully if API is starting up
	}
	return {
		siteDesign: DEFAULT_SITE_DESIGN,
		categories: [],
		products: []
	};
}
