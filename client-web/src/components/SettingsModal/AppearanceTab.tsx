import { useTranslation } from 'react-i18next';
import { Check } from 'lucide-react';
import { useAppStore } from '@/store/store';
import { ChatBackgroundPicker } from '@/domains/themes/components/chat-background-picker';
import { ThemesSection } from '@/domains/themes/components/themes-section';

export const AppearanceTab = () => {
	const { t, i18n } = useTranslation();
	const messageLayout = useAppStore((s) => s.messageLayout);
	const setMessageLayout = useAppStore((s) => s.setMessageLayout);

	const changeLanguage = (lng: string) => {
		i18n.changeLanguage(lng);
	};

	return (
		<div className="w-full max-w-[500px] mx-auto animate-in fade-in slide-in-from-right-4 rtl:slide-in-from-left-4 duration-300">
			<h2 className="text-2xl font-semibold tracking-tight text-foreground mb-5">
				{t('settings.appearance')}
			</h2>

			<div className="space-y-8">
				<ThemesSection />

				{/* Chat Background Section */}
				<section>
					<h3 className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-3">
						{t('settings.chat_background')}
					</h3>
					<ChatBackgroundPicker />
					<p className="text-[11px] text-muted-foreground mt-2">{t('settings.chat_bg_hint')}</p>
				</section>

				{/* Message layout */}
				<section>
					<h3 className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-3">
						{t('settings.message_layout')}
					</h3>
					<div role="radiogroup" aria-label={t('settings.message_layout')} className="grid grid-cols-2 gap-1 rounded-xl bg-card p-1">
						{(['bubbles', 'rows'] as const).map((id) => (
							<button
								key={id}
								type="button"
								role="radio"
								aria-checked={messageLayout === id}
								data-testid={`layout-${id}`}
								onClick={() => setMessageLayout(id)}
								className={`rounded-lg px-3 py-2 text-sm font-medium transition-colors cursor-pointer select-none ${
									messageLayout === id ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:bg-hover-card hover:text-foreground'
								}`}
							>
								{t(`settings.layout_${id}`)}
							</button>
						))}
					</div>
					<p className="text-[11px] text-muted-foreground mt-2">{t('settings.layout_hint')}</p>
				</section>

				{/* Language Section */}
				<section>
					<h3 className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-3">
						{t('settings.language')}
					</h3>
					<div className="divide-y divide-border/60 bg-card rounded-xl overflow-hidden">
						{[
							{ id: 'en', name: 'English', local: 'English' },
							{ id: 'fa', name: 'Persian', local: 'فارسی' },
							{ id: 'ar', name: 'Arabic', local: 'العربية' },
							{ id: 'ru', name: 'Russian', local: 'Русский' },
							{ id: 'tr', name: 'Turkish', local: 'Türkçe' },
						].map((lang) => (
							<button
								key={lang.id}
								onClick={() => changeLanguage(lang.id)}
								className={`w-full flex items-center justify-between px-4 py-2.5 transition-colors text-sm font-medium cursor-pointer select-none ${
									i18n.language.startsWith(lang.id)
										? 'bg-accent text-accent-foreground'
										: 'text-foreground hover:bg-accent/50'
								}`}
							>
								<div className="flex flex-col items-start leading-tight select-none pointer-events-none">
									<span className="select-none pointer-events-none">{lang.name}</span>
									<span className="text-[11px] opacity-60 select-none pointer-events-none">
										{lang.local}
									</span>
								</div>
								{i18n.language.startsWith(lang.id) && (
									<Check size={16} className="text-link pointer-events-none" />
								)}
							</button>
						))}
					</div>
				</section>
			</div>
		</div>
	);
};
