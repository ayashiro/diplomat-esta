import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderApp, startApp } from "./app";
import type { Area, Census } from "./census";
import { fetchCensus, isCensus } from "./census";
import { formatShare } from "./charts";

function area(name: string, young: number, old: number): Area {
  return {
    name,
    total: young + old,
    ages: [
      { label: "0～9歳", count: young },
      { label: "10～19歳", count: old },
      { label: "生年月日未登録", count: 0 },
    ],
    genders: [
      { label: "男性", longTerm: young, permanent: 0 },
      { label: "女性", longTerm: 0, permanent: old },
    ],
  };
}

const census: Census = {
  asOf: "2026年現在",
  world: area("世界全体", 3000, 1000),
  regions: [
    { name: "アジア", countries: [area("インド", 1500, 500), area("タイ", 0, 0)] },
    { name: "北米", countries: [area("米国", 1500, 500)] },
  ],
};

let root: HTMLElement;

beforeEach(() => {
  root = document.createElement("div");
});

function countryButton(name: string): HTMLButtonElement {
  const button = [...root.querySelectorAll("button")].find((b) => b.firstChild?.textContent === name);
  if (button === undefined) {
    throw new Error(`No button for ${name}`);
  }
  return button;
}

function cells(table: number): (string | null)[][] {
  const rows = root.querySelectorAll("table")[table]?.querySelectorAll("tbody tr") ?? [];
  return [...rows].map((row) => [...row.children].map((cell) => cell.textContent));
}

function search(query: string): string[] {
  const input = root.querySelector("input");
  if (input === null) {
    throw new Error("No search box");
  }
  input.value = query;
  input.dispatchEvent(new Event("input"));
  return [...root.querySelectorAll("button")]
    .filter((b) => b.closest("[hidden]") === null)
    .map((b) => b.firstChild?.textContent ?? "");
}

describe("renderApp", () => {
  it("shows the world first", () => {
    renderApp(root, census);
    expect(root.querySelector("main h2")?.textContent).toBe("世界全体の在留邦人数");
    expect(root.querySelector(".hero")?.textContent).toBe("4,000 人");
    expect(root.querySelector(".as-of")?.textContent).toContain("2026年現在");
  });

  it("shows age and gender numbers for the selected country", () => {
    renderApp(root, census);
    countryButton("インド").click();
    expect(root.querySelector("main h2")?.textContent).toBe("インドの在留邦人数");
    expect(root.querySelectorAll("[aria-current]")).toHaveLength(1);
    expect(countryButton("インド").getAttribute("aria-current")).toBe("true");
    expect(cells(0)).toEqual([
      ["長期滞在者", "1,500", "0", "1,500"],
      ["永住者", "0", "500", "500"],
      ["合計", "1,500", "500", "2,000"],
      ["割合", "75.0%", "25.0%", "100.0%"],
    ]);
    expect(cells(1)).toEqual([
      ["男性", "", "1,500"],
      ["女性", "", "500"],
    ]);
    expect(cells(2)).toEqual([
      ["0～9歳", "", "1,500"],
      ["10～19歳", "", "500"],
    ]);
  });

  it("shows unregistered birth dates only when there are any", () => {
    const world = { ...census.world, ages: [{ label: "生年月日未登録", count: 2 }] };
    renderApp(root, { ...census, world });
    expect(cells(2)).toEqual([["生年月日未登録", "", "2"]]);
  });

  it("scales bars to the largest value and draws none for zero", () => {
    renderApp(root, census);
    const shares = [...root.querySelectorAll<HTMLElement>(".segment")].map((s) =>
      Number(s.style.getPropertyValue("--share")),
    );
    expect(shares).toEqual([1, 1 / 3, 1, 1 / 3]);
    countryButton("タイ").click();
    expect(root.querySelectorAll(".segment")).toHaveLength(0);
  });

  it("filters countries by name", () => {
    renderApp(root, census);
    expect(search("米")).toEqual(["米国"]);
    expect(search("zzz")).toEqual([]);
    expect(root.querySelector<HTMLElement>(".empty")?.hidden).toBe(false);
    expect(search(" ")).toEqual(["世界全体", "インド", "タイ", "米国"]);
  });
});

describe("country tree", () => {
  const openRegions = (): boolean[] => [...root.querySelectorAll("details")].map((d) => d.open);

  it("groups countries under collapsed regions with totals", () => {
    renderApp(root, census);
    expect([...root.querySelectorAll("summary")].map((s) => [...s.children].map((c) => c.textContent))).toEqual([
      ["アジア", "2,000"],
      ["北米", "2,000"],
    ]);
    expect(openRegions()).toEqual([false, false]);
    expect(countryButton("米国").closest("details")?.querySelector("summary")?.textContent).toContain("北米");
  });

  it("opens regions while searching and restores them afterwards", () => {
    renderApp(root, census);
    const first = root.querySelector("details");
    first?.setAttribute("open", "");
    search("米");
    search("米国");
    expect(openRegions()).toEqual([true, true]);
    search("");
    expect(openRegions()).toEqual([true, false]);
  });
});

describe("startApp", () => {
  it("renders loaded data", async () => {
    await startApp(root, () => Promise.resolve(census));
    expect(root.querySelector("main")).not.toBeNull();
  });

  it("reports a failure", async () => {
    const log = vi.spyOn(console, "error").mockImplementation(() => undefined);
    await startApp(root, () => Promise.reject(new Error("offline")));
    expect(root.querySelector("[role=alert]")?.textContent).toContain("読み込めませんでした");
    expect(log).toHaveBeenCalled();
  });
});

describe("fetchCensus", () => {
  it.each([
    ["valid data", new Response(JSON.stringify(census)), null],
    ["an error status", new Response("", { status: 500 }), "status 500"],
    ["an unexpected body", new Response("{}"), "unexpected format"],
  ])("handles %s", async (_name, response, message) => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));
    if (message === null) {
      await expect(fetchCensus()).resolves.toEqual(census);
    } else {
      await expect(fetchCensus()).rejects.toThrow(message);
    }
    vi.unstubAllGlobals();
  });
});

describe("isCensus", () => {
  it.each([
    null,
    { ...census, world: { ...census.world, ages: [{ label: "0～9歳" }] } },
    { ...census, world: { ...census.world, genders: [{ label: "男性" }] } },
    { ...census, regions: [{ name: 1 }] },
  ])("rejects malformed data %#", (value) => {
    expect(isCensus(value)).toBe(false);
  });
});

it("shows a dash for a share of nothing", () => {
  expect(formatShare(0, 0)).toBe("–");
});
