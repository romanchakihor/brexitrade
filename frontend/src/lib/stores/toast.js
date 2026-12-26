import { writable } from 'svelte/store';

export const toasts = writable([]);

let nextToastId = 1;

export function showToast(message, type = 'success') {
	const id = nextToastId++;
	toasts.update((list) => [...list, { id, message, type }]);
	setTimeout(() => {
		dismissToast(id);
	}, 4200);
}

export function dismissToast(id) {
	toasts.update((list) => list.filter((t) => t.id !== id));
}
