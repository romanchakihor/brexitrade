<script>
	import Icon from '../Icon.svelte';
	import { api } from '$lib/api.js';
	import { showToast } from '$lib/stores/toast.js';

	// 16 MB per chunk — passes cleanly through Cloudflare HTTPS (100 MB limit) and mobile 4G/5G networks
	const CHUNK_SIZE = 16 * 1024 * 1024;

	let currentDir = $state('');
	let items = $state([]);
	let disk = $state(null);
	let smb = $state(null);
	let loading = $state(true);
	let search = $state('');
	let dragActive = $state(false);
	let showSmbHelp = $state(false);
	let selectedPaths = $state([]);
	let zipPreparing = $state(false);

	// Upload state
	let fileInputEl = $state(null);
	let uploading = $state(false);
	let uploadFileName = $state('');
	let uploadFileIndex = $state(0);
	let uploadTotalFiles = $state(0);
	let uploadBytesDone = $state(0);
	let uploadBytesTotal = $state(0);
	let uploadSpeedText = $state('');
	let abortController = null;
	let currentUploadId = '';
	let cancelRequested = false;

	// Modals
	let mkdirOpen = $state(false);
	let newFolderName = $state('');

	let renameTarget = $state(null);
	let renameInput = $state('');

	let deleteTarget = $state(null);
	let previewItem = $state(null);

	function formatBytes(b) {
		const n = Number(b) || 0;
		if (n < 1024) return `${n} Б`;
		const units = ['КБ', 'МБ', 'ГБ', 'ТБ'];
		let val = n;
		for (let i = 0; i < units.length; i++) {
			val /= 1024;
			if (val < 1024 || i === units.length - 1) {
				return `${val >= 100 ? val.toFixed(0) : val.toFixed(2)} ${units[i]}`;
			}
		}
		return `${n} Б`;
	}

	function isVideoExt(ext) {
		return ['mp4', 'webm', 'mov', 'mkv', 'm4v', 'ogv', 'avi'].includes(ext);
	}
	function isAudioExt(ext) {
		return ['mp3', 'm4a', 'wav', 'flac', 'ogg', 'aac'].includes(ext);
	}
	function isImageExt(ext) {
		return ['jpg', 'jpeg', 'png', 'webp', 'gif', 'svg', 'bmp'].includes(ext);
	}
	function isPdfExt(ext) {
		return ext === 'pdf';
	}
	function isPreviewable(it) {
		if (!it || it.isDir) return false;
		return isVideoExt(it.ext) || isAudioExt(it.ext) || isImageExt(it.ext) || isPdfExt(it.ext);
	}

	function getFileEmoji(it) {
		if (it.isDir) return '📁';
		if (isVideoExt(it.ext)) return '🎬';
		if (isImageExt(it.ext)) return '🖼️';
		if (isAudioExt(it.ext)) return '🎵';
		if (isPdfExt(it.ext)) return '📕';
		if (['xls', 'xlsx', 'csv'].includes(it.ext)) return '📊';
		if (['doc', 'docx', 'txt', 'md', 'rtf'].includes(it.ext)) return '📄';
		if (['zip', 'rar', '7z', 'tar', 'gz', 'iso'].includes(it.ext)) return '🗜️';
		return '📦';
	}

	let breadcrumbs = $derived.by(() => {
		if (!currentDir) return [];
		const parts = currentDir.split('/').filter(Boolean);
		let acc = '';
		return parts.map((p) => {
			acc = acc ? `${acc}/${p}` : p;
			return { label: p, path: acc };
		});
	});

	let filteredItems = $derived.by(() => {
		if (!search.trim()) return items;
		const q = search.trim().toLowerCase();
		return items.filter((it) => it.name.toLowerCase().includes(q));
	});

	let allVisibleSelected = $derived(
		filteredItems.length > 0 && filteredItems.every((it) => selectedPaths.includes(it.relPath))
	);

	function toggleSelectItem(relPath) {
		if (selectedPaths.includes(relPath)) {
			selectedPaths = selectedPaths.filter((p) => p !== relPath);
		} else {
			selectedPaths = [...selectedPaths, relPath];
		}
	}

	function toggleSelectAllVisible() {
		if (allVisibleSelected) {
			const visibleSet = new Set(filteredItems.map((it) => it.relPath));
			selectedPaths = selectedPaths.filter((p) => !visibleSet.has(p));
		} else {
			const merged = new Set([...selectedPaths, ...filteredItems.map((it) => it.relPath)]);
			selectedPaths = Array.from(merged);
		}
	}

	async function handleDownloadZip() {
		if (zipPreparing) return;
		if (selectedPaths.length === 0) {
			window.location.href = api.getHomeShareZipUrl(currentDir);
			return;
		}
		zipPreparing = true;
		try {
			const res = await api.homeSharePrepareZip(currentDir, selectedPaths);
			window.location.href = api.getHomeShareZipUrl('', [], res.zipId);
		} catch (err) {
			showToast(err.message || 'Не вдалося підготувати ZIP-архів', 'error');
		} finally {
			zipPreparing = false;
		}
	}

	let uploadPct = $derived(
		uploadBytesTotal > 0 ? Math.min(100, Math.round((uploadBytesDone / uploadBytesTotal) * 100)) : 0
	);

	async function loadDir(dir = currentDir) {
		loading = true;
		try {
			const data = await api.homeShareList(dir);
			const nextDir = data.currentDir || '';
			const nextItems = data.items || [];
			if (nextDir !== currentDir) {
				selectedPaths = [];
			} else {
				const validSet = new Set(nextItems.map((it) => it.relPath));
				selectedPaths = selectedPaths.filter((p) => validSet.has(p));
			}
			currentDir = nextDir;
			items = nextItems;
			disk = data.disk || null;
			smb = data.smb || null;
		} catch (err) {
			showToast(err.message || 'Не вдалося відкрити Домашню папку', 'error');
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		loadDir('');
	});

	function navigateUp() {
		if (!currentDir) return;
		const parts = currentDir.split('/').filter(Boolean);
		parts.pop();
		search = '';
		loadDir(parts.join('/'));
	}

	async function handleCreateFolder(e) {
		e.preventDefault();
		if (!newFolderName.trim()) return;
		try {
			const res = await api.homeShareMkdir(currentDir, newFolderName.trim());
			mkdirOpen = false;
			newFolderName = '';
			showToast(`Папку «${res.created}» створено!`);
			await loadDir(currentDir);
		} catch (err) {
			showToast(err.message || 'Помилка створення папки', 'error');
		}
	}

	async function handleRenameSubmit(e) {
		e.preventDefault();
		if (!renameTarget || !renameInput.trim()) return;
		try {
			const res = await api.homeShareRename(renameTarget.relPath, renameInput.trim());
			renameTarget = null;
			showToast(`Перейменовано на «${res.renamed}»`);
			await loadDir(currentDir);
		} catch (err) {
			showToast(err.message || 'Помилка перейменування', 'error');
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		try {
			const name = deleteTarget.name;
			await api.homeShareDelete(deleteTarget.relPath);
			deleteTarget = null;
			showToast(`«${name}» видалено`);
			await loadDir(currentDir);
		} catch (err) {
			showToast(err.message || 'Помилка видалення', 'error');
		}
	}

	async function cancelActiveUpload() {
		cancelRequested = true;
		abortController?.abort();
		if (currentUploadId) {
			try {
				await api.homeShareUploadAbort(currentUploadId);
			} catch {
				// ignore
			}
		}
	}

	async function uploadSingleFileChunked(file, targetDir, onChunkProgress) {
		const initRes = await api.homeShareUploadInit(targetDir, file.name, file.size);
		if (initRes.completed) {
			onChunkProgress(file.size);
			return;
		}

		currentUploadId = initRes.uploadId;
		let offset = 0;

		while (offset < file.size) {
			if (cancelRequested) {
				throw new Error('Завантаження скасовано користувачем');
			}
			const end = Math.min(offset + CHUNK_SIZE, file.size);
			const slice = file.slice(offset, end);

			let attempt = 0;
			let chunkSuccess = false;
			while (!chunkSuccess) {
				attempt++;
				abortController = new AbortController();
				try {
					const res = await api.homeShareUploadChunk(
						currentUploadId,
						offset,
						slice,
						abortController.signal
					);
					offset = Number(res.nextOffset) || end;
					chunkSuccess = true;
					onChunkProgress(offset);
				} catch (err) {
					if (cancelRequested || attempt >= 4) {
						try {
							await api.homeShareUploadAbort(currentUploadId);
						} catch {
							// ignore
						}
						throw err;
					}
					// Wait briefly before retrying chunk on unstable mobile networks
					await new Promise((r) => setTimeout(r, attempt * 1200));
				}
			}
		}

		await api.homeShareUploadComplete(currentUploadId);
		currentUploadId = '';
	}

	async function handleFilesSelected(fileList) {
		const files = Array.from(fileList || []);
		if (files.length === 0 || uploading) return;

		uploading = true;
		cancelRequested = false;
		uploadTotalFiles = files.length;
		uploadBytesTotal = files.reduce((sum, f) => sum + f.size, 0);
		uploadBytesDone = 0;
		uploadSpeedText = '';

		const targetDir = currentDir;
		const startedAt = Date.now();
		let completedFilesBytes = 0;
		let uploadedCount = 0;

		try {
			for (let i = 0; i < files.length; i++) {
				const file = files[i];
				uploadFileIndex = i + 1;
				uploadFileName = file.name;

				await uploadSingleFileChunked(file, targetDir, (fileOffset) => {
					uploadBytesDone = completedFilesBytes + fileOffset;
					const elapsedSec = Math.max(0.2, (Date.now() - startedAt) / 1000);
					const bytesPerSec = uploadBytesDone / elapsedSec;
					uploadSpeedText = `${formatBytes(bytesPerSec)}/с`;
				});

				completedFilesBytes += file.size;
				uploadBytesDone = completedFilesBytes;
				uploadedCount++;
			}

			showToast(`Успішно записано у Домашню папку: ${uploadedCount} файл(ів)!`);
			await loadDir(targetDir);
		} catch (err) {
			if (cancelRequested) {
				showToast('Завантаження скасовано', 'error');
			} else {
				showToast(err.message || 'Помилка під час запису файлу', 'error');
			}
			await loadDir(targetDir);
		} finally {
			uploading = false;
			currentUploadId = '';
			abortController = null;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	function handleRowClick(it) {
		if (it.isDir) {
			search = '';
			loadDir(it.relPath);
		} else if (isPreviewable(it)) {
			previewItem = it;
		} else {
			window.location.href = api.getHomeShareDownloadUrl(it.relPath, false);
		}
	}
</script>

<div class="space-y-6">
	<!-- ЗАГОЛОВОК ТА ДИСКОВИЙ ПРОСТІР СЕРВЕРА -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h2 class="text-xl sm:text-2xl font-extrabold text-slate-900 flex items-center gap-2">
				<span>📂 Домашня папка</span>
				<span
					class="px-2.5 py-0.5 rounded-full bg-cyan-100 text-cyan-900 border border-cyan-300 text-[11px] font-extrabold"
				>
					Доступ звідусіль • Без ліміту розміру
				</span>
			</h2>
			<p class="text-xs text-slate-500 mt-0.5">
				Записуйте, переглядайте та скачуйте фільми, відео, фото й документи з мобільного телефона чи
				ноутбука як вдома, так і з будь-якої точки світу
			</p>
		</div>

		{#if disk && disk.totalHuman}
			<div class="bg-white rounded-2xl border border-slate-200 px-4 py-3 shadow-sm min-w-[245px]">
				<div class="flex items-center justify-between gap-2.5 text-xs">
					<span class="font-bold text-slate-600">Об'єм папки:</span>
					<span class="font-extrabold text-emerald-700"
						>Вільно {disk.freeHuman} із {disk.totalHuman}</span
					>
				</div>
				<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden mt-1.5">
					<div
						style="width: {Math.min(100, Math.max(2, disk.usedPct || 0))}%;"
						class="h-full rounded-full {(disk.usedPct || 0) > 85
							? 'bg-rose-500'
							: 'bg-gradient-to-r from-emerald-500 to-cyan-500'}"
					></div>
				</div>
			</div>
		{/if}
	</div>

	<!-- ПАНЕЛЬ ДІЙ ТА ЗОНА ЗАВАНТАЖЕННЯ ВЕЛИКИХ ФАЙЛІВ / ФІЛЬМІВ -->
	<div class="bg-white rounded-2xl border border-slate-200 p-4 sm:p-5 shadow-sm space-y-4">
		<div class="flex flex-wrap items-center justify-between gap-2.5">
			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					disabled={uploading}
					onclick={() => fileInputEl?.click()}
					class="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:opacity-60 text-white text-xs sm:text-sm font-extrabold shadow-lg shadow-emerald-600/20 transition"
				>
					<Icon name="upload-cloud" class="w-4 h-4" />
					Завантажити файли / фільми / фото
				</button>

				<button
					type="button"
					onclick={() => {
						newFolderName = '';
						mkdirOpen = true;
					}}
					class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold transition"
				>
					<Icon name="folder-plus" class="w-4 h-4 text-emerald-400" />
					Нова папка
				</button>

				<button
					type="button"
					disabled={zipPreparing || (selectedPaths.length === 0 && items.length === 0)}
					onclick={handleDownloadZip}
					class="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl border text-xs font-extrabold transition disabled:opacity-50 {selectedPaths.length > 0
						? 'bg-blue-600 hover:bg-blue-500 border-blue-600 text-white shadow-md shadow-blue-600/20'
						: 'bg-slate-100 hover:bg-slate-200 border-slate-300 text-slate-800'}"
				>
					<Icon name="download" class="w-4 h-4 {selectedPaths.length > 0 ? 'text-white' : 'text-blue-600'}" />
					{#if selectedPaths.length > 0}
						Скачати вибране ZIP ({selectedPaths.length})
					{:else}
						Скачати всю папку ZIP
					{/if}
				</button>

				{#if selectedPaths.length > 0}
					<button
						type="button"
						onclick={() => (selectedPaths = [])}
						class="inline-flex items-center gap-1 px-3 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-600 text-xs font-bold transition"
						title="Зняти позначки з усіх вибраних елементів"
					>
						✕ Скинути вибір
					</button>
				{/if}
			</div>

			<div class="flex items-center gap-2">
				{#if smb?.lanIp}
					<button
						type="button"
						onclick={() => (showSmbHelp = !showSmbHelp)}
						class="px-3.5 py-2.5 rounded-xl bg-cyan-50 hover:bg-cyan-100 border border-cyan-200 text-cyan-950 text-xs font-bold transition"
					>
						💻 Локальний диск вдома (SMB)
					</button>
				{/if}
				<button
					type="button"
					onclick={() => loadDir(currentDir)}
					class="px-3.5 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-bold transition"
				>
					↻ Оновити
				</button>
			</div>
		</div>

		<input
			bind:this={fileInputEl}
			type="file"
			multiple
			onchange={(e) => handleFilesSelected(e.currentTarget.files)}
			class="hidden"
		/>

		<!-- Зона Drag & Drop -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div
			onclick={() => {
				if (!uploading) fileInputEl?.click();
			}}
			ondragenter={(e) => {
				e.preventDefault();
				dragActive = true;
			}}
			ondragover={(e) => {
				e.preventDefault();
				dragActive = true;
			}}
			ondragleave={(e) => {
				e.preventDefault();
				dragActive = false;
			}}
			ondrop={(e) => {
				e.preventDefault();
				dragActive = false;
				if (!uploading && e.dataTransfer?.files?.length) {
					handleFilesSelected(e.dataTransfer.files);
				}
			}}
			class="rounded-2xl border-2 border-dashed p-5 text-center transition cursor-pointer {dragActive
				? 'border-emerald-600 bg-emerald-100/70 scale-[1.005]'
				: 'border-emerald-400 bg-emerald-50/50 hover:bg-emerald-50'}"
		>
			<div class="text-xs sm:text-sm font-extrabold text-emerald-950">
				📤 Натисніть сюди на телефоні або перетягніть файли чи великі фільми мишкою з ноутбука
			</div>
			<div class="text-[11px] text-emerald-800 mt-1">
				Розумне потокове завантаження блоками по 16 МБ — стабільно передає навіть фільми на 10–50 ГБ
				через мобільний інтернет та HTTPS
			</div>
		</div>

		<!-- Прогрес-бар великого завантаження -->
		{#if uploading}
			<div class="rounded-2xl bg-slate-900 text-white p-4 space-y-2.5 shadow-lg">
				<div class="flex flex-wrap items-center justify-between gap-2 text-xs">
					<div class="font-bold truncate max-w-md">
						⏫ Запис файлу ({uploadFileIndex}/{uploadTotalFiles}):
						<span class="text-emerald-400">{uploadFileName}</span>
					</div>
					<div class="flex items-center gap-3">
						{#if uploadSpeedText}
							<span class="px-2 py-0.5 rounded bg-slate-800 text-cyan-300 font-mono font-bold">
								{uploadSpeedText}
							</span>
						{/if}
						<span class="font-extrabold text-emerald-400 text-sm">{uploadPct}%</span>
						<button
							type="button"
							onclick={cancelActiveUpload}
							class="px-2.5 py-1 rounded-lg bg-rose-600 hover:bg-rose-500 text-white text-[11px] font-extrabold"
						>
							⏹ Скасувати
						</button>
					</div>
				</div>

				<div class="w-full h-3 rounded-full bg-slate-800 overflow-hidden">
					<div
						style="width: {uploadPct}%;"
						class="h-full rounded-full bg-gradient-to-r from-emerald-400 to-cyan-400 transition-all duration-150"
					></div>
				</div>

				<div class="text-[11px] text-slate-400 flex items-center justify-between">
					<span>Передано: <strong class="text-white">{formatBytes(uploadBytesDone)}</strong> із {formatBytes(uploadBytesTotal)}</span>
					<span>Автоматичне докачування чанків при збоях зв'язку</span>
				</div>
			</div>
		{/if}

		<!-- Довідка підключення по SMB та Wi-Fi в локальній мережі -->
		{#if showSmbHelp && smb?.lanIp}
			<div class="rounded-2xl bg-slate-50 border border-slate-200 p-4 grid sm:grid-cols-3 gap-3 text-xs">
				<div class="space-y-1">
					<div class="font-extrabold text-slate-900">⚡ Прямий вхід у браузері (вдома у Wi-Fi):</div>
					{#if smb.lanWebUrl}
						<a
							href={smb.lanWebUrl}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white font-extrabold transition shadow-sm"
						>
							🌐 Відкрити {smb.lanWebUrl}
						</a>
					{/if}
					<div class="text-[11px] text-slate-500">
						Миттєва передача файлів напряму через домашній роутер без лімітів інтернету
					</div>
				</div>
				<div class="space-y-1">
					<div class="font-extrabold text-slate-900">💻 Провідник Windows (вдома у Wi-Fi):</div>
					<code class="inline-block px-2.5 py-1 rounded-lg bg-slate-900 text-cyan-300 font-mono font-bold select-all">
						{smb.smbWin}
					</code>
					<div class="text-[11px] text-slate-500">
						Логін: <strong>{smb.smbUser}</strong> • Пароль: <strong>{smb.smbPass}</strong>
					</div>
				</div>
				<div class="space-y-1">
					<div class="font-extrabold text-slate-900">🍏 Додаток «Файли» iPhone / macOS (вдома):</div>
					<code class="inline-block px-2.5 py-1 rounded-lg bg-slate-900 text-cyan-300 font-mono font-bold select-all">
						{smb.smbUnix}
					</code>
					<div class="text-[11px] text-slate-500">
						Логін: <strong>{smb.smbUser}</strong> • Пароль: <strong>{smb.smbPass}</strong>
					</div>
				</div>
			</div>
		{/if}
	</div>

	<!-- НАВІГАЦІЯ ПАПКАМИ ТА СПИСОК ФАЙЛІВ -->
	<div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
		<div
			class="px-4 sm:px-5 py-3.5 bg-slate-50 border-b border-slate-200 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
		>
			<div class="flex flex-wrap items-center gap-1.5 text-xs font-bold">
				<button
					type="button"
					onclick={() => {
						search = '';
						loadDir('');
					}}
					class="px-3 py-1.5 rounded-xl border transition {!currentDir
						? 'bg-slate-900 text-white border-slate-900'
						: 'bg-white text-slate-800 border-slate-200 hover:bg-slate-100'}"
				>
					🏠 Домашня папка
				</button>
				{#each breadcrumbs as bc}
					<span class="text-slate-400">/</span>
					<button
						type="button"
						onclick={() => {
							search = '';
							loadDir(bc.path);
						}}
						class="px-3 py-1.5 rounded-xl border transition {currentDir === bc.path
							? 'bg-slate-900 text-white border-slate-900'
							: 'bg-white text-slate-800 border-slate-200 hover:bg-slate-100'}"
					>
						{bc.label}
					</button>
				{/each}
			</div>

			<div class="relative w-full sm:w-64">
				<span class="text-slate-400 absolute left-3 top-2.5">
					<Icon name="search" class="w-3.5 h-3.5" />
				</span>
				<input
					type="text"
					bind:value={search}
					placeholder="Пошук у цій папці..."
					class="w-full pl-8 pr-3 py-1.5 rounded-xl border border-slate-300 bg-white text-xs focus:outline-none focus:border-emerald-500"
				/>
			</div>
		</div>

		{#if loading}
			<div class="p-12 text-center text-xs text-slate-500">Завантаження вмісту Домашньої папки...</div>
		{:else}
			<div class="divide-y divide-slate-100">
				{#if currentDir}
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<div
						onclick={navigateUp}
						class="px-2.5 sm:px-4 py-1.5 sm:py-2 flex items-center gap-2 sm:gap-2.5 hover:bg-slate-50 cursor-pointer transition text-xs font-extrabold text-slate-700"
					>
						<span class="w-7 h-7 sm:w-8 sm:h-8 rounded-lg bg-amber-100 flex items-center justify-center text-sm">
							⬆️
						</span>
						<span class="truncate">.. (На рівень вище)</span>
					</div>
				{/if}

				{#if filteredItems.length === 0}
					<div class="p-12 text-center space-y-2">
						<div class="text-3xl">📂</div>
						<div class="text-sm font-extrabold text-slate-800">
							{search ? 'За вашим пошуком файлів не знайдено' : 'У цій папці поки немає файлів'}
						</div>
						<p class="text-xs text-slate-500">
							Натисніть «Завантажити файли / фільми / фото», щоб записати сюди будь-які файли з
							телефона чи комп'ютера.
						</p>
					</div>
				{:else}
					<div class="px-2.5 sm:px-4 py-2 bg-slate-50/70 flex flex-wrap items-center justify-between gap-2 text-xs">
						<label class="inline-flex items-center gap-2 cursor-pointer select-none font-bold text-slate-700 hover:text-slate-950">
							<input
								type="checkbox"
								checked={allVisibleSelected}
								onchange={toggleSelectAllVisible}
								class="w-4 h-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500 cursor-pointer accent-blue-600"
							/>
							<span>
								{allVisibleSelected ? 'Зняти всі' : 'Вибрати всі'} ({filteredItems.length})
							</span>
						</label>

						{#if selectedPaths.length > 0}
							<div class="flex items-center gap-2">
								<span class="text-blue-700 font-extrabold">Вибрано: {selectedPaths.length}</span>
								<button
									type="button"
									onclick={handleDownloadZip}
									class="px-2.5 py-1 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-extrabold transition"
								>
									📦 ZIP ({selectedPaths.length})
								</button>
							</div>
						{:else}
							<span class="hidden sm:inline text-[11px] text-slate-500">
								Позначте файли чи папки галочками, щоб скачати їх одним ZIP-архівом
							</span>
						{/if}
					</div>

					{#each filteredItems as it (it.relPath)}
						{@const isSelected = selectedPaths.includes(it.relPath)}
						<div
							class="px-2.5 sm:px-4 py-1.5 sm:py-2 flex items-center justify-between gap-1.5 sm:gap-3 transition {isSelected
								? 'bg-blue-50/70 hover:bg-blue-50'
								: 'hover:bg-slate-50/90'}"
						>
							<div class="flex items-center gap-2 sm:gap-2.5 min-w-0 flex-1">
								<label
									class="flex items-center justify-center p-1 -m-1 cursor-pointer shrink-0"
									title="Позначити для скачування у ZIP"
								>
									<input
										type="checkbox"
										checked={isSelected}
										onchange={() => toggleSelectItem(it.relPath)}
										class="w-4 h-4 rounded border-slate-300 text-blue-600 focus:ring-blue-500 cursor-pointer accent-blue-600"
									/>
								</label>

								<!-- svelte-ignore a11y_click_events_have_key_events -->
								<!-- svelte-ignore a11y_no_static_element_interactions -->
								<div
									onclick={() => handleRowClick(it)}
									title={it.name}
									class="flex items-center gap-2 sm:gap-2.5 min-w-0 flex-1 cursor-pointer group"
								>
									<div
										class="w-7 h-7 sm:w-8 sm:h-8 rounded-lg flex items-center justify-center text-sm sm:text-base shrink-0 {it.isDir
											? 'bg-amber-100/80'
											: isVideoExt(it.ext)
												? 'bg-purple-100/80'
												: isImageExt(it.ext)
													? 'bg-emerald-100/80'
													: 'bg-slate-100'}"
									>
										{getFileEmoji(it)}
									</div>
									<div class="min-w-0 flex-1">
										<div
											class="text-xs sm:text-[13px] font-bold text-slate-900 group-hover:text-emerald-700 truncate leading-tight"
										>
											{it.name}
										</div>
										<div class="text-[10px] sm:text-[11px] text-slate-500 truncate leading-tight mt-0.5">
											{it.sizeHuman} • {it.modTimeStr}
										</div>
									</div>
								</div>
							</div>

							<div class="flex items-center gap-1 sm:gap-1.5 shrink-0">
								{#if isPreviewable(it)}
									<button
										type="button"
										onclick={() => (previewItem = it)}
										class="px-1.5 sm:px-2.5 py-1 sm:py-1.5 rounded-lg bg-emerald-50 hover:bg-emerald-600 text-emerald-800 hover:text-white border border-emerald-200 text-[11px] font-extrabold transition"
										title="Дивитися / Відкрити онлайн"
									>
										{#if isVideoExt(it.ext)}
											▶️ <span class="hidden sm:inline">Дивитись</span>
										{:else}
											👁️ <span class="hidden sm:inline">Відкрити</span>
										{/if}
									</button>
								{/if}

								{#if it.isDir}
									<a
										href={api.getHomeShareZipUrl(currentDir, [it.relPath])}
										class="px-1.5 sm:px-2.5 py-1 sm:py-1.5 rounded-lg bg-blue-50 hover:bg-blue-600 text-blue-800 hover:text-white border border-blue-200 text-[11px] font-extrabold transition"
										title="Скачати цю папку одним ZIP-архівом"
									>
										📦 <span class="hidden sm:inline">ZIP</span>
									</a>
								{:else}
									<a
										href={api.getHomeShareDownloadUrl(it.relPath, false)}
										class="px-1.5 sm:px-2.5 py-1 sm:py-1.5 rounded-lg bg-slate-900 hover:bg-emerald-600 text-white text-[11px] font-bold transition"
										title="Скачати файл на пристрій"
									>
										⬇️ <span class="hidden sm:inline">Скачати</span>
									</a>
								{/if}

								<button
									type="button"
									onclick={() => {
										renameTarget = it;
										renameInput = it.name;
									}}
									class="px-1.5 sm:px-2 py-1 sm:py-1.5 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] sm:text-xs font-bold transition"
									title="Перейменувати"
								>
									✏️
								</button>

								<button
									type="button"
									onclick={() => (deleteTarget = it)}
									class="px-1.5 sm:px-2 py-1 sm:py-1.5 rounded-lg bg-rose-50 hover:bg-rose-600 text-rose-600 hover:text-white text-[11px] sm:text-xs font-bold transition"
									title="Видалити"
								>
									🗑️
								</button>
							</div>
						</div>
					{/each}
				{/if}
			</div>
		{/if}
	</div>
</div>

<!-- МОДАЛКА ОНЛАЙН-ПЛЕЄРА ФІЛЬМІВ / АУДІО / ФОТО / PDF -->
{#if previewItem}
	{@const streamUrl = api.getHomeShareDownloadUrl(previewItem.relPath, true)}
	{@const downloadUrl = api.getHomeShareDownloadUrl(previewItem.relPath, false)}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) previewItem = null;
		}}
		class="fixed inset-0 z-[75] bg-slate-950/85 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6"
	>
		<div
			class="bg-slate-900 text-white rounded-3xl shadow-2xl w-full max-w-4xl overflow-hidden border border-slate-700 flex flex-col max-h-[92vh]"
		>
			<div class="px-5 py-3.5 bg-slate-950 flex items-center justify-between gap-3 border-b border-slate-800">
				<div class="min-w-0">
					<div class="font-extrabold text-xs sm:text-sm truncate">{previewItem.name}</div>
					<div class="text-[11px] text-slate-400">{previewItem.sizeHuman}</div>
				</div>
				<div class="flex items-center gap-2 shrink-0">
					<a
						href={downloadUrl}
						class="px-3.5 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-extrabold transition"
					>
						⬇️ Скачати файл
					</a>
					<button
						type="button"
						onclick={() => (previewItem = null)}
						class="px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-300 hover:text-white text-xs font-bold"
					>
						✕ Закрити
					</button>
				</div>
			</div>

			<div class="p-4 flex-1 overflow-auto flex items-center justify-center bg-black/60 min-h-[260px]">
				{#if isVideoExt(previewItem.ext)}
					<!-- svelte-ignore a11y_media_has_caption -->
					<video
						src={streamUrl}
						controls
						autoplay
						playsinline
						class="max-h-[74vh] w-full rounded-xl bg-black"
					></video>
				{:else if isAudioExt(previewItem.ext)}
					<div class="w-full max-w-md p-6 text-center space-y-4">
						<div class="text-5xl">🎵</div>
						<div class="font-bold text-sm">{previewItem.name}</div>
						<audio src={streamUrl} controls autoplay class="w-full"></audio>
					</div>
				{:else if isImageExt(previewItem.ext)}
					<img
						src={streamUrl}
						alt={previewItem.name}
						class="max-h-[75vh] max-w-full object-contain rounded-xl"
					/>
				{:else if isPdfExt(previewItem.ext)}
					<iframe
						src={streamUrl}
						title={previewItem.name}
						class="w-full h-[75vh] rounded-xl bg-white"
					></iframe>
				{/if}
			</div>
		</div>
	</div>
{/if}

<!-- СТВОРИТИ ПАПКУ -->
{#if mkdirOpen}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) mkdirOpen = false;
		}}
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={handleCreateFolder}
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-slate-900">📁 Створити нову папку</h4>
			<input
				type="text"
				required
				bind:value={newFolderName}
				placeholder="Наприклад: Фільми, Сімейні фото, Документи..."
				class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-bold focus:outline-none focus:border-emerald-500"
			/>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (mkdirOpen = false)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="submit"
					class="px-5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 font-extrabold text-white"
				>
					Створити
				</button>
			</div>
		</form>
	</div>
{/if}

<!-- ПЕРЕЙМЕНУВАТИ -->
{#if renameTarget}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) renameTarget = null;
		}}
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<form
			onsubmit={handleRenameSubmit}
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-slate-900">✏️ Перейменувати</h4>
			<input
				type="text"
				required
				bind:value={renameInput}
				class="w-full px-3.5 py-2.5 rounded-xl border border-slate-300 font-bold focus:outline-none focus:border-emerald-500"
			/>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (renameTarget = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="submit"
					class="px-5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 font-extrabold text-white"
				>
					Зберегти
				</button>
			</div>
		</form>
	</div>
{/if}

<!-- ВИДАЛИТИ -->
{#if deleteTarget}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteTarget = null;
		}}
		class="fixed inset-0 z-[70] bg-slate-950/75 backdrop-blur-sm flex items-center justify-center p-4"
	>
		<div
			class="bg-white rounded-2xl shadow-2xl w-full max-w-md p-5 border border-slate-200 space-y-3 text-xs"
		>
			<h4 class="font-extrabold text-sm text-rose-600">🗑️ Видалити з Домашньої папки?</h4>
			<p class="text-slate-600">
				Ви дійсно бажаєте видалити <strong>{deleteTarget.name}</strong>?
			</p>
			<div class="flex justify-end gap-2 pt-2">
				<button
					type="button"
					onclick={() => (deleteTarget = null)}
					class="px-4 py-2 rounded-xl bg-slate-100 font-bold text-slate-700"
				>
					Скасувати
				</button>
				<button
					type="button"
					onclick={confirmDelete}
					class="px-5 py-2 rounded-xl bg-rose-600 hover:bg-rose-500 font-extrabold text-white"
				>
					Видалити
				</button>
			</div>
		</div>
	</div>
{/if}
