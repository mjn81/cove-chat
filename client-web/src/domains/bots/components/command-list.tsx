import { cn } from '@/lib/utils';

interface CommandListProps {
	commands: { name: string; description?: string }[];
	className?: string;
	testId?: string;
}

/**
 * A bot's commands as a list: the name in its own line (always left-to-right, never squeezed) with the description
 * under it. A long description wraps inside the width, breaks a very long word instead of overflowing, and follows
 * the text direction of the app. Used by the bot profile, the install review, and the marketplace and uploaded-bot
 * details.
 */
export function CommandList({ commands, className, testId }: CommandListProps) {
	return (
		<ul className={cn('min-w-0 space-y-2', className)} data-testid={testId}>
			{commands.map((c) => (
				<li key={c.name} className="min-w-0">
					<span dir="ltr" className="block truncate font-mono text-sm text-foreground">
						/{c.name}
					</span>
					{c.description && (
						<span className="block min-w-0 whitespace-normal break-words text-sm leading-snug text-muted-foreground [overflow-wrap:anywhere]">
							{c.description}
						</span>
					)}
				</li>
			))}
		</ul>
	);
}
