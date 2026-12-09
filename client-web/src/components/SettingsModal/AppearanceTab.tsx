import { useTranslation } from 'react-i18next';
import { ChatBackgroundPicker } from '@/domains/themes/components/chat-background-picker';
import { ThemesSection } from '@/domains/themes/components/themes-section';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { LAYOUT_DIRECTION_CHOICES, type LayoutDirectionChoice } from '@/i18n/direction';
import { useAppStore } from '@/store/app.slice';
import { IconBell, IconChat, IconCheckCheck, IconLock, IconMic, IconSearch, IconSend, IconSettings } from '@cove/icons';

const LABEL = 'text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-3';

/** A row of everyday icons, drawn in the style being chosen. */
const PREVIEW_ICONS = [IconSend, IconSearch, IconBell, IconChat, IconMic, IconLock, IconCheckCheck, IconSettings];

const LANGUAGES = [
	{ id: 'en', local: 'English' },
	{ id: 'fa', local: 'فارسی' },
	{ id: 'ar', local: 'العربية' },
	{ id: 'ru', local: 'Русский' },
	{ id: 'tr', local: 'Türkçe' },
];

export const AppearanceTab = () => {
	const { t, i18n } = useTranslation();
	const messageLayout = useAppStore((s) => s.messageLayout);
	const setMessageLayout = useAppStore((s) => s.setMessageLayout);
	const iconStyle = useAppStore((s) => s.iconStyle);
	const setIconStyle = useAppStore((s) => s.setIconStyle);
	const layoutDirection = useAppStore((st) => st.layoutDirection);
	const setLayoutDirection = useAppStore((st) => st.setLayoutDirection);
	const currentLanguage = LANGUAGES.find((l) => i18n.language.startsWith(l.id))?.id ?? 'en';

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

				{/* Icon style */}
				<section>
					<h3 className="text-[11px] font-bold text-muted-foreground uppercase tracking-wider mb-3">
						{t('settings.icon_style')}
					</h3>
					<div role="radiogroup" aria-label={t('settings.icon_style')} className="grid grid-cols-2 gap-1 rounded-xl bg-card p-1">
						{(['standard', 'doodle'] as const).map((id) => (
							<button
								key={id}
								type="button"
								role="radio"
								aria-checked={iconStyle === id}
								data-testid={`icon-style-${id}`}
								onClick={() => setIconStyle(id)}
								className={`rounded-lg px-3 py-2 text-sm font-medium transition-colors cursor-pointer select-none ${
									iconStyle === id ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:bg-hover-card hover:text-foreground'
								}`}
							>
								{t(`settings.icon_style_${id}`)}
							</button>
						))}
					</div>
					<div className="mt-3 flex flex-wrap items-center gap-4 rounded-xl bg-card px-4 py-3 text-foreground" data-testid="icon-style-preview" aria-hidden>
						{PREVIEW_ICONS.map((Icon, i) => (
							<Icon key={i} size={22} iconStyle={iconStyle} />
						))}
					</div>
					<p className="text-[11px] text-muted-foreground mt-2">{t('settings.icon_style_hint')}</p>
				</section>

				{/* Language and layout direction, side by side */}
				<section>
					<div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div className="min-w-0">
							<h3 id="language-label" className={LABEL}>
								{t('settings.language')}
							</h3>
							<Select value={currentLanguage} onValueChange={changeLanguage}>
								<SelectTrigger id="language-select" aria-labelledby="language-label">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{LANGUAGES.map((lang) => (
										<SelectItem key={lang.id} value={lang.id}>
											<bdi>{lang.local}</bdi>
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
						<div className="min-w-0">
							<h3 id="layout-direction-label" className={LABEL}>
								{t('settings.layout_direction')}
							</h3>
							<Select value={layoutDirection} onValueChange={(v) => setLayoutDirection(v as LayoutDirectionChoice)}>
								<SelectTrigger id="layout-direction-select" aria-labelledby="layout-direction-label">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{LAYOUT_DIRECTION_CHOICES.map((c) => (
										<SelectItem key={c} value={c}>
											{t(`settings.layout_direction_${c}`)}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</div>
					</div>
					<p dir="auto" className="text-[11px] text-muted-foreground mt-2">{t('settings.layout_direction_hint')}</p>
				</section>
			</div>
		</div>
	);
};
