import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Coordinates, SavedLocation } from "#lib/types/location.ts";
import type { Place } from "#lib/types/place.ts";

const services = vi.hoisted(() => ({ nearest: vi.fn() }));
vi.mock("#lib/services/places.ts", () => ({ nearestPlace: services.nearest }));

const daruvar: Place = { name: "Daruvar", county: "Bjelovarsko-bilogorska županija", latitude: 45.59, longitude: 17.23 };
const zagreb: Place = { name: "Zagreb", county: "Grad Zagreb", latitude: 45.81, longitude: 15.98 };
const split: SavedLocation = { kind: "place", name: "Split", county: "Splitsko-dalmatinska županija", latitude: 43.51, longitude: 16.44 };

/** The device's pending position requests, oldest first: resolve one to answer it. */
let fixes: ((at: Coordinates) => void)[];
let permission: PromiseWithResolvers<{ state: PermissionState }>;

function stubBrowser(saved: Record<string, unknown> = {}) {
  const storage = new Map(Object.entries(saved).map(([k, v]) => [k, JSON.stringify(v)]));
  vi.stubGlobal("localStorage", {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => storage.set(key, value),
  });
  vi.stubGlobal("navigator", {
    geolocation: {
      getCurrentPosition: vi.fn((resolve: PositionCallback) => {
        fixes.push((coords) => resolve({ coords } as GeolocationPosition));
      }),
    },
    permissions: { query: () => permission.promise },
  });
}

/** A fresh store per test: it is a module singleton that reads storage on import. */
async function store() {
  vi.resetModules();
  return (await import("#lib/stores/location.svelte.ts")).locationStore;
}

beforeEach(() => {
  fixes = [];
  permission = Promise.withResolvers();
  services.nearest.mockReset();
  services.nearest.mockImplementation(async (at: Coordinates) => (at.latitude > 45.7 ? zagreb : daruvar));
});

afterEach(() => vi.unstubAllGlobals());

describe("locationStore", () => {
  it("names a position after the nearest settlement", async () => {
    stubBrowser();
    const location = await store();

    const located = location.locate();
    fixes[0]({ latitude: 45.5936, longitude: 17.2251 });

    expect(await located).toBe(true);
    expect(location.current).toEqual({ kind: "gps", name: "Daruvar", county: daruvar.county, latitude: 45.59, longitude: 17.23 });
    expect(location.locating).toBe(false);
  });

  // A slow GPS fix that lands after the reader picked a place must not take them back.
  it("keeps a place picked while the device was still locating", async () => {
    stubBrowser();
    const location = await store();

    const located = location.locate();
    location.choose(split);
    fixes[0]({ latitude: 45.5936, longitude: 17.2251 });

    expect(await located).toBe(false);
    expect(location.current?.name).toBe("Split");
    expect(location.locating).toBe(false);
  });

  it("keeps the newest position when an older request lands last", async () => {
    stubBrowser();
    const location = await store();

    const first = location.locate();
    const second = location.locate();
    fixes[1]({ latitude: 45.81, longitude: 15.98 });
    expect(await second).toBe(true);
    expect(location.locating).toBe(false);
    fixes[0]({ latitude: 45.5936, longitude: 17.2251 });

    expect(await first).toBe(false);
    expect(location.current?.name).toBe("Zagreb");
  });

  it("stays locating until the newest request settles", async () => {
    stubBrowser();
    const location = await store();

    const first = location.locate();
    const second = location.locate();
    fixes[0]({ latitude: 45.5936, longitude: 17.2251 });
    await first;

    expect(location.locating).toBe(true);
    fixes[1]({ latitude: 45.81, longitude: 15.98 });
    await second;
    expect(location.locating).toBe(false);
  });

  // The permission check on open is asynchronous too: a pick made meanwhile wins.
  it("doesn't follow the device on open once the reader has picked a place", async () => {
    stubBrowser({ "vrijeme.location": { kind: "gps", name: "Daruvar", county: null, latitude: 45.59, longitude: 17.23 } });
    const location = await store();

    const relocating = location.relocateIfGranted();
    location.choose(split);
    permission.resolve({ state: "granted" });
    await relocating;

    expect(navigator.geolocation.getCurrentPosition).not.toHaveBeenCalled();
    expect(location.current?.name).toBe("Split");
  });
});
