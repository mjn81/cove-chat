/**
 * The curved tail on the last bubble of a sender's block. The path and the soft shadow filter are Telegram Web A's
 * (MessageAppendix.tsx; 9x20, offset 1px, blur 1, 15%), filled with the bubble colour.
 * Position (message-content.scss:514-535): bottom -1px, height 18px (1.125rem); 0.551rem / 0.562rem past the bubble there, here 0.5rem so the straight edge overlaps the bubble by 1px and no seam shows.
 */
const OWN = 'M6 17H0V0c.193 2.84.876 5.767 2.05 8.782.904 2.325 2.446 4.485 4.625 6.48A1 1 0 016 17z';
const INCOMING = 'M3 17h6V0c-.193 2.84-.876 5.767-2.05 8.782-.904 2.325-2.446 4.485-4.625 6.48A1 1 0 003 17z';

export function BubbleTail({ own }: { own: boolean }) {
	const path = own ? OWN : INCOMING;
	return (
		<svg
			aria-hidden="true"
			width="9"
			height="20"
			data-bubble-tail=""
			className={`pointer-events-none absolute -bottom-px h-[18px] w-[9px] overflow-hidden rtl:-scale-x-100 ${
				own ? 'end-[-0.5rem] fill-message-own' : 'start-[-0.5rem] fill-message-incoming'
			}`}
		>
			<defs>
				<filter x="-50%" y="-14.7%" width="200%" height="141.2%" filterUnits="objectBoundingBox" id="bubbleTailShadow">
					<feOffset dy="1" in="SourceAlpha" result="o" />
					<feGaussianBlur stdDeviation="1" in="o" result="b" />
					<feColorMatrix values="0 0 0 0 0.0621962482 0 0 0 0 0.138574144 0 0 0 0 0.185037364 0 0 0 0.15 0" in="b" />
				</filter>
			</defs>
			<g fillRule="evenodd">
				<path d={path} fill="#000" filter="url(#bubbleTailShadow)" />
				<path d={path} />
			</g>
		</svg>
	);
}
