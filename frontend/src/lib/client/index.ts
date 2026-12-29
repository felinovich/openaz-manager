// SPDX-License-Identifier: GPL-3.0-only

import type { OpenAzClient } from './types';
import { WailsClient } from './wails';

class UnavailableClient implements OpenAzClient {
  readonly mode = 'wails' as const;

  async detectEnvironment() {
    return {
      mode: this.mode,
      state: 'degraded' as const,
      message: 'La interfaz se abrió fuera del entorno de escritorio. Ejecuta OpenAz Manager mediante Wails; no se usarán datos ficticios.'
    };
  }

  private unavailable(): never {
    throw new Error('Los servicios locales de Go no están disponibles fuera del ejecutable de OpenAz Manager.');
  }

  async login(): ReturnType<OpenAzClient['login']> { return this.unavailable(); }
  async logout(): ReturnType<OpenAzClient['logout']> { return this.unavailable(); }
  async listAzureOptions(): ReturnType<OpenAzClient['listAzureOptions']> { return this.unavailable(); }
  async selectSubscription(): ReturnType<OpenAzClient['selectSubscription']> { return this.unavailable(); }
  async runQuery(): ReturnType<OpenAzClient['runQuery']> { return this.unavailable(); }
  async listResources(): ReturnType<OpenAzClient['listResources']> { return this.unavailable(); }
  async listFiles(): ReturnType<OpenAzClient['listFiles']> { return this.unavailable(); }
  async runOperation(): ReturnType<OpenAzClient['runOperation']> { return this.unavailable(); }
  async reviewPublication(): ReturnType<OpenAzClient['reviewPublication']> { return this.unavailable(); }
  async startPublication(): ReturnType<OpenAzClient['startPublication']> { return this.unavailable(); }
  async getOperation(): ReturnType<OpenAzClient['getOperation']> { return this.unavailable(); }
  async cancelOperation(): ReturnType<OpenAzClient['cancelOperation']> { return this.unavailable(); }
  async listOperations(): ReturnType<OpenAzClient['listOperations']> { return this.unavailable(); }
  async listCapabilities(): ReturnType<OpenAzClient['listCapabilities']> { return this.unavailable(); }
  async openExternalURL(): ReturnType<OpenAzClient['openExternalURL']> { return this.unavailable(); }
  async listLogs(): ReturnType<OpenAzClient['listLogs']> { return this.unavailable(); }
  async getMetrics(): ReturnType<OpenAzClient['getMetrics']> { return this.unavailable(); }
  async getCosts(): ReturnType<OpenAzClient['getCosts']> { return this.unavailable(); }
  async listAppSettings(): ReturnType<OpenAzClient['listAppSettings']> { return this.unavailable(); }
  async updateAppSettings(): ReturnType<OpenAzClient['updateAppSettings']> { return this.unavailable(); }
  async selectProjectDirectory(): ReturnType<OpenAzClient['selectProjectDirectory']> { return this.unavailable(); }
  async getPreference(): ReturnType<OpenAzClient['getPreference']> { return this.unavailable(); }
  async setPreference(): ReturnType<OpenAzClient['setPreference']> { return this.unavailable(); }
  async savePublicationProfile(): ReturnType<OpenAzClient['savePublicationProfile']> { return this.unavailable(); }
  async listPublicationProfiles(): ReturnType<OpenAzClient['listPublicationProfiles']> { return this.unavailable(); }
  async deletePublicationProfile(): ReturnType<OpenAzClient['deletePublicationProfile']> { return this.unavailable(); }
  async listFavorites(): ReturnType<OpenAzClient['listFavorites']> { return this.unavailable(); }
  async listRecent(): ReturnType<OpenAzClient['listRecent']> { return this.unavailable(); }
  async toggleFavorite(): ReturnType<OpenAzClient['toggleFavorite']> { return this.unavailable(); }
  async registerRecent(): ReturnType<OpenAzClient['registerRecent']> { return this.unavailable(); }
}

export function createClient(): OpenAzClient {
  const binding = window.go?.main?.App;
  return binding ? new WailsClient(binding) : new UnavailableClient();
}

export * from './types';
