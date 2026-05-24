import { getPublicMapTilerApiKey } from "@/lib/geocoding/config";

const MAPTILER_GEOCODING_BASE = "https://api.maptiler.com/geocoding";
const FETCH_TIMEOUT_MS = 12_000;

export type MapTilerFetchOptions = {
  apiKey?: string;
  signal?: AbortSignal;
};

export type MapTilerFetchResult =
  | { ok: true; data: MapTilerSearchResponse }
  | { ok: false; status: number; message: string };

export type MapTilerContextItem = {
  id?: string;
  text?: string;
};

export type MapTilerFeature = {
  id?: string;
  text?: string;
  place_name?: string;
  place_type?: string[];
  context?: MapTilerContextItem[];
  center?: [number, number];
  geometry?: { coordinates?: [number, number] };
};

export type MapTilerSearchResponse = {
  type?: string;
  features?: MapTilerFeature[];
};

export function buildMapTilerGeocodingUrl(
  pathSegment: string,
  apiKey: string,
  params: Record<string, string | number | undefined> = {}
): string {
  const url = new URL(`${MAPTILER_GEOCODING_BASE}/${pathSegment}`);
  url.searchParams.set("key", apiKey);
  for (const [name, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") {
      url.searchParams.set(name, String(value));
    }
  }
  return url.toString();
}

export async function fetchMapTiler(
  pathSegment: string,
  params: Record<string, string | number | undefined> = {},
  options: MapTilerFetchOptions = {}
): Promise<MapTilerFetchResult> {
  const apiKey = options.apiKey ?? getPublicMapTilerApiKey();
  if (!apiKey) {
    return {
      ok: false,
      status: 503,
      message: "MapTiler API key is not configured",
    };
  }

  const url = buildMapTilerGeocodingUrl(pathSegment, apiKey, params);

  const timeoutController = new AbortController();
  const timeoutId = setTimeout(() => timeoutController.abort(), FETCH_TIMEOUT_MS);
  const signal = options.signal ?? timeoutController.signal;

  try {
    const res = await fetch(url, {
      headers: { Accept: "application/json" },
      cache: "no-store",
      signal,
    });

    const text = await res.text();
    let data: unknown;
    try {
      data = text ? JSON.parse(text) : null;
    } catch {
      return {
        ok: false,
        status: 502,
        message: "Invalid response from geocoding service",
      };
    }

    if (!res.ok) {
      if (res.status === 403) {
        return {
          ok: false,
          status: 403,
          message: "Invalid or restricted MapTiler API key",
        };
      }
      if (res.status === 429) {
        return {
          ok: false,
          status: 429,
          message: "Too many geocoding requests — wait a few seconds",
        };
      }
      return {
        ok: false,
        status: res.status >= 500 ? 502 : res.status,
        message: "Geocoding service unavailable",
      };
    }

    if (!data || typeof data !== "object") {
      return {
        ok: false,
        status: 502,
        message: "Invalid response from geocoding service",
      };
    }

    return { ok: true, data: data as MapTilerSearchResponse };
  } catch (err) {
    if (options.signal?.aborted) {
      throw err;
    }
    const isAbort = err instanceof Error && err.name === "AbortError";
    return {
      ok: false,
      status: 504,
      message: isAbort
        ? "Geocoding service timed out"
        : "Could not connect to geocoding service",
    };
  } finally {
    clearTimeout(timeoutId);
  }
}
