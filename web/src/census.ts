export interface AgeCount {
  label: string;
  count: number;
}

export interface GenderCount {
  label: string;
  longTerm: number;
  permanent: number;
}

export interface Area {
  name: string;
  total: number;
  ages: AgeCount[];
  genders: GenderCount[];
}

export interface Region {
  name: string;
  countries: Area[];
}

export interface Census {
  asOf: string;
  world: Area;
  regions: Region[];
}

const REQUEST_TIMEOUT_MS = 10_000;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isListOf<T>(value: unknown, isItem: (item: unknown) => item is T): value is T[] {
  return Array.isArray(value) && value.every(isItem);
}

function isAgeCount(value: unknown): value is AgeCount {
  return isRecord(value) && typeof value.label === "string" && typeof value.count === "number";
}

function isGenderCount(value: unknown): value is GenderCount {
  return (
    isRecord(value) &&
    typeof value.label === "string" &&
    typeof value.longTerm === "number" &&
    typeof value.permanent === "number"
  );
}

function isArea(value: unknown): value is Area {
  return (
    isRecord(value) &&
    typeof value.name === "string" &&
    typeof value.total === "number" &&
    isListOf(value.ages, isAgeCount) &&
    isListOf(value.genders, isGenderCount)
  );
}

function isRegion(value: unknown): value is Region {
  return isRecord(value) && typeof value.name === "string" && isListOf(value.countries, isArea);
}

export function isCensus(value: unknown): value is Census {
  return (
    isRecord(value) &&
    typeof value.asOf === "string" &&
    isArea(value.world) &&
    isListOf(value.regions, isRegion)
  );
}

export async function fetchCensus(): Promise<Census> {
  const response = await fetch("/api/census", { signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS) });
  if (!response.ok) {
    throw new Error(`Census request failed with status ${response.status}`);
  }
  const body: unknown = await response.json();
  if (!isCensus(body)) {
    throw new Error("Census response has an unexpected format");
  }
  return body;
}
