# Corporate Internal Operations - Visual Design System Directive

## 1. Core Color Palette (Cyberpunk Command Center - Dark Mode Only)
All UI elements must strictly map to these CSS variables / Tailwind color classes. Do not introduce arbitrary colors.

* **Background (Primary):** `#030712` (Slate-950) - Deep canvas background.
* **Background (Surface/Tiles):** `#0b1329` / `#111827` (Gray-900) - For video blocks and control panels.
* **Borders (Default):** `#1f2937` (Gray-800) - Crisp, ultra-thin container dividers.
* **Accent / Active State:** `#10b981` (Emerald-500) - Represents healthy connectivity, online users, and active media tracks.
* **Muted Text / Placeholders:** `#9ca3af` (Gray-400) - For labels, user metrics, and timestamps.
* **Alert / Disconnect State:** `#ef4444` (Red-500) - Exclusively for the "Leave" action or muted microphones.

## 2. Geometry & Spatial Layout Rules
* **Borders:** All borders must be exactly `1px solid`. Use subtle opacity transitions (`border-slate-800/60`).
* **Corner Radii:** Avoid aggressive circles. Use sharp, professional rounding:
    * Video Grid Tiles: `12px` (`rounded-xl`)
    * Control Buttons/Badges: `6px` (`rounded-md`)
* **Padding & Gaps:** Maintain absolute symmetry using a strict 4-pixel grid cadence:
    * Video Grid Gap: `16px` (`gap-4`)
    * Inside Card Padding: `12px` (`p-3`) or `16px` (`p-4`)

## 3. Typography Hierarchy
* **Font Family:** Prioritize clean, high-performance sans-serif system fonts: Inter, SF Pro Display, or system-ui.
* **System Status/Labels:** Use monospace (`font-mono`) in uppercase for technical identifiers, like user IDs (`USER-1K4QDU`) or room types (`ROOM_TYPE: VIDEO`).
* **Font Weights:** Keep titles semi-bold (`font-semibold`); keep secondary status labels regular (`font-normal`) and track information small (`text-xs`).

## 4. Specific Component Blueprints

### A. The Video Grid Slot
* Every remote participant video block must be wrapped in an individual container card with a relative layout position.
* The raw `<video>` element must use `object-cover` so it perfectly maps to its frame layout without black bars inside the box.
* The Participant Identity Badge must sit as a floating overlay positioned at the bottom-left corner (`absolute bottom-3 left-3`), styled with a blurred translucent backdrop: `bg-slate-950/70 backdrop-blur-md px-2.5 py-1 rounded-md text-xs font-mono`.

### B. Active Audio Indicator
* When a participant speaks (`participant.isSpeaking` is true), do not flash distracting animations. Apply a subtle border color interpolation change to their parent video card wrapper: transform the border color from standard Gray-800 straight to `border-emerald-500`. Add a smooth transition constraint: `transition-all duration-200`.

### C. System Telemetry Sidebar
* Allocate a distinct 300px sidebar panel on the left or right side of the screen layout. 
* This panel acts as an IT Ops monitoring station. It features a vertical scrollable list tracking connected peer nodes, local latency values, packet transmission states, and real-time AI transcription logs.