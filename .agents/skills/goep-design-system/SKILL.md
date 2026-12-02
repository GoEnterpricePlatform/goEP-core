---
name: goep-design-system
description: Inspect, build, or audit GoEP web interfaces while keeping shared layouts, components, and visual conventions consistent across modules.
---

# GoEP Design System

Use this skill for interface work anywhere in GoEP, including module-specific pages and visual audits. Treat the existing application as the source of truth: do not introduce arbitrary colors, spacing, typography, borders, or interaction patterns when established conventions or reusable components already serve the need.

## Project references

These are confirmed locations in the current GoEP repository; re-check them when the project structure changes:

- Shared web UI: `addons/web-app/src/ui/components/` and `addons/web-app/src/ui/layouts/`.
- Shared CSS entry point: `addons/web-app/src/css/app.css`.
- Generated CSS served by the app: `addons/web-app/resources/static/css/app.css`. Treat this as build output; make source changes in the CSS entry point or relevant templates instead.
- GoEP is a Go application. Its web UI uses `templ` templates and Tailwind CSS (currently v4); do not assume a JavaScript framework or a separate token package.
- Module-specific UI and assets live under their respective `addons/<module>/` directories. Inspect the target module's templates, styles, manifest, and integration with shared UI before deciding where a change belongs.

The current shared UI includes `Header`, `DashboardHeader`, `Sidebar`, form fields, and page layouts. Search for the exact component or an equivalent before creating another. Existing pages commonly use a restrained black, white, and zinc palette, Tailwind spacing and typography utilities, rounded-lg controls, and zinc borders. These are observations to verify against current source, not permission to hard-code a new specification or override newer conventions.

For `<select>` controls, keep a clear, consistent gap between the dropdown chevron and the right border. Native indicators can sit too close to the edge; when that happens, hide only the native indicator, overlay a decorative chevron inset from the edge, and reserve matching right padding for option text. Keep the native `<select>` itself for keyboard and form behavior.

## Workflow

1. Read applicable `AGENTS.md` instructions and inspect the target module's current page, its layout, nearby templates/styles, and related routes or integration points.
2. Inspect shared components and the CSS source for existing patterns, tokens, and variants. Reuse or extend shared UI for cross-module conventions; keep genuinely specialized components in the module that owns them. Do not duplicate shared headers, navigation, forms, buttons, or other established UI.
3. For relevant HTML, CSS, or browser-platform changes, consult the available `modern-web-guidance` skill. Preserve GoEP's existing templ, Tailwind, and build conventions. If no centralized token exists for a needed value, first reuse the closest established convention; add or change a shared token only when the task justifies a system-wide decision.
4. Implement the smallest coherent change that fits the shared visual identity. Module-specific layouts are fine when the functionality calls for them, while shared interaction and visual conventions should remain consistent.
5. Verify the affected interface at narrow and wide viewport sizes, and inspect semantic structure, keyboard focus, contrast, and relevant interaction states (such as hover, focus, disabled, loading, validation, error, or success). Use the browser to inspect the running app when available and useful; first check the repository's documented run instructions, such as `Taskfile.yml`, rather than assuming a command or route. If visual inspection cannot be done, state that limitation and verify what is possible from source.
6. When the request is exclusively an audit or analysis, do not modify project code. Report inconsistencies with their locations and explain which shared convention or component would resolve them.

## Global rules

- Write repository-authored documentation, CLI output, code comments, and generated templates in English. Keep localized text in the appropriate `i18n/<locale>/` catalogs; Spanish belongs only in Spanish i18n catalogs.
- All modules follow the shared GoEP visual identity and use centralized tokens or established utilities where available.
- Inspect before creating; reuse shared UI whenever it fits.
- Keep component ownership clear: shared conventions belong in shared UI, specialized behavior belongs with its module.
- Keep page headers, navigation, forms, buttons, and interactions consistent. Depart from shared layouts only for a functional reason.
- Every user action that sends a request to the backend—through a native form, Datastar, `fetch`, or another client request—must immediately show a clear loading state and prevent duplicate requests. Disable the submit/action control while the request is in flight and show a spinner with concise progress text; guard the request itself against a second submission. Preserve validation and error feedback, and do not enter loading state when client-side validation cancels the action. If the request can fail without navigating or replacing the view, clear the loading state and re-enable the control on failure.
- Do not claim visual verification unless the rendered interface was actually inspected.
