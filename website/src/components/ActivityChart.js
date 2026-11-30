'use client';

import { format } from 'date-fns';
import { ChartColumnIcon, TableIcon } from 'lucide-react';
import { useState } from 'react';
import IconCard from '@/components/IconCard';
import TableContainer from '@/components/TableContainer';
import { Button } from '@/components/shadcn/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/shadcn/table';
import useElementWidth from '@/hooks/useElementWidth';

const height = 220;
const margin = { top: 12, right: 8, bottom: 26, left: 40 };

const series = [
    { key: 'received', label: 'Received', color: 'var(--chart-1)' },
    { key: 'sent', label: 'Sent', color: 'var(--chart-2)' }
];

// niceTicks returns round, whole tick values from 0 up to at least max, since emails are counted in whole numbers
function niceTicks(max) {
    if (max <= 0) return [0, 1];

    const rough = max / 4;
    const magnitude = 10 ** Math.floor(Math.log10(rough));
    const step = Math.max(1, [1, 2, 5, 10].map((factor) => factor * magnitude).find((value) => value >= rough));

    return Array.from({ length: Math.ceil(max / step) + 1 }, (_, index) => index * step);
}

// barPath draws a column with a rounded top and a square base
function barPath(x, y, width, barHeight) {
    const radius = Math.min(4, width / 2, barHeight);

    return `M${x},${y + barHeight}V${y + radius}Q${x},${y} ${x + radius},${y}H${x + width - radius}Q${x + width},${y} ${x + width},${y + radius}V${y + barHeight}Z`;
}

function dayLabel(id, pattern) {
    return format(new Date(`${id}T00:00:00`), pattern);
}

export default function ActivityChart({ stats }) {
    const [ref, width] = useElementWidth();
    const [hovered, setHovered] = useState(null);
    const [showTable, setShowTable] = useState(false);

    const ticks = niceTicks(Math.max(...stats.flatMap((day) => series.map((item) => day[item.key]))));
    const top = ticks[ticks.length - 1];
    const plotWidth = Math.max(0, width - margin.left - margin.right);
    const plotHeight = height - margin.top - margin.bottom;
    const band = plotWidth / stats.length;
    const barWidth = Math.max(3, Math.min(12, (band - 10) / 2));
    const labelEvery = band < 44 ? 2 : 1;
    const y = (value) => margin.top + plotHeight - (value / top) * plotHeight;

    return (
        <IconCard
            title="Email activity"
            description="Emails received and sent each day, over the last two weeks"
            icon={ChartColumnIcon}
            actions={
                <Button variant="outline" size="sm" onClick={() => setShowTable(!showTable)}>
                    {showTable ? <ChartColumnIcon data-icon="inline-start" /> : <TableIcon data-icon="inline-start" />}
                    {showTable ? 'Show chart' : 'Show table'}
                </Button>
            }
        >
            {
                showTable
                    ? <TableContainer>
                        <Table>
                            <TableHeader className="bg-muted/50">
                                <TableRow>
                                    <TableHead>Day</TableHead>
                                    {series.map((item) => <TableHead key={item.key} className="text-right">{item.label}</TableHead>)}
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {
                                    [...stats].reverse().map((day) => (
                                        <TableRow key={day.date}>
                                            <TableCell>{dayLabel(day.date, 'EEE, MMM d')}</TableCell>
                                            {series.map((item) => <TableCell key={item.key} className="text-right tabular-nums">{day[item.key].toLocaleString()}</TableCell>)}
                                        </TableRow>
                                    ))
                                }
                            </TableBody>
                        </Table>
                    </TableContainer>
                    : <div className="flex flex-col gap-3">
                        <div className="flex items-center gap-4 text-xs text-muted-foreground">
                            {
                                series.map((item) => (
                                    <span key={item.key} className="flex items-center gap-1.5">
                                        <span className="size-2.5 rounded-[3px]" style={{ backgroundColor: item.color }} />
                                        {item.label}
                                    </span>
                                ))
                            }
                        </div>
                        <div ref={ref} className="relative" onPointerLeave={() => setHovered(null)}>
                            {
                                width > 0
                                    ? <svg width={width} height={height} role="img" aria-label="Emails received and sent each day over the last two weeks">
                                        {
                                            ticks.map((tick) => (
                                                <g key={tick}>
                                                    <line x1={margin.left} x2={width - margin.right} y1={y(tick)} y2={y(tick)} className="stroke-border" strokeWidth={1} />
                                                    <text x={margin.left - 8} y={y(tick)} dy="0.32em" textAnchor="end" className="fill-muted-foreground text-[11px] tabular-nums">{tick.toLocaleString()}</text>
                                                </g>
                                            ))
                                        }
                                        {
                                            stats.map((day, index) => {
                                                const groupX = margin.left + index * band + (band - (barWidth * 2 + 2)) / 2;

                                                return (
                                                    <g key={day.date}>
                                                        {
                                                            hovered === index
                                                                ? <rect x={margin.left + index * band} y={margin.top} width={band} height={plotHeight} className="fill-muted" rx={4} />
                                                                : null
                                                        }
                                                        {
                                                            series.map((item, seriesIndex) => day[item.key] > 0
                                                                ? <path key={item.key} d={barPath(groupX + seriesIndex * (barWidth + 2), y(day[item.key]), barWidth, y(0) - y(day[item.key]))} fill={item.color} />
                                                                : null)
                                                        }
                                                        {
                                                            index % labelEvery === (stats.length - 1) % labelEvery
                                                                ? <text x={margin.left + index * band + band / 2} y={height - 8} textAnchor="middle" className="fill-muted-foreground text-[11px]">{dayLabel(day.date, 'MMM d')}</text>
                                                                : null
                                                        }
                                                        <rect
                                                            x={margin.left + index * band}
                                                            y={margin.top}
                                                            width={band}
                                                            height={plotHeight}
                                                            fill="transparent"
                                                            tabIndex={0}
                                                            className="outline-none"
                                                            aria-label={`${dayLabel(day.date, 'MMMM d')}: ${day.received} received, ${day.sent} sent`}
                                                            onPointerEnter={() => setHovered(index)}
                                                            onFocus={() => setHovered(index)}
                                                            onBlur={() => setHovered(null)}
                                                        />
                                                    </g>
                                                );
                                            })
                                        }
                                    </svg>
                                    : <div style={{ height }} />
                            }
                            {
                                hovered !== null
                                    ? <div
                                        className="pointer-events-none absolute z-10 min-w-36 -translate-x-1/2 rounded-lg border bg-popover px-3 py-2 text-xs shadow-md"
                                        style={{ left: Math.min(Math.max(margin.left + hovered * band + band / 2, 72), width - 72), top: 0 }}
                                    >
                                        <div className="mb-1.5 text-muted-foreground">{dayLabel(stats[hovered].date, 'EEEE, MMMM d')}</div>
                                        {
                                            series.map((item) => (
                                                <div key={item.key} className="flex items-center gap-2">
                                                    <span className="h-0.5 w-3 rounded-full" style={{ backgroundColor: item.color }} />
                                                    <span className="font-semibold tabular-nums">{stats[hovered][item.key].toLocaleString()}</span>
                                                    <span className="text-muted-foreground">{item.label.toLowerCase()}</span>
                                                </div>
                                            ))
                                        }
                                    </div>
                                    : null
                            }
                        </div>
                    </div>
            }
        </IconCard>
    );
}