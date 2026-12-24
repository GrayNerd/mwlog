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
// filter. A column marks itself with `tickBox: true`, which is our own marker
// and not a Tabulator option, so the column builder must delete it before the
// definition reaches Tabulator.
//
// Detecting the column by comparing headerFilterFunc to boolHeaderFilter looked
// safe but was not: a component that imported the function into a local wrapper
// failed the identity check and silently got a text filter for every tick box
// (commit 711740a). It also made headerFilterFunc do two jobs at once. Keep the
// marker explicit.
export function isBooleanColumn(column) {
  return Boolean(column) && column.tickBox === true;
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
  // Match whole words: a substring test let "check" match "unchecked" and keep
  // unticked rows, which is the opposite of what was asked for.
  const value = checked ? "checked yes true 1" : "unchecked no false 0";
  return value.split(" ").includes(search);
}

// Give every column its header filter: a checkbox for the tick-box columns and
// a text input for the rest. Kept here rather than in the component so the
// wiring itself can be unit tested, which is what the 711740a regression lacked.
// The tickBox marker is consumed here and must not reach Tabulator.
export function withHeaderFilters(columns, booleanElement) {
  return (columns || []).map((column) => {
    const isBoolean = isBooleanColumn(column);
    const { tickBox, ...definition } = column || {};
    return {
      ...definition,
      headerFilter: isBoolean ? booleanElement : "input",
      ...(isBoolean
        ? // A checkbox has no text to type into: Tabulator's live filter reads
          // element.value (always "on" for a checkbox) on every keyup and would
          // empty the table. The element builder in Logbook.svelte also stops
          // the click from reaching Tabulator's column-move and sort handlers.
          { headerFilterLiveFilter: false }
        : { headerFilterPlaceholder: "Filter" }),
    };
  });
}
