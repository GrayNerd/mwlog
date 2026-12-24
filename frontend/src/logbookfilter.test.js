// Unit tests for the Logbook boolean-column header filter.
// Run with: npm test  (node --test src/)
import test from "node:test";
import assert from "node:assert/strict";
import {
  CHECKED_FILTER,
  boolHeaderFilter,
  isBooleanColumn,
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

test("columns that use the boolean filter are recognised", () => {
  assert.equal(isBooleanColumn({ headerFilterFunc: boolHeaderFilter }), true);
  assert.equal(isBooleanColumn({ field: "callSign" }), false);
  assert.equal(isBooleanColumn({ headerFilter: "input" }), false);
  assert.equal(isBooleanColumn(undefined), false);
  // A different filter function is not a tick box.
  assert.equal(isBooleanColumn({ headerFilterFunc: () => true }), false);
});
