import { api } from "#lib/api/client.ts";
import type { Coordinates } from "#lib/types/location.ts";
import type { Warning } from "#lib/types/warning.ts";

export const fetchWarnings = (at: Coordinates, signal?: AbortSignal, fetch?: typeof globalThis.fetch) =>
  api.get<Warning[]>("/warnings", { query: { lat: at.latitude, lon: at.longitude }, signal, fetch });
