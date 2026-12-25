export type Money = { minor: number; text: string; symbol: string; plain?: boolean };
export type Option = { value: string; label: string; kind?: string };
export type Column = { key: string; label: string; wide: boolean };
export type Cell = { text: string; money?: Money; badge?: string };
export type Row = { cells: Cell[]; href?: string; edit?: string; delete?: string; confirm?: string };
export type Table = { columns: Column[]; rows: Row[]; sort: string; desc: boolean; empty: string; emptyBody: string };
export type Filter = { name: string; label: string; value: string; options?: Option[] };
export type ChartConfig = {
    type: 'bar' | 'doughnut' | 'line';
    labels: string[];
    links: string[] | null;
    colors?: string[];
    stacked?: boolean;
    series: {
        label?: string;
        color?: string;
        data: (number | null)[];
        fill?: boolean;
        dashed?: boolean;
        stack?: string;
    }[];
};
export type Tab = { label: string; href: string; active: boolean };
export type Goal = {
    target: Money;
    expense: Money;
    saving: Money;
    withdrawal: string;
    liquidPercent: number;
    totalPercent: number;
    monthsCovered: number;
    reached: string;
    scenarios: { rate: string; date: string }[] | null;
};
export type FormField = {
    name: string;
    label: string;
    type: string;
    value: string;
    showFor?: string;
    required?: boolean;
    min?: string;
    max?: string;
    options?: Option[];
};
export type Form = {
    title: string;
    action: string;
    edit: boolean;
    hidden: Record<string, string>;
    fields: FormField[];
    tabs?: Option[];
    active: string;
    note?: string;
};
