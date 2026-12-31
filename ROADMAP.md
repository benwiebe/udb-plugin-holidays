# Holiday board roadmap

This is a proposed short-term order, not a release schedule. The aim is a mix of holidays observed by communities around the world and strong Canadian coverage, including distinctive regional celebrations. Each entry is a candidate for one or more boards; it is not a commitment to the proposed imagery or date rules.

Prioritize occasions that people actively celebrate or observe, have a recognizable cultural identity, and inspire a distinctive scene, countdown, or greeting. Being a public holiday, having a day off, or filling a gap on a map is not enough on its own. Regional celebrations are welcome when they meet those criteria; there is no goal to cover every province and territory. Commemorative or solemn observances can be considered separately if requested, rather than treated as festive boards.

The New Year countdown is implemented. Design and preview each new board before treating the ideas below as settled.

## First wave: broad reach and Canadian foundations

| Priority | Occasion | Candidate boards and character | Date considerations |
|---|---|---|---|
| 1 | Christmas | Countdown plus a warm, animated scene: lights, a tree, or a winter window. Consider secular and religious expressions separately rather than assuming one suits everyone. | December 25; configurable celebration period and timezone. Winter imagery should not be the only option worldwide. |
| 2 | Canada Day | Countdown and celebration: a Canadian colour palette and a flag-inspired or summer scene. Fireworks are an optional celebration treatment. | July 1; distinguish the calendar date from any observed day off. Newfoundland and Labrador also marks Memorial Day on July 1; do not obscure that distinct commemoration. |
| 3 | Ramadan and Eid al-Fitr | A quiet Ramadan scene with lanterns or a night sky, followed by a distinct Eid greeting or celebration. A countdown to the beginning can be optional; Ramadan is a month of observance, not simply a countdown to Eid. | Islamic lunar dates vary by community and may depend on announcements. Allow the user to provide or adjust dates; label calculated dates as estimates. |
| 4 | Lunar New Year | Countdown and celebration with lanterns, warm lights, and optional confetti. Explore culturally specific variants instead of presenting a single tradition as universal. | Lunisolar date changes annually; celebrations and calendar conventions vary. Choose and document the supported calendar and allow a date override. |
| 5 | Canadian Thanksgiving | A harvest scene and optional countdown, with a calm celebration-day state. | Second Monday in October; distinct from US Thanksgiving. |
| 6 | Diwali | A lights-focused scene, such as rows of diyas or glowing lanterns, with an optional countdown and greeting. | Dates and observances vary by tradition and location; support a clear calendar convention and user override. |

## Second wave: wider global and Canadian coverage

| Occasion | Candidate direction | Date or design considerations |
|---|---|---|
| Easter | Spring or Easter-themed scene and optional countdown. | Western and Orthodox dates can differ; make the tradition explicit. |
| Eid al-Adha | A distinct greeting or scene rather than reusing the Eid al-Fitr board unchanged. | Lunar date and local confirmation require the same override and estimate handling as Ramadan. |
| Hanukkah | A lights-based scene that can progress over the holiday; design with attention to candle order and timing before implementing. | Hebrew calendar; begins at sundown, spans multiple nights, and needs an explicit timezone and convention. |
| Holi | A colourful, animated decorative scene, potentially with an optional countdown. | Date and observance vary by region; allow overrides. |
| Halloween | Playful decorative scene and optional countdown. | October 31; widely enjoyed but not a statutory holiday. |

## Distinctive Canadian regional celebrations to explore

These are candidates for discussion, not commitments or an exhaustive list. Choose them for their cultural character and potential as display boards, rather than their status as days off.

| Occasion | Why it may fit | Design and date considerations |
|---|---|---|
| Fête nationale du Québec / Saint-Jean-Baptiste Day | A distinctive Québec celebration with recognizable local identity. | June 24; explore a festive scene and French-first greeting. |
| National Acadian Day | An opportunity for a vibrant Acadian celebration with its own identity. | August 15; research the traditions and symbolism before choosing a scene. |
| Nunavut Day | A territorial celebration worth exploring for a distinctive board. | July 9; seek local input and avoid generic or invented Inuit motifs. |
| National Indigenous Peoples Day | A celebration of First Nations, Inuit, and Métis cultures across Canada. | June 21; explore only with appropriate Indigenous input, without treating many distinct cultures as one visual style. |

Other regional occasions can be added when there is a clear connection to the plugin's purpose. Family Day and Ontario's Civic Holiday are not short-term candidates simply because they appear on the calendar. Names and observances can vary by place; verify relevant sources when designing a board. Where occasions share a date, make each independently selectable.

## Holiday-date datasource plan

Introduce a holiday-date datasource in this plugin when the next time-dependent board needs it. It resolves occurrences; boards decide how to render countdowns, observances, and celebrations. Consider moving general-purpose calendar functionality into Temporal later if other plugins need it.

- Provide a stable holiday identifier and occurrence window, timezone or local-date semantics, source/convention, and whether the date is estimated, confirmed, or supplied by the user. Explicit per-occurrence user overrides take precedence.
- Calculate fixed Gregorian dates and simple weekday rules offline. Use vetted calendar libraries for more complex calendars as needed, with documented conventions, supported ranges, and compatible licenses.
- Treat lunar dates that depend on local sightings or announcements as estimates until confirmed under the selected community's practice. Allow a user to replace those dates; do not imply a single date is authoritative for everyone.
- Consider optional user-selected iCalendar or CalDAV sources via Temporal's existing calendar capabilities. Define reliable event selection, missing-event behaviour, and date semantics before adopting a feed. Choose sources per holiday rather than requiring one global service.
- Cache the last usable online data, report stale or unavailable results, and refresh outside the render path. Offline calculations and user overrides should not require network access.
- UDB boards currently declare one datasource type. A board using the holiday-date datasource can use the render context's timestamp for current time; it cannot also independently request Temporal's current-time datasource under the existing contract. Keep the existing New Year board on current-time unless there is a reason to migrate it. A broader multi-datasource design is a separate Core decision.
- Test calculations against trusted published dates over multiple years, including leap years, timezone and daylight-saving boundaries, observance start and end, convention variants, overrides, stale data, and unavailable sources. Include preview controls for dates and phase transitions.

### Scheduling facts

Have each configured holiday-date datasource instance implement UDB's scheduling datasource capability, so playlist conditions and board overrides can target its selected holiday. Candidate facts (names and units to be finalized during implementation):

- `seconds_until_start`: a numeric countdown to the next occurrence, available before it starts, so a rule could bring a board forward shortly before midnight. Define what happens at the boundary and when the following occurrence becomes the next one.
- `observance_active`: whether the configured holiday's actual observance window is active.
- `celebration_active`: whether the configured display celebration window is active, which may extend past the observance and should have independently defined settings.
- A date certainty or status enum, so rules can distinguish an estimated date from a confirmed or user-supplied date when that distinction matters.

Define timezone, inclusive start and exclusive end, countdown units, and fact validity deadlines explicitly. Ensure facts and Core reevaluation support transitions at the intended thresholds even if the holiday board is not on screen; do not rely on rendering the board to update scheduling. Unknown, missing, expired, or untrustworthy dates should make dependent facts unavailable rather than produce misleading `false` or countdown values. Test overrides across thresholds, midnight, the end of each window, date overrides, stale feeds, and recovery. This will let the New Year board be scheduled precisely once it uses—or is paired with—the new datasource.

## Shared design and implementation work

- Keep boards grouped by holiday under `boards/`; extract shared utilities only when multiple boards need them. A holiday may have a countdown, a decorative scene, or both.
- Choose the datasource appropriate to each time-dependent board: Temporal current-time for simple clock-driven boards, or the holiday-date datasource for resolved occurrences. Keep calendar resolution separate from rendering and reuse Temporal capabilities where appropriate.
- Support local timezone, day and multi-day observance windows, and clear rollover behaviour. Use local calendar arithmetic for day boundaries and daylight-saving transitions.
- For dates that depend on religious or regional practice, document the convention and source, distinguish estimates from confirmed dates, and provide explicit user overrides. Do not silently present one community's date as universal.
- Keep countdowns optional where a holiday is better represented by an ongoing scene or a respectful greeting. Differentiate reflection and commemoration from celebrations.
- Extend the browser preview with representative dates and transitions for each board, including pre-event, event, end of observance, and year rollover. Test leap years, timezone boundaries, regional variants, and overrides.
- Keep text legible at 64×32 and make smaller-display behaviour explicit. Reuse plugin-library fonts and suitable existing icons; use procedural rendering for simple or animated elements. Ask for artwork when a scene needs an asset rather than generating new assets for the plugin.
- Consider language, regional settings, configurable celebration duration, and colour choices without requiring every board to expose every option from day one.

## References for date and context research

- [Government of Canada's federal general holidays](https://www.canada.ca/en/services/jobs/workplace/federal-labour-standards/vacations-holidays.html) — federal context; check each province and territory separately.
- [Newfoundland and Labrador government calendar](https://www.gov.nl.ca/gs/files/GNL2026_Calendar.pdf) — example of Memorial Day and Canada Day sharing July 1, and of local holiday variation.
- [Manitoba Education: Islam resource](https://www.edu.gov.mb.ca/k12/docs/support/world_religions/islam/foundational.pdf) — lunar dates and local moon-sighting variation.
