# FloodTest Forge Engine UI Redesign — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Completely redesign the FloodTest dashboard with an ultra-premium 2026 aesthetic — deep black backgrounds, heavy glassmorphism, Framer Motion animations, refined color palette — while preserving 100% of existing functionality, data, and component architecture.

**Architecture:** Migrate from Tailwind CSS v3 to v4 (CSS-first config), add Framer Motion for spring animations and layout transitions, replace all CSS keyframe animations with Framer Motion equivalents, and rewrite every component's visual layer while keeping all data flow, API calls, WebSocket hooks, and business logic untouched.

**Tech Stack:** React 18 + TypeScript + Tailwind CSS v4 + Framer Motion + Recharts + Lucide React + Geist fonts (unchanged: Vite, React Router v7, canvas renderer)

---

## Color System Reference

| Role | Old Color | New Color | Hex |
|------|-----------|-----------|-----|
| Background | `#09090b` (forge-base) | Deep black | `#0a0a0a` |
| Surface/Card | `#18181b` (forge-surface) | Frosted glass | `rgba(255,255,255,0.03)` + blur |
| Border | `#27272a` | Luminescent | `rgba(255,255,255,0.06)` |
| Download accent | `#f59e0b` amber | Electric cyan | `#06b6d4` (cyan-500) |
| Upload accent | `#94a3b8` slate | Warm amber | `#f59e0b` (amber-500) |
| Healthy/Success | `#22c55e` emerald | Same emerald | `#22c55e` |
| Danger/Throttle | `#ef4444` red | Same red | `#ef4444` |
| Text primary | `#fafafa` zinc-50 | Same | `#fafafa` |
| Text secondary | `#71717a` zinc-500 | Lighter | `#a1a1aa` zinc-400 |
| Text muted | `#52525b` zinc-600 | Same | `#52525b` |

**Key color swap:** Download was amber/orange, now cyan/blue. Upload was slate/gray, now amber/orange. This affects every chart, icon, progress bar, and speed display across all components.

---

## File Inventory (all paths relative to `frontend/`)

### Will be DELETED:
- `tailwind.config.js` — replaced by CSS-first `@theme` in index.css
- `postcss.config.js` — replaced by `@tailwindcss/vite` plugin

### Will be MODIFIED (every file):
| File | Changes |
|------|---------|
| `package.json` | Add framer-motion, upgrade tailwindcss to v4, add @tailwindcss/vite, remove autoprefixer |
| `vite.config.ts` | Add @tailwindcss/vite plugin |
| `index.html` | Update body classes for new bg |
| `src/index.css` | Complete rewrite: @import tailwindcss, @theme block, glass utilities, FM-compatible animations |
| `src/App.tsx` | Redesigned sidebar, ambient background, FM page transitions |
| `src/components/Dashboard.tsx` | FM card entrances, new glass cards, color swap, sparkline glow |
| `src/components/ControlSurface.tsx` | FM launch button, glass panels, new color scheme |
| `src/components/ThroughputColumn.tsx` | Cyan download colors, FM number transitions |
| `src/components/ServerPoolColumn.tsx` | Glass health ring, glowing provider bars |
| `src/components/SessionMetrics.tsx` | Glass inset panels, FM stagger |
| `src/components/ModeToggle.tsx` | FM spring toggle, glass pill |
| `src/components/TrafficFlow.tsx` | Updated canvas color palette |
| `src/components/Charts.tsx` | Glowing chart, glass tooltip, FM reveals |
| `src/components/ThrottleLog.tsx` | Glass table, hover highlights |
| `src/components/Schedule.tsx` | Glass form cards, FM list animations |
| `src/components/Settings.tsx` | Glass input groups, FM transitions |
| `src/components/ServerHealth.tsx` | Glowing progress bars, FM accordion |
| `src/components/ProviderAccordion.tsx` | FM expand/collapse, glass rows |
| `src/components/Updates.tsx` | Glass cards, FM status transitions |
| `src/components/SetupWizard.tsx` | Glass wizard steps, FM page transitions |
| `src/components/EngineLog.tsx` | Glass log container, FM list items |
| `src/utils/trafficFlowRenderer.ts` | New color constants (cyan DL, amber UL) |
| `src/utils/providerGrouping.ts` | Updated color palette array |

### Will NOT change:
- `src/api/client.ts` — no visual layer
- `src/hooks/useWebSocket.ts` — no visual layer
- `src/hooks/usePageVisibility.ts` — no visual layer
- `src/__tests__/*` — update only if imports change

---

## Task 1: Tailwind v4 + Framer Motion Migration

**Files:**
- Modify: `package.json`
- Modify: `vite.config.ts`
- Delete: `tailwind.config.js`
- Delete: `postcss.config.js`
- Modify: `index.html`

**Step 1: Install new dependencies**

```bash
cd frontend
npm install framer-motion@^12
npm install -D tailwindcss@^4 @tailwindcss/vite
npm uninstall autoprefixer
```

**Step 2: Verify package.json has correct deps**

```bash
cat package.json | grep -E "tailwindcss|framer-motion|autoprefixer|@tailwindcss"
```

Expected:
- `"tailwindcss": "^4.x"`
- `"@tailwindcss/vite": "^4.x"`
- `"framer-motion": "^12.x"`
- No `autoprefixer`

**Step 3: Update vite.config.ts**

Replace the entire file:

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    proxy: {
      '/api': 'http://localhost:7860',
      '/ws': {
        target: 'ws://localhost:7860',
        ws: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
})
```

**Step 4: Delete old config files**

```bash
rm tailwind.config.js postcss.config.js
```

**Step 5: Update index.html**

```html
<!DOCTYPE html>
<html lang="en" class="dark">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>FloodTest — ISP Throttle Detection</title>
  </head>
  <body class="bg-[#0a0a0a] text-zinc-100">
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

**Step 6: Commit**

```bash
git add -A
git commit -m "chore: migrate to Tailwind CSS v4 + add Framer Motion"
```

---

## Task 2: Design System — Rewrite index.css

**Files:**
- Rewrite: `src/index.css`

This is the foundation for everything else. Tailwind v4 uses `@import "tailwindcss"` instead of `@tailwind` directives, and theme customization is done via `@theme { }` blocks in CSS.

**Step 1: Rewrite src/index.css completely**

```css
@import 'tailwindcss';
@import '@fontsource-variable/geist';
@import '@fontsource-variable/geist-mono';

/* ========================================
   Theme — Design Tokens (Tailwind v4)
   ======================================== */

@theme {
  /* Forge color palette */
  --color-forge-base: #0a0a0a;
  --color-forge-surface: #111113;
  --color-forge-raised: #1a1a1e;
  --color-forge-inset: #08080a;
  --color-forge-border: rgba(255, 255, 255, 0.06);
  --color-forge-border-subtle: rgba(255, 255, 255, 0.03);
  --color-forge-border-strong: rgba(255, 255, 255, 0.1);

  /* Accent colors — NEW palette */
  --color-dl: #06b6d4;        /* cyan-500: download */
  --color-dl-dim: #0891b2;    /* cyan-600: download muted */
  --color-dl-glow: rgba(6, 182, 212, 0.15);
  --color-ul: #f59e0b;        /* amber-500: upload */
  --color-ul-dim: #d97706;    /* amber-600: upload muted */
  --color-ul-glow: rgba(245, 158, 11, 0.15);
  --color-ok: #22c55e;        /* emerald-500: healthy */
  --color-ok-glow: rgba(34, 197, 94, 0.15);
  --color-danger: #ef4444;    /* red-500: throttle/error */
  --color-danger-glow: rgba(239, 68, 68, 0.15);

  /* Fonts */
  --font-sans: 'Geist Variable', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
  --font-mono: 'Geist Mono Variable', 'JetBrains Mono', 'Fira Code', monospace;
}

/* ========================================
   Base Layer
   ======================================== */

@layer base {
  body {
    font-family: var(--font-sans);
    background: var(--color-forge-base);
    color: #fafafa;
    -webkit-font-smoothing: antialiased;
    -moz-osx-font-smoothing: grayscale;
  }

  /* Scrollbar */
  ::-webkit-scrollbar { width: 5px; height: 5px; }
  ::-webkit-scrollbar-track { background: transparent; }
  ::-webkit-scrollbar-thumb { background: rgba(255,255,255,0.08); border-radius: 3px; }
  ::-webkit-scrollbar-thumb:hover { background: rgba(255,255,255,0.14); }
}

/* ========================================
   Glass Morphism Utilities
   ======================================== */

@utility glass {
  background: rgba(255, 255, 255, 0.03);
  backdrop-filter: blur(16px) saturate(120%);
  -webkit-backdrop-filter: blur(16px) saturate(120%);
  border: 1px solid rgba(255, 255, 255, 0.06);
}

@utility glass-strong {
  background: rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(24px) saturate(130%);
  -webkit-backdrop-filter: blur(24px) saturate(130%);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

@utility glass-inset {
  background: rgba(0, 0, 0, 0.3);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  border: 1px solid rgba(255, 255, 255, 0.03);
}

@utility glass-card {
  background: rgba(255, 255, 255, 0.02);
  backdrop-filter: blur(12px) saturate(110%);
  -webkit-backdrop-filter: blur(12px) saturate(110%);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 16px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

@utility glass-card-hover {
  background: rgba(255, 255, 255, 0.02);
  backdrop-filter: blur(12px) saturate(110%);
  -webkit-backdrop-filter: blur(12px) saturate(110%);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 16px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  &:hover {
    background: rgba(255, 255, 255, 0.04);
    border-color: rgba(255, 255, 255, 0.1);
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.04);
    transform: translateY(-1px);
  }
}

/* ========================================
   Gradient Text Utilities
   ======================================== */

@utility text-gradient-cyan {
  background: linear-gradient(135deg, #06b6d4, #22d3ee);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

@utility text-gradient-amber {
  background: linear-gradient(135deg, #f59e0b, #fbbf24);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

@utility text-gradient-fire {
  background: linear-gradient(135deg, #fbbf24, #f59e0b, #ea580c);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

/* ========================================
   Glow Utilities
   ======================================== */

@utility glow-cyan {
  box-shadow: 0 0 40px rgba(6, 182, 212, 0.06), 0 0 80px rgba(6, 182, 212, 0.03);
}

@utility glow-amber {
  box-shadow: 0 0 40px rgba(245, 158, 11, 0.06), 0 0 80px rgba(245, 158, 11, 0.03);
}

@utility glow-cyan-strong {
  box-shadow: 0 0 30px rgba(6, 182, 212, 0.12), 0 0 60px rgba(6, 182, 212, 0.06);
}

@utility glow-amber-strong {
  box-shadow: 0 0 30px rgba(245, 158, 11, 0.12), 0 0 60px rgba(245, 158, 11, 0.06);
}

/* ========================================
   Gradient Border Utility
   ======================================== */

@utility gradient-border {
  position: relative;
  border-radius: 16px;
  background: linear-gradient(135deg, #06b6d4, #f59e0b, #06b6d4);
  background-size: 300% 300%;
  animation: border-flow 6s ease infinite;
  padding: 1px;
}

@utility gradient-border-inner {
  background: #0a0a0a;
  border-radius: 15px;
}

/* ========================================
   Nav Indicator
   ======================================== */

@utility nav-indicator {
  position: relative;
  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%) scaleY(0);
    width: 2px;
    height: 60%;
    border-radius: 0 2px 2px 0;
    background: linear-gradient(180deg, #06b6d4, #0891b2);
    transition: transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  }
  &.active::before {
    transform: translateY(-50%) scaleY(1);
  }
}

/* ========================================
   Progress Shimmer
   ======================================== */

@utility progress-shimmer {
  &::after {
    content: '';
    position: absolute;
    top: 0; left: 0; right: 0; bottom: 0;
    background: linear-gradient(90deg, transparent 0%, rgba(255,255,255,0.08) 50%, transparent 100%);
    background-size: 200% 100%;
    animation: shimmer 2s ease-in-out infinite;
  }
}

/* ========================================
   Keyframe Animations (for non-FM uses)
   ======================================== */

@keyframes shimmer {
  0%   { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

@keyframes border-flow {
  0%   { background-position: 0% 50%; }
  50%  { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}

@keyframes breathe {
  0%, 100% { opacity: 0.3; }
  50%      { opacity: 0.7; }
}

@keyframes ambient-drift {
  0%   { transform: translateX(-20%) translateY(-10%) rotate(0deg); }
  33%  { transform: translateX(10%) translateY(-20%) rotate(120deg); }
  66%  { transform: translateX(-10%) translateY(10%) rotate(240deg); }
  100% { transform: translateX(-20%) translateY(-10%) rotate(360deg); }
}

/* Ambient background light ribbons */
.ambient-bg {
  position: fixed;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 0;
}

.ambient-bg::before,
.ambient-bg::after {
  content: '';
  position: absolute;
  width: 600px;
  height: 600px;
  border-radius: 50%;
  filter: blur(120px);
  opacity: 0.03;
  animation: ambient-drift 30s ease-in-out infinite;
}

.ambient-bg::before {
  top: -200px;
  right: -100px;
  background: radial-gradient(circle, #06b6d4, transparent 70%);
}

.ambient-bg::after {
  bottom: -200px;
  left: -100px;
  background: radial-gradient(circle, #f59e0b, transparent 70%);
  animation-delay: -15s;
  animation-direction: reverse;
}
```

**Step 2: Verify Tailwind v4 builds cleanly**

```bash
cd frontend && npx tsc --noEmit 2>&1 | head -20
```

Note: This will likely show many class-name errors until components are updated. The CSS layer itself should parse correctly. Run `npm run build` to verify — Tailwind v4 will warn about unknown classes but still build.

**Step 3: Commit**

```bash
git add src/index.css
git commit -m "feat: rewrite design system for Tailwind v4 with glass morphism tokens"
```

---

## Task 3: Layout Shell — App.tsx

**Files:**
- Modify: `src/App.tsx`

Redesign the sidebar, mobile menu, and ambient background. Add Framer Motion page transitions and sidebar hover effects.

**Step 1: Rewrite App.tsx**

Key changes:
- Import `motion` and `AnimatePresence` from `framer-motion`
- Sidebar: sleeker with icon-only mode possibility, active cyan glow/underline instead of amber
- NavItem: `active` state uses `bg-cyan-500/10 text-cyan-400` instead of amber
- Mobile menu: FM slide animation replacing CSS `animate-slide-in-left`
- Add `<div className="ambient-bg" />` in Layout for fluid light ribbons
- Page transitions with FM `<AnimatePresence mode="wait">`
- Brand logo: keep Flame icon but use cyan glow instead of amber

```typescript
import { Suspense, lazy, useEffect, useState, useCallback } from 'react'
import { BrowserRouter, Routes, Route, NavLink, useLocation } from 'react-router-dom'
import { Gauge, BarChart3, Clock, Settings as SettingsIcon, RefreshCw, Server, Flame, Menu, X } from 'lucide-react'
import { motion, AnimatePresence } from 'framer-motion'
import { api } from './api/client'
import { useWebSocket } from './hooks/useWebSocket'
import Dashboard from './components/Dashboard'

const Charts = lazy(() => import('./components/Charts'))
const SchedulePage = lazy(() => import('./components/Schedule'))
const SettingsPage = lazy(() => import('./components/Settings'))
const SetupWizard = lazy(() => import('./components/SetupWizard'))
const UpdatesPage = lazy(() => import('./components/Updates'))
const ServerHealth = lazy(() => import('./components/ServerHealth'))

const mainNav = [
  { to: '/', icon: Gauge, label: 'Dashboard' },
  { to: '/charts', icon: BarChart3, label: 'Charts' },
  { to: '/schedule', icon: Clock, label: 'Schedule' },
  { to: '/servers', icon: Server, label: 'Servers' },
]
const bottomNav = [
  { to: '/settings', icon: SettingsIcon, label: 'Settings' },
  { to: '/updates', icon: RefreshCw, label: 'Updates' },
]

function NavItem({ to, icon: Icon, label, onClick }: { to: string; icon: typeof Gauge; label: string; onClick?: () => void }) {
  const location = useLocation()
  const isActive = to === '/' ? location.pathname === '/' : location.pathname.startsWith(to)
  return (
    <NavLink
      to={to}
      end={to === '/'}
      onClick={onClick}
      className={`nav-indicator group relative flex items-center gap-3 px-4 py-2.5 rounded-xl text-sm font-medium transition-all duration-200 ${
        isActive
          ? 'active bg-cyan-500/8 text-cyan-400'
          : 'text-zinc-500 hover:text-zinc-300 hover:bg-white/[0.03]'
      }`}
    >
      <motion.div
        className="relative"
        whileHover={{ scale: 1.1 }}
        transition={{ type: 'spring', stiffness: 400, damping: 20 }}
      >
        <Icon size={18} strokeWidth={isActive ? 2.5 : 1.8} />
        {/* Cyan glow behind active icon */}
        {isActive && <div className="absolute inset-0 blur-md bg-cyan-500/40" />}
      </motion.div>
      <span className="relative">{label}</span>
      {/* Active indicator dot with breathing animation */}
      {isActive && (
        <motion.div
          className="absolute right-3 w-1.5 h-1.5 rounded-full bg-cyan-400"
          animate={{ opacity: [0.3, 0.8, 0.3] }}
          transition={{ duration: 3, repeat: Infinity, ease: 'easeInOut' }}
        />
      )}
    </NavLink>
  )
}

function SidebarContent({ onNavigate }: { onNavigate?: () => void }) {
  return (
    <>
      {/* Brand */}
      <div className="px-5 py-5 border-b border-white/[0.04]">
        <div className="flex items-center gap-3">
          <div className="relative">
            <motion.div
              className="w-9 h-9 rounded-xl bg-gradient-to-br from-cyan-500 to-blue-600 flex items-center justify-center shadow-lg shadow-cyan-500/20"
              whileHover={{ scale: 1.05 }}
              transition={{ type: 'spring', stiffness: 400, damping: 20 }}
            >
              <Flame size={18} className="text-white" strokeWidth={2.5} />
            </motion.div>
            <motion.div
              className="absolute inset-0 rounded-xl bg-gradient-to-br from-cyan-500 to-blue-600 blur-lg"
              animate={{ opacity: [0.2, 0.4, 0.2] }}
              transition={{ duration: 3, repeat: Infinity, ease: 'easeInOut' }}
            />
          </div>
          <div>
            <div className="text-base font-bold text-gradient-fire tracking-tight">FloodTest</div>
            <div className="text-[10px] text-zinc-600 font-medium tracking-widest uppercase">Forge Engine</div>
          </div>
        </div>
      </div>

      {/* Main nav */}
      <nav className="flex-1 flex flex-col px-3 py-4 gap-0.5">
        <div className="px-3 mb-2">
          <span className="text-[10px] font-semibold text-zinc-600 uppercase tracking-[0.15em]">Monitor</span>
        </div>
        {mainNav.map((item) => (
          <NavItem key={item.to} {...item} onClick={onNavigate} />
        ))}
      </nav>

      {/* Bottom nav */}
      <nav className="px-3 py-3 border-t border-white/[0.04] flex flex-col gap-0.5">
        <div className="px-3 mb-1">
          <span className="text-[10px] font-semibold text-zinc-600 uppercase tracking-[0.15em]">System</span>
        </div>
        {bottomNav.map((item) => (
          <NavItem key={item.to} {...item} onClick={onNavigate} />
        ))}
      </nav>

      {/* Version badge */}
      <div className="px-5 py-3 border-t border-white/[0.04]">
        <div className="flex items-center gap-2">
          <motion.div
            className="w-2 h-2 rounded-full bg-emerald-500"
            animate={{ opacity: [0.4, 1, 0.4] }}
            transition={{ duration: 2, repeat: Infinity, ease: 'easeInOut' }}
          />
          <span className="text-[10px] text-zinc-600 font-mono">System Online</span>
        </div>
      </div>
    </>
  )
}

function Layout({ children }: { children: React.ReactNode }) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const location = useLocation()

  useEffect(() => {
    setMobileMenuOpen(false)
  }, [location.pathname])

  const closeMobile = useCallback(() => setMobileMenuOpen(false), [])

  return (
    <div className="min-h-screen bg-forge-base">
      {/* Ambient animated background */}
      <div className="ambient-bg" />

      {/* Mobile top bar */}
      <div className="fixed top-0 left-0 right-0 h-14 glass z-50 lg:hidden flex items-center justify-between px-4">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-cyan-500 to-blue-600 flex items-center justify-center">
            <Flame size={16} className="text-white" strokeWidth={2.5} />
          </div>
          <span className="text-sm font-bold text-gradient-fire">FloodTest</span>
        </div>
        <motion.button
          onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
          className="w-9 h-9 rounded-xl glass-strong flex items-center justify-center text-zinc-400 hover:text-zinc-200"
          whileTap={{ scale: 0.95 }}
        >
          {mobileMenuOpen ? <X size={20} /> : <Menu size={20} />}
        </motion.button>
      </div>

      {/* Mobile menu overlay */}
      <AnimatePresence>
        {mobileMenuOpen && (
          <div className="fixed inset-0 z-40 lg:hidden" onClick={closeMobile}>
            <motion.div
              className="absolute inset-0 bg-black/60 backdrop-blur-sm"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
            />
            <motion.aside
              className="absolute top-14 left-0 bottom-0 w-64 bg-forge-surface/95 backdrop-blur-xl border-r border-white/[0.06] flex flex-col overflow-y-auto"
              initial={{ x: -264, opacity: 0 }}
              animate={{ x: 0, opacity: 1 }}
              exit={{ x: -264, opacity: 0 }}
              transition={{ type: 'spring', stiffness: 300, damping: 30 }}
              onClick={(e) => e.stopPropagation()}
            >
              <SidebarContent onNavigate={closeMobile} />
            </motion.aside>
          </div>
        )}
      </AnimatePresence>

      {/* Desktop sidebar */}
      <aside className="fixed top-0 left-0 h-screen w-56 bg-forge-surface/80 backdrop-blur-xl border-r border-white/[0.04] flex-col z-40 hidden lg:flex">
        <SidebarContent />
      </aside>

      {/* Main content */}
      <main className="pt-14 lg:pt-0 lg:ml-56 p-4 lg:p-6 relative z-10">
        {children}
      </main>
    </div>
  )
}

function ScreenLoader() {
  return (
    <div className="flex items-center justify-center h-screen bg-forge-base">
      <motion.div
        className="text-center"
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <div className="relative inline-block mb-4">
          <motion.div
            className="w-12 h-12 rounded-2xl bg-gradient-to-br from-cyan-500 to-blue-600 flex items-center justify-center"
            animate={{ y: [0, -4, 0] }}
            transition={{ duration: 3, repeat: Infinity, ease: 'easeInOut' }}
          >
            <Flame size={24} className="text-white" strokeWidth={2.5} />
          </motion.div>
          <motion.div
            className="absolute inset-0 rounded-2xl bg-gradient-to-br from-cyan-500 to-blue-600 blur-xl"
            animate={{ opacity: [0.2, 0.5, 0.2] }}
            transition={{ duration: 3, repeat: Infinity, ease: 'easeInOut' }}
          />
        </div>
        <div className="text-lg font-bold text-gradient-fire mb-1">FloodTest</div>
        <div className="text-zinc-500 text-sm">Initializing engine...</div>
      </motion.div>
    </div>
  )
}

export default function App() {
  const [setupRequired, setSetupRequired] = useState<boolean | null>(null)
  const [setupDone, setSetupDone] = useState(false)
  const ws = useWebSocket()

  useEffect(() => {
    api.isSetupRequired()
      .then((r) => setSetupRequired(r.required))
      .catch(() => setSetupRequired(false))
  }, [])

  if (setupRequired === null) {
    return <ScreenLoader />
  }

  if (setupRequired && !setupDone) {
    return (
      <Suspense fallback={<ScreenLoader />}>
        <SetupWizard onComplete={() => setSetupDone(true)} />
      </Suspense>
    )
  }

  return (
    <BrowserRouter>
      <Suspense fallback={<ScreenLoader />}>
        <Layout>
          <Routes>
            <Route path="/" element={<Dashboard ws={ws} />} />
            <Route path="/charts" element={<Charts />} />
            <Route path="/schedule" element={<SchedulePage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="/updates" element={<UpdatesPage />} />
            <Route path="/servers" element={<ServerHealth />} />
          </Routes>
        </Layout>
      </Suspense>
    </BrowserRouter>
  )
}
```

**Step 2: Verify it compiles**

```bash
cd frontend && npx tsc --noEmit
```

**Step 3: Commit**

```bash
git add src/App.tsx
git commit -m "feat: redesign layout shell with glass sidebar and FM animations"
```

---

## Task 4: ModeToggle Component

**Files:**
- Modify: `src/components/ModeToggle.tsx`

Small component — good warmup for the FM pattern used everywhere.

**Step 1: Rewrite ModeToggle.tsx**

```typescript
import { Shield, Zap } from 'lucide-react'
import { motion } from 'framer-motion'

interface ModeToggleProps {
  mode: string
  onChange: (mode: string) => void
  compact?: boolean
}

export default function ModeToggle({ mode, onChange, compact }: ModeToggleProps) {
  const modes = [
    { key: 'reliable', label: 'Reliable', icon: Shield },
    { key: 'max', label: 'Max', icon: Zap },
  ]

  return (
    <div className={`inline-flex rounded-xl glass-inset p-1 ${compact ? 'text-xs' : 'text-sm'}`}>
      {modes.map(m => {
        const Icon = m.icon
        const isActive = mode === m.key
        return (
          <motion.button
            key={m.key}
            onClick={() => onChange(m.key)}
            className={`flex items-center gap-1.5 rounded-lg font-medium transition-colors duration-200 ${
              compact ? 'px-3 py-1.5' : 'px-4 py-2'
            } ${
              isActive
                ? m.key === 'max'
                  ? 'bg-red-500/15 text-red-400 border border-red-500/20 shadow-sm shadow-red-500/10'
                  : 'bg-cyan-500/10 text-cyan-400 border border-cyan-500/20 shadow-sm shadow-cyan-500/10'
                : 'text-zinc-500 hover:text-zinc-300 border border-transparent'
            }`}
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
            transition={{ type: 'spring', stiffness: 400, damping: 25 }}
          >
            <Icon size={compact ? 12 : 14} strokeWidth={isActive ? 2.5 : 2} />
            <span>{m.label}</span>
          </motion.button>
        )
      })}
    </div>
  )
}
```

Note: "Reliable" mode now uses cyan instead of amber to match the new download accent.

**Step 2: Commit**

```bash
git add src/components/ModeToggle.tsx
git commit -m "feat: redesign ModeToggle with glass inset and FM springs"
```

---

## Task 5: ThroughputColumn — Running State Speed Display

**Files:**
- Modify: `src/components/ThroughputColumn.tsx`

Key changes: Download → cyan color, Upload → amber color (swapped from current). FM number animations. Glowing sparkline.

**Step 1: Rewrite ThroughputColumn.tsx**

Replace the entire component. Critical color changes:
- Download icon/text: `text-orange-400` → `text-cyan-400`, bg `orange-500/10` → `cyan-500/10`
- Upload icon/text: `text-slate-400` → `text-amber-400`, bg `slate-500/10` → `amber-500/10`
- Download sparkline color: `#f97316` → `#06b6d4`
- Download bar: `bg-orange-500/60` → `bg-cyan-500/60`
- Upload bar: `bg-slate-500/60` → `bg-amber-500/60`
- Stream counters: `text-orange-400` → `text-cyan-400` for DL, `text-slate-400` → `text-amber-400` for UL
- Efficiency bar colors remain contextual (emerald/amber/red based on %)
- Wrap speed numbers with `<motion.span key={speed} initial={{ opacity: 0.6, scale: 0.97 }} animate={{ opacity: 1, scale: 1 }} />`
- Replace inline SVG sparkline background: `#f97316` → `#06b6d4`
- Add `glass-inset` to the sparkline container

**Step 2: Verify it compiles**

```bash
cd frontend && npx tsc --noEmit
```

**Step 3: Commit**

```bash
git add src/components/ThroughputColumn.tsx
git commit -m "feat: redesign ThroughputColumn with cyan DL, amber UL, FM animations"
```

---

## Task 6: ServerPoolColumn

**Files:**
- Modify: `src/components/ServerPoolColumn.tsx`

Key changes:
- Health ring stroke: keep contextual colors (emerald/amber/red) — no change needed
- Provider bar colors: these come from `providerGrouping.ts` color palette — will update in Task 14
- Section header icon: keep `Server` icon
- Add `glass-inset` to the health summary container
- Wrap provider bars with FM stagger: `<motion.div initial={{ opacity: 0, x: -8 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: i * 0.05 }} />`
- Bottom metrics: add subtle glass backgrounds

**Step 1: Rewrite ServerPoolColumn.tsx with FM stagger on provider bars and glass styling**

Apply changes listed above. The component structure stays identical — only visual classes and FM wrappers change.

**Step 2: Commit**

```bash
git add src/components/ServerPoolColumn.tsx
git commit -m "feat: redesign ServerPoolColumn with glass styling and FM stagger"
```

---

## Task 7: SessionMetrics

**Files:**
- Modify: `src/components/SessionMetrics.tsx`

Key changes:
- Download bytes icon: `text-orange-400` → `text-cyan-400`
- Upload bytes icon: `text-slate-400` → `text-amber-400`
- Timer icon: `text-amber-400` → `text-cyan-400` (session = download-accent themed)
- Data container: add `glass-inset` class
- Event dots: `bg-amber-400` → `bg-cyan-400` for stream events
- Wrap the uptime number with FM `<motion.span>` for count-up feel
- Add FM stagger on event list items

**Step 1: Apply color swaps and FM wrappers throughout the component**

**Step 2: Commit**

```bash
git add src/components/SessionMetrics.tsx
git commit -m "feat: redesign SessionMetrics with cyan/amber colors and FM animations"
```

---

## Task 8: ControlSurface — Complete Rewrite

**Files:**
- Modify: `src/components/ControlSurface.tsx`

This is the hero component. Two states: idle and running.

**IDLE STATE changes:**
- `gradient-border` wrapper: keep, but the gradient is now cyan→amber→cyan (defined in CSS Task 2)
- `glow-amber` → `glow-cyan` on the wrapper
- Standby icon: `text-amber-400` → `text-cyan-400`, background `amber-500/10` → `cyan-500/10`
- Badge: `bg-amber-500/10 text-amber-400` → `bg-cyan-500/10 text-cyan-400`
- ISP speeds: arrow directions keep meaning, but DL uses cyan text, UL uses amber text
- ISP test progress bar: `from-amber-500 to-orange-500` → `from-cyan-500 to-blue-500`
- **Launch button**: Complete redesign with FM:
  - Gradient: `from-cyan-600 via-blue-500 to-cyan-400` (was amber→orange→red)
  - FM `whileHover={{ scale: 1.01 }}` and `whileTap={{ scale: 0.98 }}`
  - Glow: `from-cyan-500 to-blue-500` blur
  - Shimmer overlay stays
  - Button text: "Launch Engine" with Flame icon

**RUNNING STATE changes:**
- Top border gradient: `from-emerald-500 via-cyan-500 to-emerald-500` (was emerald→amber→emerald)
- Mode label color stays white, uptime stays neutral
- Stop button: keep red scheme
- Border: `border-emerald-500/20` stays
- `glow-amber` → `glow-cyan`
- ISP test bar: cyan gradient
- Three-column grid: unchanged structurally (uses redesigned ThroughputColumn, ServerPoolColumn, SessionMetrics from Tasks 5-7)

**Step 1: Rewrite ControlSurface.tsx with all color swaps and FM wrappers**

Replace all amber references in the idle state with cyan. Keep ModeToggle import and usage identical. Wrap launch button with `<motion.button>`. Add `<motion.div>` for the running state entrance.

**Step 2: Verify it compiles**

```bash
cd frontend && npx tsc --noEmit
```

**Step 3: Commit**

```bash
git add src/components/ControlSurface.tsx
git commit -m "feat: redesign ControlSurface with cyan theme and FM launch button"
```

---

## Task 9: Dashboard — Complete Rewrite

**Files:**
- Modify: `src/components/Dashboard.tsx`

This is the largest component. Every card and panel needs the glass treatment and color swap.

**COLOR SWAPS throughout entire file:**
- Every `ArrowDownCircle` icon: `text-orange-400` → `text-cyan-400`
- Every `ArrowUpCircle` icon: `text-slate-400` → `text-amber-400`
- Download speed text: `text-orange-400` → `text-cyan-400`
- Upload speed text: `text-zinc-300`/`text-slate-300` → `text-amber-400`
- Sparkline gradient: `#f59e0b` → `#06b6d4`
- Sparkline stroke: `#f59e0b` → `#06b6d4`
- Usage card configs: update `iconColor` and `borderColor` but keep differentiated per-card accents:
  - Session: cyan (DL-themed) — `text-cyan-400`, `border-cyan-500/20`
  - Today: amber (UL-themed) — `text-amber-400`, `border-amber-500/20`
  - This Month: rose — keep
  - All Time: violet — keep
- Peak Performance icon: `text-orange-400` → `text-cyan-400`
- Peak DL text: `text-orange-400` → `text-cyan-400`
- Peak UL text: `text-slate-300` → `text-amber-400`
- ISP icon: `text-amber-400` → `text-cyan-400`
- Daily Usage download bar: `fill="#f97316"` → `fill="#06b6d4"`
- Daily Usage upload bar: `fill="#64748b"` → `fill="#f59e0b"`
- Daily Usage legend: download dot `bg-orange-500` → `bg-cyan-500`, upload dot `bg-slate-500` → `bg-amber-500`
- Top Providers: bars `from-purple-500 to-violet-400` — keep (neutral accent)
- ISP Speed chart: download line `stroke="#f59e0b"` → `stroke="#06b6d4"`, dots same
- ISP Speed chart: upload line `stroke="#94a3b8"` → `stroke="#f59e0b"`, dots same

**GLASS CARD changes:**
- Every `bg-forge-surface rounded-xl border border-forge-border` → `glass-card-hover`
- Where `card-hover` was used, the glass utility includes hover behavior
- The specific border color overrides (like `border-cyan-500/20` on usage cards) still apply as additional classes

**FRAMER MOTION changes:**
- Replace `animate-fade-in-up stagger-N` with FM `<motion.div>` wrappers:
  ```tsx
  <motion.div
    initial={{ opacity: 0, y: 12 }}
    animate={{ opacity: 1, y: 0 }}
    transition={{ delay: N * 0.06, duration: 0.4, ease: [0.4, 0, 0.2, 1] }}
  >
  ```
- Replace `animate-fade-in` on header with FM equivalent
- Usage grid: FM stagger on each card
- Data panel rows: FM stagger

**CHART TOOLTIPS:**
- All Recharts `<Tooltip>` contentStyle: `background: 'rgba(255,255,255,0.03)'`, `backdropFilter: 'blur(16px)'`, `border: '1px solid rgba(255,255,255,0.08)'`, `borderRadius: '12px'`

**Step 1: Apply all color swaps listed above systematically**

Go through the file top to bottom. Every `orange-400` used for download becomes `cyan-400`. Every `slate-400` used for upload becomes `amber-400`. Every `#f59e0b`/`#f97316` in charts becomes `#06b6d4`. Every `#94a3b8`/`#64748b` in charts becomes `#f59e0b`.

**Step 2: Replace all card containers with glass utilities**

**Step 3: Replace all CSS animation classes with FM motion.div wrappers**

**Step 4: Update chart tooltip styles to frosted glass**

**Step 5: Verify it compiles**

```bash
cd frontend && npx tsc --noEmit
```

**Step 6: Commit**

```bash
git add src/components/Dashboard.tsx
git commit -m "feat: redesign Dashboard with glass cards, cyan/amber palette, FM animations"
```

---

## Task 10: Charts Page

**Files:**
- Modify: `src/components/Charts.tsx`

**COLOR SWAPS:**
- Avg Download card: `border-orange-500/20` → `border-cyan-500/20`, icon bg `orange-500/10` → `cyan-500/10`, icon `text-orange-400` → `text-cyan-400`, value `text-orange-400` → `text-cyan-400`, hover gradient `from-orange-500` → `from-cyan-500`
- Avg Upload card: `border-slate-500/20` → `border-amber-500/20`, icon bg `slate-500/10` → `amber-500/10`, icon `text-slate-400` → `text-amber-400`, value `text-slate-400` → `text-amber-400`, hover gradient `from-slate-500` → `from-amber-500`
- Range selector active: `bg-amber-500 text-zinc-950 shadow-amber-500` → `bg-cyan-500 text-zinc-950 shadow-cyan-500`
- Chart header icon: `bg-amber-500/10 text-amber-400` → `bg-cyan-500/10 text-cyan-400`
- Throughput chart gradients: download `#f59e0b` → `#06b6d4`, upload `#94a3b8` → `#f59e0b`
- Throughput chart strokes: same as gradients
- Custom tooltip: download `text-orange-400` → `text-cyan-400`, upload `text-slate-400` → `text-amber-400`, tooltip border `border-amber-500/30` → `border-cyan-500/30`
- Legend dots: download `bg-amber-500` → `bg-cyan-500`, upload `bg-slate-400` → `bg-amber-500`
- Daily usage bars: download `fill="#f59e0b"` → `fill="#06b6d4"`, upload `fill="#94a3b8"` → `fill="#f59e0b"`
- Speed test scatter: download `fill="#f59e0b"` → `fill="#06b6d4"`, upload `fill="#94a3b8"` → `fill="#f59e0b"`

**GLASS:**
- All card containers → `glass-card-hover`
- Tooltip container → glass styling

**FM:**
- Summary stat cards: FM stagger entrance
- Chart reveal: FM fade-in with slight y offset

**Step 1: Apply all color and glass changes**

**Step 2: Add FM wrappers**

**Step 3: Commit**

```bash
git add src/components/Charts.tsx
git commit -m "feat: redesign Charts page with cyan/amber palette and glass cards"
```

---

## Task 11: ThrottleLog Component

**Files:**
- Modify: `src/components/ThrottleLog.tsx`

**Changes:**
- Card container → `glass-card`
- Table rows: add `hover:bg-white/[0.02]` (already exists) — keep
- Download direction icon: `text-orange-400` → `text-cyan-400`, text same swap
- Upload direction icon: `text-slate-400` → `text-amber-400`, text same swap
- Active row border: keep `border-l-red-500`
- Header icon backgrounds: keep emerald/red contextual
- Loading spinner: wrap with FM rotation
- Empty state: FM entrance

**Step 1: Apply color swaps and glass container**

**Step 2: Commit**

```bash
git add src/components/ThrottleLog.tsx
git commit -m "feat: redesign ThrottleLog with glass styling and color updates"
```

---

## Task 12: TrafficFlow Canvas Colors

**Files:**
- Modify: `src/utils/trafficFlowRenderer.ts`

**Changes:**
- Download accent color constant: `#f59e0b` → `#06b6d4`
- Upload accent color constant: `#94a3b8` → `#f59e0b`
- Node background: `#18181b` → `#111113` (forge-surface updated)
- Pipe/particle colors for download: amber→cyan
- Pipe/particle colors for upload: slate→amber
- Center node border: update to match new scheme
- Labels: download speed text color → cyan, upload speed text color → amber

**Step 1: Search for all hex color constants in the file and update them**

Look for these patterns and replace:
- `#f59e0b` → `#06b6d4` (download accent)
- `#94a3b8` → `#f59e0b` (upload accent)
- `#18181b` → `#111113` (surface bg)
- Any `orange` CSS color references → cyan equivalents
- Keep `#22c55e` (emerald/healthy) unchanged
- Keep `#ef4444` (red/error) unchanged

**Step 2: Commit**

```bash
git add src/utils/trafficFlowRenderer.ts
git commit -m "feat: update traffic flow canvas to cyan download / amber upload palette"
```

---

## Task 13: Provider Color Palette

**Files:**
- Modify: `src/utils/providerGrouping.ts`

**Changes:**
- The 16-color palette was all amber/orange/red shades. Replace with a broader, more distinct palette that includes cyan/blue tones for download providers:

```typescript
const COLORS = [
  '#06b6d4', '#0ea5e9', '#3b82f6', '#6366f1', '#8b5cf6',
  '#a855f7', '#d946ef', '#ec4899', '#f43f5e', '#f59e0b',
  '#84cc16', '#22c55e', '#14b8a6', '#0891b2', '#f97316',
  '#64748b',
]
```

This gives download provider bars a varied but cohesive look across the dashboard.

**Step 1: Replace the COLORS array**

**Step 2: Commit**

```bash
git add src/utils/providerGrouping.ts
git commit -m "feat: diversify provider color palette for redesigned dashboard"
```

---

## Task 14: Schedule Page

**Files:**
- Modify: `src/components/Schedule.tsx`

**Changes:**
- All card containers → `glass-card` or `glass-card-hover`
- Form inputs: `bg-forge-raised border-forge-border` → `glass-inset` with `rounded-xl`
- Day checkboxes active: `bg-amber-500` → `bg-cyan-500`
- Save/Add buttons: amber gradients → cyan gradients
- Delete button: keep red
- Enabled schedule indicator: `bg-teal-400` → `bg-cyan-400`
- Download speed icon: `text-orange-400` → `text-cyan-400`
- Upload speed icon: `text-slate-400` → `text-amber-400`
- FM: stagger animation on schedule list items, spring on button presses

**Step 1: Apply glass, color, and FM changes**

**Step 2: Commit**

```bash
git add src/components/Schedule.tsx
git commit -m "feat: redesign Schedule page with glass forms and cyan palette"
```

---

## Task 15: Settings Page

**Files:**
- Modify: `src/components/Settings.tsx`

**Changes:**
- All section cards → `glass-card`
- Form inputs: add `glass-inset` background, `rounded-xl`, `focus:ring-cyan-500/30 focus:border-cyan-500/30`
- Save button: amber gradient → cyan gradient
- Test connection button: keep its current color but add FM `whileTap`
- Section header icons: keep their current accent colors (they differentiate sections)
- Add server URL input: `focus:ring-cyan-500/30`
- Success/error badges: keep emerald/red
- FM: wrap each settings section in `<motion.div>` with stagger

**Step 1: Apply glass, input styling, and FM changes**

**Step 2: Commit**

```bash
git add src/components/Settings.tsx
git commit -m "feat: redesign Settings page with glass inputs and cyan accents"
```

---

## Task 16: ServerHealth + ProviderAccordion

**Files:**
- Modify: `src/components/ServerHealth.tsx`
- Modify: `src/components/ProviderAccordion.tsx`

**ServerHealth changes:**
- Page container → `glass-card`
- Section toggle buttons: active uses cyan instead of amber
- Download section icon: `text-orange-400` → `text-cyan-400`
- Upload section icon: `text-slate-400` → `text-amber-400`
- Speed test button: amber → cyan

**ProviderAccordion changes:**
- Provider header row: `glass-card` with hover
- Expand/collapse: FM `<AnimatePresence>` with `<motion.div>` height animation
- Server rows: FM stagger on expand
- Healthy dot: keep emerald
- Blocked/error: keep red
- Speed bars: use provider color (from updated palette)
- Bytes text: download `text-orange-400` → `text-cyan-400`

**Step 1: Apply changes to both files**

**Step 2: Commit**

```bash
git add src/components/ServerHealth.tsx src/components/ProviderAccordion.tsx
git commit -m "feat: redesign ServerHealth and ProviderAccordion with glass and FM"
```

---

## Task 17: Updates Page

**Files:**
- Modify: `src/components/Updates.tsx`

**Changes:**
- All cards → `glass-card-hover`
- Check for updates button: amber → cyan gradient
- Apply update button: keep emerald/green
- Version info card: `glass-card`
- Update history list: FM stagger
- Auto-update toggle: `accent-amber-500` → `accent-cyan-500` (or custom toggle)
- Status badges: keep emerald (up to date) / amber (available)
- FM: entrance animations on cards

**Step 1: Apply glass and color changes**

**Step 2: Commit**

```bash
git add src/components/Updates.tsx
git commit -m "feat: redesign Updates page with glass cards and cyan buttons"
```

---

## Task 18: SetupWizard + EngineLog

**Files:**
- Modify: `src/components/SetupWizard.tsx`
- Modify: `src/components/EngineLog.tsx`

**SetupWizard changes:**
- Wizard container: `glass-strong` full-screen overlay
- Step indicators: active `bg-cyan-500`, inactive `bg-zinc-700`
- Form inputs: `glass-inset`, `focus:ring-cyan-500/30`
- Next/Complete buttons: cyan gradient
- FM: page transitions between steps with `<AnimatePresence>`

**EngineLog changes:**
- Container: `glass-inset`
- Terminal header icon: keep current
- Log entries: FM list animation
- Scroll container: subtle inner shadow

**Step 1: Apply changes to both files**

**Step 2: Commit**

```bash
git add src/components/SetupWizard.tsx src/components/EngineLog.tsx
git commit -m "feat: redesign SetupWizard and EngineLog with glass and FM transitions"
```

---

## Task 19: Type Check and Build Verification

**Files:** All frontend files

**Step 1: Run TypeScript type check**

```bash
cd frontend && npx tsc --noEmit
```

Fix any type errors (likely from FM `motion.div` vs `div` prop mismatches).

**Step 2: Run Vite build**

```bash
cd frontend && npm run build
```

Fix any build errors. Common issues:
- Tailwind v4 custom utility syntax errors in CSS
- Missing `@theme` variable references
- FM import paths

**Step 3: Run frontend tests**

```bash
cd frontend && npx vitest run
```

Fix any test failures. Tests may need updates if they assert on CSS class names that changed (e.g., `bg-forge-surface` → `glass-card`). The test mocking infrastructure (WebSocket, fetch) should be unaffected since no business logic changed.

**Step 4: Commit any fixes**

```bash
git add -A
git commit -m "fix: resolve type errors and test failures from UI redesign"
```

---

## Task 20: Docker Build + E2E Verification

**Files:** None (testing only)

**Step 1: Build and run in Docker locally**

```bash
cd /Users/tyler/wanthroughputdocker
docker compose build
docker compose up -d
```

**Step 2: Run E2E tests**

```bash
cd e2e && npx playwright test
```

E2E tests navigate to pages and check for text content. Since we didn't change any text or functionality, they should pass. If any fail:
- Check if tests relied on specific CSS classes or background colors
- Check if `getByText` selectors still match (text content unchanged)
- The Launch button E2E gotcha: uses `getByText` not `getByRole`, so overlay divs don't matter

**Step 3: Visual smoke test**

Open `http://localhost:7860` in browser. Check:
- [ ] Sidebar renders with cyan active state
- [ ] Ambient background light ribbons visible (very subtle)
- [ ] Dashboard loads with glass cards
- [ ] Control surface idle state: cyan "Launch Engine" button
- [ ] Start engine: running state shows cyan download, amber upload speeds
- [ ] Traffic flow canvas: cyan download particles, amber upload particles
- [ ] Charts page: cyan download lines, amber upload lines
- [ ] All cards have frosted glass effect
- [ ] Hover states show lift + inner glow
- [ ] Mobile responsive: hamburger menu works, cards stack properly
- [ ] No console errors

**Step 4: Stop Docker**

```bash
docker compose down
```

**Step 5: Commit if any fixes were needed**

```bash
git add -A
git commit -m "fix: post-E2E adjustments for UI redesign"
```

---

## Task 21: Final Polish Pass

**Files:** Various

After visual testing, do a polish pass:
- Ensure consistent border-radius (16px / `rounded-2xl` on all cards)
- Verify all charts have the glass tooltip style
- Check that no amber/orange download colors remain (search for `orange-400` in all tsx files — should only appear in provider-specific or non-download contexts)
- Check that no slate upload colors remain (search for `slate-400` in tsx files — should be zero)
- Verify FM animations are smooth, not janky (springs not too bouncy)
- Check dark-on-dark contrast — text should be readable
- Verify `font-mono` on all numeric values
- Remove any leftover CSS animation classes that were replaced by FM (`animate-fade-in-up`, `stagger-N`, etc.)

**Step 1: Search for stale color references**

```bash
cd frontend && grep -rn "orange-400" src/components/ --include="*.tsx"
cd frontend && grep -rn "slate-400" src/components/ --include="*.tsx"
cd frontend && grep -rn "animate-fade-in" src/components/ --include="*.tsx"
```

Any matches indicate missed swaps. Fix them.

**Step 2: Final commit**

```bash
git add -A
git commit -m "polish: final color consistency and animation cleanup"
```

---

## Quick Reference: Color Swap Cheat Sheet

Use this when editing any component. Find-and-replace within context:

| Pattern (old) | Replacement (new) | Context |
|---------------|-------------------|---------|
| `text-orange-400` | `text-cyan-400` | Download speed/icon text |
| `text-amber-400` (download) | `text-cyan-400` | Download labels |
| `text-slate-400` (upload) | `text-amber-400` | Upload speed/icon text |
| `bg-orange-500/10` | `bg-cyan-500/10` | Download icon backgrounds |
| `bg-amber-500/10` (DL) | `bg-cyan-500/10` | Download section backgrounds |
| `bg-slate-500/10` | `bg-amber-500/10` | Upload icon backgrounds |
| `border-orange-500/20` | `border-cyan-500/20` | Download-themed borders |
| `border-amber-500/20` (DL) | `border-cyan-500/20` | Download card borders |
| `from-amber-500` (DL) | `from-cyan-500` | Download gradients |
| `from-orange-500` | `from-cyan-500` | Download gradients |
| `shadow-amber-500` (DL) | `shadow-cyan-500` | Download shadows |
| `#f59e0b` (charts DL) | `#06b6d4` | Recharts download color |
| `#f97316` (charts DL) | `#06b6d4` | Recharts download alt |
| `#94a3b8` (charts UL) | `#f59e0b` | Recharts upload color |
| `#64748b` (charts UL) | `#f59e0b` | Recharts upload alt |
| `bg-forge-surface rounded-xl border border-forge-border` | `glass-card-hover` | Card containers |
| `animate-fade-in-up stagger-N` | `<motion.div>` with delay | Card entrances |
| `animate-breathe` | FM `animate={{ opacity: [...] }}` | Breathing dots |
| `animate-pulse` | FM equivalent or keep | Pulsing indicators |

**CAREFUL:** Not all `amber-400` references are download-related. In the running state header, "Reliable" mode text was amber but now becomes cyan. The brand "FloodTest" gradient text (`text-gradient-fire`) stays amber/fire. The Upload accent is NOW amber, so upload-specific things should use amber. Read context before swapping.

---

## Execution Notes

- **No functionality changes.** Every API call, WebSocket handler, state variable, data computation, and user interaction stays identical.
- **No new components.** Same file structure, same exports, same props interfaces.
- **Tailwind v4 breaking change:** `darkMode: 'class'` no longer exists. Since we're on a dark-only app with hardcoded dark backgrounds, this is fine — no conditional dark mode needed.
- **Tailwind v4 class compatibility:** Most Tailwind v3 utility classes work in v4. The main change is configuration (now in CSS). Custom utilities use `@utility` instead of `@layer utilities { .name { } }`.
- **Framer Motion bundle size:** ~30KB gzipped. Acceptable for a dashboard app.
- **Test impact:** Vitest tests mock fetch/WS and test component behavior, not visual styling. They should pass without changes unless they assert on specific CSS classes.
- **E2E impact:** Playwright tests use text selectors and page navigation. No visual assertions. Should pass unchanged.
