import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { ImageEditor } from '@/components/ImageEditor';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { isImageFile } from '../utils/drop-routing';
import { ImageDropCard, type ImageUpload } from './image-drop-card';

/** How long the green "Uploaded" state stays before the dialog closes by itself. */
const CLOSE_AFTER_MS = 1400;

interface Props {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	title: string;
	/** Largest accepted file in MB (checked before cropping). */
	maxMB: number;
	/** Crop shape and ratio, as for the image editor. */
	aspectRatio?: number;
	circularCrop?: boolean;
	/**
	 * Uploads the cropped picture and applies it (sets the avatar and so on).
	 *
	 * @param blob - The cropped image.
	 * @param mime - Its type.
	 * @param onProgress - Report 0-100 as the upload advances.
	 */
	upload: (blob: Blob, mime: string, onProgress: (percent: number) => void) => Promise<void>;
}

/**
 * Picture upload for profile, group and server images: the image drop card to choose or drop a file, the cropper, then
 * the same card showing the upload developing and the green "Uploaded" line.
 */
export const ImageUploadDialog = ({ open, onOpenChange, title, maxMB, aspectRatio = 1, circularCrop = true, upload }: Props) => {
	const { t } = useTranslation();
	const inputRef = useRef<HTMLInputElement>(null);
	const [cropFile, setCropFile] = useState<File | null>(null);
	const [state, setState] = useState<ImageUpload | null>(null);
	const [problem, setProblem] = useState<string | null>(null);
	const closeTimer = useRef<ReturnType<typeof setTimeout>>(undefined);

	const previewUrl = state?.previewUrl;
	useEffect(
		() => () => {
			if (previewUrl) URL.revokeObjectURL(previewUrl);
		},
		[previewUrl],
	);
	useEffect(() => () => clearTimeout(closeTimer.current), []);

	const reset = useCallback(() => {
		clearTimeout(closeTimer.current);
		setCropFile(null);
		setState(null);
		setProblem(null);
	}, []);

	const choose = (files: File[]) => {
		const file = files.find(isImageFile);
		setProblem(null);
		if (!file) return setProblem(t('uploads.not_an_image'));
		if (file.size > maxMB * 1024 * 1024) return setProblem(t('errors.image_too_large', { size: maxMB }));
		setCropFile(file);
	};

	const send = async (blob: Blob, mime: string) => {
		const name = cropFile?.name ?? 'photo';
		setCropFile(null);
		setState({ previewUrl: URL.createObjectURL(blob), name, size: blob.size, progress: 0, status: 'uploading' });
		try {
			await upload(blob, mime, (progress) => setState((s) => (s ? { ...s, progress } : s)));
			setState((s) => (s ? { ...s, progress: 100, status: 'done' } : s));
			closeTimer.current = setTimeout(() => {
				onOpenChange(false);
				reset();
			}, CLOSE_AFTER_MS);
		} catch (err) {
			setState((s) => (s ? { ...s, status: 'failed', error: err instanceof Error ? err.message : undefined } : s));
		}
	};

	return (
		<>
			<Dialog
				open={open && !cropFile}
				onOpenChange={(next) => {
					onOpenChange(next);
					if (!next) reset();
				}}
			>
				<DialogContent data-upload-zone className="max-w-[500px] border-0 bg-transparent p-0 shadow-none sm:rounded-none" closeClassName="hidden">
					<DialogTitle className="sr-only">{title}</DialogTitle>
					<DialogDescription className="sr-only">{t('uploads.dialog_hint')}</DialogDescription>
					<input
						ref={inputRef}
						type="file"
						className="hidden"
						accept="image/*,.svg,.heic,.heif"
						onChange={(e) => {
							const files = Array.from(e.target.files ?? []);
							e.target.value = '';
							if (files.length) choose(files);
						}}
					/>
					<ImageDropCard
						maxMB={maxMB}
						onBrowse={() => inputRef.current?.click()}
						onFiles={choose}
						upload={state}
						onRemove={reset}
						className="mx-auto"
					/>
					{problem && (
						<p role="alert" className="text-center text-sm font-medium text-destructive">
							{problem}
						</p>
					)}
				</DialogContent>
			</Dialog>
			{cropFile && (
				<ImageEditor
					open
					onOpenChange={(next) => !next && setCropFile(null)}
					file={cropFile}
					onSave={send}
					aspectRatio={aspectRatio}
					circularCrop={circularCrop}
					maxSizeMB={maxMB}
				/>
			)}
		</>
	);
};
