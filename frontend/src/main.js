import './style.css'
// Remove Tabulator CSS import here - we'll use CDN in index.html
import App from './App.svelte'

const app = new App({
  target: document.getElementById('app'),
})

export default app