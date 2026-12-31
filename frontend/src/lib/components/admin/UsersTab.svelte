<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { PERMISSIONS, PERMISSIONS_LIST, ROLE_PRESETS } from '$lib/permissions.js';
	import { showToast } from '$lib/stores/toast.js';
	import { formatDateTimeUA } from '$lib/utils.js';

	let { users = [], currentUser = null, onRefresh } = $props();

	let modalOpen = $state(false);
	let editingId = $state(null);
	let username = $state('');
	let displayName = $state('');
	let roleLabel = $state('Менеджер продажів');
	let password = $state('');
	let showPassword = $state(false);
	let selectedPerms = $state([PERMISSIONS.ORDERS_MANAGE, PERMISSIONS.CRM_MANAGE]);
	let isActive = $state(true);
	let saving = $state(false);

	let deleteConfirmUser = $state(null);

	let kpis = $derived.by(() => {
		const total = users.length;
		const active = users.filter((u) => u.isActive).length;
		const fullAdmins = users.filter(
			(u) => u.isActive && Array.isArray(u.permissions) && u.permissions.includes(PERMISSIONS.USERS_MANAGE)
		).length;
		return { total, active, fullAdmins };
	});

	function openCreateModal() {
		editingId = null;
		username = '';
		displayName = '';
		roleLabel = 'Менеджер продажів';
		password = '';
		showPassword = false;
		selectedPerms = [PERMISSIONS.ORDERS_MANAGE, PERMISSIONS.CRM_MANAGE];
		isActive = true;
		modalOpen = true;
	}

	function openEditModal(u) {
		editingId = u.id;
		username = u.username;
		displayName = u.displayName || '';
		roleLabel = u.roleLabel || 'Менеджер';
		password = '';
		showPassword = false;
		selectedPerms = Array.isArray(u.permissions) ? [...u.permissions] : [];
		isActive = Boolean(u.isActive);
		modalOpen = true;
	}

	function applyRolePreset(preset) {
		roleLabel = preset.roleLabel;
		selectedPerms = [...preset.permissions];
	}

	function togglePermission(permId) {
		if (selectedPerms.includes(permId)) {
			selectedPerms = selectedPerms.filter((p) => p !== permId);
		} else {
			selectedPerms = [...selectedPerms, permId];
		}
	}

	function generateStrongPassword() {
		const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%&*';
		const arr = new Uint32Array(14);
		crypto.getRandomValues(arr);
		let out = '';
		for (let i = 0; i < arr.length; i++) {
			out += chars[arr[i] % chars.length];
		}
		password = out;
		showPassword = true;
	}

	async function handleSaveUser(e) {
		e.preventDefault();
		if (!username.trim()) {
			showToast('Введіть логін користувача', 'error');
			return;
		}
		if (!editingId && password.trim().length < 6) {
			showToast('Пароль нового користувача має містити щонайменше 6 символів', 'error');
			return;
		}
		if (selectedPerms.length === 0) {
			showToast('Оберіть хоча б одне право доступу', 'error');
			return;
		}

		saving = true;
		try {
			const payload = {
				username: username.trim(),
				displayName: displayName.trim() || username.trim(),
				roleLabel: roleLabel.trim() || 'Користувач',
				password: password.trim(),
				permissions: selectedPerms,
				isActive
			};

			if (editingId) {
				await api.updateUser(editingId, payload);
				showToast(`Права та дані користувача «${payload.username}» оновлено!`);
			} else {
				await api.createUser(payload);
				showToast(`Користувача «${payload.username}» створено!`);
			}
			modalOpen = false;
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка збереження користувача', 'error');
		} finally {
			saving = false;
		}
	}

	async function confirmDeleteUser() {
		if (!deleteConfirmUser) return;
		try {
			await api.deleteUser(deleteConfirmUser.id);
			showToast(`Користувача «${deleteConfirmUser.username}» видалено`);
			deleteConfirmUser = null;
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення користувача', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				🛡️ Адміністратори, Користувачі та Права доступу
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Керуйте обліковими записами працівників, призначайте індивідуальні дозволи на розділи та
				приховуйте внутрішню собівартість від менеджерів чи комірників
			</p>
		</div>
		<button
			type="button"
			onclick={openCreateModal}
			class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs sm:text-sm font-extrabold shadow-lg shadow-emerald-600/20 transition"
		>
			<Icon name="user-plus" class="w-4 h-4" />
			Додати адміністратора / користувача
		</button>
	</div>

	<!-- KPI безпеки та користувачів -->
	<div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="bg-white rounded-2xl border border-slate-200 p-4 shadow-sm">
			<div class="text-xs font-semibold text-slate-500">Всього облікових записів</div>
			<div class="text-2xl font-extrabold text-slate-900 mt-1">{kpis.total}</div>
			<div class="text-[11px] text-slate-400 mt-0.5">У таблиці admin_users</div>
		</div>
		<div class="bg-white rounded-2xl border border-emerald-200 p-4 shadow-sm bg-emerald-50/40">
			<div class="text-xs font-semibold text-emerald-900">Активних доступів</div>
			<div class="text-2xl font-extrabold text-emerald-700 mt-1">{kpis.active}</div>
			<div class="text-[11px] text-emerald-700 mt-0.5">Мають дозвіл на вхід</div>
		</div>
		<div class="bg-white rounded-2xl border border-blue-200 p-4 shadow-sm bg-blue-50/30">
			<div class="text-xs font-semibold text-blue-900">Адміністраторів (повний доступ)</div>
			<div class="text-2xl font-extrabold text-blue-700 mt-1">{kpis.fullAdmins}</div>
			<div class="text-[11px] text-blue-700 mt-0.5">Керування доступами та бекапами</div>
		</div>
		<div class="bg-slate-900 text-white rounded-2xl border border-slate-800 p-4 shadow-sm">
			<div class="text-xs font-semibold text-emerald-400 flex items-center gap-1.5">
				<Icon name="shield-check" class="w-4 h-4" />
				Криптографічний захист
			</div>
			<div class="text-sm font-extrabold text-white mt-1.5">bcrypt + IP Lockout</div>
			<div class="text-[11px] text-slate-400 mt-0.5">
				Блокування на 15 хв після 5 невдалих спроб
			</div>
		</div>
	</div>

	<!-- Список користувачів -->
	<div class="space-y-4">
		{#each users as u (u.id)}
			{@const isMe = currentUser?.id === u.id}
			{@const uPerms = Array.isArray(u.permissions) ? u.permissions : []}
			<div
				class="bg-white rounded-2xl border-2 {u.isActive
					? isMe
						? 'border-emerald-500/60'
						: 'border-slate-200'
					: 'border-rose-200 opacity-75'} p-5 shadow-sm space-y-3.5"
			>
				<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="flex items-start gap-3.5">
						<div
							class="w-11 h-11 rounded-2xl {u.isActive
								? 'bg-slate-900 text-emerald-400'
								: 'bg-rose-100 text-rose-600'} font-extrabold text-sm flex items-center justify-center shrink-0"
						>
							{(u.displayName || u.username || 'U').slice(0, 2).toUpperCase()}
						</div>
						<div>
							<div class="flex flex-wrap items-center gap-2">
								<h3 class="font-extrabold text-base text-slate-900">
									{u.displayName || u.username}
								</h3>
								<span class="font-mono text-xs px-2 py-0.5 rounded bg-slate-100 border border-slate-200 font-bold text-slate-700">
									@{u.username}
								</span>
								<span class="px-2.5 py-0.5 rounded-full bg-blue-100 text-blue-900 text-[11px] font-extrabold">
									{u.roleLabel || 'Користувач'}
								</span>
								{#if isMe}
									<span class="px-2 py-0.5 rounded-full bg-emerald-600 text-white text-[10px] font-extrabold">
										ВИ (ПОТОЧНА СЕСІЯ)
									</span>
								{/if}
								{#if !u.isActive}
									<span class="px-2.5 py-0.5 rounded-full bg-rose-600 text-white text-[10px] font-extrabold">
										ЗАБЛОКОВАНИЙ
									</span>
								{/if}
							</div>
							<div class="text-xs text-slate-500 mt-1">
								Останній вхід:
								<strong class="text-slate-700"
									>{u.lastLoginAt ? formatDateTimeUA(u.lastLoginAt) : 'Ще не входив'}</strong
								>
								• Створено: {formatDateTimeUA(u.createdAt)}
							</div>
						</div>
					</div>

					<div class="flex items-center gap-2 shrink-0">
						<button
							type="button"
							onclick={() => openEditModal(u)}
							class="px-3.5 py-2 rounded-xl bg-slate-900 hover:bg-emerald-600 text-white text-xs font-bold transition"
						>
							✏️ Права та пароль
						</button>
						{#if !isMe}
							<button
								type="button"
								onclick={() => (deleteConfirmUser = u)}
								class="px-3 py-2 rounded-xl bg-rose-50 hover:bg-rose-600 text-rose-600 hover:text-white text-xs font-bold transition"
								title="Видалити користувача"
							>
								🗑️
							</button>
						{/if}
					</div>
				</div>

				<div class="pt-3 border-t border-slate-100 flex flex-wrap items-center gap-1.5">
					<span class="text-[11px] font-bold text-slate-400 mr-1">Активні права доступу ({uPerms.length}/{PERMISSIONS_LIST.length}):</span>
					{#each PERMISSIONS_LIST as pm}
						{#if uPerms.includes(pm.id)}
							<span
								class="px-2.5 py-1 rounded-lg text-[11px] font-bold {pm.id ===
								PERMISSIONS.COSTS_VIEW
									? 'bg-amber-100 text-amber-950 border border-amber-300'
									: pm.id === PERMISSIONS.USERS_MANAGE
										? 'bg-purple-100 text-purple-900 border border-purple-300'
										: 'bg-emerald-50 text-emerald-900 border border-emerald-200'}"
							>
								{pm.label}
							</span>
						{/if}
					{/each}
				</div>
			</div>
		{/each}
	</div>
</div>

{#if modalOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) modalOpen = false;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-3 sm:p-5"
	>
		<div
			class="bg-white rounded-3xl shadow-2xl w-full max-w-2xl max-h-[92vh] flex flex-col overflow-hidden border border-slate-200"
		>
			<div class="px-6 py-4 bg-slate-900 text-white flex items-center justify-between">
				<h3 class="font-extrabold text-sm sm:text-base">
					{editingId
						? `✏️ Редагування користувача @${username}`
						: '➕ Додати нового адміністратора або працівника'}
				</h3>
				<button
					type="button"
					onclick={() => (modalOpen = false)}
					class="p-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white"
				>
					<Icon name="x" class="w-5 h-5" />
				</button>
			</div>

			<form onsubmit={handleSaveUser} class="p-5 sm:p-6 overflow-y-auto space-y-5 text-xs">
				<div class="grid sm:grid-cols-3 gap-3">
					<div>
						<label class="block font-extrabold text-slate-800 mb-1" for="ufLogin">
							Логін для входу *
						</label>
						<input
							id="ufLogin"
							type="text"
							required
							bind:value={username}
							placeholder="manager_lviv"
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-mono font-bold"
						/>
					</div>

					<div>
						<label class="block font-extrabold text-slate-800 mb-1" for="ufName">
							Ім'я / ПІБ працівника
						</label>
						<input
							id="ufName"
							type="text"
							bind:value={displayName}
							placeholder="Олена Ковальчук"
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-semibold"
						/>
					</div>

					<div>
						<label class="block font-extrabold text-slate-800 mb-1" for="ufRole">
							Назва посади / ролі
						</label>
						<input
							id="ufRole"
							type="text"
							bind:value={roleLabel}
							placeholder="Менеджер продажів"
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-semibold"
						/>
					</div>
				</div>

				<!-- Пароль + генератор -->
				<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 space-y-2">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<label class="font-extrabold text-slate-800" for="ufPass">
							{editingId
								? 'Новий пароль (залиште порожнім, щоб не змінювати поточний)'
								: 'Пароль доступу (мінімум 6 символів, зберігається у bcrypt) *'}
						</label>
						<button
							type="button"
							onclick={generateStrongPassword}
							class="px-2.5 py-1 rounded-lg bg-emerald-100 hover:bg-emerald-200 text-emerald-900 font-bold text-[11px] transition"
						>
							🎲 Згенерувати надійний пароль
						</button>
					</div>

					<div class="relative">
						<input
							id="ufPass"
							type={showPassword ? 'text' : 'password'}
							required={!editingId}
							bind:value={password}
							placeholder={editingId ? '•••••••• (без змін)' : 'Введіть або згенеруйте пароль...'}
							class="w-full pl-3.5 pr-10 py-2.5 rounded-xl border border-slate-300 bg-white font-mono font-bold"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute right-3 top-2.5 text-slate-400 hover:text-slate-700"
						>
							<Icon name={showPassword ? 'eye-off' : 'eye'} class="w-4 h-4" />
						</button>
					</div>
				</div>

				<!-- Шаблони ролей -->
				<div class="space-y-2">
					<div class="font-extrabold text-slate-800">Швидкі шаблони прав доступу (в 1 клік):</div>
					<div class="flex flex-wrap gap-1.5">
						{#each ROLE_PRESETS as preset}
							<button
								type="button"
								onclick={() => applyRolePreset(preset)}
								class="px-3 py-1.5 rounded-xl bg-slate-100 hover:bg-emerald-50 border border-slate-300 hover:border-emerald-400 text-slate-800 font-bold text-[11px] transition"
							>
								{preset.buttonLabel}
							</button>
						{/each}
					</div>
				</div>

				<!-- Чекбокси прав доступу -->
				<div class="space-y-2">
					<div class="font-extrabold text-slate-800">
						Індивідуальний вибір прав доступу ({selectedPerms.length} з {PERMISSIONS_LIST.length}):
					</div>
					<div class="grid sm:grid-cols-2 gap-2">
						{#each PERMISSIONS_LIST as pm}
							{@const checked = selectedPerms.includes(pm.id)}
							<label
								class="flex items-start gap-2.5 p-3 rounded-xl border cursor-pointer transition {checked
									? 'bg-emerald-50/70 border-emerald-500 shadow-sm'
									: 'bg-white border-slate-200 hover:border-slate-300'}"
							>
								<input
									type="checkbox"
									{checked}
									onchange={() => togglePermission(pm.id)}
									class="w-4 h-4 mt-0.5 rounded accent-emerald-600 shrink-0"
								/>
								<div>
									<div class="font-extrabold text-slate-900 leading-snug">{pm.label}</div>
									<div class="text-[11px] text-slate-500 mt-0.5 leading-snug">{pm.desc}</div>
								</div>
							</label>
						{/each}
					</div>
				</div>

				<!-- Статус активності -->
				<label class="flex items-center gap-2.5 p-3 rounded-xl bg-slate-50 border border-slate-200 cursor-pointer">
					<input type="checkbox" bind:checked={isActive} class="w-4 h-4 rounded accent-emerald-600" />
					<span class="font-bold text-slate-800">
						Обліковий запис активний (дозволити вхід у Кабінет адміністратора)
					</span>
				</label>

				<div class="flex justify-end gap-2.5 pt-3 border-t border-slate-200">
					<button
						type="button"
						onclick={() => (modalOpen = false)}
						class="px-5 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 font-bold"
					>
						Скасувати
					</button>
					<button
						type="submit"
						disabled={saving}
						class="px-6 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white font-extrabold shadow-lg shadow-emerald-600/20"
					>
						{saving ? 'Збереження...' : '💾 Зберегти користувача'}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}

{#if deleteConfirmUser}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteConfirmUser = null;
		}}
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs">
			<h4 class="font-extrabold text-sm text-rose-600">
				🗑️ Видалити користувача @{deleteConfirmUser.username}?
			</h4>
			<p class="text-slate-600">
				Працівник <strong>{deleteConfirmUser.displayName || deleteConfirmUser.username}</strong> миттєво
				втратить доступ до Кабінету адміністратора.
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteConfirmUser = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDeleteUser}
					class="px-4 py-2 rounded-xl bg-rose-600 font-extrabold text-white"
				>
					Видалити доступ
				</button>
			</div>
		</div>
	</div>
{/if}
