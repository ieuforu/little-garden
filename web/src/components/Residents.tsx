import { memo } from "react";
import type { CSSProperties } from "react";
import type { GardenLife, ResidentID } from "../garden/life";

function Eyes({ gap = 15 }: { gap?: number }) {
  return (
    <g stroke="none">
      {[-1, 1].map((side) => (
        <g key={side} transform={`scale(${side} 1)`}>
          <ellipse cx={gap + 8} cy="7" rx="7" ry="4.6" fill="#ef8e7b" opacity=".62" />
          <g className="blink">
            <ellipse cx={gap} cy="0" rx="3.15" ry="4.3" fill="#4f4038" />
            <circle cx={gap - 1} cy="-1.5" r="1" fill="white" />
          </g>
        </g>
      ))}
    </g>
  );
}

function Momo() {
  return (
    <g stroke="#925d51" fill="#f9c4b6">
      <circle cx="89" cy="97" r="11" fill="#ffefe2" />
      <path d="M41 99C23 125 58 126 58 107M64 107C65 126 96 122 80 98" />
      <path d="M45 65Q28 89 35 108Q57 117 85 108Q89 95 75 64" fill="#af7370" />
      <path d="M36 105Q58 110 84 105M54 78L49 110M69 77L73 110" stroke="#f5b5a0" strokeWidth="2" />
      <g className="tilt">
        <g className="ear">
          <path d="M31 46C12 11 30-17 47 24L51 40" />
          <path d="M37 38C23 7 35 2 44 36" fill="#e88d87" stroke="none" />
        </g>
        <path d="M65 38C68-9 101-3 88 38L84 46" />
        <path d="M72 36C77 5 91 4 80 39" fill="#e88d87" stroke="none" />
        <path d="M32 37C7 52 16 82 59 82C108 82 115 45 81 34Q60 27 43 34" />
        <path
          d="M24 66C36 77 45 77 61 77Q86 77 95 65C89 85 33 87 24 66"
          fill="#e7a89e"
          stroke="none"
        />
        <ellipse cx="59" cy="62" rx="17" ry="12" fill="#fff0dc" stroke="none" />
        <g transform="translate(59 55)">
          <Eyes gap={16} />
          <path d="M-6 8Q-3 13 0 7Q3 13 6 8" fill="none" strokeWidth="1.8" />
          <path d="M-3 5Q0 3 3 5L0 8Z" fill="#955946" strokeWidth="1.2" />
        </g>
        <g transform="translate(86 37)">
          <path d="M0 0Q6-17 18-12Q15-2 0 0" fill="#8eae75" stroke="#677951" />
          <path
            d="M-3-4C-11-10 2-16 4-6C14-9 15 3 7 3C6 12-2 10-4 5C-15 8-14-5-3-4Z"
            fill="#fff4d3"
            strokeWidth="1.5"
          />
          <circle r="3.5" fill="#ebb658" stroke="none" />
        </g>
      </g>
      <g transform="rotate(10 60 95)">
        <rect x="42" y="82" width="37" height="25" rx="2" fill="#fff6dc" />
        <path d="M60 103V92M59 100L53 96M61 99L66 95" stroke="#91a173" strokeWidth="2" />
        <path
          d="M60 92C47 97 52 86 57 89C55 83 66 83 63 89C70 86 69 97 60 92"
          fill="#cf7458"
          stroke="none"
        />
      </g>
      <path d="M35 84C23 89 35 108 46 95C51 88 41 82 35 84M81 88C67 89 72 105 83 102C96 97 90 88 81 88" />
      <path d="M84 101L98 69" stroke="#a66d38" strokeWidth="4" />
      <path d="M94 75Q92 70 102 62Q105 76 94 75" fill="#c76e63" strokeWidth="1.4" />
    </g>
  );
}

function Tuan() {
  return (
    <g stroke="#825936" fill="#f3cf90">
      <path d="M39 97C18 119 47 129 57 111M65 110C71 128 99 119 81 98" />
      <path d="M39 69C6 113 37 115 63 115C99 115 106 104 77 69" />
      <path d="M45 74L38 110Q62 118 86 109L75 74" fill="#96a37b" />
      <g className="tilt">
        <circle cx="29" cy="37" r="15" />
        <circle cx="91" cy="37" r="15" />
        <g fill="#ce925f" stroke="none">
          <circle cx="29" cy="37" r="8.5" />
          <circle cx="91" cy="37" r="8.5" />
        </g>
        <path d="M18 58C18 18 95 9 103 58C109 100 10 97 18 58Z" />
        <path d="M22 68Q61 95 99 68C88 93 33 94 22 68" stroke="none" fill="#e9b977" />
        <ellipse cx="61" cy="66" rx="16" ry="12" fill="#fff1cd" stroke="none" />
        <g transform="translate(61 57)">
          <Eyes gap={17} />
          <ellipse cy="6" rx="5.3" ry="3.8" fill="#624332" stroke="none" />
          <path d="M0 8V11M-5 12Q0 16 5 12" fill="none" strokeWidth="1.8" />
        </g>
        <g transform="rotate(-10 58 28)" fill="#fff8e8">
          <path d="M40 27C22 20 36 3 47 12C49 0 70-1 71 11C87 6 93 26 77 27V33Q56 29 40 34Z" />
          <path
            d="M41 28Q59 24 77 27M50 23L49 19M67 23L68 19"
            fill="none"
            stroke="#c7ab87"
            strokeWidth="1.7"
          />
        </g>
      </g>
      <g transform="rotate(-8 59 96)">
        <path d="M36 101C37 80 78 75 86 98C88 112 38 117 36 101Z" fill="#d79049" />
        <path d="M46 91L53 97M57 87L64 94M69 88L75 94" stroke="#ffdd9b" strokeWidth="4" />
      </g>
      <path d="M35 88C20 83 20 105 36 105C49 105 48 94 35 88M86 87C98 80 103 102 87 103C73 104 74 94 86 87" />
    </g>
  );
}

function Lu() {
  return (
    <g stroke="#4c6872" fill="#90bdcd">
      <path d="M45 111L43 118H37M71 110L72 118H77" stroke="#b47a48" strokeWidth="3.4" fill="none" />
      <path d="M79 89Q109 71 113 80Q115 86 103 92Q121 103 84 103Z" fill="#719eb2" />
      <path d="M38 63C7 91 30 113 59 113C94 113 109 88 76 61" />
      <path d="M29 93Q54 56 81 101C75 117 36 114 29 93" fill="#fff6db" stroke="none" />
      <g className="tilt">
        <path d="M49 34C34 12 53 9 57 28C68 7 83 15 68 33C105 39 109 85 59 86C-1 87 15 37 49 34Z" />
        <path
          d="M25 66C29 50 40 49 56 57C72 47 88 53 91 68C89 90 30 90 25 66Z"
          fill="#fff6df"
          stroke="none"
        />
        <g transform="translate(56 61)">
          <Eyes gap={15} />
          <path d="M-7 5Q0-2 7 5L0 11Z" fill="#edb14c" stroke="#ac6e3a" strokeWidth="1.7" />
        </g>
        <path d="M73 39L80 43M69 43L74 46" stroke="#c6e1e5" strokeWidth="2.6" />
      </g>
      <path
        d="M35 83Q75 93 87 81L100 93L86 92L92 100L79 95L77 90Q62 96 35 89Z"
        fill="#d67957"
        stroke="#a35840"
        strokeWidth="1.7"
      />
      <g transform="rotate(9 56 100)" stroke="#966549" strokeWidth="1.7">
        <rect x="38" y="90" width="35" height="20" rx="2" fill="#fff9e9" />
        <path d="M39 91L55 102L72 91" fill="none" />
        <circle cx="55" cy="101" r="3.2" fill="#c86b56" stroke="none" />
      </g>
      <path d="M27 76Q3 74 7 82Q3 90 14 90Q20 96 31 85" className="wing" />
      <path d="M89 79Q106 92 80 103Q68 109 71 98Q65 96 77 89" fill="#75a7bd" />
    </g>
  );
}

export const Portrait = memo(function Portrait({ id }: { id: ResidentID }) {
  return (
    <svg
      className={`portrait ${id}`}
      viewBox="0 0 120 127"
      strokeWidth="2.4"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {id === "momo" ? <Momo /> : id === "tuan" ? <Tuan /> : <Lu />}
    </svg>
  );
});

export function Heart() {
  return (
    <svg width="13" height="13" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
      <path d="M10 17.5C8 16 1 11.5 1 6.6C1 .5 8 1 10 5C12 1 19 .5 19 6.6C19 11.5 12 16 10 17.5Z" />
    </svg>
  );
}

export function Residents({
  life,
  inspect,
  reveal,
}: {
  life: GardenLife;
  inspect: (id: ResidentID) => void;
  reveal: (id: ResidentID) => void;
}) {
  const latest = life.stories[0];
  return life.residents.map((r) => (
    <button
      key={r.id}
      type="button"
      className={`neighbor ${r.id}`}
      aria-label={`看看${r.name}，${r.role}`}
      aria-haspopup="dialog"
      style={{ "--world-x": r.x, "--world-y": r.y, zIndex: Math.round(r.y) } as CSSProperties}
      onFocus={(event) => {
        if (event.target.matches(":focus-visible")) reveal(r.id);
      }}
      onClick={() => inspect(r.id)}
    >
      <span className="buddy">
        <Portrait id={r.id} />
      </span>
      <span className="name-tag">{r.name}</span>
      {latest?.actors.includes(r.id) && (
        <span className="flutter" key={latest.id}>
          <Heart />
          <Heart />
          <Heart />
        </span>
      )}
    </button>
  ));
}
