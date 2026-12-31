import type { Area } from "./census";
import { createElement } from "./dom";

interface Segment {
  label: string;
  count: number;
  series: "series-1" | "series-2";
}

const LONG_TERM_LABEL = "長期滞在者";
const PERMANENT_LABEL = "永住者";
const UNKNOWN_AGE_LABEL = "生年月日未登録";

const countFormat = new Intl.NumberFormat("ja-JP");
const shareFormat = new Intl.NumberFormat("ja-JP", { style: "percent", minimumFractionDigits: 1 });

export function formatCount(count: number): string {
  return countFormat.format(count);
}

export function formatShare(count: number, total: number): string {
  return total === 0 ? "–" : shareFormat.format(count / total);
}

function createBar(segments: Segment[], max: number): HTMLElement {
  const bar = createElement("div", "bar");
  for (const { label, count, series } of segments) {
    if (count === 0) {
      continue;
    }
    const segment = createElement("div", `segment ${series}`);
    segment.title = `${label} ${formatCount(count)}人`;
    // The width depends on data, so it is passed to the stylesheet as a variable.
    segment.style.setProperty("--share", String(count / max));
    bar.append(segment);
  }
  return bar;
}

function createHeading(text: string, scope: "col" | "row"): HTMLElement {
  const heading = createElement("th", "", text);
  heading.scope = scope;
  return heading;
}

function createNumbers(values: string[]): HTMLElement[] {
  return values.map((value) => createElement("td", "number", value));
}

/** Creates bars with the exact number beside each one. */
function createBarTable(caption: string, rows: { label: string; segments: Segment[] }[]): HTMLElement {
  const totalOf = (segments: Segment[]): number => segments.reduce((sum, { count }) => sum + count, 0);
  const max = Math.max(...rows.map(({ segments }) => totalOf(segments)));
  return createElement(
    "table",
    "bars",
    createElement("caption", "visually-hidden", caption),
    createElement(
      "tbody",
      "",
      ...rows.map(({ label, segments }) =>
        createElement(
          "tr",
          "",
          createHeading(label, "row"),
          createElement("td", "bar-cell", createBar(segments, max)),
          ...createNumbers([formatCount(totalOf(segments))]),
        ),
      ),
    ),
  );
}

export function createAgeChart(area: Area): HTMLElement {
  const rows = area.ages
    .filter(({ label, count }) => label !== UNKNOWN_AGE_LABEL || count > 0)
    .map(({ label, count }) => ({
      label,
      segments: [{ label, count, series: "series-1" as const }],
    }));
  return createBarTable(`${area.name}：年齢別人数`, rows);
}

function createLegend(): HTMLElement {
  return createElement(
    "div",
    "legend",
    createElement("span", "legend-item", createElement("span", "swatch series-1"), LONG_TERM_LABEL),
    createElement("span", "legend-item", createElement("span", "swatch series-2"), PERMANENT_LABEL),
  );
}

export function createGenderChart(area: Area): HTMLElement {
  const rows = area.genders.map(({ label, longTerm, permanent }) => ({
    label,
    segments: [
      { label: LONG_TERM_LABEL, count: longTerm, series: "series-1" as const },
      { label: PERMANENT_LABEL, count: permanent, series: "series-2" as const },
    ],
  }));
  return createElement("div", "gender-chart", createLegend(), createBarTable(`${area.name}：男女別人数`, rows));
}

export function createResidencyTable(area: Area): HTMLElement {
  const totals = area.genders.map(({ longTerm, permanent }) => longTerm + permanent);
  const createRow = (label: string, counts: number[]): HTMLElement => {
    const sum = counts.reduce((left, right) => left + right, 0);
    return createElement("tr", "", createHeading(label, "row"), ...createNumbers([...counts, sum].map(formatCount)));
  };
  const totalRow = createRow("合計", totals);
  totalRow.className = "total";
  return createElement(
    "table",
    "residency",
    createElement("caption", "visually-hidden", `${area.name}：滞在区分・男女別人数`),
    createElement(
      "thead",
      "",
      createElement(
        "tr",
        "",
        ...["区分", ...area.genders.map(({ label }) => label), "計"].map((text) => createHeading(text, "col")),
      ),
    ),
    createElement(
      "tbody",
      "",
      createRow(LONG_TERM_LABEL, area.genders.map(({ longTerm }) => longTerm)),
      createRow(PERMANENT_LABEL, area.genders.map(({ permanent }) => permanent)),
      totalRow,
      createElement(
        "tr",
        "",
        createHeading("割合", "row"),
        ...createNumbers([...totals, area.total].map((count) => formatShare(count, area.total))),
      ),
    ),
  );
}
