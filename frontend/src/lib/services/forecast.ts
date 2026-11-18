import { api } from "#lib/api/client.ts";
import type { Forecast } from "#lib/types/forecast.ts";
import type { Coordinates } from "#lib/types/location.ts";

export const fetchForecast = (at: Coordinates, signal?: AbortSignal, fetch?: typeof globalThis.fetch) =>
  api.get<Forecast>("/forecast", { query: { lat: at.latitude, lon: at.longitude }, signal, fetch });
