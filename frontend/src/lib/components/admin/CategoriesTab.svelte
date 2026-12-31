<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';

	let { categories = [], products = [], onRefresh } = $props();

	let newCatName = $state('');
	let newCatIcon = $state('laptop');
	let newSubInputs = $state({});

	let renameCatTarget = $state(null);
	let renameCatInput = $state('');

	let deleteCatTarget = $state(null);
	let moveTargetCatId = $state('');

	let renameSubTarget = $state(null); // { cat, index, oldName }
	let renameSubInput = $state('');

	async function handleAddCategory(e) {
		e.preventDefault();
		if (!newCatName.trim()) return;
		try {
			await api.createCategory({ name: newCatName.trim(), icon: newCatIcon });
			showToast(`Категорію «${newCatName.trim()}» додано!`);
			newCatName = '';
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка створення категорії', 'error');
		}
	}

	async function confirmRenameCategory() {
		if (!renameCatTarget || !renameCatInput.trim()) return;
		try {
			await api.updateCategory(renameCatTarget.id, { name: renameCatInput.trim() });
			renameCatTarget = null;
			showToast('Назву категорії оновлено!');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка перейменування категорії', 'error');
		}
	}

	function openDeleteCat(cat) {
		if (categories.length <= 1) {
			showToast('У магазині повинна залишатися хоча б одна категорія!', 'error');
			return;
		}
		const others = categories.filter((c) => c.id !== cat.id);
		moveTargetCatId = others[0]?.id || '';
		deleteCatTarget = cat;
	}

	async function confirmDeleteCategory() {
		if (!deleteCatTarget) return;
		try {
			await api.deleteCategory(deleteCatTarget.id, moveTargetCatId);
			deleteCatTarget = null;
			showToast('Категорію видалено!');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення категорії', 'error');
		}
	}

	async function handleAddSubcategory(catId) {
		const val = (newSubInputs[catId] || '').trim();
		if (!val) return;
		try {
			await api.addSubcategory(catId, val);
			newSubInputs = { ...newSubInputs, [catId]: '' };
			showToast(`Підкатегорію «${val}» додано!`);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка додавання підкатегорії', 'error');
		}
	}

	async function confirmRenameSubcategory() {
		if (!renameSubTarget || !renameSubInput.trim()) return;
		try {
			await api.renameSubcategory(
				renameSubTarget.cat.id,
				renameSubTarget.index,
				renameSubInput.trim()
			);
			renameSubTarget = null;
			showToast('Підкатегорію та привʼязані товари оновлено!');
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка перейменування підкатегорії', 'error');
		}
	}

	async function handleDeleteSubcategory(cat, idx) {
		const removedName = cat.subcategories[idx];
		try {
			await api.deleteSubcategory(cat.id, idx);
			showToast(`Підкатегорію «${removedName}» видалено`);
			await onRefresh?.();
		} catch (err) {
			showToast(err.message || 'Помилка видалення підкатегорії', 'error');
		}
	}
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900">
				🗂️ Управління категоріями та підкатегоріями
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Будь-які зміни миттєво оновлюють меню вітрини магазину, фільтри та форму редагування товарів
			</p>
		</div>
	</div>

	<form
		onsubmit={handleAddCategory}
		class="bg-white rounded-2xl border border-slate-200 p-4 sm:p-5 shadow-sm grid sm:grid-cols-12 gap-3 items-end"
	>
		<div class="sm:col-span-5">
			<label class="block text-xs font-bold text-slate-700 mb-1" for="newCatName">
				Назва нової категорії *
			</label>
			<input
				id="newCatName"
				type="text"
				required
				bind:value={newCatName}
				placeholder="Наприклад: Монітори та ДБЖ"
				class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold"
			/>
		</div>
		<div class="sm:col-span-4">
			<label class="block text-xs font-bold text-slate-700 mb-1" for="newCatIcon"
				>Іконка категорії</label
			>
			<select
				id="newCatIcon"
				bind:value={newCatIcon}
				class="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-xs font-semibold bg-white"
			>
				<option value="laptop">💻 Ноутбук (laptop)</option>
				<option value="monitor">🖥️ Монітор / ПК (monitor)</option>
				<option value="server">🗄️ Сервер (server)</option>
				<option value="network">🌐 Мережа / Свіч (network)</option>
				<option value="coffee">☕ Побутова техніка (coffee)</option>
				<option value="snowflake">❄️ Холодильне обладнання Foster (snowflake)</option>
				<option value="cpu">⚙️ Комплектуючі (cpu)</option>
				<option value="battery-charging">🔋 Живлення / ДБЖ (battery)</option>
				<option value="hard-drive">💾 Накопичувачі (hard-drive)</option>
			</select>
		</div>
		<div class="sm:col-span-3">
			<button
				type="submit"
				class="w-full py-2.5 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-extrabold text-xs transition flex items-center justify-center gap-1.5"
			>
				<Icon name="folder-plus" class="w-4 h-4" />
				Додати категорію
			</button>
		</div>
	</form>

	<div class="grid md:grid-cols-2 gap-5">
		{#each categories as cat (cat.id)}
			{@const prodCount = products.filter((p) => p.categoryId === cat.id).length}
			{@const subs = Array.isArray(cat.subcategories) ? cat.subcategories : []}
			<div
				class="bg-white rounded-2xl border border-slate-200 p-5 shadow-sm flex flex-col justify-between space-y-4"
			>
				<div>
					<div class="flex items-start justify-between gap-2 border-b border-slate-100 pb-3">
						<div class="flex items-center gap-3">
							<div
								class="w-10 h-10 rounded-xl bg-slate-900 text-emerald-400 flex items-center justify-center"
							>
								<Icon name={cat.icon || 'folder'} class="w-5 h-5" />
							</div>
							<div>
								<h3 class="font-extrabold text-base text-slate-900">{cat.name}</h3>
								<span class="text-[11px] text-slate-500"
									>Товарів у категорії: <strong class="text-slate-800">{prodCount}</strong></span
								>
							</div>
						</div>

						<div class="flex items-center gap-1.5">
							<button
								type="button"
								onclick={() => {
									renameCatTarget = cat;
									renameCatInput = cat.name;
								}}
								class="px-2.5 py-1.5 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-800 text-[11px] font-bold"
							>
								✏️ Назва
							</button>
							<button
								type="button"
								onclick={() => openDeleteCat(cat)}
								class="px-2.5 py-1.5 rounded-lg bg-rose-50 hover:bg-rose-600 text-rose-600 hover:text-white text-[11px] font-bold transition"
							>
								🗑️
							</button>
						</div>
					</div>

					<div class="mt-3 space-y-2">
						<div class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
							Підкатегорії ({subs.length}):
						</div>
						{#if subs.length === 0}
							<p class="text-xs text-slate-400 italic">Підкатегорій ще немає</p>
						{:else}
							{#each subs as sub, sIdx}
								{@const subProdCount = products.filter(
									(p) => p.categoryId === cat.id && p.subcategory === sub
								).length}
								<div
									class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-slate-50 border border-slate-200/80 text-xs"
								>
									<div>
										<span class="font-bold text-slate-800">{sub}</span>
										<span class="text-[11px] text-slate-400 ml-1">({subProdCount} тов.)</span>
									</div>
									<div class="flex items-center gap-1.5">
										<button
											type="button"
											onclick={() => {
												renameSubTarget = { cat, index: sIdx, oldName: sub };
												renameSubInput = sub;
											}}
											class="text-blue-600 hover:text-blue-800 font-bold text-[11px]"
										>
											Перейменувати
										</button>
										<span class="text-slate-300">|</span>
										<button
											type="button"
											onclick={() => handleDeleteSubcategory(cat, sIdx)}
											class="text-rose-600 hover:text-rose-800 font-bold text-[11px]"
										>
											Видалити
										</button>
									</div>
								</div>
							{/each}
						{/if}
					</div>
				</div>

				<div class="flex gap-2 pt-2 border-t border-slate-100">
					<input
						type="text"
						value={newSubInputs[cat.id] || ''}
						oninput={(e) => (newSubInputs = { ...newSubInputs, [cat.id]: e.currentTarget.value })}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								handleAddSubcategory(cat.id);
							}
						}}
						placeholder="Нова підкатегорія..."
						class="flex-1 px-3 py-2 rounded-xl border border-slate-300 text-xs"
					/>
					<button
						type="button"
						onclick={() => handleAddSubcategory(cat.id)}
						class="px-3.5 py-2 rounded-xl bg-slate-900 hover:bg-emerald-600 text-white text-xs font-bold transition"
					>
						+ Додати
					</button>
				</div>
			</div>
		{/each}
	</div>
</div>

{#if renameCatTarget}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) renameCatTarget = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3">
			<h4 class="font-extrabold text-sm text-slate-900">✏️ Перейменувати категорію</h4>
			<input
				type="text"
				bind:value={renameCatInput}
				class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-bold"
			/>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (renameCatTarget = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 text-xs font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmRenameCategory}
					class="px-4 py-2 rounded-xl bg-emerald-600 text-xs font-bold text-white"
				>
					Зберегти
				</button>
			</div>
		</div>
	</div>
{/if}

{#if deleteCatTarget}
	{@const attachedCount = products.filter((p) => p.categoryId === deleteCatTarget.id).length}
	{@const otherCategories = categories.filter((c) => c.id !== deleteCatTarget.id)}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteCatTarget = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3">
			<h4 class="font-extrabold text-sm text-rose-600">
				🗑️ Видалення категорії «{deleteCatTarget.name}»
			</h4>
			{#if attachedCount > 0}
				<div class="p-3 rounded-xl bg-amber-50 border border-amber-300 text-xs text-amber-950 space-y-2">
					<p>
						⚠️ У цій категорії зараз є <strong>{attachedCount} товарів</strong>. Оберіть категорію,
						куди перенести ці товари:
					</p>
					<select
						bind:value={moveTargetCatId}
						class="w-full px-3 py-2 rounded-lg border border-amber-400 bg-white font-bold text-xs"
					>
						{#each otherCategories as oc (oc.id)}
							<option value={oc.id}>{oc.name}</option>
						{/each}
					</select>
				</div>
			{:else}
				<p class="text-xs text-slate-600">У цій категорії немає товарів. Видалити її?</p>
			{/if}
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteCatTarget = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 text-xs font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDeleteCategory}
					class="px-4 py-2 rounded-xl bg-rose-600 text-xs font-bold text-white"
				>
					Видалити категорію
				</button>
			</div>
		</div>
	</div>
{/if}

{#if renameSubTarget}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) renameSubTarget = null;
		}}
		class="fixed inset-0 z-[65] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3">
			<h4 class="font-extrabold text-sm text-slate-900">✏️ Перейменувати підкатегорію</h4>
			<p class="text-xs text-slate-500">
				Категорія: {renameSubTarget.cat.name} (товари цієї підкатегорії оновляться автоматично)
			</p>
			<input
				type="text"
				bind:value={renameSubInput}
				class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 text-xs font-bold"
			/>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (renameSubTarget = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 text-xs font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmRenameSubcategory}
					class="px-4 py-2 rounded-xl bg-emerald-600 text-xs font-bold text-white"
				>
					Оновити
				</button>
			</div>
		</div>
	</div>
{/if}
