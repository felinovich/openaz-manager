<!-- SPDX-License-Identifier: GPL-3.0-only -->

<script lang="ts">
  import Icon from '#lib/components/Icon.svelte';
  import { appState, dispatch, selectedResource, resourceContext } from '#lib/state/app';
  import { captureResourceLoad, resourceLoadResponseIsCurrent } from '../state/resource-load';
  import { freezeTransfer, transferSelectionIsCurrent } from '#lib/state/files-transfer';
  import type { FileEntry, OpenAzClient } from '#lib/client/types';

  export let client: OpenAzClient;

  let localPath = '';
  let remotePath = '/site/wwwroot';
  let localGeneration = 0;
  let remoteGeneration = 0;

  function toggle(side: 'local' | 'remote', name: string, multiple: boolean): void {
    const current = side === 'local' ? $appState.selectedLocal : $appState.selectedRemote;
    let names = multiple
      ? current.includes(name) ? current.filter((item) => item !== name) : [...current, name]
      : [name];
    if (current.length === 1 && current[0] === name && !multiple) names = [];
    dispatch({ type: 'select-files', side, names });
  }

  async function transfer(direction: 'subida' | 'descarga'): Promise<void> {
    const resource = $selectedResource;
    if (!resource) return;
    const frozenLocalPath = localPath;
    const frozenRemotePath = remotePath;
    const frozenRemoteFiles = $appState.remoteFiles.map((entry) => ({ ...entry }));
    const source = direction === 'subida' ? $appState.localFiles : $appState.remoteFiles;
    const selected = direction === 'subida' ? $appState.selectedLocal : $appState.selectedRemote;
    const files = source.filter((file) => selected.includes(file.name));
    if (!files.length) {
      dispatch({ type: 'set-message', message: `Selecciona al menos un elemento para ${direction}.` });
      return;
    }
    for (const file of files) {
      const frozen = freezeTransfer(
        resource,
        file,
        frozenLocalPath,
        frozenRemotePath,
        frozenRemoteFiles,
        direction
      );
      const id = crypto.randomUUID();
      dispatch({
        type: 'add-transfer',
        transfer: { id, name: file.name, size: file.size ?? 0, direction, state: 'preparando' }
      });
      try {
        const targetPath = direction === 'subida'
          ? `${frozen.remotePath}/${frozen.entry.name}`.replaceAll('//', '/')
          : `${frozen.localPath}/${frozen.entry.name}`.replaceAll('//', '/');
        let versionBase = frozen.versionBase;
        if (direction === 'subida') {
          const colision = frozenRemoteFiles.find((item) =>
            item.name === frozen.entry.name ||
            item.path.replace(/\/+$/, '') === targetPath.replace(/\/+$/, '')
          );
          if (colision) {
            if (!versionBase) {
              throw new Error('Kudu no informó una ETag para validar la sobrescritura. Actualiza el listado.');
            }
            if (!window.confirm(`El archivo remoto «${file.name}» existe. ¿Sobrescribirlo usando la versión ${colision.etag}?`)) {
              dispatch({ type: 'set-transfer', id, state: 'error' });
              continue;
            }
          }
        }
        const productionPhrase = (resource.environment === 'Producción' || resource.environment === 'Sin especificar')
          ? window.prompt(`Confirma la transferencia en Producción. Escribe: TRANSFERIR ${resource.name}`) ?? ''
          : '';
        if (!transferSelectionIsCurrent(frozen, $appState.selectedResourceId)) {
          dispatch({ type: 'set-transfer', id, state: 'error' });
          dispatch({
            type: 'set-message',
            message: `Se canceló ${direction} de ${frozen.entry.name}: cambió el recurso seleccionado antes de iniciar.`
          });
          continue;
        }
        dispatch({ type: 'set-transfer', id, state: 'en curso' });
        const operation = await client.runOperation({
          kind: direction === 'subida' ? 'upload' : 'download',
          context: frozen.context,
          payload: {
            sourcePath: direction === 'subida'
              ? `${frozen.localPath}/${frozen.entry.name}`
              : (frozen.entry.path || `${frozen.remotePath}/${frozen.entry.name}`),
            targetPath,
            versionBase,
            productionPhrase
          }
        });
        dispatch({ type: 'add-operation', operation });
        let estado = operation;
        while (estado.state === 'queued' || estado.state === 'running') {
          await new Promise((resolve) => window.setTimeout(resolve, 400));
          estado = await client.getOperation(estado.id);
          dispatch({
            type: 'set-transfer',
            id,
            progress: estado.progress,
            state: 'en curso'
          });
        }
        dispatch({ type: 'replace-operation', operation: estado });
        dispatch({
          type: 'set-transfer',
          id,
          progress: estado.progress,
          state: estado.state === 'completed' ? 'completado' : 'error'
        });
      } catch (error) {
        dispatch({ type: 'set-transfer', id, state: 'error' });
        dispatch({
          type: 'set-error',
          error: {
            code: direction === 'subida' ? 'SUBIDA_FALLIDA' : 'DESCARGA_FALLIDA',
            message: `No se pudo ${direction === 'subida' ? 'subir' : 'descargar'} ${file.name}.`,
            detail: error instanceof Error ? error.message : String(error)
          }
        });
      }
    }
    dispatch({ type: 'select-panel', tab: 'Transferencias' });
    dispatch({ type: 'set-message', message: `${files.length} transferencia(s) añadida(s) a la cola local.` });
  }

  function fileIcon(file: FileEntry): string {
    if (file.kind === 'folder') return 'folder';
    return 'file';
  }

  async function chooseLocal(): Promise<void> {
    const resource = $selectedResource;
    if (!resource) return;
    const request = captureResourceLoad(resource, ++localGeneration);
    const isCurrent = () =>
      resourceLoadResponseIsCurrent(request, localGeneration, $selectedResource);
    try {
      const selected = await client.selectProjectDirectory();
      if (!selected || !isCurrent()) return;
      localPath = selected;
      const files = await client.listFiles({
        context: request.context, side: 'local', path: selected
      });
      if (!isCurrent()) return;
      dispatch({ type: 'set-files', side: 'local', files });
    } catch (error) {
      if (!isCurrent()) return;
      showFileError('CARPETA_LOCAL', 'No se pudo abrir la carpeta local.', error);
    }
  }

  async function refresh(side: 'local' | 'remote', path: string): Promise<void> {
    const resource = $selectedResource;
    if (!resource) return;
    const generation = side === 'local' ? ++localGeneration : ++remoteGeneration;
    const request = captureResourceLoad(resource, generation);
    const isCurrent = () => resourceLoadResponseIsCurrent(
      request,
      side === 'local' ? localGeneration : remoteGeneration,
      $selectedResource
    );
    try {
      const files = await client.listFiles({ context: request.context, side, path });
      if (!isCurrent()) return;
      dispatch({ type: 'set-files', side, files });
    } catch (error) {
      if (!isCurrent()) return;
      showFileError(
        side === 'remote' ? 'ARCHIVOS_REMOTOS' : 'ARCHIVOS_LOCALES',
        `No se pudo consultar ${side === 'remote' ? 'Kudu' : 'la carpeta local'}.`,
        error
      );
    }
  }

  function showFileError(code: string, message: string, error: unknown): void {
    dispatch({
      type: 'set-error',
      error: { code, message, detail: error instanceof Error ? error.message : String(error) }
    });
  }
</script>

<div class="files-view">
  <div class="files-toolbar">
    <div class="toolbar-main">
      <button class="button primary" type="button" onclick={() => transfer('subida')}><Icon name="arrow-right" size={18} /> Subir</button>
      <button class="button" type="button" onclick={() => transfer('descarga')}><Icon name="download" size={18} /> Descargar</button>
      <button class="button" type="button" onclick={() => { void refresh('local', localPath); void refresh('remote', remotePath); }}><Icon name="sync" size={18} /> Actualizar ambos</button>
    </div>
    <div class="toolbar-main">
      <button class="button" type="button" onclick={chooseLocal}><Icon name="folder" size={18} /> Elegir carpeta local</button>
    </div>
  </div>
  <div class="file-panels">
    {#each [{ side: 'local', title: 'Equipo local', path: localPath, setPath: (value: string) => localPath = value, files: $appState.localFiles, selected: $appState.selectedLocal }, { side: 'remote', title: 'Servidor Azure', path: remotePath, setPath: (value: string) => remotePath = value, files: $appState.remoteFiles, selected: $appState.selectedRemote }] as panel}
      <section class="file-panel">
        <header>
          <h2><Icon name={panel.side === 'local' ? 'server' : 'cloud'} size={23} /> {panel.title}</h2>
          <button class="icon-button" type="button" aria-label={`Actualizar ${panel.title}`} onclick={() => refresh(panel.side as 'local' | 'remote', panel.path)}><Icon name="refresh" size={18} /></button>
        </header>
        <div class="path-row">
          <button class="icon-button" type="button" aria-label="Subir nivel" onclick={() => { const previous = panel.path.split('/').slice(0, -1).join('/') || '/'; panel.setPath(previous); void refresh(panel.side as 'local' | 'remote', previous); }}><Icon name="arrow-up" size={18} /></button>
          <input aria-label={`Ruta de ${panel.title}`} value={panel.path} oninput={(event) => panel.setPath(event.currentTarget.value)} onkeydown={(event) => { if (event.key === 'Enter') void refresh(panel.side as 'local' | 'remote', panel.path); }} />
        </div>
        <div class="file-table" role="grid" aria-label={`Archivos de ${panel.title}`}>
          <div class="file-row file-head" role="row">
            <span role="columnheader">Nombre</span><span role="columnheader">Tamaño</span><span role="columnheader">Modificado</span>
          </div>
          {#each panel.files as file}
            <button
              class="file-row"
              class:selected={panel.selected.includes(file.name)}
              type="button"
              role="row"
              onclick={(event) => toggle(panel.side as 'local' | 'remote', file.name, event.ctrlKey || event.metaKey)}
              ondblclick={() => {
                if (file.kind === 'folder') {
                  const next = `${panel.path}/${file.name}`.replaceAll('//', '/');
                  panel.setPath(next);
                  void refresh(panel.side as 'local' | 'remote', next);
                } else {
                  dispatch({ type: 'set-message', message: `${file.name}: se añadió a la selección; la lectura remota requiere una operación de descarga.` });
                }
              }}
            >
              <span class="file-name" role="gridcell"><Icon name={fileIcon(file)} size={18} />{file.name}</span>
              <span role="gridcell">{file.kind === 'folder' ? '—' : formatSize(file.size ?? 0)}</span>
              <span role="gridcell">{file.modified}</span>
            </button>
          {/each}
        </div>
        <footer>{panel.files.length} elementos{panel.selected.length ? ` · ${panel.selected.length} seleccionados` : ''}</footer>
      </section>
    {/each}
  </div>
  <p class="security-note"><Icon name="shield" size={16} /> Las transferencias y sobrescrituras se delegan a bindings tipados; nunca se ejecuta contenido del archivo.</p>
</div>

<script context="module" lang="ts">
  export function formatSize(bytes: number): string {
    if (bytes === 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    const index = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
    return `${(bytes / 1024 ** index).toFixed(index > 1 ? 1 : 0)} ${units[index]}`;
  }
</script>

<style>
  .files-view {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .files-toolbar {
    min-height: 52px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 7px 10px;
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    background: var(--surface);
  }
  .toolbar-main {
    display: flex;
    gap: 7px;
  }
  .file-panels {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .file-panel {
    min-width: 0;
    overflow: hidden;
    border: 1px solid var(--border-strong);
    border-radius: 10px;
    background: var(--surface);
  }
  .file-panel header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 16px 8px;
  }
  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: 20px;
  }
  .path-row {
    display: flex;
    gap: 8px;
    padding: 0 16px 12px;
  }
  .path-row input {
    min-width: 0;
    flex: 1;
  }
  .file-table {
    border-top: 1px solid var(--border);
  }
  .file-row {
    width: 100%;
    min-height: 34px;
    display: grid;
    grid-template-columns: minmax(150px, 1fr) 90px 120px;
    align-items: center;
    border: 0;
    border-bottom: 1px solid var(--row-border);
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
  }
  button.file-row {
    cursor: pointer;
  }
  .file-row.selected {
    background: var(--selection);
  }
  .file-row > span {
    min-width: 0;
    padding: 7px 12px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .file-head {
    min-height: 34px;
    background: var(--table-head);
    color: var(--muted);
    font-size: 12px;
    font-weight: 750;
  }
  .file-name {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .file-name :global(svg) {
    color: #e5a800;
  }
  footer {
    min-height: 36px;
    display: flex;
    align-items: center;
    padding: 0 12px;
    color: var(--muted);
    font-size: 12px;
  }
  .security-note {
    display: flex;
    align-items: center;
    gap: 7px;
    margin: 0;
    color: var(--muted);
    font-size: 12px;
  }
  @media (max-width: 1180px) {
    .file-row {
      grid-template-columns: minmax(120px, 1fr) 80px;
    }
    .file-row > span:last-child {
      display: none;
    }
  }
  @media (max-width: 760px) {
    .file-panels {
      grid-template-columns: 1fr;
    }
    .files-toolbar {
      align-items: flex-start;
      flex-direction: column;
    }
  }
</style>
