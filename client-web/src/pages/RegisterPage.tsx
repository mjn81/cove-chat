import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { Eye, EyeOff } from 'lucide-react';
import { BASE_URL } from '@/api/client';
import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { CaptchaField } from '@/domains/auth/components/captcha-field';
import { useAuthStore } from '@/store/store';
import {
	Card,
	CardContent,
	CardDescription,
	CardFooter,
	CardHeader,
	CardTitle,
} from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Checkbox } from '@/components/ui/checkbox';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { MarkdownText } from '@/components/markdown-text';
import { isWails } from '@/utils/wails';
import { APP_NAME } from '@/lib/brand';

export default function RegisterPage() {
	const { t } = useTranslation();
	const navigate = useNavigate();
	const register = useAuthStore((state) => state.register);

	const [username, setUsername] = useState('');
	const [password, setPassword] = useState('');
	const [showPassword, setShowPassword] = useState(false);
	const [inviteCode, setInviteCode] = useState('');
	const [error, setError] = useState('');
	const [loading, setLoading] = useState(false);
	const [captchaToken, setCaptchaToken] = useState<string | null>(null);
	// Solutions are single use, so a failed attempt remounts the check to get a fresh challenge.
	const [captchaReset, setCaptchaReset] = useState(0);

	// The first account on a fresh server is always allowed (it becomes the
	// owner), so `needs_owner` overrides the closed / invite-only policy.
	const { data: info } = useGetServerInfo();
	const open = !info || info.needs_owner || info.registration_mode === 'open';
	const closed = !open && info?.registration_mode === 'closed';
	const needsInvite = !open && info?.registration_mode === 'invite_only';
	// An admin can require a proof-of-work check (solved automatically by this client); the server never asks
	// for it on the first account, which becomes the owner.
	const needsCaptcha = Boolean(info?.captcha_required);
	// A privacy notice must be accepted before an account can be created; the server refuses without its version.
	const notice = info?.privacy_notice;
	const [noticeAccepted, setNoticeAccepted] = useState(false);
	const [noticeOpen, setNoticeOpen] = useState(false);

	const handleSubmit = async (e: React.FormEvent) => {
		e.preventDefault();
		setError('');

		if (!username || !password) {
			setError(t('auth.errors.required'));
			return;
		}
		if (username.length < 3) {
			setError(t('auth.errors.username_length') || 'Username must be at least 3 characters');
			return;
		}
		if (password.length < 8) {
			setError(t('auth.errors.password_length'));
			return;
		}

		if (needsCaptcha && !captchaToken) {
			setError(t('auth.errors.captcha_required'));
			return;
		}
		if (notice && !noticeAccepted) {
			setError(t('auth.errors.privacy_notice_required'));
			return;
		}

		setLoading(true);
		try {
			await register(
				username,
				password,
				needsInvite ? inviteCode.trim() : undefined,
				needsCaptcha ? (captchaToken ?? undefined) : undefined,
				notice && noticeAccepted ? notice.version : undefined,
			);
			navigate('/', { replace: true });
		} catch (err: unknown) {
			setError(t((err as Error).message) || t('auth.errors.register_failed'));
			setCaptchaReset((n) => n + 1);
		} finally {
			setLoading(false);
		}
	};

	return (
		<div className="flex h-screen w-full flex-col items-center justify-center bg-background relative overflow-hidden">
			<Card className="w-full max-w-[480px] bg-background border-0 sm:border sm:border-border sm:bg-secondary/50 sm:backdrop-blur-md sm:shadow-lg sm:p-4 text-foreground z-10">
				<CardHeader className="text-center space-y-2 pb-6">
					<CardTitle className="text-2xl font-bold text-foreground tracking-wide">
						{t('auth.create_account')}
					</CardTitle>
					<CardDescription className="text-muted-foreground text-base">
						{t('auth.join_subtitle', { app: APP_NAME })}
					</CardDescription>
				</CardHeader>
				<CardContent>
					{error && (
						<div className="bg-destructive/10 text-destructive text-sm p-3 rounded-md mb-4 border border-destructive/20 text-center">
							{error}
						</div>
					)}

					{closed && (
						<p className="rounded-md border border-border p-3 text-center text-sm text-muted-foreground">
							{t('auth.errors.registration_closed')}
						</p>
					)}

					{!closed && (
					<form onSubmit={handleSubmit} className="space-y-4">
						<div className="space-y-2">
							<Label
								htmlFor="reg-username"
								className="text-xs uppercase font-bold text-muted-foreground"
							>
								{t('auth.username')}
								<span className="text-destructive ms-1">*</span>
							</Label>
							<Input
								id="reg-username"
								className="bg-popover border-none text-[15px] h-10 text-foreground focus-visible:ring-0 focus-visible:ring-offset-0"
								value={username}
								onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
									setUsername(e.target.value)
								}
								autoComplete="username"
								autoCorrect="off"
								autoCapitalize="none"
								autoFocus
								required
							/>
						</div>
						<div className="space-y-2">
							<Label
								htmlFor="reg-password"
								className="text-xs uppercase font-bold text-muted-foreground"
							>
								{t('auth.password')}
								<span className="text-destructive ms-1">*</span>
							</Label>
							<div className="relative">
								<Input
									id="reg-password"
									type={showPassword ? 'text' : 'password'}
									className="bg-popover border-none text-[15px] h-10 text-foreground focus-visible:ring-0 focus-visible:ring-offset-0 pe-10"
									value={password}
									onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
										setPassword(e.target.value)
									}
									autoComplete="new-password"
									required
								/>
								<button
									type="button"
									onClick={() => setShowPassword((prev) => !prev)}
									className="absolute end-0 top-0 h-full px-3 text-muted-foreground hover:text-foreground focus:outline-none flex items-center justify-center transition-colors"
									aria-label={showPassword ? t('auth.hide_password') : t('auth.show_password')}
									tabIndex={-1}
								>
									{showPassword ? (
										<EyeOff className="h-4 w-4" />
									) : (
										<Eye className="h-4 w-4" />
									)}
								</button>
							</div>
						</div>
						{needsInvite && (
							<div className="space-y-2">
								<Label
									htmlFor="reg-invite"
									className="text-xs uppercase font-bold text-muted-foreground"
								>
									{t('auth.invite_code')}
									<span className="text-destructive ms-1">*</span>
								</Label>
								<Input
									id="reg-invite"
									className="bg-popover border-none text-[15px] h-10 text-foreground focus-visible:ring-0 focus-visible:ring-offset-0"
									value={inviteCode}
									onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
										setInviteCode(e.target.value)
									}
									autoComplete="off"
									autoCorrect="off"
									autoCapitalize="none"
									spellCheck={false}
									required
								/>
							</div>
						)}
						{needsCaptcha && <CaptchaField key={captchaReset} onPayload={setCaptchaToken} />}
						{notice && (
							<div className="flex items-start gap-2 text-sm text-foreground">
								<Checkbox
									id="reg-privacy"
									className="mt-0.5"
									checked={noticeAccepted}
									onCheckedChange={(v) => setNoticeAccepted(v === true)}
								/>
								<label htmlFor="reg-privacy" className="leading-snug">
									{t('auth.privacy.accept')}{' '}
									<button
										type="button"
										onClick={() => setNoticeOpen(true)}
										className="text-primary hover:underline font-medium"
									>
										{t('auth.privacy.read')}
									</button>
								</label>
							</div>
						)}
						<Button
							type="submit"
							className="w-full h-11 bg-primary hover:opacity-90 text-primary-foreground font-medium text-base mt-2 transition-colors"
							disabled={loading || (needsCaptcha && !captchaToken) || (Boolean(notice) && !noticeAccepted)}
						>
							{loading ? <span className="spinner" /> : t('auth.continue')}
						</Button>
					</form>
					)}

					<div className="text-sm text-muted-foreground mt-4 text-center">
						<Link
							to="/login"
							className="text-primary hover:underline font-medium"
						>
							{t('auth.have_account')}
						</Link>
					</div>
				</CardContent>

				{isWails() && (
					<CardFooter className="flex flex-col items-start gap-2 pt-2">
						<div className="mt-4 pt-4 border-t border-border/10 w-full flex items-center justify-between text-[11px] text-muted-foreground/60 italic">
							<span>{t('auth.connecting_to', { url: BASE_URL })}</span>
							<Link
								to="/connect"
								className="text-primary hover:underline not-italic font-medium"
							>
								{t('auth.change_server')}
							</Link>
						</div>
					</CardFooter>
				)}
			</Card>

			{notice && (
				<Dialog open={noticeOpen} onOpenChange={setNoticeOpen}>
					<DialogContent className="max-w-2xl">
						<DialogHeader>
							<DialogTitle>{t('auth.privacy.title')}</DialogTitle>
							<DialogDescription>{t('auth.privacy.version', { version: notice.version })}</DialogDescription>
						</DialogHeader>
						<div className="max-h-[60vh] overflow-y-auto text-sm">
							<MarkdownText text={notice.text} mode="document" />
						</div>
					</DialogContent>
				</Dialog>
			)}

			<div className="absolute bottom-8 flex flex-col items-center gap-1 opacity-40 hover:opacity-100 transition-opacity duration-300">
				<p className="text-[10px] font-bold uppercase tracking-[0.2em] text-muted-foreground select-none">
					{t('serverSelect.openSource', { app: APP_NAME })}
				</p>
				<p className="text-[10px] font-medium text-muted-foreground select-none">
					{t('serverSelect.madeBy')} <span className="text-foreground">mjn</span>
				</p>
			</div>
		</div>
	);
}
