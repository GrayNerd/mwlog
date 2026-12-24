import { mount } from 'svelte'
import './theme.css'
import './style.css'
// Remove Tabulator CSS import here - we'll use CDN in index.html
import App from './App.svelte'
import SettingsWindow from './components/SettingsDialog.svelte'
import AudioPlayerWindow from './components/AudioPlayerDialog.svelte'
import FCCImportWindow from './components/FCCImportDialog.svelte'
import LoggingImportWindow from './components/LoggingImportMapping.svelte'
import ExportWindow from './components/ExportDialog.svelte'
import ReportsWindow from './components/ReportsDialog.svelte'
import LogbookWindow from './components/Logbook.svelte'
import AboutWindow from './components/AboutDialog.svelte'
import MapWindow from './Map.svelte'
import { loadTheme } from './theme.js'
import { loadPrefs } from './units.js'
import { loadTimeZone } from './timezone.js'
import { loadDateFormat } from './dateformat.js'
import { loadLoggingListMode } from './logginglist.js'
import { loadReferenceListMode } from './referencelist.js'
import { loadLogbookMode } from './logbook.js'

// The Go backend opens the settings, map and import dialogs in separate
// windows using URL fragments (see app.go). All windows load this same app
// entry point; the fragment decides which root component to mount.
const isSettingsWindow = window.location.hash === '#settings'
const isMapWindow = window.location.hash === '#map'
const isFCCImportWindow = window.location.hash === '#fccimport'
const isLoggingImportWindow = window.location.hash === '#loggingimport'
const isExportWindow = window.location.hash === '#export'
const isReportsWindow = window.location.hash === '#reports'
const isLogbookWindow = window.location.hash === '#logbook'
const isAudioPlayerWindow = window.location.hash === '#audioplayer'
const isAboutWindow = window.location.hash === '#about'

const target = document.getElementById('app')
if (!target) {
  throw new Error('App target element #app not found')
}

const Root = isSettingsWindow
  ? SettingsWindow
  : isFCCImportWindow
    ? FCCImportWindow
    : isLoggingImportWindow
      ? LoggingImportWindow
      : isExportWindow
        ? ExportWindow
        : isReportsWindow
          ? ReportsWindow
          : isLogbookWindow
            ? LogbookWindow
            : isMapWindow
              ? MapWindow
              : isAudioPlayerWindow
                ? AudioPlayerWindow
                : isAboutWindow
                  ? AboutWindow
                  : App

const app = mount(Root, { target })

// Apply the saved theme before the window renders its first frame.
loadTheme()
loadPrefs()
loadTimeZone()
loadDateFormat()
loadLoggingListMode()
loadReferenceListMode()
loadLogbookMode()

export default app