import './style.css'
// Remove Tabulator CSS import here - we'll use CDN in index.html
import App from './App.svelte'
import SettingsWindow from './components/SettingsDialog.svelte'

// The Go backend opens the settings in a separate window using the
// "#settings" URL fragment (see App.ShowSettingsDialog in app.go).
// Both windows load this same app entry point: the fragment decides
// which root component to mount.
const isSettingsWindow = window.location.hash === '#settings'

const app = new (isSettingsWindow ? SettingsWindow : App)({
  target: document.getElementById('app'),
})

export default app