const TOKEN_STORAGE_KEY = 'brexitrade_admin_token';

export function getAdminToken() {
	if (typeof window === 'undefined') return null;
	try {
		return sessionStorage.getItem(TOKEN_STORAGE_KEY);
	} catch {
		return null;
	}
}

export function setAdminToken(token) {
	if (typeof window === 'undefined') return;
	try {
		if (token) {
			sessionStorage.setItem(TOKEN_STORAGE_KEY, token);
		} else {
			sessionStorage.removeItem(TOKEN_STORAGE_KEY);
		}
	} catch {
		// ignore storage errors
	}
}

async function apiFetch(path, options = {}) {
	const headers = { ...(options.headers || {}) };
	if (options.body && !headers['Content-Type']) {
		headers['Content-Type'] = 'application/json';
	}

	const token = getAdminToken();
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	const resp = await fetch(path, {
		...options,
		credentials: 'same-origin',
		headers
	});

	let data = null;
	const text = await resp.text();
	if (text) {
		try {
			data = JSON.parse(text);
		} catch {
			data = { error: text };
		}
	}

	if (!resp.ok) {
		if (resp.status === 401 && path.startsWith('/api/admin')) {
			setAdminToken(null);
		}
		const err = new Error(data?.error || `Помилка запиту (${resp.status})`);
		// @ts-ignore
		err.status = resp.status;
		// @ts-ignore
		err.data = data;
		throw err;
	}

	return data;
}

export const api = {
	getStorefront: () => apiFetch('/api/storefront'),
	submitPublicOrder: (payload) =>
		apiFetch('/api/orders', { method: 'POST', body: JSON.stringify(payload) }),
	loginAdmin: (username, password) =>
		apiFetch('/api/auth/login', {
			method: 'POST',
			body: JSON.stringify({ username, password })
		}),
	logoutAdmin: async () => {
		try {
			await apiFetch('/api/auth/logout', { method: 'POST' });
		} finally {
			setAdminToken(null);
		}
	},
	verifyAdmin: () => apiFetch('/api/auth/verify'),
	changeOwnPassword: (currentPassword, newPassword) =>
		apiFetch('/api/auth/change-password', {
			method: 'POST',
			body: JSON.stringify({ currentPassword, newPassword })
		}),

	getAdminBootstrap: () => apiFetch('/api/admin/bootstrap'),
	exportDatabaseBackup: async () => {
		const backupData = await apiFetch('/api/admin/backup');
		const now = new Date();
		const pad = (n) => String(n).padStart(2, '0');
		const stamp = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}_${pad(now.getHours())}-${pad(now.getMinutes())}`;
		const fileName = `BREXITRADE_DB_Backup_${stamp}.json`;
		const blob = new Blob([JSON.stringify(backupData, null, 2)], {
			type: 'application/json;charset=utf-8'
		});
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = fileName;
		document.body.appendChild(a);
		a.click();
		a.remove();
		URL.revokeObjectURL(url);
		return { fileName, counts: backupData?.counts };
	},
	restoreDatabaseBackup: (backupPayload) =>
		apiFetch('/api/admin/restore', {
			method: 'POST',
			body: JSON.stringify(backupPayload)
		}),

	// Users & RBAC
	listUsers: () => apiFetch('/api/admin/users'),
	createUser: (payload) =>
		apiFetch('/api/admin/users', { method: 'POST', body: JSON.stringify(payload) }),
	updateUser: (id, payload) =>
		apiFetch(`/api/admin/users/${encodeURIComponent(id)}`, {
			method: 'PUT',
			body: JSON.stringify(payload)
		}),
	deleteUser: (id) =>
		apiFetch(`/api/admin/users/${encodeURIComponent(id)}`, { method: 'DELETE' }),

	// Products & Barcode/QR Scanner
	listProducts: () => apiFetch('/api/admin/products'),
	lookupProductByCode: (code) =>
		apiFetch(`/api/admin/products/lookup?code=${encodeURIComponent(code)}`),
	adjustProductStock: (id, payload) =>
		apiFetch(`/api/admin/products/${encodeURIComponent(id)}/stock`, {
			method: 'PATCH',
			body: JSON.stringify(payload)
		}),
	createProduct: (prod) =>
		apiFetch('/api/admin/products', { method: 'POST', body: JSON.stringify(prod) }),
	updateProduct: (id, prod) =>
		apiFetch(`/api/admin/products/${encodeURIComponent(id)}`, {
			method: 'PUT',
			body: JSON.stringify(prod)
		}),
	deleteProduct: (id) =>
		apiFetch(`/api/admin/products/${encodeURIComponent(id)}`, { method: 'DELETE' }),
	applyBulkDiscount: (productIds, discountPercent) =>
		apiFetch('/api/admin/products/bulk-discount', {
			method: 'POST',
			body: JSON.stringify({ productIds, discountPercent })
		}),
	updateQuickDiscount: (id, discountPercent) =>
		apiFetch(`/api/admin/products/${encodeURIComponent(id)}/discount`, {
			method: 'PATCH',
			body: JSON.stringify({ discountPercent })
		}),
	updateQuickCosts: (id, costs) =>
		apiFetch(`/api/admin/products/${encodeURIComponent(id)}/costs`, {
			method: 'PATCH',
			body: JSON.stringify(costs)
		}),
	importProducts: (mode, items) =>
		apiFetch('/api/admin/products/import', {
			method: 'POST',
			body: JSON.stringify({ mode, items })
		}),

	// Categories
	listCategories: () => apiFetch('/api/admin/categories'),
	createCategory: (payload) =>
		apiFetch('/api/admin/categories', { method: 'POST', body: JSON.stringify(payload) }),
	updateCategory: (id, payload) =>
		apiFetch(`/api/admin/categories/${encodeURIComponent(id)}`, {
			method: 'PATCH',
			body: JSON.stringify(payload)
		}),
	deleteCategory: (id, moveTo) =>
		apiFetch(
			`/api/admin/categories/${encodeURIComponent(id)}?moveTo=${encodeURIComponent(moveTo || '')}`,
			{ method: 'DELETE' }
		),
	addSubcategory: (catId, name) =>
		apiFetch(`/api/admin/categories/${encodeURIComponent(catId)}/subcategories`, {
			method: 'POST',
			body: JSON.stringify({ name })
		}),
	renameSubcategory: (catId, index, newName) =>
		apiFetch(`/api/admin/categories/${encodeURIComponent(catId)}/subcategories`, {
			method: 'PUT',
			body: JSON.stringify({ index, newName })
		}),
	deleteSubcategory: (catId, index) =>
		apiFetch(
			`/api/admin/categories/${encodeURIComponent(catId)}/subcategories?index=${index}`,
			{ method: 'DELETE' }
		),

	// Orders
	listOrders: () => apiFetch('/api/admin/orders'),
	updateOrderStatus: (id, status) =>
		apiFetch(`/api/admin/orders/${encodeURIComponent(id)}/status`, {
			method: 'PATCH',
			body: JSON.stringify({ status })
		}),
	updateOrderTTN: (id, ttnAndNote) =>
		apiFetch(`/api/admin/orders/${encodeURIComponent(id)}/ttn`, {
			method: 'PATCH',
			body: JSON.stringify({ ttnAndNote })
		}),
	deleteOrder: (id) =>
		apiFetch(`/api/admin/orders/${encodeURIComponent(id)}`, { method: 'DELETE' }),

	// CRM Customers
	listCustomers: () => apiFetch('/api/admin/customers'),
	createCustomer: (payload) =>
		apiFetch('/api/admin/customers', { method: 'POST', body: JSON.stringify(payload) }),
	updateCustomerNote: (id, notes) =>
		apiFetch(`/api/admin/customers/${encodeURIComponent(id)}/note`, {
			method: 'PATCH',
			body: JSON.stringify({ notes })
		}),
	deleteCustomer: (id) =>
		apiFetch(`/api/admin/customers/${encodeURIComponent(id)}`, { method: 'DELETE' }),

	// Site Design
	getDesign: () => apiFetch('/api/admin/design'),
	saveDesign: (design) =>
		apiFetch('/api/admin/design', { method: 'PUT', body: JSON.stringify(design) }),
	resetDesign: () => apiFetch('/api/admin/design/reset', { method: 'POST' }),

	// Analytics
	getAnalytics: ({ period, dateFrom, dateTo, statusScope }) => {
		const params = new URLSearchParams({
			period: period || 'month',
			dateFrom: dateFrom || '',
			dateTo: dateTo || '',
			statusScope: statusScope || 'active'
		});
		return apiFetch(`/api/admin/analytics?${params.toString()}`);
	},

	// HomeShare Cloud Folder (multi-GB chunked upload + streaming download from anywhere)
	homeShareList: (dir = '') =>
		apiFetch(`/api/admin/homeshare/list?dir=${encodeURIComponent(dir)}`),
	homeShareMkdir: (dir, name) =>
		apiFetch('/api/admin/homeshare/mkdir', {
			method: 'POST',
			body: JSON.stringify({ dir, name })
		}),
	homeShareRename: (path, newName) =>
		apiFetch('/api/admin/homeshare/rename', {
			method: 'POST',
			body: JSON.stringify({ path, newName })
		}),
	homeShareDelete: (path) =>
		apiFetch('/api/admin/homeshare/delete', {
			method: 'POST',
			body: JSON.stringify({ path })
		}),
	homeShareUploadInit: (dir, fileName, totalSize) =>
		apiFetch('/api/admin/homeshare/upload/init', {
			method: 'POST',
			body: JSON.stringify({ dir, fileName, totalSize })
		}),
	homeShareUploadChunk: (uploadId, offset, blob, signal) =>
		apiFetch(
			`/api/admin/homeshare/upload/chunk?id=${encodeURIComponent(uploadId)}&offset=${offset}`,
			{
				method: 'POST',
				headers: { 'Content-Type': 'application/octet-stream' },
				body: blob,
				signal
			}
		),
	homeShareUploadComplete: (uploadId) =>
		apiFetch('/api/admin/homeshare/upload/complete', {
			method: 'POST',
			body: JSON.stringify({ uploadId })
		}),
	homeShareUploadAbort: (uploadId) =>
		apiFetch('/api/admin/homeshare/upload/abort', {
			method: 'POST',
			body: JSON.stringify({ uploadId })
		}),
	homeSharePrepareZip: (dir = '', paths = []) =>
		apiFetch('/api/admin/homeshare/zip/prepare', {
			method: 'POST',
			body: JSON.stringify({ dir, paths })
		}),
	getHomeShareDownloadUrl: (path, inline = false) => {
		const params = new URLSearchParams({ path });
		if (inline) params.set('inline', '1');
		const tok = getAdminToken();
		if (tok) params.set('token', tok);
		return `/api/admin/homeshare/download?${params.toString()}`;
	},
	getHomeShareZipUrl: (dir = '', paths = [], zipId = '') => {
		const params = new URLSearchParams();
		if (zipId) {
			params.set('id', zipId);
		} else {
			if (dir) params.set('dir', dir);
			for (const p of paths || []) {
				if (p) params.append('path', p);
			}
		}
		const tok = getAdminToken();
		if (tok) params.set('token', tok);
		return `/api/admin/homeshare/zip?${params.toString()}`;
	}
};
