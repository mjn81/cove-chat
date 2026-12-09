import { useTranslation } from 'react-i18next';

import { FormField } from '@/components/form-field';
import { Input } from '@/components/ui/input';
import { NativeSelect } from '@/components/ui/native-select';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { useAuthStore, useChannelStore, getChannelDisplayName } from '@/store/store';
import { isDirectMessage, isSavedChannel } from '@/utils/channel';
import type { MarketplaceField, MarketplaceTranslation } from '../types/marketplace.types';
import { fieldHelp, fieldLabel, optionLabel, type MarketplaceDraft } from '../utils/marketplace';

interface Props {
	fields: MarketplaceField[];
	translation?: MarketplaceTranslation;
	draft: MarketplaceDraft;
	onChange: (key: string, value: string | boolean) => void;
	disabled?: boolean;
	/** The setting the server refused, highlighted with its reason. */
	error?: { key: string; message: string };
}

/** The settings form of a marketplace bot, built from the bot's schema. */
export function MarketplaceConfigForm({ fields, translation, draft, onChange, disabled, error }: Props) {
	const { t } = useTranslation();
	const userId = useAuthStore((s) => s.user?.id ?? '');
	const channels = useChannelStore((s) => s.channels);
	const groups = channels.filter((c) => !isDirectMessage(c) && !isSavedChannel(c));

	if (fields.length === 0) {
		return <p className="text-sm text-muted-foreground">{t('admin.marketplace.no_settings')}</p>;
	}
	return (
		<div className="space-y-4">
			{fields.map((f) => {
				const label = fieldLabel(f, translation);
				const hint = fieldHelp(f, translation);
				const err = error?.key === f.key ? error.message : undefined;
				if (f.type === 'bool') {
					return (
						<div key={f.key} className="flex items-center justify-between gap-4">
							<div className="min-w-0">
								<div className="text-sm font-medium text-foreground">{label}</div>
								{hint && <div className="text-xs text-muted-foreground">{hint}</div>}
							</div>
							<Switch checked={draft[f.key] === true} onCheckedChange={(v) => onChange(f.key, v)} disabled={disabled} aria-label={label} />
						</div>
					);
				}
				return (
					<FormField key={f.key} label={label} hint={hint || undefined} error={err} required={f.required}>
						{(c) => {
							const value = String(draft[f.key] ?? '');
							if (f.type === 'text') {
								return <Textarea {...c} value={value} rows={4} maxLength={f.max_length || undefined} disabled={disabled} onChange={(e) => onChange(f.key, e.target.value)} />;
							}
							if (f.type === 'select') {
								return (
									<NativeSelect {...c} value={value} disabled={disabled} onChange={(e) => onChange(f.key, e.target.value)}>
										{!f.required && !f.default && <option value="" />}
										{f.options?.map((o) => (
											<option key={o.value} value={o.value}>
												{optionLabel(f, o.value, translation)}
											</option>
										))}
									</NativeSelect>
								);
							}
							if (f.type === 'channel') {
								return (
									<NativeSelect {...c} value={value} disabled={disabled} onChange={(e) => onChange(f.key, e.target.value)}>
										<option value="">{t('admin.marketplace.all_chats')}</option>
										{groups.map((ch) => (
											<option key={ch.id} value={ch.id}>
												{getChannelDisplayName(ch, userId)}
											</option>
										))}
									</NativeSelect>
								);
							}
							return (
								<Input
									{...c}
									type={f.type === 'number' ? 'number' : 'text'}
									inputMode={f.type === 'number' ? 'decimal' : undefined}
									min={f.min}
									max={f.max}
									maxLength={f.max_length || undefined}
									value={value}
									disabled={disabled}
									dir={f.key === 'feed_url' || f.key === 'time' || f.key === 'timezone' ? 'ltr' : undefined}
									onChange={(e) => onChange(f.key, e.target.value)}
								/>
							);
						}}
					</FormField>
				);
			})}
		</div>
	);
}
