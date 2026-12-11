import { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { IconFileText, IconFilm, IconHardDrive, IconImage, IconLoader, IconMessageSquare, IconMic, IconRefresh, IconTrash } from '@cove-suite/icons';
import { storageService, type StorageStats, type StorageCategory } from '@/lib/db';
import { ConfirmModal } from '../ConfirmModal';

function formatBytes(bytes: number): string {
	if (bytes === 0) return '0 B';
	if (bytes < 1024) return `${bytes} B`;
	if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
	if (bytes < 1024 * 1024 * 1024)
		return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
	return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

export const StorageTab = () => {
	const { t } = useTranslation();
	const [stats, setStats] = useState<StorageStats | null>(null);
	const [isLoading, setIsLoading] = useState(true);
	const [clearingCategory, setClearingCategory] = useState<string | null>(null);
	const [showClearAllModal, setShowClearAllModal] = useState(false);

	const loadStats = async () => {
		try {
			const data = await storageService.getStorageStats();
			setStats(data);
		} catch (err) {
			console.error('Failed to get storage stats:', err);
		} finally {
			setIsLoading(false);
		}
	};

	useEffect(() => {
		// One-off fetch on mount; loadStats flips the loading flag itself.
		// eslint-disable-next-line react-hooks/set-state-in-effect
		loadStats();
	}, []);

	const handleClearCategory = async (category: StorageCategory) => {
		setClearingCategory(category);
		try {
			await storageService.clearCategory(category);
			await loadStats();
		} catch (err) {
			console.error(`Failed to clear category ${category}:`, err);
		} finally {
			setClearingCategory(null);
		}
	};

	const handleClearAll = async () => {
		setShowClearAllModal(false);
		setClearingCategory('all');
		try {
			await storageService.clearCategory('all');
			await loadStats();
		} catch (err) {
			console.error('Failed to clear all storage:', err);
		} finally {
			setClearingCategory(null);
		}
	};

	const totalBytes = stats?.totalBytes || 0;
	const getPercentage = (bytes: number) => {
		if (totalBytes === 0) return 0;
		return Math.max(2, Math.min(100, (bytes / totalBytes) * 100));
	};

	return (
		<div className="w-full max-w-[540px] mx-auto animate-in fade-in slide-in-from-right-4 rtl:slide-in-from-left-4 duration-300 select-none pb-8">
			<div className="flex items-center justify-between mb-2">
				<h2 className="text-2xl font-semibold tracking-tight text-foreground">
					{t('settings.storage')}
				</h2>
				<button
					onClick={() => {
						setIsLoading(true);
						loadStats();
					}}
					disabled={isLoading}
					className="p-1.5 rounded-md hover:bg-secondary text-muted-foreground hover:text-foreground transition cursor-pointer"
					title={t('storage_stats.refresh')}
				>
					<IconRefresh size={16} className={isLoading ? 'animate-spin' : ''} />
				</button>
			</div>
			<p className="text-sm text-muted-foreground mb-6">
				{t('settings.storage_description')}
			</p>

			{/* Total Overview Card */}
			<div className="bg-secondary/60 border border-border/70 rounded-xl p-5 mb-6 shadow-sm">
				<div className="flex items-center justify-between mb-3">
					<div className="flex items-center gap-3">
						<div className="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center text-link">
							<IconHardDrive size={22} />
						</div>
						<div>
							<div className="text-2xl font-bold text-foreground tracking-tight tabular-nums">
								{isLoading ? '...' : formatBytes(totalBytes)}
							</div>
							<div className="text-xs text-muted-foreground">
								{isLoading
									? t('storage_stats.calculating')
									: `${stats?.totalCount || 0} ${t('settings.cached_items')}`}
							</div>
						</div>
					</div>
					{totalBytes > 0 && (
						<button
							onClick={() => setShowClearAllModal(true)}
							disabled={clearingCategory !== null}
							className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold bg-destructive/10 text-destructive hover:bg-destructive/20 border border-destructive/20 transition cursor-pointer"
						>
							<IconTrash size={14} />
							{t('settings.clear_all_cache')}
						</button>
					)}
				</div>

				{/* Visual Storage Distribution Bar */}
				{totalBytes > 0 && stats && (
					<div className="w-full h-2 rounded-full overflow-hidden bg-background/50 flex gap-0.5 mt-4">
						{stats.images.bytes > 0 && (
							<div
								className="bg-primary h-full rounded-full transition-all duration-300"
								style={{ width: `${getPercentage(stats.images.bytes)}%` }}
								title={t('storage_stats.images', { size: formatBytes(stats.images.bytes) })}
							/>
						)}
						{stats.videos.bytes > 0 && (
							<div
								className="bg-primary h-full rounded-full transition-all duration-300"
								style={{ width: `${getPercentage(stats.videos.bytes)}%` }}
								title={t('storage_stats.videos', { size: formatBytes(stats.videos.bytes) })}
							/>
						)}
						{stats.voices.bytes > 0 && (
							<div
								className="bg-warning h-full rounded-full transition-all duration-300"
								style={{ width: `${getPercentage(stats.voices.bytes)}%` }}
								title={t('storage_stats.voices', { size: formatBytes(stats.voices.bytes) })}
							/>
						)}
						{stats.otherFiles.bytes > 0 && (
							<div
								className="bg-success h-full rounded-full transition-all duration-300"
								style={{ width: `${getPercentage(stats.otherFiles.bytes)}%` }}
								title={t('storage_stats.files', { size: formatBytes(stats.otherFiles.bytes) })}
							/>
						)}
						{stats.messages.bytes > 0 && (
							<div
								className="bg-primary h-full rounded-full transition-all duration-300"
								style={{ width: `${getPercentage(stats.messages.bytes)}%` }}
								title={t('storage_stats.messages', { size: formatBytes(stats.messages.bytes) })}
							/>
						)}
					</div>
				)}
			</div>

			{/* Categories List */}
			<div className="space-y-2.5">
				<h3 className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-2 px-1">
					{t('settings.categories')}
				</h3>

				{/* Images */}
				<div className="flex items-center justify-between p-3.5 bg-secondary/40 border border-border/50 rounded-lg hover:bg-secondary/60 transition">
					<div className="flex items-center gap-3">
						<div className="w-8 h-8 rounded-md bg-primary/10 text-link flex items-center justify-center">
							<IconImage size={18} />
						</div>
						<div>
							<div className="text-sm font-medium text-foreground">
								{t('settings.cached_images')}
							</div>
							<div className="text-xs text-muted-foreground tabular-nums">
								{t('storage_stats.files_count', { count: stats?.images.count || 0 })} •{' '}
								{formatBytes(stats?.images.bytes || 0)}
							</div>
						</div>
					</div>
					<button
						onClick={() => handleClearCategory('images')}
						disabled={
							(stats?.images.count || 0) === 0 || clearingCategory !== null
						}
						className="px-2.5 py-1 text-xs font-semibold rounded-md border border-border bg-background hover:bg-accent text-foreground disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
					>
						{clearingCategory === 'images' ? (
							<IconLoader size={12} className="animate-spin" />
						) : (
							t('settings.clear')
						)}
					</button>
				</div>

				{/* Videos */}
				<div className="flex items-center justify-between p-3.5 bg-secondary/40 border border-border/50 rounded-lg hover:bg-secondary/60 transition">
					<div className="flex items-center gap-3">
						<div className="w-8 h-8 rounded-md bg-primary/10 text-link flex items-center justify-center">
							<IconFilm size={18} />
						</div>
						<div>
							<div className="text-sm font-medium text-foreground">
								{t('settings.cached_videos')}
							</div>
							<div className="text-xs text-muted-foreground tabular-nums">
								{t('storage_stats.files_count', { count: stats?.videos.count || 0 })} •{' '}
								{formatBytes(stats?.videos.bytes || 0)}
							</div>
						</div>
					</div>
					<button
						onClick={() => handleClearCategory('videos')}
						disabled={
							(stats?.videos.count || 0) === 0 || clearingCategory !== null
						}
						className="px-2.5 py-1 text-xs font-semibold rounded-md border border-border bg-background hover:bg-accent text-foreground disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
					>
						{clearingCategory === 'videos' ? (
							<IconLoader size={12} className="animate-spin" />
						) : (
							t('settings.clear')
						)}
					</button>
				</div>

				{/* Voice Notes */}
				<div className="flex items-center justify-between p-3.5 bg-secondary/40 border border-border/50 rounded-lg hover:bg-secondary/60 transition">
					<div className="flex items-center gap-3">
						<div className="w-8 h-8 rounded-md bg-warning/10 text-warning flex items-center justify-center">
							<IconMic size={18} />
						</div>
						<div>
							<div className="text-sm font-medium text-foreground">
								{t('settings.cached_voices')}
							</div>
							<div className="text-xs text-muted-foreground tabular-nums">
								{t('storage_stats.voice_notes_count', { count: stats?.voices.count || 0 })} •{' '}
								{formatBytes(stats?.voices.bytes || 0)}
							</div>
						</div>
					</div>
					<button
						onClick={() => handleClearCategory('voices')}
						disabled={
							(stats?.voices.count || 0) === 0 || clearingCategory !== null
						}
						className="px-2.5 py-1 text-xs font-semibold rounded-md border border-border bg-background hover:bg-accent text-foreground disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
					>
						{clearingCategory === 'voices' ? (
							<IconLoader size={12} className="animate-spin" />
						) : (
							t('settings.clear')
						)}
					</button>
				</div>

				{/* Other Files */}
				<div className="flex items-center justify-between p-3.5 bg-secondary/40 border border-border/50 rounded-lg hover:bg-secondary/60 transition">
					<div className="flex items-center gap-3">
						<div className="w-8 h-8 rounded-md bg-success/10 text-success flex items-center justify-center">
							<IconFileText size={18} />
						</div>
						<div>
							<div className="text-sm font-medium text-foreground">
								{t('settings.cached_files')}
							</div>
							<div className="text-xs text-muted-foreground tabular-nums">
								{t('storage_stats.files_count', { count: stats?.otherFiles.count || 0 })} •{' '}
								{formatBytes(stats?.otherFiles.bytes || 0)}
							</div>
						</div>
					</div>
					<button
						onClick={() => handleClearCategory('otherFiles')}
						disabled={
							(stats?.otherFiles.count || 0) === 0 || clearingCategory !== null
						}
						className="px-2.5 py-1 text-xs font-semibold rounded-md border border-border bg-background hover:bg-accent text-foreground disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
					>
						{clearingCategory === 'otherFiles' ? (
							<IconLoader size={12} className="animate-spin" />
						) : (
							t('settings.clear')
						)}
					</button>
				</div>

				{/* Messages */}
				<div className="flex items-center justify-between p-3.5 bg-secondary/40 border border-border/50 rounded-lg hover:bg-secondary/60 transition">
					<div className="flex items-center gap-3">
						<div className="w-8 h-8 rounded-md bg-primary/10 text-link flex items-center justify-center">
							<IconMessageSquare size={18} />
						</div>
						<div>
							<div className="text-sm font-medium text-foreground">
								{t('settings.cached_messages')}
							</div>
							<div className="text-xs text-muted-foreground tabular-nums">
								{t('storage_stats.messages_count', { count: stats?.messages.count || 0 })} • ~
								{formatBytes(stats?.messages.bytes || 0)}
							</div>
						</div>
					</div>
					<button
						onClick={() => handleClearCategory('messages')}
						disabled={
							(stats?.messages.count || 0) === 0 || clearingCategory !== null
						}
						className="px-2.5 py-1 text-xs font-semibold rounded-md border border-border bg-background hover:bg-accent text-foreground disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
					>
						{clearingCategory === 'messages' ? (
							<IconLoader size={12} className="animate-spin" />
						) : (
							t('settings.clear')
						)}
					</button>
				</div>
			</div>

			<ConfirmModal
				isOpen={showClearAllModal}
				onClose={() => setShowClearAllModal(false)}
				onConfirm={handleClearAll}
				title={t('settings.clear_all_cache')}
				message={t('storage_stats.clear_all_confirm')}
				confirmText={t('settings.clear_all_cache')}
				variant="danger"
			/>
		</div>
	);
};
