// SPDX-License-Identifier: GPL-3.0-only

import type { Theme } from './app';

const key = 'openaz-manager:preferences:v1';

export interface StoredPreferences {
  theme: Theme;
  compactMode: boolean;
  notificationsEnabled: boolean;
}

export function loadPreferences(): StoredPreferences | null {
  try {
    const raw = localStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<StoredPreferences>;
    if (!['system', 'light', 'dark'].includes(parsed.theme ?? '')) return null;
    return {
      theme: parsed.theme as Theme,
      compactMode: Boolean(parsed.compactMode),
      notificationsEnabled: parsed.notificationsEnabled !== false
    };
  } catch {
    return null;
  }
}

export function savePreferences(preferences: StoredPreferences): void {
  localStorage.setItem(key, JSON.stringify(preferences));
}
