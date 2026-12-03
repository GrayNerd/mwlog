import './theme.css'
import './style.css'
// Remove Tabulator CSS import here - we'll use CDN in index.html
import App from './App.svelte'
import SettingsWindow from './components/SettingsDialog.svelte'
import { loadTheme } from './theme.js'
import { loadPrefs } from './units.js'
import { loadTimeZone } from './timezone.js'
import { loadDateFormat } from './dateformat.js'

// The Go backend opens the settings in a separate window using the
// "#settings" URL fragment (see App.ShowSettingsDialog in app.go).
// Both windows load this same app entry point: the fragment decides
// which root component to mount.
const isSettingsWindow = window.location.hash === '#settings'

const target = document.getElementById('app')
if (!target) {
  throw new Error('App target element #app not found')
}

const app = new (isSettingsWindow ? SettingsWindow : App)({
  target,
})

// Apply the saved theme before the window renders its first frame.
loadTheme()
loadPrefs()
loadTimeZone()
loadDateFormat()

export default app