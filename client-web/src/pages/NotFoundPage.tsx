import { Link } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { IconHome } from '@cove/icons';
import { useTranslation } from 'react-i18next';
import { NotFoundDoodle } from '@/components/doodles';

export default function NotFoundPage() {
	const { t } = useTranslation();
	return (
		<div className="flex h-screen w-full flex-col items-center justify-center overflow-y-auto bg-background px-6 py-8 text-foreground">
			<main className="flex w-full max-w-md animate-in fade-in flex-col items-center text-center duration-500">
				<div className="mb-6 w-full max-w-[340px]">
					<NotFoundDoodle surface="background" className="max-h-60" />
				</div>

				<p className="mb-2 text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">{t('notfound.label')}</p>
				<h1 className="mb-3 text-2xl font-bold tracking-tight">{t('notfound.title')}</h1>
				<p className="mb-8 text-[15px] leading-relaxed text-muted-foreground">{t('notfound.body')}</p>

				<div className="flex w-full flex-col gap-3 sm:flex-row">
					<Button asChild className="h-11 flex-1 rounded-md text-[14px] font-bold shadow-none transition-all active:scale-95">
						<Link to="/">
							<IconHome className="me-2 h-4 w-4" />
							{t('notfound.home')}
						</Link>
					</Button>
					<Button asChild variant="secondary" className="h-11 flex-1 rounded-md text-[14px] font-bold shadow-none transition-all active:scale-95">
						<a href="https://github.com/cove-suite/cove-chat" target="_blank" rel="noreferrer">
							{t('notfound.report')}
						</a>
					</Button>
				</div>
			</main>
		</div>
	);
}
