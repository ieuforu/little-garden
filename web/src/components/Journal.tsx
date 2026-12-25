import { useEffect, useRef, useState } from "react";
import type { GardenLife, Resident, ResidentID, Story } from "../garden/life";
import { phases, returnStories, storyIdsSince } from "../garden/life";
import { palettes } from "../garden/model";
import { Heart, Portrait } from "./Residents";

// No identity or visitor history: one public story ID, evicted as soon as
// another garden or a newer visible entry replaces it.
export function useReturnStories(
  garden: number | undefined,
  life: GardenLife | undefined,
  connected: boolean,
) {
  const [missedIds, setMissedIds] = useState<string[]>([]);
  const missed = returnStories(life?.stories ?? [], missedIds);
  const away = useRef(true);
  const saved = useRef<string | null>(null);
  useEffect(() => {
    const key = "little-garden.latest";
    const prefix = garden + "/";
    setMissedIds([]);
    away.current = true;
    try {
      const value = localStorage.getItem(key);
      saved.current = value?.startsWith(prefix) ? value.slice(prefix.length) : null;
    } catch {
      saved.current = null;
    }
  }, [garden]);
  useEffect(() => {
    function sync() {
      if (!connected || !life || document.hidden) {
        away.current = true;
        return;
      }
      const latest = life.stories[0]?.id;
      if (!latest) return;
      if (away.current) {
        const entries = storyIdsSince(life.stories, saved.current);
        if (entries.length) setMissedIds(entries);
        away.current = false;
      }
      if (saved.current === latest) return;
      saved.current = latest;
      try {
        localStorage.setItem("little-garden.latest", garden + "/" + latest);
      } catch {
        // A tab can still catch up after being hidden when storage is disabled.
      }
    }
    sync();
    document.addEventListener("visibilitychange", sync);
    return () => document.removeEventListener("visibilitychange", sync);
  }, [garden, life, connected]);
  return { missed, dismiss: () => setMissedIds([]) };
}

function Book() {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.6"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M12 6C8 4 6 4 2 5V19Q7 17 12 20Q17 17 22 19V5Q17 3 12 6V20M16 4V11L18 9L19 10V4" />
    </svg>
  );
}

function NextPage({ at }: { at: string }) {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  const seconds = Math.ceil((Date.parse(at) - now) / 1000);
  // The server determines when stories change. A skewed client clock must
  // not leave a fake countdown or trigger any local simulation.
  if (!(seconds > 0 && seconds <= 30)) return null;
  return (
    <span className="next-page" aria-hidden="true">
      <span>下一页 · {seconds} 秒</span>
      <span className="page-progress" style={{ width: `${100 - (seconds / 30) * 100}%` }} />
    </span>
  );
}

export function JournalStrip({
  life,
  missed,
  open,
  connected,
}: {
  life: GardenLife;
  missed: Story[];
  open: () => void;
  connected: boolean;
}) {
  const latest = life.stories[0];
  return (
    <button className="journal-strip" aria-haspopup="dialog" onClick={open}>
      <span className="journal-title">
        <Book />
        花园手记
      </span>
      <span className="news" aria-live="polite" aria-atomic="true">
        {missed.length > 0 && (
          <strong>{latest?.id === missed[0].id ? "你不在时" : "有未读故事"}</strong>
        )}
        <span className="headline" key={latest?.id}>
          {latest?.text ?? "第一页，等一朵小花。"}
        </span>
      </span>
      <span className="journal-open">
        {connected && <NextPage at={life.nextAt} />}
        <span className="journal-more">
          {!connected ? "等待重连" : missed.length ? "回看故事" : "全部故事"}
        </span>
        <svg
          viewBox="0 0 16 16"
          width="15"
          height="15"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.4"
          aria-hidden="true"
        >
          <path d="m6 3 5 5-5 5" />
        </svg>
      </span>
    </button>
  );
}

type Locate = (flowerId: string) => void;
function Timeline({
  entries,
  avatars = false,
  locate,
}: {
  entries: Story[];
  avatars?: boolean;
  locate?: Locate;
}) {
  return (
    <ol className="timeline">
      {entries.map((story) => {
        const date = new Date(story.at);
        return (
          <li key={story.id}>
            {avatars && story.actors[0] && <Portrait id={story.actors[0]} />}
            <span>{story.text}</span>
            <div className="journal-when">
              <time dateTime={story.at} title={date.toLocaleString("zh-CN")}>
                {date.toLocaleTimeString("zh-CN", {
                  hour: "2-digit",
                  minute: "2-digit",
                  hour12: false,
                })}
              </time>
              {locate && story.flowerId && (
                <button
                  className="find-bloom"
                  onClick={() => locate(story.flowerId!)}
                  aria-label="在花田里找到这朵花"
                >
                  <svg
                    width="13"
                    height="13"
                    viewBox="0 0 20 20"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.7"
                    aria-hidden="true"
                  >
                    <path d="M10 18S3 11 3 8a7 7 0 0 1 14 0c0 3-7 10-7 10Z" />
                    <circle cx="10" cy="8" r="2.4" />
                  </svg>
                  找花
                </button>
              )}
            </div>
          </li>
        );
      })}
    </ol>
  );
}

export function Journal({
  life,
  inspect,
  missed,
  connected,
  locate,
}: {
  life: GardenLife;
  inspect: (id: ResidentID) => void;
  locate?: Locate;
  missed: Story[];
  connected: boolean;
}) {
  const rest = life.stories.filter((story) => !missed.some((s) => s.id === story.id));
  return (
    <>
      <p>
        {connected
          ? `现在是${phases[life.phase]}。花园的一天只有 12 分钟，哪怕没人来，小居民也照常过日子。`
          : "暂时离线，重连后会带回新的故事。"}
      </p>
      <div className="journal-guests">
        {life.residents.map((r) => (
          <button key={r.id} onClick={() => inspect(r.id)}>
            <Portrait id={r.id} />
            <span>{r.name}</span>
          </button>
        ))}
      </div>
      {missed.length > 0 && (
        <>
          <h3>你不在时</h3>
          <Timeline locate={locate} entries={missed} avatars />
        </>
      )}
      {rest.length > 0 && (
        <>
          <h3>{missed.length ? "其他片段" : "最近的故事"}</h3>
          <Timeline locate={locate} entries={rest} avatars />
        </>
      )}
    </>
  );
}

export function Profile({
  resident: r,
  life,
  palette,
  inspect,
  plant,
  journal,
  locked,
  locate,
}: {
  resident: Resident;
  life: GardenLife;
  palette: number;
  inspect: (id: ResidentID) => void;
  locate?: Locate;
  plant: () => void;
  journal: () => void;
  locked: string;
}) {
  return (
    <>
      <div className="identity">
        <Portrait id={r.id} />
        <div>
          <span>
            {r.role}　·　{r.place}
          </span>
          <blockquote>“{r.thought}”</blockquote>
        </div>
      </div>
      <button className="plant-button gift" onClick={plant} disabled={!!locked}>
        <span style={{ background: palettes[palette].color }} />
        {locked || `给${r.name}种一朵${palettes[palette].name}花`}
      </button>
      <h3>最近常在一起</h3>
      <div className="friends">
        {r.bonds.map((bond) => {
          const friend = life.residents.find((other) => other.id === bond.id);
          return (
            friend && (
              <button
                key={bond.id}
                onClick={() => inspect(friend.id)}
                aria-label={`看看${friend.name}，亲密度 ${bond.level} / 5`}
              >
                <Portrait id={friend.id} />
                <span>
                  {friend.name}
                  <span className="affinity" aria-hidden="true">
                    {Array.from({ length: 5 }, (_, i) => (
                      <span key={i} className={i < bond.level ? "full" : ""}>
                        <Heart />
                      </span>
                    ))}
                  </span>
                </span>
              </button>
            )
          );
        })}
      </div>
      <h3>记在心里的事</h3>
      <Timeline locate={locate} entries={r.memories} />
      <button className="back-journal" onClick={journal}>
        <Book />
        翻开花园手记
      </button>
    </>
  );
}
