// Theme helpers shared by the main and Settings windows. The chosen theme is
// persisted with the rest of the settings and applied by toggling the
// "theme-light" class on the document root; theme.css holds both palettes.
import { GetSettings } from "../bindings/mwlog/app.js";

export const THEME_DARK = "dark";
export const THEME_LIGHT = "light";

// applyTheme switches the current window to the given theme without waiting
// for the backend, so the Settings window can preview the choice immediately.
export function applyTheme(theme) {
  const light = theme === THEME_LIGHT;
  const root = document.documentElement;
  root.classList.toggle("theme-light", light);
  root.style.colorScheme = light ? "light" : "dark";
}

// loadTheme reads the persisted theme and applies it. It is called once by
// each window on startup; a failed read simply leaves the dark default.
export async function loadTheme() {
  try {
    const settings = await GetSettings();
    applyTheme(settings?.theme || THEME_DARK);
  } catch (err) {
    applyTheme(THEME_DARK);
  }
}
