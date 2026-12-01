import { formatInt } from "@/lib/format";

const weekday = new Intl.DateTimeFormat("pt-BR", { weekday: "narrow", timeZone: "UTC" });
const dayMonth = new Intl.DateTimeFormat("pt-BR", { day: "2-digit", month: "2-digit", timeZone: "UTC" });

/**
 * Plain SVG bar chart: one bar per day, today highlighted in the signal
 * colour. Small enough that a chart library would be overkill.
 */
export function OutflowChart({ days }: { days: { day: string; units: number }[] }) {
  const max = Math.max(1, ...days.map((d) => d.units));
  const total = days.reduce((sum, d) => sum + d.units, 0);
  const width = 560;
  const height = 180;
  const gap = 6;
  const barW = (width - gap * (days.length - 1)) / Math.max(days.length, 1);
  const workdays = days.filter((d) => d.units > 0);
  const average = workdays.length ? Math.round(total / workdays.length) : 0;
  const peak = days.reduce((a, b) => (b.units > a.units ? b : a), days[0] ?? { day: "", units: 0 });
  const today = days.at(-1)?.units ?? 0;

  return (
    <figure>
      <div className="mb-3 flex items-baseline justify-between">
        <p className="display text-[34px]">{formatInt(total)}</p>
        <p className="label">unidades retiradas</p>
      </div>
      <svg
        viewBox={`0 0 ${width} ${height + 28}`}
        className="w-full"
        role="img"
        aria-label={`Saídas por dia nos últimos ${days.length} dias, total de ${total} unidades`}
      >
        <line x1="0" x2={width} y1={height} y2={height} stroke="#141414" strokeWidth="1" />
        {days.map((d, i) => {
          const h = (d.units / max) * (height - 16);
          const x = i * (barW + gap);
          const isToday = i === days.length - 1;
          const date = new Date(d.day);
          return (
            <g key={d.day}>
              <title>{`${dayMonth.format(date)}: ${d.units} un.`}</title>
              <rect x={x} y={height - h} width={barW} height={h} fill={isToday ? "#E8540B" : "#141414"} />
              <text
                x={x + barW / 2}
                y={height + 18}
                textAnchor="middle"
                className="fill-muted font-mono text-[11px] uppercase"
              >
                {weekday.format(date)}
              </text>
            </g>
          );
        })}
      </svg>
      <figcaption className="sr-only">Barra laranja indica o dia de hoje.</figcaption>
      <dl className="mt-6 grid grid-cols-3 border-y border-ink text-[13px]">
        {[
          ["Média por dia ativo", formatInt(average)],
          ["Pico", peak.day ? `${formatInt(peak.units)} · ${dayMonth.format(new Date(peak.day))}` : "—"],
          ["Hoje", formatInt(today)],
        ].map(([label, value], i) => (
          <div key={label} className={i > 0 ? "border-l border-ink px-4 py-3" : "py-3 pr-4"}>
            <dt className="label">{label}</dt>
            <dd className="mt-1 font-mono text-[16px] font-medium">{value}</dd>
          </div>
        ))}
      </dl>
    </figure>
  );
}
