export type Toast = { id: number; text: string; undo?: string };

let next = 0;
export const toasts = $state<Toast[]>([]);

export function dismiss(id: number) {
    const i = toasts.findIndex((x) => x.id === id);
    if (i >= 0) toasts.splice(i, 1);
}

export function toast(text: string, undo?: string) {
    const id = ++next;
    toasts.push({ id, text, undo });
    setTimeout(() => dismiss(id), 4000);
}
