<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';

	let { open = false, currentUser = null, onClose } = $props();

	let currentPassword = $state('');
	let newPassword = $state('');
	let confirmPassword = $state('');
	let showPass = $state(false);
	let saving = $state(false);

	$effect(() => {
		if (open) {
			currentPassword = '';
			newPassword = '';
			confirmPassword = '';
			showPass = false;
		}
	});

	async function handleSubmit(e) {
		e.preventDefault();
		if (newPassword.trim().length < 6) {
			showToast('Новий пароль має містити щонайменше 6 символів', 'error');
			return;
		}
		if (newPassword.trim() !== confirmPassword.trim()) {
			showToast('Новий пароль та підтвердження не збігаються', 'error');
			return;
		}

		saving = true;
		try {
			await api.changeOwnPassword(currentPassword.trim(), newPassword.trim());
			showToast('Ваш пароль успішно оновлено та захешовано (bcrypt)!');
			onClose?.();
		} catch (err) {
			showToast(err.message || 'Не вдалося змінити пароль', 'error');
		} finally {
			saving = false;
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
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={handleSubmit}
			class="bg-white rounded-3xl shadow-2xl w-full max-w-md overflow-hidden border border-slate-200"
		>
			<div class="px-5 py-4 bg-slate-900 text-white flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Icon name="key" class="w-4 h-4 text-emerald-400" />
					<h3 class="font-extrabold text-sm">
						Зміна пароля (@{currentUser?.username || 'admin'})
					</h3>
				</div>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="text-slate-400 hover:text-white font-bold"
				>
					✕
				</button>
			</div>

			<div class="p-5 space-y-3.5 text-xs">
				<div>
					<label class="block font-bold text-slate-700 mb-1" for="cpCur">Поточний пароль *</label>
					<input
						id="cpCur"
						type={showPass ? 'text' : 'password'}
						required
						bind:value={currentPassword}
						class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-bold"
					/>
				</div>

				<div>
					<label class="block font-bold text-slate-700 mb-1" for="cpNew">
						Новий пароль (мінімум 6 символів) *
					</label>
					<input
						id="cpNew"
						type={showPass ? 'text' : 'password'}
						required
						bind:value={newPassword}
						class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-bold"
					/>
				</div>

				<div>
					<label class="block font-bold text-slate-700 mb-1" for="cpConf">
						Повторіть новий пароль *
					</label>
					<input
						id="cpConf"
						type={showPass ? 'text' : 'password'}
						required
						bind:value={confirmPassword}
						class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-bold"
					/>
				</div>

				<label class="inline-flex items-center gap-2 text-slate-600 cursor-pointer">
					<input type="checkbox" bind:checked={showPass} class="rounded accent-emerald-600" />
					<span>Показати символи паролів</span>
				</label>

				<div class="flex justify-end gap-2 pt-2 border-t border-slate-100">
					<button
						type="button"
						onclick={() => onClose?.()}
						class="px-4 py-2.5 rounded-xl bg-slate-100 font-bold text-slate-700"
					>
						Скасувати
					</button>
					<button
						type="submit"
						disabled={saving}
						class="px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-extrabold"
					>
						{saving ? 'Оновлення...' : '💾 Оновити пароль'}
					</button>
				</div>
			</div>
		</form>
	</div>
{/if}
