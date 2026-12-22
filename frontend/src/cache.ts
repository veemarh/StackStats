import type {
    Analysis,
    EngagementByTech,
    Question,
    TechnologyPopularity,
} from './api'

const CACHE_KEY = 'stackstats.dashboard.v3'

export type DashboardSnapshot = {
    savedAt: number
    analysis: Analysis | null
    questions: Question[]
    popularity: TechnologyPopularity[]
    engagement: EngagementByTech[]
}

export function readDashboardCache(): DashboardSnapshot | null {
    try {
        const raw = window.localStorage.getItem(CACHE_KEY)
        if (!raw) return null
        const parsed = JSON.parse(raw) as DashboardSnapshot
        if (!parsed || typeof parsed.savedAt !== 'number') return null
        if (!Array.isArray(parsed.questions) || !Array.isArray(parsed.popularity) || !Array.isArray(parsed.engagement)) {
            return null
        }
        return parsed
    } catch {
        return null
    }
}

export function writeDashboardCache(
    snapshot: Omit<DashboardSnapshot, 'savedAt'>,
): void {
    try {
        const payload: DashboardSnapshot = {
            ...snapshot,
            savedAt: Date.now(),
        }
        window.localStorage.setItem(CACHE_KEY, JSON.stringify(payload))
    } catch {
        // quota / private mode - ignore
    }
}
