<script>
	import Icon from './Icon.svelte';
	import { api, setAdminToken } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';

	let { open = false, onClose, onAuthenticated } = $props();

	let pin = $state('');
	let errorMsg = $state('');
	let loading = $state(false);
	let inputEl = $state(null);

	$effect(() => {
		if (open) {
			pin = '';
			errorMsg = '';
			setTimeout(() => inputEl?.focus(), 60);
		}
	});

	async function handleSubmit(e) {
		e.preventDefault();
		errorMsg = '';
		loading = true;
		try {
			const res = await api.loginAdmin(pin.trim());
			setAdminToken(res.token);
			showToast('Вітаємо в Кабінеті адміністратора БРЕКЗІТ ТРЕЙД!');
			onAuthenticated?.();
		} catch (err) {
			errorMsg = err.message || 'Невірний PIN-код. Спробуйте ще раз.';
			pin = '';
			inputEl?.focus();
		} finally {
			loading = false;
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
		class="fixed inset-0 z-[60] bg-slate-950/80 backdrop-blur-md flex items-center justify-center p-4"
	>
		<div
			class="bg-slate-900 border border-slate-700 text-white rounded-3xl shadow-2xl w-full max-w-sm p-6 space-y-4"
		>
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl bg-emerald-500/20 border border-emerald-500/40 text-emerald-400 flex items-center justify-center"
					>
						<Icon name="lock" class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-extrabold text-sm">Доступ адміністратора</h3>
						<p class="text-[11px] text-slate-400">BREXITRADE ERP / CRM</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => onClose?.()}
					class="text-slate-400 hover:text-white text-sm font-bold"
				>
					✕
				</button>
			</div>

			<form onsubmit={handleSubmit} class="space-y-3">
				<div>
					<label class="block text-xs font-semibold text-slate-300 mb-1.5" for="adminPinField">
						Введіть PIN-код адміністратора:
					</label>
					<input
						bind:this={inputEl}
						id="adminPinField"
						type="password"
						inputmode="numeric"
						maxlength="16"
						bind:value={pin}
						placeholder="••••••••"
						class="w-full px-4 py-3 rounded-xl bg-slate-800 border border-slate-700 text-center text-lg font-extrabold tracking-widest text-white focus:outline-none focus:border-emerald-500"
					/>
					{#if errorMsg}
						<p class="text-xs text-rose-400 font-semibold mt-1.5 text-center">{errorMsg}</p>
					{/if}
				</div>
				<button
					type="submit"
					disabled={loading}
					class="w-full py-3 rounded-xl bg-emerald-500 hover:bg-emerald-400 disabled:opacity-60 text-slate-950 font-extrabold text-xs uppercase tracking-wider transition"
				>
					{loading ? 'Перевірка...' : 'Увійти в кабінет'}
				</button>
			</form>
		</div>
	</div>
{/if}
