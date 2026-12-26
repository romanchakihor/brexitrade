<script>
	import Icon from './Icon.svelte';
	import { api, setAdminToken } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';

	let { open = false, onClose, onAuthenticated } = $props();

	let username = $state('admin');
	let password = $state('');
	let showPassword = $state(false);
	let errorMsg = $state('');
	let loading = $state(false);
	let passInputEl = $state(null);

	$effect(() => {
		if (open) {
			password = '';
			showPassword = false;
			errorMsg = '';
			setTimeout(() => passInputEl?.focus(), 60);
		}
	});

	async function handleSubmit(e) {
		e.preventDefault();
		errorMsg = '';
		loading = true;
		try {
			const res = await api.loginAdmin(username.trim() || 'admin', password.trim());
			setAdminToken(res.token);
			const disp = res.user?.displayName || res.user?.username || 'Адміністратор';
			showToast(`Вітаємо в кабінеті, ${disp}!`);
			onAuthenticated?.(res.user);
		} catch (err) {
			errorMsg = err.message || 'Невірний логін або пароль.';
			password = '';
			passInputEl?.focus();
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
						<Icon name="shield-check" class="w-5 h-5" />
					</div>
					<div>
						<h3 class="font-extrabold text-sm">Вхід у кабінет ERP / CRM</h3>
						<p class="text-[11px] text-slate-400">Захищено bcrypt • Brute-Force Lockout</p>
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
					<label class="block text-xs font-semibold text-slate-300 mb-1" for="adminUserField">
						Логін користувача / адміністратора:
					</label>
					<input
						id="adminUserField"
						type="text"
						required
						autocomplete="username"
						bind:value={username}
						placeholder="admin"
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-white focus:outline-none focus:border-emerald-500"
					/>
				</div>

				<div>
					<label class="block text-xs font-semibold text-slate-300 mb-1" for="adminPassField">
						Пароль доступу:
					</label>
					<div class="relative">
						<input
							bind:this={passInputEl}
							id="adminPassField"
							type={showPassword ? 'text' : 'password'}
							required
							maxlength="128"
							autocomplete="current-password"
							bind:value={password}
							placeholder="••••••••••••"
							class="w-full pl-3.5 pr-10 py-2.5 rounded-xl bg-slate-800 border border-slate-700 text-sm font-bold text-white focus:outline-none focus:border-emerald-500"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute right-2.5 top-2.5 text-slate-400 hover:text-white"
							aria-label="Показати пароль"
						>
							<Icon name={showPassword ? 'eye-off' : 'eye'} class="w-4 h-4" />
						</button>
					</div>
					{#if errorMsg}
						<p class="text-xs text-rose-400 font-semibold mt-2 text-center leading-snug">
							{errorMsg}
						</p>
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
