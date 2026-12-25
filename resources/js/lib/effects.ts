import { page } from '@inertiajs/svelte';

const reducedQuery = matchMedia('(prefers-reduced-motion: reduce)');

export const reducedMotion = () => reducedQuery.matches;
export const effectsOn = () => Boolean(page.props.effects) && !reducedMotion();

export function rain(glyphs: string[], count = 40) {
    if (!effectsOn()) return;
    for (let i = 0; i < count; i++) {
        const particle = document.body.appendChild(document.createElement('span'));
        particle.className = 'particle';
        particle.textContent = glyphs[i % glyphs.length];
        particle.style.insetInlineStart = `${Math.random() * 98}%`;
        particle.style.animationDelay = `${Math.random()}s`;
        particle.addEventListener('animationend', () => particle.remove());
    }
}

export function dance() {
    for (const piggy of document.querySelectorAll('[data-piggy]')) {
        piggy.classList.remove('dance');
        void piggy.getBoundingClientRect();
        piggy.classList.add('dance');
    }
}

/** Once per month with money left over. */
export function celebrate(month: string, net: number) {
    const key = `celebrated-${month}`;
    if (net <= 0 || !effectsOn() || localStorage.getItem(key)) return;
    localStorage.setItem(key, '1');
    rain(['🎉', '✨', '💚'], 30);
    dance();
}

/** The direction the next month or year slides in from. */
export const slide = { direction: '' };

const konami = 'ArrowUp ArrowUp ArrowDown ArrowDown ArrowLeft ArrowRight ArrowLeft ArrowRight b a';

/** Global shortcuts: n adds, arrows switch period, and one secret. */
export function shortcuts(add: () => void) {
    let keys: string[] = [];
    const listener = (e: KeyboardEvent) => {
        keys = [...keys, e.key].slice(-10);
        if (keys.join(' ') === konami) rain(['🪙', '💰'], 60);
        const typing = (e.target as Element).closest('input, select, textarea, [role=dialog], [role=alertdialog]');
        if (typing || e.metaKey || e.ctrlKey || e.altKey) return;
        if (e.key === 'n') {
            e.preventDefault();
            add();
        }
        const rtl = document.documentElement.dir === 'rtl';
        const click = (dir: string) => document.querySelector<HTMLElement>(`[data-slide="${dir}"]`)?.click();
        if (e.key === (rtl ? 'ArrowLeft' : 'ArrowRight')) click('next');
        if (e.key === (rtl ? 'ArrowRight' : 'ArrowLeft')) click('prev');
    };
    document.addEventListener('keydown', listener);
    return () => document.removeEventListener('keydown', listener);
}
