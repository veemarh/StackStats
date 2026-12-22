import {useCallback, useEffect, useMemo, useState} from 'react'
import {
    Bar,
    BarChart,
    Line,
    LineChart,
    CartesianGrid,
    Legend,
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

const cachedDashboard = typeof window !== 'undefined' ? readDashboardCache() : null

export default function App() {
    const [analysis, setAnalysis] = useState<Analysis | null>(cachedDashboard?.analysis ?? null)
    const [questions, setQuestions] = useState<Question[]>(cachedDashboard?.questions ?? [])
    const [engagement, setEngagement] = useState<EngagementByTech[]>(cachedDashboard?.engagement ?? [])
    const [popularity, setPopularity] = useState<TechnologyPopularity[]>(cachedDashboard?.popularity ?? [])
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(!cachedDashboard)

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
            setError(err instanceof Error ? err.message : 'Ошибка загрузки')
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

    const popularityColors = [
        '#2563eb', '#0f766e', '#dc2626', '#7c3aed', '#d97706',
        '#0891b2', '#be123c', '#4d7c0f', '#9333ea', '#c2410c',
        '#0369a1', '#a21caf', '#15803d', '#b45309', '#4338ca',
        '#0e7490', '#9f1239', '#65a30d', '#6d28d9', '#ea580c', '#475569',
    ]

    return (
        <div className="page">
            <header className="hero">
                <div>
                    <h1>StackStats</h1>
                    <p className="eyebrow">
                        Анализ вопросов Stack Overflow с использованием Stack Exchange API
                    </p>
                </div>
            </header>

            {error ? <p className="error">{error}</p> : null}

            <section className="cards">
                <article className="card">
                    <span>Вопросы</span>
                    <strong>{analysis?.total_questions ?? '—'}</strong>
                </article>
                <article className="card">
                    <span>Технологии</span>
                    <strong>{solvedBars.length || '—'}</strong>
                </article>
            </section>

            <section className="panel">
                <h2>Динамика количества вопросов по месяцам в разрезе технологических тегов за период с января 2019 года
                    по декабрь 2026 года</h2>
                <div className="popularity-chart popularity-chart--combined">
                    <ResponsiveContainer width="100%" height="100%">
                        <LineChart
                            data={popularityChartData}
                            margin={{top: 12, right: 24, bottom: 12, left: 8}}
                        >
                            <CartesianGrid strokeDasharray="3 3" stroke="#dbe4f0"/>
                            <XAxis
                                dataKey="date"
                                tick={{fontSize: 11}}
                                minTickGap={28}
                                tickFormatter={(value: string) => value.slice(2)}
                            />
                            <YAxis allowDecimals={false} width={56} tick={{fontSize: 11}}/>
                            <Tooltip
                                labelFormatter={(value) => value}
                                formatter={(value, name) => [value, name]}
                                itemSorter={(item) => -Number(item.value ?? 0)}
                            />
                            <Legend
                                layout="horizontal"
                                verticalAlign="bottom"
                                align="center"
                                iconType="plainline"
                                wrapperStyle={{fontSize: '11px', paddingTop: '18px'}}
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
                    <p className="muted">Нет данных.</p>
                ) : null}
            </section>

            <section className="panel">
                <h2>Общее количество вопросов, содержащих соответствующие технологические теги</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={solvedBars} barCategoryGap="25%" barGap={-28}>
                            <CartesianGrid strokeDasharray="3 3" stroke="#dbe4f0"/>
                            <XAxis dataKey="tag" tick={{fontSize: 11}} interval={0} angle={-30} textAnchor="end"
                                   height={80}/>
                            <YAxis allowDecimals={false}/>
                            <Tooltip/>
                            <Legend/>
                            <Bar dataKey="total" name="Всего вопросов" fill="#93c5fd" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                            <Bar dataKey="answered" name="С принятым ответом" fill="#0f766e" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>Доля вопросов с принятым ответом в общем количестве вопросов, содержащих соответствующие
                    технологические теги</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={solvedBars} barCategoryGap="25%">
                            <CartesianGrid strokeDasharray="3 3" stroke="#dbe4f0"/>
                            <XAxis dataKey="tag" tick={{fontSize: 11}} interval={0} angle={-30} textAnchor="end"
                                   height={80}/>
                            <YAxis domain={[0, 100]} tickFormatter={(value) => `${value}%`}/>
                            <Tooltip
                                formatter={(value) => [`${Number(value).toFixed(2)}%`, 'С принятым ответом']}/>
                            <Legend/>
                            <Bar dataKey="solved_percent" name="С принятым ответом" fill="#8b5cf6" barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>Среднее количество ответов на вопрос в разрезе технологических тегов</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={engagementChartData} barCategoryGap="25%">
                            <CartesianGrid strokeDasharray="3 3" stroke="#dbe4f0"/>
                            <XAxis dataKey="tag" tick={{fontSize: 11}} interval={0} angle={-30} textAnchor="end"
                                   height={80}/>
                            <YAxis allowDecimals={true}/>
                            <Tooltip formatter={(value) => [Number(value).toFixed(2), 'Ответов на вопрос']}/>
                            <Legend/>
                            <Bar dataKey="average_answers" name="Среднее количество ответов" fill="#d97706"
                                 barSize={28}
                                 radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>Среднее количество просмотров вопроса в разрезе технологических тегов</h2>
                <div className="chart chart--wide">
                    <ResponsiveContainer width="100%" height="100%">
                        <BarChart data={engagementChartData} barCategoryGap="25%">
                            <CartesianGrid strokeDasharray="3 3" stroke="#dbe4f0"/>
                            <XAxis dataKey="tag" tick={{fontSize: 11}} interval={0} angle={-30} textAnchor="end"
                                   height={80}/>
                            <YAxis allowDecimals={true}/>
                            <Tooltip formatter={(value) => [Number(value).toFixed(2), 'Просмотров вопроса']}/>
                            <Legend/>
                            <Bar dataKey="average_views" name="Среднее количество просмотров" fill="#0891b2"
                                 barSize={28} radius={[6, 6, 0, 0]}/>
                        </BarChart>
                    </ResponsiveContainer>
                </div>
            </section>

            <section className="panel">
                <h2>Последние вопросы</h2>
                <div className="table-wrap">
                    <table>
                        <thead>
                        <tr>
                            <th>Вопрос</th>
                            <th>Тэги</th>
                            <th>Оценка</th>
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
                                    Нет данных.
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
