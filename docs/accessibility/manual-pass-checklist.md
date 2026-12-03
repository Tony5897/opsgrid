# Manual accessibility pass checklist

Use this checklist for the human WCAG 2.2 AA pass. Automated axe coverage remains part of the test suite; these checks cover keyboard and screen-reader behavior that automation cannot establish. Do not mark the evidence ledger complete until both assistive-technology columns have been filled and any blocking findings have been resolved.

## Test setup

- Use the production-like app at `http://localhost:8080` with the seeded demo data.
- Test desktop flows at 1280 × 720 or larger with default browser zoom, then repeat at 200% zoom and 320 CSS px reflow where applicable.
- Run each row with NVDA + Firefox on Windows and VoiceOver + Safari on macOS.
- Use `dana` for dispatcher screens, `owen` for owner-only screens and `maria` for the technician permission view. All demo passwords are `opsgrid-dev-password`.
- Record `Pass`, `Fail` or `N/A` in each result column. Add the date, browser/assistive-technology versions and an issue link or explanation in Notes.

## Global checks

| Check | Expected result | NVDA + Firefox | VoiceOver + Safari | Notes |
|---|---|---|---|---|
| Page title, language and landmarks | The document language is announced; banner, navigation and main landmarks are distinct; every page has a useful title and one level-one heading. | | | |
| Keyboard order and focus visibility | Tab and Shift+Tab follow the visual order; focus is always visible, unobscured and never trapped outside an open modal. | | | |
| Skip link | The first keyboard focus exposes “Skip to main content”; activation moves focus into the main landmark. | | | |
| Zoom and reflow | At 200% zoom and 320 CSS px, content remains usable without two-dimensional scrolling except for data tables. | | | |
| Text spacing | Increased line, paragraph, letter and word spacing does not clip or overlap content. | | | |
| Color and non-color cues | Status, priority, errors and selection are conveyed by text or icon as well as color. | | | |
| Reduced motion | With reduced motion enabled, focus, navigation and status changes remain understandable without unnecessary animation. | | | |
| Offline and error feedback | Network loss and request failures are announced once, include actionable text and do not strand focus. | | | |

## Screen and flow checks

| Screen or flow | Keyboard and screen-reader checks | NVDA + Firefox | VoiceOver + Safari | Notes |
|---|---|---|---|---|
| Landing and sign-in | The OpsGrid heading and status copy are announced; Sign in has an accessible name and activates with Enter/Space; a failed sign-in alert is announced once. | | | |
| Organization chooser | Signed-in identity and organization memberships are announced in a meaningful order; organization links include name and role; focus is preserved after returning from an organization. | | | |
| Application shell | Sidebar collapse, mobile navigation, organization switcher, account menu, theme and density controls expose name, role, state and current value; Escape closes menus and returns focus to the trigger. | | | |
| Overview | Heading, summary cards, open-work list and recent activity have meaningful structure; links distinguish their destinations; loading, empty and error states are announced. | | | |
| Ctrl/⌘K page jumper | The dialog announces its name and instructions; focus moves to the combobox; arrow keys change the active option; Enter navigates; Escape closes and restores focus; filtered counts and no-results state are announced. | | | |
| Work-orders list | Heading, filters, table headers, status/priority text and work-order links are announced; keyboard users can reach Create work order and every row action without relying on pointer hover. | | | |
| Create work order | Dialog focus is contained and initially useful; labels and required state are announced; validation errors are linked to fields; submission state is announced; close returns focus to the opener. | | | |
| Work-order detail | Work-order number, title, customer, site, priority and status are announced in order; only valid lifecycle actions appear; activating an action announces the resulting state; the cancel confirmation describes consequences and restores focus. | | | |
| Work-order notes | Existing notes have author/time context; the note field has a persistent label; validation and submission results are announced without moving focus unexpectedly. | | | |
| Customers list | Heading, create action, table headers and customer rows are announced; loading, empty, forbidden and error states are distinguishable. | | | |
| Sites list | Heading, table headers and site rows are announced; customer/location relationships are understandable without visual position alone; shared feedback states are announced. | | | |
| Assets list | Heading, table headers, asset identity/status and related site are announced; shared feedback states are announced. | | | |
| Audit log (owner) | The append-only description is announced; table headers associate with cells; actor, action, entity, timestamp and request ID are understandable when navigating by table commands. | | | |
| Permission-gated navigation | Dana, Owen and Maria hear only links their roles may open; direct access to a forbidden route produces a clear state without exposing hidden data. | | | |
| Placeholder routes | Dispatch, Schedule, Reports, Team, Settings and Platform Health identify themselves as unavailable/planned without presenting inactive controls as working features. | | | |
| Responsive/mobile shell | At narrow width, the menu trigger announces expanded state; the navigation sheet traps focus while open, closes with Escape and returns focus to its trigger; targets remain operable. | | | |

## Completion record

| Item | Value |
|---|---|
| Tester | |
| Date | |
| NVDA version | |
| Firefox version | |
| VoiceOver/macOS version | |
| Safari version | |
| Open issues | |
| Retest date | |
| Final outcome | |
