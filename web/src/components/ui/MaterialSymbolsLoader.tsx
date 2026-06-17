'use client';

import { useEffect } from 'react';

const READY_CLASS = 'material-symbols-ready';

export default function MaterialSymbolsLoader() {
  useEffect(() => {
    if (typeof document === 'undefined') {
      return;
    }

    const root = document.documentElement;

    const markReady = () => {
      root.classList.add(READY_CLASS);
    };

    if (!('fonts' in document)) {
      markReady();
      return;
    }

    if (document.fonts.check('24px "Material Symbols Outlined"')) {
      markReady();
      return;
    }

    let cancelled = false;

    Promise.race([
      document.fonts.load('24px "Material Symbols Outlined"'),
      new Promise(resolve => window.setTimeout(resolve, 2000)),
    ]).then(() => {
      if (!cancelled) {
        markReady();
      }
    });

    return () => {
      cancelled = true;
    };
  }, []);

  return null;
}
