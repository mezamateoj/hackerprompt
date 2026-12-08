export interface Tag {
    name: string;
    slug: string;
}

// Matches prompts.Summary in handlers/prompts/prompts.go.
export interface PromptSummary {
    id: number;
    title: string;
    slug: string;
    score: number;
    commentCount: number;
    createdAt: string;
    author: { username: string };
    tags: Tag[];
}

// Matches prompts.Detail.
export interface PromptDetail extends PromptSummary {
    body: string;
    description: string | null;
    exampleOutput: string | null;
}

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
