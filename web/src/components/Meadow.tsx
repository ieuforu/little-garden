import { memo } from "react";

function Twig({
  x,
  y,
  angle = 0,
  scale = 1,
}: {
  x: number;
  y: number;
  angle?: number;
  scale?: number;
}) {
  return (
    <g transform={`translate(${x} ${y}) rotate(${angle}) scale(${scale})`} fill="currentColor">
      <path d="M0 0Q-4-48 4-95" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M-1-18Q-34-25-37-52Q-9-46-1-18M0-36Q25-45 24-65Q6-61 0-36M0-52Q-26-68-23-87Q-1-78 0-52M2-71Q22-79 21-100Q6-93 2-71M3-84Q-10-101 6-117Q15-106 3-84" />
    </g>
  );
}

function Border() {
  return (
    <svg viewBox="0 0 160 160" aria-hidden="true">
      <g opacity=".52">
        <Twig x={6} y={149} angle={24} scale={1.38} />
        <Twig x={63} y={169} angle={35} scale={0.88} />
      </g>
      <Twig x={30} y={169} angle={-12} />
      <Twig x={87} y={197} angle={42} />
      <g fill="#edc875">
        <circle cx="64" cy="106" r="4.5" />
        <circle cx="59" cy="93" r="3" />
        <circle cx="77" cy="95" r="4" />
      </g>
    </svg>
  );
}

export const Meadow = memo(function Meadow() {
  return (
    <div className="meadow" aria-hidden="true">
      <div className="sun-disc" />
      <svg className="sketch-cloud" viewBox="0 0 150 36">
        <path d="M0 32Q3 21 23 23C25 8 42 8 48 11C60-6 92-3 99 19Q111 13 120 25Q143 23 149 32Q60 39 0 32" />
      </svg>
      <svg className="sketch-cloud second" viewBox="0 0 110 30">
        <path d="M0 26Q4 20 14 20Q20 9 33 14C43-4 71-4 74 17Q86 12 94 21Q104 21 109 26Q40 32 0 26" />
      </svg>
      <svg className="horizon" viewBox="0 0 1100 400" preserveAspectRatio="none">
        <path
          className="ridge"
          d="M0 58Q98 6 267 61T530 78Q664 25 768 57T965 56Q1030 33 1100 36V400H0"
        />
        <path
          className="hedge"
          d="M0 60Q20 40 38 61Q60 21 100 57Q123 47 131 69Q144 56 156 71Q181 51 203 76Q230 67 235 89Q293 53 312 96L847 95Q854 75 885 80Q898 59 915 72Q932 54 958 65Q990 32 1021 57Q1048 24 1067 48Q1092 22 1100 44V400H0"
        />
        <path className="rise" d="M0 61Q150 74 301 94Q449 106 620 77Q904 52 1100 87V400H0" />
        <path className="lawn" d="M0 86Q110 58 371 85Q636 115 807 96Q1047 73 1100 61V400H0" />
        <path className="bank" d="M0 339Q127 392 351 375Q605 360 762 379Q956 391 1100 302V400H0" />
      </svg>
      {Array.from({ length: 12 }, (_, i) => (
        <svg
          key={i}
          className="glint"
          viewBox="0 0 16 16"
          style={{
            left: `${(i * 73 + 5) % 97}%`,
            top: `${(i * 17 + 6) % 90}%`,
            animationDelay: `${-i * 1.7}s`,
          }}
        >
          <path d="M8 0Q9 7 15 8Q9 9 8 16Q7 9 1 8Q7 7 8 0" />
        </svg>
      ))}
      <div className="spray">
        <Border />
      </div>
      <div className="spray right">
        <Border />
      </div>
    </div>
  );
});
