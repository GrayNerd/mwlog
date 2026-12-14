import './theme.css'
import './style.css'
// Remove Tabulator CSS import here - we'll use CDN in index.html
import App from './App.svelte'
import SettingsWindow from './components/SettingsDialog.svelte'
import FCCImportWindow from './components/FCCImportDialog.svelte'
import MapWindow from './Map.svelte'
import { loadTheme } from './theme.js'
import { loadPrefs } from './units.js'
import { loadTimeZone } from './timezone.js'
import { loadDateFormat } from './dateformat.js'

// The Go backend opens the settings, map and FCC import dialogs in separate
// windows using the "#settings", "#map" and "#fccimport" URL fragments (see
// App.ShowSettingsDialog / ShowMapWindow / ShowFCCImportDialog in app.go).
// All windows load this same app entry point; the fragment decides which root
// component to mount.
const isSettingsWindow = window.location.hash === '#settings'
const isMapWindow = window.location.hash === '#map'
const isFCCImportWindow = window.location.hash === '#fccimport'

const target = document.getElementById('app')
if (!target) {
  throw new Error('App target element #app not found')
}

const app = new (isSettingsWindow
  ? SettingsWindow
  : isFCCImportWindow
    ? FCCImportWindow
    : isMapWindow
      ? MapWindow
      : App)({
  target,
})

// Apply the saved theme before the window renders its first frame.
loadTheme()
loadPrefs()
loadTimeZone()
loadDateFormat()

export default app