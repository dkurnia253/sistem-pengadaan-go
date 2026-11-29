---
name: Frontend Tailwind v4
description: Modern UI layout, theme switching, and responsive styling guidelines with Tailwind CSS v4.
requires: node
---

# Tailwind CSS v4 Architecture & Styling Guidelines

## Core Principles
1. **Utility-First**: Use Tailwind utility classes directly in components. Avoid ad-hoc CSS files where utilities suffice.
2. **Semantic Dark Mode**: Always pair light/dark classes using `bg-background text-foreground`, `dark:bg-zinc-950 dark:text-zinc-50`.
3. **Color Discipline**: Avoid arbitrary color hexes (`#123456`). Use CSS custom variables or Tailwind standard palette tokens (`zinc`, `slate`, `blue`).
4. **Layout Composition**:
   - Prefer Flexbox for 1D toolbars and card layouts (`flex items-center justify-between gap-3`).
   - Prefer CSS Grid for 2D dashboards and responsive card grids (`grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6`).

## Component Structure Pattern
```tsx
export function MetricCard({ title, value, change }: MetricCardProps) {
  return (
    <div className="rounded-xl border border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-900 p-5 shadow-xs transition-all hover:border-zinc-300 dark:hover:border-zinc-700">
      <span className="text-xs font-medium text-zinc-500 dark:text-zinc-400">{title}</span>
      <div className="mt-2 text-2xl font-semibold tracking-tight text-zinc-900 dark:text-zinc-100">{value}</div>
    </div>
  );
}
```
