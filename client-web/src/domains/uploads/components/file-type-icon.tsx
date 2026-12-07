import { cn } from '@/lib/utils';
import { badgeClass, badgeLabel, fileKind, type FileKind } from '../utils/file-kind';

interface FileTypeIconProps {
	name: string;
	/** MIME type if known; the extension is used when it is empty. */
	type?: string;
	/** Overrides the kind worked out from the name. */
	kind?: FileKind;
	/** Width in pixels; the page is 4:5. */
	size?: number;
	className?: string;
}

/**
 * A document page with a folded corner and a coloured badge showing the extension (PDF in red, and so on). Colours are
 * theme tokens, so it follows light, dark and custom themes.
 */
export const FileTypeIcon = ({ name, type = '', kind, size = 44, className }: FileTypeIconProps) => {
	const k = kind ?? fileKind(name, type);
	const w = size;
	const h = Math.round(size * 1.25);
	return (
		<div
			className={cn('relative shrink-0 select-none', className)}
			style={{ width: w, height: h }}
			aria-hidden
			data-testid="file-type-icon"
		>
			<svg viewBox="0 0 44 55" width={w} height={h} className="absolute inset-0 drop-shadow-sm" fill="none">
				<path
					d="M5 1.5h24.5L42.5 14.5V50a3.5 3.5 0 0 1-3.5 3.5H5A3.5 3.5 0 0 1 1.5 50V5A3.5 3.5 0 0 1 5 1.5Z"
					className="fill-popover stroke-border"
					strokeWidth="1.5"
				/>
				<path d="M29.5 1.5V11a3.5 3.5 0 0 0 3.5 3.5h9.5" className="stroke-border" strokeWidth="1.5" />
				<rect x="8" y="14" width="19" height="3" rx="1.5" className="fill-muted-foreground/25" />
				<rect x="8" y="21" width="26" height="3" rx="1.5" className="fill-muted-foreground/25" />
				<rect x="8" y="28" width="15" height="3" rx="1.5" className="fill-muted-foreground/25" />
			</svg>
			<span
				className={cn(
					'absolute bottom-[10%] start-[12%] rounded-[3px] px-[0.28em] py-[0.08em] font-bold leading-none tracking-wide',
					badgeClass(k),
				)}
				style={{ fontSize: Math.max(6, Math.round(size * 0.2)) }}
			>
				{badgeLabel(name, k)}
			</span>
		</div>
	);
};
