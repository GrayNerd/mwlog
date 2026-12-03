// Theme helpers shared by the main and Settings windows. The chosen theme is
// persisted with the rest of the settings and applied by toggling a class on
// the document root; theme.css holds the three palettes.
import { GetSettings } from "../bindings/mwlog/app.js";

// Persisted theme values. The settings migration converts the old "dark"
// (Blue Mode) and "neutral" (Dark Mode) keys to these names.
export const THEME_LIGHT = "light";
export const THEME_BLUE = "blue";
export const THEME_DARK = "dark";

export const DEFAULT_THEME = THEME_LIGHT;

// Labels shown in Settings > Appearance.
export const THEME_OPTIONS = [
  { value: THEME_LIGHT, label: "Light Mode" },
  { value: THEME_BLUE, label: "Blue Mode" },
  { value: THEME_DARK, label: "Dark Mode" },
];

// applyTheme switches the current window to the given theme without waiting
// for the backend, so the Settings window can preview the choice immediately.
export function applyTheme(theme) {
  const root = document.documentElement;
  const light = theme === THEME_LIGHT;
  const dark = theme === THEME_DARK;
  root.classList.toggle("theme-light", light);
  root.classList.toggle("theme-dark", dark);
  root.style.colorScheme = light ? "light" : "dark";
}

// loadTheme reads the persisted theme and applies it. It is called once by
// each window on startup; a failed read simply leaves the default palette.
export async function loadTheme() {
  try {
    const settings = await GetSettings();
    applyTheme(settings?.theme || DEFAULT_THEME);
  } catch (err) {
    applyTheme(DEFAULT_THEME);
  }
}
