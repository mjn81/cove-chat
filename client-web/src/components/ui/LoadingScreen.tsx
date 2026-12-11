import React, { useState, useEffect } from 'react';
import { useAppStore } from '@/store/app.slice';
import { useAuthStore } from '@/store/auth.slice';
import GooLoaderDark from './GooLoaderDark';
import GooLoaderLight from './GooLoaderLight';
import { IconLogin, IconRefresh, IconRotateCcw } from '@cove-suite/icons';
import { APP_NAME } from '@/lib/brand';
import { useTranslation } from 'react-i18next';

interface LoadingScreenProps {
  message?: string;
  subtext?: string;
}

export const LoadingScreen: React.FC<LoadingScreenProps> = ({
  message,
  subtext,
}) => {
  const { t } = useTranslation();
  const title = message ?? t('common.connecting_to_app', { app: APP_NAME });
  const detail = subtext ?? t('common.establishing_session');
  const theme = useAppStore((s) => s.theme);
  const [showTroubleshoot, setShowTroubleshoot] = useState(false);
  const [isRetrying, setIsRetrying] = useState(false);

  useEffect(() => {
    const timer = setTimeout(() => {
      setShowTroubleshoot(true);
    }, 4000);

    return () => clearTimeout(timer);
  }, []);

  const handleRetry = async () => {
    setIsRetrying(true);
    try {
      await useAuthStore.getState().initAuth();
    } finally {
      setIsRetrying(false);
    }
  };

  const handleGoToLogin = () => {
    useAuthStore.setState({ isAuthLoading: false, user: null });
  };

  return (
    <div className="fixed inset-0 z-50 flex flex-col items-center justify-center bg-background select-none">
      <div className="mb-6">
        {theme === 'light' ? <GooLoaderLight /> : <GooLoaderDark />}
      </div>

      <div className="flex flex-col items-center text-center space-y-1.5 px-4">
        <span className="text-base font-semibold text-foreground">{title}</span>
        {detail && (
          <p className="text-xs text-muted-foreground">{detail}</p>
        )}
      </div>

      {showTroubleshoot && (
        <div className="mt-8 flex flex-col items-center gap-2 animate-in fade-in slide-in-from-bottom-2 duration-300">
          <p className="text-xs text-muted-foreground mb-1">
            {t('common.slow_loading')}
          </p>
          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={isRetrying}
              onClick={handleRetry}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md bg-secondary hover:bg-accent text-foreground transition-colors cursor-pointer border border-border"
            >
              <IconRefresh size={12} className={isRetrying ? 'animate-spin' : ''} />
              {t('chat.retry')}
            </button>
            <button
              type="button"
              onClick={handleGoToLogin}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md bg-primary text-primary-foreground hover:bg-primary/90 transition-colors cursor-pointer"
            >
              <IconLogin size={12} />
              {t('common.go_to_login')}
            </button>
            <button
              type="button"
              onClick={() => window.location.reload()}
              className="inline-flex items-center gap-1.5 px-2.5 py-1.5 text-xs font-medium rounded-md text-muted-foreground hover:text-foreground hover:bg-accent/50 transition-colors cursor-pointer"
              title={t('common.reload_page')}
            >
              <IconRotateCcw size={12} />
            </button>
          </div>
        </div>
      )}
    </div>
  );
};

export default LoadingScreen;

