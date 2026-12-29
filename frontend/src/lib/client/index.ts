// SPDX-License-Identifier: GPL-3.0-only

import { DemoClient } from './demo';
import type { OpenAzClient } from './types';
import { WailsClient } from './wails';

export function createClient(): OpenAzClient {
  const binding = window.go?.main?.App;
  return binding ? new WailsClient(binding) : new DemoClient();
}

export * from './types';
