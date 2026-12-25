import { canPlant } from "./model";
import type { Flower, Garden, Point } from "./model";

export type ResidentID = "momo" | "tuan" | "lu";
export interface Story {
  id: string;
  at: string;
  text: string;
  actors: ResidentID[];
  flowerId?: string;
}

export interface Resident extends Point {
  id: ResidentID;
  name: string;
  role: string;
  place: string;
  thought: string;
  memories: Story[];
  bonds: { id: ResidentID; level: number }[];
}

export interface GardenLife {
  tick: number;
  phase: "morning" | "day" | "dusk" | "night";
  nextAt: string;
  residents: Resident[];
  stories: Story[];
}

export interface LifeEvent {
  type: "life";
  gardenId: number;
  revision: number;
  life: GardenLife;
}

export const phases = {
  morning: "清晨",
  day: "白昼",
  dusk: "黄昏",
  night: "夜晚",
};

// Never plant on behalf of a different resident if the area fills up.
export function nearbySpot(
  resident: Resident,
  residents: Resident[],
  flowers: Flower[],
  garden: Garden,
): Point | null {
  let fallback: Point | null = null;
  let bestClearance = 0;
  // Prefer an open diagonal toward the middle, clear of the name label
  // and existing flower heads. A crowded garden can use a tighter spot.
  const direction = resident.x > garden.width / 2 ? -1 : 1;
  for (const radius of [225, 265, 305, 175, 135]) {
    for (let i = 0; i < 16; i++) {
      const angle = ((i - 2) * Math.PI) / 8;
      const point = {
        x: Math.round(resident.x + direction * Math.cos(angle) * radius),
        y: Math.round(resident.y + Math.sin(angle) * radius),
      };
      if (
        residents.some(
          (other) =>
            other.id !== resident.id &&
            Math.hypot(other.x - point.x, other.y - point.y) <= radius + 1,
        )
      )
        continue;
      if (!canPlant(point, flowers, garden)) continue;
      const clearance = flowers.reduce(
        (min, f) => Math.min(min, Math.hypot(f.x - point.x, f.y - point.y)),
        Infinity,
      );
      if (clearance >= 175) return point;
      if (clearance > bestClearance) {
        fallback = point;
        bestClearance = clearance;
      }
    }
  }
  return fallback;
}

// Keep only a bookmark locally. The shared journal, including all return
// stories, is always sourced from the server. Its history has a bounded length.
export function storyIdsSince(stories: Story[], bookmark: string | null): string[] {
  if (!bookmark) return [];
  const position = stories.findIndex((story) => story.id === bookmark);
  return (position < 0 ? stories : stories.slice(0, position)).map((story) => story.id);
}

// Moderation can replace the words in a story or remove it entirely.
// Resolve the bookmark against the latest shared journal on every update.
export function returnStories(stories: Story[], ids: string[]): Story[] {
  return stories.filter((entry) => ids.includes(entry.id));
}
