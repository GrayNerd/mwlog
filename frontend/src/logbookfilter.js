// Logbook column-filter helpers. Boolean columns (QSL Sent, Paper QSL, the
// attachment indicators and the report checkboxes) get a single checkbox in
// their header instead of a text field, because the value is only ever ticked
// or not. Keeping the rule here lets it be unit tested without a browser.
//
// Tabulator's headerFilter contract: the function receives the filter value and
// the row value and returns true when the row should stay visible.

// The filter value a ticked header checkbox stores. A cleared checkbox stores
// "" (Tabulator treats that as "no filter"), so every row comes back.
export const CHECKED_FILTER = "checked";

// True when the column is a tick box, and so should use a checkbox header
// filter. Columns mark themselves by reusing this module's boolHeaderFilter.
export function isBooleanColumn(column) {
  return Boolean(column) && column.headerFilterFunc === boolHeaderFilter;
}

export function boolHeaderFilter(filterVal, rowVal) {
  // No filter, or a cleared checkbox: show every row.
  const search = String(filterVal ?? "").trim().toLowerCase();
  if (!search) return true;
  // Cells hold 0 or 1. Treat anything non-numeric (null, undefined, NaN, a
  // stray "yes") as unticked, which is what the numeric column means.
  const checked = Boolean(Number(rowVal));
  // The header checkbox asks for ticked rows only.
  if (search === CHECKED_FILTER) return checked;
  // Free-typed values still work for the legacy text filter ("yes", "no", ...).
  const value = checked ? "checked yes true 1" : "unchecked no false 0";
  return value.includes(search);
}
