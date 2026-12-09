import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { JoinPreview } from '@/components/Chat/JoinPreview';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';

import { inviteCodeFromInput } from '../utils/invite-message';

interface JoinWithLinkDialogProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

/** "Join with invite link": paste a link (or the bare code) and the same join card as in a message appears. */
export const JoinWithLinkDialog = ({ open, onOpenChange }: JoinWithLinkDialogProps) => {
	const { t } = useTranslation();
	const [text, setText] = useState('');
	const code = inviteCodeFromInput(text);

	const change = (value: boolean) => {
		if (!value) setText('');
		onOpenChange(value);
	};

	return (
		<Dialog open={open} onOpenChange={change}>
			<DialogContent className="max-w-md" data-testid="join-with-link">
				<DialogHeader>
					<DialogTitle>{t('sidebar.join_title')}</DialogTitle>
					<DialogDescription>{t('sidebar.join_hint')}</DialogDescription>
				</DialogHeader>
				<Input
					autoFocus
					dir="ltr"
					value={text}
					onChange={(e) => setText(e.target.value)}
					placeholder={t('sidebar.join_placeholder')}
					aria-label={t('sidebar.join_title')}
				/>
				{code && (
					<div className="flex justify-center" data-testid="join-with-link-card">
						<JoinPreview key={code} inviteCode={code} onDone={() => change(false)} />
					</div>
				)}
			</DialogContent>
		</Dialog>
	);
};
