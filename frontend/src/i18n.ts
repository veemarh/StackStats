export const LANGUAGES = ['ru', 'en'] as const

export type Lang = (typeof LANGUAGES)[number]

export type Messages = {
    eyebrow: string
    loadError: string
    questions: string
    technologies: string
    popularityTitle: string
    totalsTitle: string
    solvedShareTitle: string
    answersTitle: string
    viewsTitle: string
    latestQuestions: string
    question: string
    tags: string
    score: string
    noData: string
    questionsCount: string
    solvedShareAxis: string
    answersPerQuestionAxis: string
    viewsPerQuestionAxis: string
    totalQuestions: string
    withAcceptedAnswer: string
    answersPerQuestion: string
    averageAnswers: string
    viewsPerQuestion: string
    averageViews: string
    thousandsSuffix: string
    language: string
    months: readonly string[]
}

const LANG_KEY = 'stackstats.lang'

export const translations: Record<Lang, Messages> = {
    ru: {
        eyebrow: 'Анализ вопросов Stack Overflow с использованием Stack Exchange API',
        loadError: 'Ошибка загрузки',
        questions: 'Вопросы',
        technologies: 'Технологии',
        popularityTitle: 'Количество вопросов по месяцам в разрезе технологических тегов за период с января 2019 года по декабрь 2026 года',
        totalsTitle: 'Общее количество вопросов, содержащих соответствующие технологические теги',
        solvedShareTitle: 'Доля вопросов с принятым ответом в общем количестве вопросов, содержащих соответствующие технологические теги',
        answersTitle: 'Среднее количество ответов на вопрос в разрезе технологических тегов',
        viewsTitle: 'Среднее количество просмотров вопроса в разрезе технологических тегов',
        latestQuestions: 'Последние вопросы',
        question: 'Вопрос',
        tags: 'Тэги',
        score: 'Оценка',
        noData: 'Нет данных.',
        questionsCount: 'Количество вопросов, шт',
        solvedShareAxis: 'Доля вопросов с принятым ответом, %',
        answersPerQuestionAxis: 'Ответов на вопрос, шт',
        viewsPerQuestionAxis: 'Просмотров на вопрос, шт',
        totalQuestions: 'Всего вопросов',
        withAcceptedAnswer: 'С принятым ответом',
        answersPerQuestion: 'Ответов на вопрос',
        averageAnswers: 'Среднее количество ответов',
        viewsPerQuestion: 'Просмотров вопроса',
        averageViews: 'Среднее количество просмотров',
        thousandsSuffix: 'к',
        language: 'Язык',
        months: ['янв', 'фев', 'мар', 'апр', 'май', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек'],
    },
    en: {
        eyebrow: 'Analysis of Stack Overflow questions using the Stack Exchange API',
        loadError: 'Failed to load data',
        questions: 'Questions',
        technologies: 'Technologies',
        popularityTitle: 'Monthly question volume by technology tag from January 2019 through December 2026',
        totalsTitle: 'Total number of questions containing the corresponding technology tags',
        solvedShareTitle: 'Share of questions with an accepted answer among questions containing the corresponding technology tags',
        answersTitle: 'Average number of answers per question by technology tag',
        viewsTitle: 'Average number of question views by technology tag',
        latestQuestions: 'Latest questions',
        question: 'Question',
        tags: 'Tags',
        score: 'Score',
        noData: 'No data.',
        questionsCount: 'Number of questions',
        solvedShareAxis: 'Share of questions with an accepted answer, %',
        answersPerQuestionAxis: 'Answers per question',
        viewsPerQuestionAxis: 'Views per question',
        totalQuestions: 'Total questions',
        withAcceptedAnswer: 'With accepted answer',
        answersPerQuestion: 'Answers per question',
        averageAnswers: 'Average number of answers',
        viewsPerQuestion: 'Question views',
        averageViews: 'Average number of views',
        thousandsSuffix: 'k',
        language: 'Language',
        months: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
    },
}

export function isLang(value: string | null): value is Lang {
    return value === 'ru' || value === 'en'
}

export function readStoredLang(): Lang {
    try {
        const saved = window.localStorage.getItem(LANG_KEY)
        if (isLang(saved)) return saved
    } catch {
        // private mode
    }
    return 'ru'
}

export function writeStoredLang(lang: Lang): void {
    try {
        window.localStorage.setItem(LANG_KEY, lang)
    } catch {
        // quota / private mode
    }
}
