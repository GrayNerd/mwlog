// Unit tests for the Logbook tick-box header filter.
// Run with: npm test  (node --test src/)
import test from "node:test";
import assert from "node:assert/strict";
import {
  CHECKED_FILTER,
  boolHeaderFilter,
  isBooleanColumn,
  withHeaderFilters,
} from "./logbookfilter.js";

test("an empty filter keeps every row", () => {
  // Tabulator passes "" for a cleared checkbox, and treats that as no filter.
  assert.equal(boolHeaderFilter("", 1), true);
  assert.equal(boolHeaderFilter("", 0), true);
  assert.equal(boolHeaderFilter(undefined, 0), true);
  assert.equal(boolHeaderFilter(null, 1), true);
  assert.equal(boolHeaderFilter("   ", 0), true);
});

test("a ticked header checkbox keeps only ticked rows", () => {
  assert.equal(boolHeaderFilter(CHECKED_FILTER, 1), true);
  assert.equal(boolHeaderFilter(CHECKED_FILTER, 0), false);
  // Values arrive as numbers, but be tolerant of strings from imports.
  assert.equal(boolHeaderFilter(CHECKED_FILTER, "1"), true);
  assert.equal(boolHeaderFilter(CHECKED_FILTER, "0"), false);
  assert.equal(boolHeaderFilter(CHECKED_FILTER, null), false);
  assert.equal(boolHeaderFilter(CHECKED_FILTER, undefined), false);
});

test("any truthy row value counts as ticked", () => {
  for (const value of [1, 2, "1", true]) {
    assert.equal(boolHeaderFilter(CHECKED_FILTER, value), true, `value ${value}`);
  }
  // Non-numeric junk means "not ticked", matching the numeric column.
  for (const value of [0, "0", "", "yes", false, null, undefined, NaN]) {
    assert.equal(boolHeaderFilter(CHECKED_FILTER, value), false, `value ${value}`);
  }
});

test("the legacy typed filters still work", () => {
  assert.equal(boolHeaderFilter("yes", 1), true);
  assert.equal(boolHeaderFilter("yes", 0), false);
  assert.equal(boolHeaderFilter("no", 0), true);
  assert.equal(boolHeaderFilter("no", 1), false);
  assert.equal(boolHeaderFilter("checked", 1), true);
  assert.equal(boolHeaderFilter("CHECKED", 1), true);
  assert.equal(boolHeaderFilter("1", 0), false);
  assert.equal(boolHeaderFilter("0", 1), false);
});

test("legacy filters match whole words only", () => {
  // A substring test used to match "check" inside "unchecked" and keep the
  // unticked rows, which is the opposite of what the filter asked for.
  assert.equal(boolHeaderFilter("check", 0), false);
  assert.equal(boolHeaderFilter("fals", 0), false);
  assert.equal(boolHeaderFilter("uncheck", 0), false);
  // "check" is not one of the aliases, so it matches no row either way now
  // rather than matching both ticked and unticked rows as it used to.
  assert.equal(boolHeaderFilter("check", 1), false);
  // The real aliases still select the right rows.
  assert.equal(boolHeaderFilter("checked", 0), false);
  assert.equal(boolHeaderFilter("unchecked", 0), true);
});

test("only columns marked tickBox are tick boxes", () => {
  assert.equal(isBooleanColumn({ field: "qslSent", tickBox: true }), true);
  assert.equal(isBooleanColumn({ field: "callSign", tickBox: false }), false);
  assert.equal(isBooleanColumn({ field: "callSign" }), false);
  assert.equal(isBooleanColumn({ headerFilter: "input" }), false);
  assert.equal(isBooleanColumn(undefined), false);
  // Loosely truthy values are not the marker; it is our own exact flag.
  assert.equal(isBooleanColumn({ tickBox: "true" }), false);
  assert.equal(isBooleanColumn({ tickBox: 1 }), false);
});

test("wrapping the filter function cannot change how a column is detected", () => {
  // Commit 711740a detected tick boxes by comparing headerFilterFunc to
  // boolHeaderFilter. A component that imported the function into a local
  // wrapper failed that identity check and every tick box silently got a text
  // filter instead of a checkbox. Detection must not depend on the function.
  const wrapper = (filterVal, rowVal) => boolHeaderFilter(filterVal, rowVal);
  assert.equal(
    isBooleanColumn({ field: "qslSent", tickBox: true, headerFilterFunc: wrapper }),
    true
  );
  assert.equal(isBooleanColumn({ field: "qslSent", headerFilterFunc: wrapper }), false);
});

test("tick-box columns get the checkbox filter and text columns get an input", () => {
  const makeCheckbox = () => {};
  const columns = withHeaderFilters(
    [
      { title: "QSL Sent", field: "qslSent", tickBox: true },
      { title: "Callsign", field: "callSign" },
    ],
    makeCheckbox
  );

  assert.equal(columns[0].headerFilter, makeCheckbox);
  // No text input to type into, so Tabulator's live filter must stay off: it
  // reads element.value ("on" for a checkbox) on keyup and would empty the table.
  assert.equal(columns[0].headerFilterLiveFilter, false);
  assert.equal(columns[0].headerFilterPlaceholder, undefined);
  // Our marker is for this module only; Tabulator must never see it.
  assert.equal("tickBox" in columns[0], false);

  assert.equal(columns[1].headerFilter, "input");
  assert.equal(columns[1].headerFilterPlaceholder, "Filter");
  assert.equal("headerFilterLiveFilter" in columns[1], false);
});

test("withHeaderFilters leaves the source columns untouched", () => {
  const source = [{ title: "QSL Sent", field: "qslSent", tickBox: true }];
  withHeaderFilters(source, () => {});
  // The marker is dropped from the copy, not deleted from the caller's catalog.
  assert.equal(source[0].tickBox, true);
  assert.equal(source[0].headerFilter, undefined);
});

test("withHeaderFilters tolerates an empty catalog", () => {
  assert.deepEqual(withHeaderFilters(undefined, () => {}), []);
  assert.deepEqual(withHeaderFilters([], () => {}), []);
});
