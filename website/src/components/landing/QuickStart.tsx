import { useRef, useState, type KeyboardEvent } from 'react';
import { Check, Copy } from 'lucide-react';
import { REPO_URL } from '@/lib/site';
import { dict, type Lang } from '@/i18n';

interface Tab {
  id: string;
  commands: string[];
}

const TABS: Tab[] = [
  {
    id: 'docker',
    commands: [
      `curl -O ${REPO_URL}/raw/main/examples/docker-compose/production/docker-compose.yml`,
      `curl -o config.toml ${REPO_URL}/raw/main/backend/config.toml.example`,
      'docker compose up -d',
    ],
  },
  {
    id: 'binary',
    commands: [
      'unzip cove-server-linux-amd64.zip',
      `curl -o config.toml ${REPO_URL}/raw/main/backend/config.toml.example`,
      'chmod +x cove-server-linux-amd64 && ./cove-server-linux-amd64',
    ],
  },
  {
    id: 'source',
    commands: [`git clone ${REPO_URL} && cd cove-chat`, 'make build', 'make front/install && make front/build'],
  },
];

/** Install-method tabs (Docker, binary, source) over a dark command block. Arrow keys move between tabs. */
export default function QuickStart({ lang }: { lang: Lang }) {
  const d = dict(lang).quick;
  const [tab, setTab] = useState(0);
  const [copied, setCopied] = useState(false);
  const refs = useRef<(HTMLButtonElement | null)[]>([]);

  const onKey = (e: KeyboardEvent) => {
    const rtl = document.documentElement.dir === 'rtl';
    const step = e.key === 'ArrowRight' ? (rtl ? -1 : 1) : e.key === 'ArrowLeft' ? (rtl ? 1 : -1) : 0;
    let next = -1;
    if (step) next = (tab + step + TABS.length) % TABS.length;
    else if (e.key === 'Home') next = 0;
    else if (e.key === 'End') next = TABS.length - 1;
    if (next < 0) return;
    e.preventDefault();
    setTab(next);
    refs.current[next]?.focus();
  };

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(TABS[tab].commands.join('\n'));
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      /* clipboard can be denied; the commands remain selectable */
    }
  };

  return (
    <div className="qs">
      <div className="qs-bar">
        <div role="tablist" aria-label={d.tabsLabel} className="qs-tabs" onKeyDown={onKey}>
          {TABS.map((t, i) => (
            <button
              key={t.id}
              ref={(el) => {
                refs.current[i] = el;
              }}
              type="button"
              role="tab"
              id={`qs-tab-${t.id}`}
              aria-selected={tab === i}
              aria-controls={`qs-panel-${t.id}`}
              tabIndex={tab === i ? 0 : -1}
              className="qs-tab"
              onClick={() => setTab(i)}
            >
              {d.tabs[i]}
            </button>
          ))}
        </div>
        <button type="button" className="qs-copy" onClick={copy}>
          {copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
          <span aria-live="polite">{copied ? d.copied : d.copy}</span>
        </button>
      </div>
      {/* Every panel sits in the same grid cell so the block is as tall as the longest one and never shifts the page. */}
      <div className="qs-panels">
        {TABS.map((t, i) => (
          <pre key={t.id} role="tabpanel" id={`qs-panel-${t.id}`} aria-labelledby={`qs-tab-${t.id}`} className={tab === i ? 'qs-pane on' : 'qs-pane'} inert={tab !== i} tabIndex={tab === i ? 0 : undefined} dir="ltr">
            {t.commands.map((c) => (
              <span key={c} className="qs-line">
                <span className="qs-prompt" aria-hidden="true">$</span> {c}
              </span>
            ))}
          </pre>
        ))}
      </div>
    </div>
  );
}
