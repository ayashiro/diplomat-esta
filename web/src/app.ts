import type { Area, Census } from "./census";
import { createAgeChart, createGenderChart, createResidencyTable, formatCount } from "./charts";
import { createElement } from "./dom";

function createSection(title: string, ...content: HTMLElement[]): HTMLElement {
  return createElement("section", "", createElement("h3", "", title), ...content);
}

function createDetail(area: Area, asOf: string): HTMLElement[] {
  return [
    createElement("h2", "", `${area.name}の在留邦人数`),
    createElement("p", "as-of", asOf),
    createElement("p", "hero", createElement("strong", "", formatCount(area.total)), " 人"),
    createSection("滞在区分・男女別（人）", createResidencyTable(area), createGenderChart(area)),
    createSection("年齢別（人）", createAgeChart(area)),
    createElement(
      "p",
      "source",
      "出典：外務省「海外在留邦人数調査統計」をもとに作成。3か月未満の短期滞在者は含まない。計・割合は算出値。年齢と性別を組み合わせた人数は公表されていない。",
    ),
  ];
}

export function renderApp(root: HTMLElement, census: Census): void {
  const detail = createElement("main", "detail");
  const list = createElement("div", "country-list");
  const empty = createElement("p", "empty", "該当する国・地域がありません");
  empty.hidden = true;
  const buttons: HTMLButtonElement[] = [];

  const addButton = (area: Area): HTMLButtonElement => {
    const button = createElement(
      "button",
      "country",
      createElement("span", "", area.name),
      createElement("span", "number", formatCount(area.total)),
    );
    button.type = "button";
    button.addEventListener("click", () => {
      for (const other of buttons) {
        other.removeAttribute("aria-current");
      }
      button.setAttribute("aria-current", "true");
      detail.replaceChildren(...createDetail(area, census.asOf));
    });
    buttons.push(button);
    return button;
  };

  const worldButton = addButton(census.world);
  list.append(worldButton);
  const groups = census.regions.map((region) => {
    const items = region.countries.map((area) => ({ name: area.name, button: addButton(area) }));
    const total = region.countries.reduce((sum, area) => sum + area.total, 0);
    const branch = createElement(
      "details",
      "",
      createElement(
        "summary",
        "region",
        createElement("span", "", region.name),
        createElement("span", "number", formatCount(total)),
      ),
      createElement("div", "branch", ...items.map((item) => item.button)),
    );
    list.append(branch);
    return { branch, items, openBeforeSearch: false };
  });
  list.append(empty);

  const search = createElement("input", "search");
  search.type = "search";
  search.placeholder = "国・地域名で検索";
  search.setAttribute("aria-label", "国・地域名で検索");
  let searching = false;
  search.addEventListener("input", () => {
    const query = search.value.trim();
    const wasSearching = searching;
    searching = query !== "";
    let matches = 0;
    for (const group of groups) {
      const { branch, items } = group;
      if (!wasSearching) {
        group.openBeforeSearch = branch.open;
      }
      branch.open = searching || group.openBeforeSearch;
      let branchMatches = 0;
      for (const { name, button } of items) {
        button.hidden = !name.includes(query);
        branchMatches += button.hidden ? 0 : 1;
      }
      branch.hidden = branchMatches === 0;
      matches += branchMatches;
    }
    worldButton.hidden = searching;
    empty.hidden = matches > 0;
  });

  const picker = createElement("nav", "picker", search, list);
  picker.setAttribute("aria-label", "国・地域");
  root.replaceChildren(
    createElement("header", "", createElement("h1", "", "海外在留邦人数")),
    createElement("div", "layout", picker, detail),
  );
  worldButton.click();
}

export async function startApp(root: HTMLElement, load: () => Promise<Census>): Promise<void> {
  root.replaceChildren(createElement("p", "status", "読み込み中…"));
  try {
    renderApp(root, await load());
  } catch (error: unknown) {
    console.error("Failed to start the app", error);
    const message = createElement("p", "status", "データを読み込めませんでした。ページを再読み込みしてください。");
    message.setAttribute("role", "alert");
    root.replaceChildren(message);
  }
}
