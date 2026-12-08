// Prop types generated from Go (go tool tygo generate). Don't edit those files;
// change the Go structs and regenerate.
export type { Author, Detail as PromptDetail, Summary as PromptSummary, Tag } from './generated/prompts';
export type { Body as PromptBody } from './generated/promptbodies';

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

// The JSON a Laravel Go paginator encodes to.
export interface Paginated<T> {
    data: T[];
    current_page: number;
    per_page: number;
    from: number | null;
    to: number | null;
    total: number;
    last_page: number;
    links: PaginationLink[];
}
