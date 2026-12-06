import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { formatCountdown, secondsLeft } from '@/domains/slow-mode/utils/slow-mode';

interface RetryButtonProps {
	onRetry?: () => void;
	/** `performance.now()` value before which the server would refuse again (slow mode); the button counts down to it. */
	notBefore?: number;
}

/** "Retry" for a message that failed to send. After a slow mode refusal it is disabled with the countdown until retrying can work. */
export function RetryButton({ onRetry, notBefore }: RetryButtonProps) {
	const { t } = useTranslation();
	const [now, setNow] = useState(() => performance.now());
	const left = secondsLeft(notBefore, now);

	useEffect(() => {
		if (!notBefore || notBefore <= performance.now()) return;
		const timer = setInterval(() => {
			const t = performance.now();
			setNow(t);
			if (t >= notBefore) clearInterval(timer);
		}, 250);
		return () => clearInterval(timer);
	}, [notBefore]);

	return (
		<button
			type="button"
			onClick={() => onRetry?.()}
			disabled={left > 0}
			className="underline hover:no-underline font-semibold disabled:no-underline disabled:opacity-70 disabled:cursor-not-allowed"
		>
			{left > 0 ? t('chat.retry_in', { time: formatCountdown(left) }) : t('chat.retry')}
		</button>
	);
}
