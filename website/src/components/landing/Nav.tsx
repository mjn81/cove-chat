import { useEffect, useRef, useState, type KeyboardEvent as ReactKeyboardEvent, type MouseEvent as ReactMouseEvent, type ReactNode } from 'react';
import { AnimatePresence, motion, useReducedMotion, type Variants } from 'motion/react';
import { ArrowUpRight, Check, Languages } from 'lucide-react';
import ThemeToggle from '../ThemeToggle';
import { GithubIcon } from './primitives';
import { APP_NAME, REPO_URL } from '@/lib/site';
import { LANGS, LANG_META, dict, localUrl, switchLangPath, type Lang } from '@/i18n';

export interface NavLink {
  label: string;
  href: string;
}

/** The Cove mark: shape and white waves are fixed, the bubble takes the palette's primary colour. */
export function CoveMark({ size = 36 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true" focusable="false">
      <path d="M22 6H42C54 6 60 12 60 22V32C60 43 54 49 42 49H30L16 59V48.5C9 46 4 40 4 32V22C4 12 10 6 22 6z" fill="var(--primary)" />
      <g fill="none" stroke="#FFFFFF" strokeWidth="4" strokeLinecap="round">
        <path d="M16 23q4-5 8 0t8 0t8 0t8 0" />
        <path d="M21 33q2.75-4 5.5 0t5.5 0t5.5 0t5.5 0" />
      </g>
    </svg>
  );
}

/** Popover that closes on outside click or Escape. */
function usePopover() {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);
  return { open, setOpen, ref };
}

function Pop({ children }: { children: ReactNode }) {
  return (
    <motion.div className="pop" initial={{ opacity: 0, y: -6, scale: 0.97 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, y: -6, scale: 0.97 }} transition={{ duration: 0.16 }}>
      {children}
    </motion.div>
  );
}

/** Language picker. Links to the same page in the other language (computed on the client). */
function LangSelect({ lang, label }: { lang: Lang; label: string }) {
  const { open, setOpen, ref } = usePopover();
  const [path, setPath] = useState('');
  useEffect(() => setPath(window.location.pathname), []);
  return (
    <div className="lang-wrap" ref={ref}>
      <button type="button" className="icon-btn lang-btn" aria-label={`${LANG_META[lang].short} ${label}`} aria-expanded={open} onClick={() => setOpen(!open)}>
        <Languages aria-hidden="true" />
        {LANG_META[lang].short}
      </button>
      <AnimatePresence>
        {open && (
          <Pop>
            {LANGS.map((l) => (
              <a key={l} href={path ? switchLangPath(path, l) : localUrl(l, '/')} hrefLang={l} lang={l} className={l === lang ? 'cur' : undefined} aria-current={l === lang ? 'true' : undefined}>
                {LANG_META[l].label}
                {l === lang && <Check aria-hidden="true" />}
              </a>
            ))}
          </Pop>
        )}
      </AnimatePresence>
    </div>
  );
}

/** Two-line hamburger that morphs into a cross. */
function MenuIcon({ open }: { open: boolean }) {
  const t = { duration: 0.35, ease: [0.22, 1, 0.36, 1] as const };
  return (
    <span className="menu-ico" aria-hidden="true">
      <motion.span initial={false} animate={open ? { y: 0, rotate: 45 } : { y: -3, rotate: 0 }} transition={t} />
      <motion.span initial={false} animate={open ? { y: 0, rotate: -45 } : { y: 3, rotate: 0 }} transition={t} />
    </span>
  );
}

const listVariants: Variants = {
  open: { transition: { staggerChildren: 0.06, delayChildren: 0.15 } },
  closed: { transition: { staggerChildren: 0.03, staggerDirection: -1 } },
};
const itemVariants: Variants = {
  closed: { opacity: 0, y: 24 },
  open: { opacity: 1, y: 0, transition: { duration: 0.5, ease: [0.22, 1, 0.36, 1] } },
};

/**
 * Full-screen mobile menu. It opens as a circle growing out of the menu button, then the links rise in one by one;
 * closing reverses it. Reduced-motion users get a plain fade.
 */
function MobileMenu({ open, links, lang, origin, onClose }: { open: boolean; links: NavLink[]; lang: Lang; origin: { x: number; y: number }; onClose: () => void }) {
  const d = dict(lang);
  const reduce = useReducedMotion();
  const sheet = useRef<HTMLDivElement>(null);
  const closeBtn = useRef<HTMLButtonElement>(null);

  // Move focus into the dialog when it opens (the toggle gets it back on close, see Nav).
  useEffect(() => {
    if (open) closeBtn.current?.focus();
  }, [open]);

  // Keep Tab inside the dialog; a tap on the empty backdrop closes it.
  const onKeyDown = (e: ReactKeyboardEvent<HTMLDivElement>) => {
    if (e.key !== 'Tab' || !sheet.current) return;
    const items = Array.from(sheet.current.querySelectorAll<HTMLElement>('a[href], button'));
    if (!items.length) return;
    const first = items[0];
    const last = items[items.length - 1];
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  };
  const onBackdrop = (e: ReactMouseEvent<HTMLDivElement>) => {
    if (!(e.target as HTMLElement).closest('a, button')) onClose();
  };
  const radius = typeof window === 'undefined' ? 0 : Math.hypot(Math.max(origin.x, window.innerWidth - origin.x), Math.max(origin.y, window.innerHeight - origin.y)) + 24;
  const clip = (r: number) => `circle(${r}px at ${origin.x}px ${origin.y}px)`;
  const reveal = reduce
    ? { initial: { opacity: 0 }, animate: { opacity: 1 }, exit: { opacity: 0 } }
    : { initial: { clipPath: clip(0) }, animate: { clipPath: clip(radius) }, exit: { clipPath: clip(0), transition: { duration: 0.38, ease: [0.64, 0, 0.78, 0] as const } } };

  return (
    <AnimatePresence>
      {open && (
        <motion.div ref={sheet} id="mobile-menu" className="mnav" role="dialog" aria-modal="true" aria-label={d.nav.menu} data-lenis-prevent onKeyDown={onKeyDown} onClick={onBackdrop} {...reveal} transition={{ duration: reduce ? 0.2 : 0.6, ease: [0.22, 1, 0.36, 1] }}>
          <button ref={closeBtn} type="button" className="icon-btn mnav-close" aria-label={d.nav.close} onClick={onClose}>
            <MenuIcon open />
          </button>
          <motion.div className="mnav-body" variants={listVariants} initial="closed" animate="open" exit="closed">
            <nav className="mnav-links" aria-label={d.nav.menu}>
              {links.map((l) => (
                <motion.a key={l.href} href={l.href} className="mnav-link" variants={itemVariants} onClick={onClose}>
                  <span className="mnav-label">{l.label}</span>
                </motion.a>
              ))}
            </nav>
            <motion.div className="mnav-foot" variants={itemVariants}>
              <a className="btn primary" href={localUrl(lang, '/download/')} onClick={onClose}>
                {d.nav.download}
              </a>
              <a className="btn ghost" href={REPO_URL} target="_blank" rel="noopener noreferrer">
                <GithubIcon /> {d.nav.github} <ArrowUpRight aria-hidden="true" className="rtl-flip" />
              </a>
            </motion.div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}

/** Site header: brand, section links, GitHub, language picker, theme switch and the Download button; a full-screen menu on small screens. */
export default function Nav({ links, stars, lang }: { links: NavLink[]; stars: number | null; lang: Lang }) {
  const d = dict(lang);
  const [menuOpen, setMenuOpen] = useState(false);
  const [origin, setOrigin] = useState({ x: 0, y: 0 });
  const menuBtn = useRef<HTMLButtonElement>(null);

  // The menu grows out of its button, so remember where the button is each time it opens.
  const closeMenu = () => {
    setMenuOpen(false);
    menuBtn.current?.focus();
  };
  const toggleMenu = () => {
    const r = menuBtn.current?.getBoundingClientRect();
    if (r) setOrigin({ x: r.left + r.width / 2, y: r.top + r.height / 2 });
    setMenuOpen((v) => !v);
  };

  // While open: lock page scroll, close on Escape, and close when the viewport grows past the mobile breakpoint.
  useEffect(() => {
    if (!menuOpen) return;
    const html = document.documentElement;
    const prev = html.style.overflow;
    html.style.overflow = 'hidden';
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && closeMenu();
    const mq = window.matchMedia('(min-width: 861px)');
    const onMq = () => mq.matches && setMenuOpen(false);
    document.addEventListener('keydown', onKey);
    mq.addEventListener('change', onMq);
    return () => {
      html.style.overflow = prev;
      document.removeEventListener('keydown', onKey);
      mq.removeEventListener('change', onMq);
    };
  }, [menuOpen]);

  return (
    <>
      <header className={`hdr ${menuOpen ? 'menu-open' : ''}`}>
        <a className="brand" href={localUrl(lang, '/')}>
          <CoveMark />
          <span>{APP_NAME}</span>
          <span className="beta-chip">{d.beta.chip}</span>
        </a>
        <nav className="hdr-links" aria-label={d.nav.menu}>
          {links.map((l) => (
            <a key={l.href} href={l.href}>
              {l.label}
            </a>
          ))}
        </nav>
        <div className="hdr-right">
          <a className="hdr-gh" href={REPO_URL} target="_blank" rel="noopener noreferrer" aria-label={stars !== null && stars > 0 ? `GitHub ${stars.toLocaleString(LANG_META[lang].numberLocale)}` : 'GitHub'}>
            <GithubIcon />
            <span className="hdr-gh-label">GitHub</span>
            {stars !== null && stars > 0 && <span className="hdr-stars">{stars.toLocaleString(LANG_META[lang].numberLocale)}</span>}
          </a>
          <LangSelect lang={lang} label={d.nav.language} />
          <ThemeToggle lightLabel={d.nav.toLight} darkLabel={d.nav.toDark} />
          <a className="btn dark hdr-dl" href={localUrl(lang, '/download/')}>
            {d.nav.download}
          </a>
          <button ref={menuBtn} type="button" className="icon-btn menu-btn" aria-label={d.nav.menu} aria-expanded={menuOpen} aria-controls="mobile-menu" onClick={toggleMenu}>
            <MenuIcon open={menuOpen} />
          </button>
        </div>
      </header>
      <MobileMenu open={menuOpen} links={links} lang={lang} origin={origin} onClose={closeMenu} />
    </>
  );
}
