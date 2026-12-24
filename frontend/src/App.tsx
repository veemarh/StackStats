import {useCallback, useEffect, useMemo, useState} from 'react'
import {
    Bar,
    BarChart,
    Line,
    LineChart,
    CartesianGrid,
    Legend,
    ReferenceLine,
    ResponsiveContainer,
    Tooltip,
    XAxis,
    YAxis,
} from 'recharts'
import {
    fetchAnalysis,
    fetchQuestions,
    fetchPopularity,
    type Analysis,
    type Question,
    type TechnologyPopularity,
    fetchEngagement,
    type EngagementByTech,
} from './api'
import {readDashboardCache, writeDashboardCache} from './cache'
import {
    LANGUAGES,
    readStoredLang,
    translations,
    writeStoredLang,
    type Lang,
} from './i18n'

const cachedDashboard = typeof window !== 'undefined' ? readDashboardCache() : null
const initialLang = typeof window !== 'undefined' ? readStoredLang() : 'ru'

const AXIS_TICK = {fontSize: 14, fontWeight: 300}
const GRID_STROKE = '#dbe4f0'

function buildTicks(maxValue: number, step: number): number[] {
    const safeMax = Number.isFinite(maxValue) && maxValue > 0 ? maxValue : step
    const stepCount = Math.max(1, Math.ceil(safeMax / step - 1e-9))
    return Array.from({length: stepCount + 1}, (_, index) => Number((index * step).toFixed(4)))
}

function formatThousands(value: number, suffix: string): string {
    if (!value) return '0'
    const thousands = value / 1000
    if (Number.isInteger(thousands * 2)) return `${thousands}${suffix}`
    return String(value)
}

function formatMonthYear(value: string, months: readonly string[]): string {
    const [year, month] = value.split('-')
    const monthIndex = Number(month) - 1
    return `${months[monthIndex] ?? month} ${year}`
}

function yAxisLabel(value: string) {
    return {
        value,
        angle: -90,
        position: 'insideLeft' as const,
        style: {...AXIS_TICK, textAnchor: 'middle', fill: '#0f2744'},
    }
}

function formatDecimalTick(value: number): string {
    return String(Number(value))
}

export default function App() {
    const [lang, setLang] = useState<Lang>(initialLang)
    const [analysis, setAnalysis] = useState<Analysis | null>(cachedDashboard?.analysis ?? null)
    const [questions, setQuestions] = useState<Question[]>(cachedDashboard?.questions ?? [])
    const [engagement, setEngagement] = useState<EngagementByTech[]>(cachedDashboard?.engagement ?? [])
    const [popularity, setPopularity] = useState<TechnologyPopularity[]>(cachedDashboard?.popularity ?? [])
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(!cachedDashboard)

    const t = translations[lang]

    const changeLang = useCallback((next: Lang) => {
        setLang(next)
        writeStoredLang(next)
    }, [])

    useEffect(() => {
        document.documentElement.lang = lang
        document.title = 'StackStats'
    }, [lang])

    const load = useCallback(async (silent = false) => {
        if (!silent) setLoading(true)
        setError('')
        try {
            const [nextAnalysis, nextQuestions, nextPopularity, nextEngagement] = await Promise.all([
                fetchAnalysis(),
                fetchQuestions(1000),
                fetchPopularity(),
                fetchEngagement(),
            ])
            setAnalysis(nextAnalysis)
            setQuestions(nextQuestions.items)
            setPopularity(nextPopularity.technologies)
            setEngagement(nextEngagement.technologies)
            writeDashboardCache({
                analysis: nextAnalysis,
                questions: nextQuestions.items,
                popularity: nextPopularity.technologies,
                engagement: nextEngagement.technologies,
            })
        } catch (err) {
            setError(err instanceof Error ? err.message : 'load')
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        void load(Boolean(cachedDashboard))
        const id = window.setInterval(() => void load(true), 30_000)
        return () => window.clearInterval(id)
    }, [load])

    const solvedBars = useMemo(
        () =>
            (analysis?.solved.by_tech ?? []).map((row) => ({
                tag: row.tag,
                total: row.total,
                answered: row.answered,
                solved_percent: row.solved_percent,
            })),
        [analysis],
    )

    const engagementChartData = useMemo(() => {
        const solved = analysis?.solved.by_tech ?? []
        const byTag = new Map(engagement.map((row) => [row.tag, row]))
        return solved.map((row) => ({
            tag: row.tag,
            solved_percent: row.solved_percent,
            average_answers: byTag.get(row.tag)?.average_answers ?? 0,
            average_views: byTag.get(row.tag)?.average_views ?? 0,
        }))
    }, [analysis, engagement])

    const popularityChartData = useMemo(() => {
        const dates = popularity.flatMap((tech) => tech.points.map((point) => point.date))
        if (!dates.length) return []

        const first = dates.reduce((a, b) => (a < b ? a : b))
        const last = dates.reduce((a, b) => (a > b ? a : b))
        const months: string[] = []
        const [startYear, startMonth] = first.split('-').map(Number)
        const [endYear, endMonth] = last.split('-').map(Number)
        let year = startYear
        let month = startMonth

        while (year < endYear || (year === endYear && month <= endMonth)) {
            months.push(`${year}-${String(month).padStart(2, '0')}`)
            month += 1
            if (month > 12) {
                month = 1
                year += 1
            }
        }

        const countsByTech = new Map(
            popularity.map((tech) => [
                tech.tag,
                new Map(tech.points.map((point) => [point.date, point.count])),
            ]),
        )

        return months.map((date) => {
            const row: Record<string, string | number> = {date}
            popularity.forEach((tech) => {
                row[tech.tag] = countsByTech.get(tech.tag)?.get(date) ?? 0
            })
            return row
        })
    }, [popularity])

    const popularityYTicks = useMemo(() => {
        let max = 0
        for (const row of popularityChartData) {
            for (const tech of popularity) {
                const value = Number(row[tech.tag] ?? 0)
                if (value > max) max = value
            }
        }
        return buildTicks(max, 5_000)
    }, [popularity, popularityChartData])

    const totalsYTicks = useMemo(() => {
        const max = solvedBars.reduce((current, row) => Math.max(current, row.total), 0)
        return buildTicks(max, 250_000)
    }, [solvedBars])

    const answersYTicks = useMemo(() => {
        const max = engagementChartData.reduce((current, row) => Math.max(current, row.average_answers), 0)
        return buildTicks(max, 0.25)
    }, [engagementChartData])

    const viewsYTicks = useMemo(() => {
        const max = engagementChartData.reduce((current, row) => Math.max(current, row.average_views), 0)
        return buildTicks(max, 500)
    }, [engagementChartData])

    const popularityColors = [
        '#2563eb', '#0f766e', '#dc2626', '#7c3aed', '#d97706',
        '#0891b2', '#be123c', '#4d7c0f', '#9333ea', '#c2410c',
        '#0369a1', '#a21caf', '#15803d', '#b45309', '#4338ca',
        '#0e7490', '#9f1239', '#65a30d', '#6d28d9', '#ea580c', '#475569',
    ]

    const formatAxisMonth = (value: string) => formatMonthYear(value, t.months)
    const formatAxisThousands = (value: number) => formatThousands(value, t.thousandsSuffix)
    const errorText = error === 'load' ? t.loadError : error

    return (
        <div className="page">
            <header className="hero">
                <div>
                    <h1>StackStats</h1>
                    <p className="eyebrow">
                        {t.eyebrow}
                    </p>
                </div>
                <div className="lang-switch" role="group" aria-label={t.language}>
                    {LANGUAGES.map((code) => (
                        <button
                            key={code}
                            type="button"
                            className={lang === code ? 'lang-btn is-active' : 'lang-btn'}
                            aria-pressed={lang === code}
                            onClick={() => changeLang(code)}
                        >
                            {code.toUpperCase()}
                        </button>
                    ))}
                </div>
            </header>

            {error ? <p className="error">{errorText}</p> : null}

            <section className="cards">
                <article className="card">
                    <span>{t.questions}</span>
                    <strong>{analysis?.total_questions ?? '—'}</strong>
                </article>
                <article className="card">
                    <span>{t.technologies}</span>
                    <strong>{solvedBars.length || '—'}</strong>
                </article>
            </section>

            <section className="panel">
                <h2>{t.popularityTitle}</h2>
                <div className="popularity-chart popularity-chart--combined">
                    <ResponsiveContainer width="100%" height="100%">
                        <LineChart
                            data={popularityChartData}
                            margin={{top: 12, right: 24, bottom: 12, left: 28}}
                        >
                            <CartesianGrid strokeDasharray="3 3" stroke={GRID_STROKE}/>
                            <XAxis
                                dataKey="date"
                                tick={AXIS_TICK}
                                interval="preserveStartEnd"
                                minTickGap={12}
                                angle={-30}
                                textAnchor="end"
                                height={88}
                                tickFormatter={formatAxisMonth}
                            />
                            <YAxis
                                allowDecimals={false}
                                width={78}
                                ticks={popularityYTicks}
                                domain={[0, popularityYTicks[popularityYTicks.length - 1]]}
                                interval={0}
                                tickFormatter={formatAxisThousands}
                                tick={AXIS_TICK}
                                label={yAxisLabel(t.questionsCount)}
                            />
                            <Tooltip
                                labelFormatter={(value) => formatAxisMonth(String(value))}
                                formatter={(value, name) => [value, name]}
                                itemSorter={(item) => -Number(item.value ?? 0)}
                            />
                            <Legend
                                layout="horizontal"
                                verticalAlign="bottom"
                                align="center"
                                iconType="plainline"
                                wrapperStyle={{fontSize: '14px', fontWeight: 300, paddingTop: '18px'}}
                            />
                            {popularity.map((tech, index) => (
                                <Line
                                    key={tech.tag}
                                    type="monotone"
                                    dataKey={tech.tag}
                                    name={tech.tag}
                                    stroke={popularityColors[index % popularityColors.length]}
                                    strokeWidth={2}
                                    dot={false}
                                    activeDot={{r: 4}}
                                    connectNulls
                                />
                            ))}
                        </LineChart>
                    </ResponsiveContainer>
                </div>
                {!popularity.length && !loading ? (
                    <p className="muted">{t.noData}</p>
                ) : null}
            </section>

            <section className="panel">
                <h2>{t.totalsTitle}</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={solvedBars} barCategoryGap="25%" barGap={-28}
                                  margin={{top: 8, right: 16, bottom: 8, left: 20}}>
                            <CartesianGrid strokeDasharray="3 3" stroke={GRID_STROKE}/>
                            <XAxis dataKey="tag" tick={AXIS_TICK} interval={0} angle={-30} textAnchor="end"
                                   height={88}/>
                            <YAxis
                                allowDecimals={false}
                                width={84}
                                ticks={totalsYTicks}
                                domain={[0, totalsYTicks[totalsYTicks.length - 1]]}
                                interval={0}
                                tickFormatter={formatAxisThousands}
                                tick={AXIS_TICK}
                                label={yAxisLabel(t.questionsCount)}
                            />
                            <Tooltip/>
                            <Legend wrapperStyle={{fontSize: '14px', fontWeight: 300}}/>
                            <Bar dataKey="total" name={t.totalQuestions} fill="#93c5fd" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                            <Bar dataKey="answered" name={t.withAcceptedAnswer} fill="#0f766e" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>{t.solvedShareTitle}</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={solvedBars} barCategoryGap="25%"
                                  margin={{top: 8, right: 16, bottom: 8, left: 28}}>
                            <CartesianGrid strokeDasharray="3 3" stroke={GRID_STROKE}/>
                            <XAxis dataKey="tag" tick={AXIS_TICK} interval={0} angle={-30} textAnchor="end"
                                   height={88}/>
                            <YAxis
                                domain={[0, 100]}
                                width={78}
                                tick={AXIS_TICK}
                                label={yAxisLabel(t.solvedShareAxis)}
                            />
                            <Tooltip
                                formatter={(value) => [`${Number(value).toFixed(2)}%`, t.withAcceptedAnswer]}/>
                            <Bar dataKey="solved_percent" name={t.withAcceptedAnswer} fill="#8b5cf6" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>{t.answersTitle}</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={engagementChartData} barCategoryGap="25%"
                                  margin={{top: 8, right: 16, bottom: 8, left: 20}}>
                            <CartesianGrid strokeDasharray="3 3" stroke={GRID_STROKE}/>
                            <XAxis dataKey="tag" tick={AXIS_TICK} interval={0} angle={-30} textAnchor="end"
                                   height={88}/>
                            <YAxis
                                allowDecimals={true}
                                width={78}
                                ticks={answersYTicks}
                                domain={[0, answersYTicks[answersYTicks.length - 1]]}
                                interval={0}
                                tickFormatter={formatDecimalTick}
                                tick={AXIS_TICK}
                                label={yAxisLabel(t.answersPerQuestionAxis)}
                            />
                            <ReferenceLine y={1} stroke="#94a3b8" strokeWidth={2}/>
                            <Tooltip formatter={(value) => [Number(value).toFixed(2), t.answersPerQuestion]}/>
                            <Bar dataKey="average_answers" name={t.averageAnswers} fill="#d97706"
                                 barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>{t.viewsTitle}</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={engagementChartData} barCategoryGap="25%"
                                  margin={{top: 8, right: 16, bottom: 8, left: 20}}>
                            <CartesianGrid strokeDasharray="3 3" stroke={GRID_STROKE}/>
                            <XAxis dataKey="tag" tick={AXIS_TICK} interval={0} angle={-30} textAnchor="end"
                                   height={88}/>
                            <YAxis
                                allowDecimals={true}
                                width={78}
                                ticks={viewsYTicks}
                                domain={[0, viewsYTicks[viewsYTicks.length - 1]]}
                                interval={0}
                                tickFormatter={formatAxisThousands}
                                tick={AXIS_TICK}
                                label={yAxisLabel(t.viewsPerQuestionAxis)}
                            />
                            <Tooltip formatter={(value) => [Number(value).toFixed(2), t.viewsPerQuestion]}/>
                            <Bar dataKey="average_views" name={t.averageViews} fill="#0891b2"
                                 barSize={28} radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>{t.latestQuestions}</h2>
                <div className="table-wrap">
                    <table>
                        <thead>
                        <tr>
                            <th>{t.question}</th>
                            <th>{t.tags}</th>
                            <th>{t.score}</th>
                        </tr>
                        </thead>
                        <tbody>
                        {questions.slice(0, 15).map((q) => (
                            <tr key={q.link} style={{backgroundColor: q.is_answered ? '#e2ffdc' : 'transparent'}}>
                                <td>
                                    <a href={q.link} target="_blank" rel="noreferrer">
                                        {q.title}
                                    </a>
                                </td>
                                <td>{q.tags?.join(', ')}</td>
                                <td>{q.score ?? 0}</td>
                            </tr>
                        ))}
                        {!questions.length && !loading ? (
                            <tr>
                                <td colSpan={4} className="muted">
                                    {t.noData}
                                </td>
                            </tr>
                        ) : null}
                        </tbody>
                    </table>
                </div>
            </section>
        </div>
    )
}
