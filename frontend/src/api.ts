export type SolvedByTech = {
    tag: string
    total: number
    answered: number
    solved_percent: number
}

export type Analysis = {
    total_questions: number
    solved: { by_tech: SolvedByTech[] }
}

export type Question = {
    title: string
    tags: string[]
    link: string
    score?: number
    view_count?: number
    answer_count?: number
    is_answered?: boolean
    creation_date?: number
}

export type PopularityPoint = {
    date: string
    count: number
}

export type TechnologyPopularity = {
    tag: string
    points: PopularityPoint[]
}

export type EngagementByTech = {
    tag: string
    average_answers: number
    average_views: number
}

const API_BASE = import.meta.env.VITE_API_BASE ?? ''

async function request<T>(path: string): Promise<T> {
    const res = await fetch(`${API_BASE}${path}`, {
        signal: AbortSignal.timeout(900_000),
    })
    if (!res.ok) {
        throw new Error(`API ${res.status}`)
    }
    return res.json() as Promise<T>
}

export function fetchAnalysis() {
    return request<Analysis>('/api/stats')
}

export function fetchQuestions(limit = 200) {
    return request<{ items: Question[] }>(`/api/questions?limit=${limit}`)
}

export function fetchPopularity() {
    return request<{ technologies: TechnologyPopularity[] }>('/api/popularity')
}

export function fetchEngagement() {
    return request<{ technologies: EngagementByTech[] }>('/api/engagement')
}
