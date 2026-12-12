import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('react-i18next', async (importOriginal) => ({
	...(await importOriginal<typeof import('react-i18next')>()),
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o?.host ? `${k}:${o.host}` : k),
		i18n: { language: 'en' },
	}),
}));

import { BotPackagePermissions } from './bot-package-permissions';

describe('BotPackagePermissions', () => {
	it('shows a wildcard host as every subdomain and an exact host as itself', () => {
		render(
			<BotPackagePermissions
				permissions={{ events: [], actions: [], network_allow: ['docs.google.com', '*.googleusercontent.com'], storage_kb: 0 }}
			/>,
		);
		expect(screen.getByText('admin.bot_packages.perm.network:docs.google.com')).toBeTruthy();
		expect(screen.getByText('admin.bot_packages.perm.network_wildcard:googleusercontent.com')).toBeTruthy();
	});
});
