import { describe, expect, it } from "vitest";
import { nearbySpot, returnStories, storyIdsSince } from "./life";
import type { GardenLife, LifeEvent, Resident, Story } from "./life";
import { acknowledge, canPlant, plantingRequest, reconcile } from "./model";
import type { Flower, FlowerEvent, Snapshot } from "./model";

const residents: Resident[] = (["momo", "tuan", "lu"] as const).map((id, i) => ({
  id,
  name: ["桃桃", "团子", "小露"][i],
  role: "邻居",
  x: 840 + i * 360,
  y: 670,
  thought: "今天的第一封信给谁？",
  place: "露珠坡",
  bonds: [],
  memories: [],
}));
const entry = (n: number): Story => ({
  id: `1-step-${n}`,
  at: new Date(n * 30000).toISOString(),
  actors: ["lu"],
  text: "小露写了封信。",
});
const life = (tick: number): GardenLife => ({
  tick,
  residents,
  phase: "day",
  nextAt: new Date(30000 * (tick + 1)).toISOString(),
  stories: [entry(tick), entry(tick - 1)],
});
const snapshot: Snapshot = {
  type: "snapshot",
  garden: {
    id: 1,
    width: 2400,
    height: 1600,
    revision: 22,
    paused: false,
    capacity: 800,
    planted: 0,
  },
  flowers: [],
  life: life(6),
};
const timed: LifeEvent = { type: "life", gardenId: 1, revision: 22, life: life(7) };
const flower: Flower = {
  id: "new",
  x: 570,
  y: 480,
  gardenId: 1,
  styleVersion: 1,
  palette: 0,
  seed: 88,
  createdAt: entry(6).at,
};
const planted: FlowerEvent = {
  type: "flower",
  revision: 23,
  flower,
  life: { ...life(6), stories: [{ ...entry(6), id: "notice", flowerId: flower.id }] },
};

describe("shared garden time", () => {
  it("updates the story without changing flower order, count or revision", () => {
    const next = reconcile(snapshot, timed)!;
    expect(next.life).toBe(timed.life);
    expect(next.garden).toBe(snapshot.garden);
    expect(next.flowers).toBe(snapshot.flowers);
    expect(reconcile(next, timed)).toBe(next);
    expect(reconcile(next, snapshot)?.life?.tick).toBe(7);
  });
  it("rejects gaps and garden changes, and ignores old broadcasts", () => {
    expect(reconcile(snapshot, { ...timed, revision: 23 })).toBeNull();
    expect(reconcile(snapshot, { ...timed, gardenId: 2 })).toBeNull();
    expect(reconcile(null, timed)).toBeNull();
    expect(reconcile(snapshot, { ...timed, revision: 21 })).toBe(snapshot);
    expect(reconcile(snapshot, { ...timed, life: life(3) })).toBe(snapshot);
    const newGarden = { ...snapshot, garden: { ...snapshot.garden, id: 2 }, life: life(0) };
    expect(reconcile(snapshot, newGarden)).toBe(newGarden);
  });
  it("shows an immediate same-tick reaction once in either HTTP or WebSocket order", () => {
    const httpFirst = acknowledge(snapshot, planted)!;
    expect(httpFirst.life?.stories[0].flowerId).toBe(flower.id);
    expect(httpFirst.garden.revision).toBe(22);
    const streamFirst = reconcile(snapshot, planted)!;
    expect(streamFirst.life).toBe(planted.life);
    expect(reconcile(httpFirst, planted)).toEqual(acknowledge(streamFirst, planted));
    const later = reconcile(streamFirst, { ...timed, revision: 23 })!;
    expect(acknowledge(later, planted)?.life).toBe(timed.life);
  });
  it("keeps pending future or duplicate responses from replacing the journal", () => {
    expect(acknowledge(snapshot, { ...planted, revision: 24 })?.life).toBe(snapshot.life);
    expect(acknowledge(snapshot, { ...planted, duplicate: true, life: undefined })).toBe(snapshot);
  });
});

describe("returning to the garden", () => {
  const stories = [entry(7), entry(6), entry(5)];
  it("does not invent stories on a first visit or an immediate refresh", () => {
    expect(storyIdsSince(stories, null)).toEqual([]);
    expect(storyIdsSince(stories, stories[0].id)).toEqual([]);
  });
  it("shows only newer entries including after a long absence", () => {
    expect(storyIdsSince(stories, stories[2].id)).toEqual(["1-step-7", "1-step-6"]);
    expect(storyIdsSince(stories, entry(1).id)).toEqual(stories.map((item) => item.id));
  });
  it("drops hidden stories and uses current text when a moderator revises the journal", () => {
    const ids = storyIdsSince(stories, stories[2].id);
    const updated = { ...stories[1], text: "小露换了一张信纸。" };
    expect(returnStories([entry(8), updated, stories[2]], ids)).toEqual([updated]);
    expect(returnStories([entry(9), entry(8)], ids)).toEqual([]);
  });
});

describe("planting beside a resident", () => {
  it("sends a recipient only for gifts, retaining it when verification moves the spot", () => {
    const spot = { x: 580, y: 600 };
    expect(plantingRequest(spot, 1, 2)).not.toHaveProperty("recipient");
    const gift = plantingRequest(spot, 1, 2, "lu");
    const moved = { ...gift, x: 880, y: 730 };
    expect(JSON.parse(JSON.stringify(moved))).toMatchObject({
      recipient: "lu",
      requestId: gift.requestId,
      gardenId: 1,
      palette: 2,
    });
  });
  it("prefers an open sightline over a legal but overlapping flower head", () => {
    const target = residents[1];
    const first = nearbySpot(target, residents, [], snapshot.garden)!;
    const neighbor = { ...flower, x: first.x + 79, y: first.y };
    expect(canPlant(first, [neighbor], snapshot.garden)).toBe(true);
    const point = nearbySpot(target, residents, [neighbor], snapshot.garden)!;
    expect(Math.hypot(point.x - neighbor.x, point.y - neighbor.y)).toBeGreaterThanOrEqual(175);
  });
  it("respects the same distances as the garden while keeping the addressee closest", () => {
    for (const target of residents) {
      const first = nearbySpot(target, residents, [], snapshot.garden)!;
      const flowers = [{ ...flower, ...first }];
      const second = nearbySpot(target, residents, flowers, snapshot.garden)!;
      expect(canPlant(second, flowers, snapshot.garden)).toBe(true);
      const byDistance = (r: Resident) => Math.hypot(second.x - r.x, second.y - r.y);
      expect([...residents].sort((a, b) => byDistance(a) - byDistance(b))[0]).toBe(target);
    }
  });
  it("does not silently plant somewhere else when the neighborhood is full", () => {
    const target = residents[0];
    const full: Flower[] = [];
    for (let x = -350; x <= 350; x += 70)
      for (let y = -350; y <= 350; y += 70)
        full.push({ ...flower, x: x + target.x, y: y + target.y });
    expect(nearbySpot(target, residents, full, snapshot.garden)).toBeNull();
  });
});
