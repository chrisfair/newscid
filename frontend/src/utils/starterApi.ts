import { getWailsApp } from './wailsApp'

export interface DroppedFileResultView {
  action: string
  path: string
  databaseName?: string
  gamesImported: number
  totalGames: number
  wiredAsReference?: boolean
  summary: string
}

export interface PlayerImportQuickRequest {
  playerName?: string
  chessComUsername?: string
  lichessUsername?: string
  targetMode: 'active' | 'dedicated' | 'blended'
  dedicatedPath?: string
  maxGames: number
  ratedOnly?: boolean
  autoDeduplicate?: boolean
  createProfile?: boolean
}

export interface PlayerImportQuickResult {
  profileId?: string
  profileName: string
  totalDownloaded: number
  lichessGames: number
  chessComGames: number
  imported: number
  duplicatesSkipped: number
  targetDbPath?: string
  durationMs?: number
  errors?: string[]
}

export interface MegaSourceView {
  id: string
  name: string
  provider: string
  category: string
  format: string
  url: string
  sizeEstimate: string
  gamesEstimate: string
  description: string
  supportsLimit: boolean
  year?: number
  isLatest?: boolean
}

export interface MegaImportProgressView {
  phase: string
  sourceName: string
  bytesDownloaded: number
  totalBytes: number
  gamesScanned: number
  gamesImported: number
  percent: number
  message: string
}

export interface MegaImportResultView {
  sourceId: string
  sourceName: string
  url: string
  gamesScanned: number
  gamesImported: number
  bytesDownloaded: number
  databasePath?: string
  durationMs: number
  cancelled?: boolean
  autoWiredAsReference?: boolean
}

export async function handleDroppedFile(filePath: string): Promise<DroppedFileResultView> {
  const app = getWailsApp()
  if (!app || typeof app.HandleDroppedFile !== 'function') {
    throw new Error('File drop handling requires the desktop app backend')
  }
  return await app.HandleDroppedFile(filePath)
}

export async function importLocalFileWithDialog(): Promise<DroppedFileResultView | null> {
  const app = getWailsApp()
  if (!app || typeof app.ImportLocalFileWithDialog !== 'function') {
    throw new Error('Native file picker requires the desktop app backend')
  }
  return await app.ImportLocalFileWithDialog()
}

export async function importPlayerGamesQuick(
  opts: PlayerImportQuickRequest
): Promise<PlayerImportQuickResult> {
  const app = getWailsApp()
  if (!app || typeof app.ImportPlayerGames !== 'function') {
    throw new Error('Player import backend is unavailable')
  }
  return await app.ImportPlayerGames(opts)
}

export async function syncUserHomeGamesQuick(maxGames = 250): Promise<PlayerImportQuickResult> {
  const app = getWailsApp()
  if (!app || typeof app.SyncUserHomeGames !== 'function') {
    throw new Error('Home database sync backend is unavailable')
  }
  return await app.SyncUserHomeGames(maxGames)
}

export async function getMegaCatalog(): Promise<MegaSourceView[]> {
  const app = getWailsApp()
  if (!app || typeof app.GetMegaDatabaseCatalog !== 'function') {
    return []
  }
  const list = await app.GetMegaDatabaseCatalog()
  return Array.isArray(list) ? list : []
}

export async function importMegaDatabaseQuick(opts: {
  sourceId: string
  customUrl?: string
  maxGames: number
  minElo: number
  createNewDatabase: string
  setAsReference: boolean
}): Promise<MegaImportResultView> {
  const app = getWailsApp()
  if (!app || typeof app.ImportMegaDatabase !== 'function') {
    throw new Error('Mega database import backend is unavailable')
  }
  return await app.ImportMegaDatabase(opts)
}

export async function cancelActiveOperationSafe(): Promise<void> {
  const app = getWailsApp()
  if (app && typeof app.CancelActiveOperation === 'function') {
    await app.CancelActiveOperation()
  }
}

export interface SavedPersonalDBInfo {
  basePath: string
  name: string
  numGames: number
  description?: string
}

export async function saveGamePGNToPersonalDB(pgnText: string): Promise<SavedPersonalDBInfo> {
  const app = getWailsApp()
  if (!app || typeof app.SaveGamePGNToPersonalDB !== 'function') {
    throw new Error('Personal database save backend is unavailable')
  }
  return await app.SaveGamePGNToPersonalDB(pgnText)
}

export interface StarterBootstrapStatusView {
  classicDbPath: string
  classicDbName: string
  classicGamesCount: number
  classicDbCreated: boolean
  autoOpenedClassic: boolean
  autoWiredReference: boolean
  engineDetected: boolean
  engineName?: string
  engineCmd?: string
  usingBuiltInCoach: boolean
  summary: string
}

export async function ensureStarterWorkspaceReady(): Promise<StarterBootstrapStatusView | null> {
  const app = getWailsApp()
  if (!app || typeof app.EnsureStarterWorkspaceReady !== 'function') {
    return null
  }
  return await app.EnsureStarterWorkspaceReady()
}
