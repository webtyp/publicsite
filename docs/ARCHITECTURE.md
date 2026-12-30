# publicsite — architecture

## 1. Overview

`publicsite` turns the public part of an app's data into a static website. Three things are kept apart:

- **The source**: any copy of the app. A [`Source`](../snapshot.go) loads a [`Snapshot`](../snapshot.go) (brand,
  specialties, team, hours, holidays) holding only fields marked public; the module adds its own settings, sections,
  notices and photos.
- **The build**: [`BuildArtifacts`](../publish.go) renders the snapshot with `layout/landing` into `index.html`, the
  stylesheet, the script, JSON-LD, `llms.txt`, `sitemap.xml`, `robots.txt`, the logo and `img/<id>` photos.
- **The destination**: a [`SitePublisher`](../publish.go) fixed when the module is built
  (`Publish(files, message) (Publication, error)`). The production server does not need the data, and the site stays up
  when the server is down.

## 2. Pieces

| Piece | File | Job |
|---|---|---|
| `Settings` (one record per organization, `OneRecordPerTenant`) | [definition.go](../definition.go) | domain, theme, colours, what search engines show (other names, text under the title, Google's code, map and Instagram addresses), `published`, `publish_requested_at`, `last_publication` (server only) |
| `Section`, `Image`, `PendingChange` | [definition.go](../definition.go) | ordered sections of the landing, their photos, and the changes the site has not gone out with |
| `Notice`, `NoticeImage`, `PublishedSite` | [definition.go](../definition.go), [facts.go](../facts.go) | what the place tells its visitors first, its photo, and what the site last went out with |
| `RenderLanding`, `SiteHTML`, `JSONLD`, `LLMsTxt` | [render.go](../render.go) | drawing |
| `PublishNow`, `WatchPublicModules`, `LastPublication` | [publish.go](../publish.go) | publishing |
| `backend.WorkerPublisher` | [backend/worker_publisher.go](../backend/worker_publisher.go) | upload to a Cloudflare Worker with static assets |
| screen | [ui/](../ui/module.go) | single «Website» screen: the live DOM preview in the site's own theme (`css.ThemeWithin`), as its visitors see it: with the drawer open, pressing a section opens it, and only that one is framed and carries a pencil (`layout/landing` `OnEdit`), and beside it a `SideDrawer` with sections, notices, settings and search engines, one step at a time: the list, or the form of the open section under a fixed line that names it and goes back; the tabs, unpublished changes, «Publish» and the last publication never scroll |

## 3. Flows

**Publish button.** «Publish», at the foot of the editor drawer ([ui/drawer_footer.go](../ui/drawer_footer.go)), updates the settings record with
`publish_requested_at` (texts «Publishing the site…» / «Site published», button busy while it runs). The Update rule
([rule_public_site_settings_update.go](../rule_public_site_settings_update.go)) sees that field, publishes, waits for
the result and saves `last_publication` («date · copy → address») in the same transaction. It refuses with a reason the
person can read: no publisher in this copy (`ErrNoPublisher`), `published` is off (`ErrNotPublished`), or the
destination's own refusal.

**Search engines.** [search.go](../search.go) writes everything a search engine reads, from the same snapshot: the title
`Name (other name) en City` (`SearchTitle`), the text under it, the share image (first cover photo), `WebSite` and the
place itself in JSON-LD (type from `Module.WithBusinessType`, address with its city, opening hours, map and profile),
`sitemap.xml` and `robots.txt`. The city is the organization's own field (`model.PublicCity`), not a setting of the site.
A `<` in any text is escaped inside JSON-LD, which travels in a `<script>`; an address that is not `https://` is left out.

**«Search engines» tab.** [ui/search_panel.go](../ui/search_panel.go) is a `view.FloatingCompanion` with a `Card`. It draws
the result with the same functions the page uses, follows the preview's snapshot (`PreviewView` hands it each one) and
saves each answer when the person leaves its box. Its settings fields have no input widget, so the «Site settings» form
does not repeat them. A check turns to ✓ from the data; the three that happen outside the app turn when their answer (code,
map link, profile address) is pasted.

**One address.** `backend.WorkerPublisher` serves the site on its first domain and redirects the others (`www`) to it with
a second small Worker, `<worker>-redirect`.

**Pending changes.** `WatchPublicModules` subscribes to the crud events of `publicsite`'s own tables and of every entity
that declares `PublicKind`, and records each change as a row in `public_site_pending_change`. The menu carries their count
and the foot of the drawer lists them; **Publish** delivers the site and clears the ones it read before building it. An
entity that does not declare `PublicKind` is never watched, even if a `Source` reads it.

**Facts go out by themselves.** A visitor acts on opening hours, closed days, the address or a notice, and nobody remembers
to press Publish for them. An entity says so with `PublicTiming: model.PublishedOnSave`; the notices always do.

```mermaid
flowchart TD
    A[A fact is saved] --> B{May the person publish the site?}
    B -- no --> C[It waits: «Approve» on its line]
    C -- approved --> D
    B -- yes --> D[Last published site + the approved facts]
    D --> E{Does the destination answer?}
    E -- yes --> F[On the site: its row is cleared]
    E -- no --> G[The «facts» task tries again every 5 minutes]
    G --> D
```

[facts.go](../facts.go) puts them on top of what the site last went out with (`PublishedSite`), so unpublished texts and
photos stay where they are, and a fact that waits stays as it was published, deleted ones included. «May publish» is
`WorksWithAllRecords` or more on `publicsite`. A site nobody has published yet, with other changes waiting, is not
published by a fact: the first time is a person's decision. Whoever saved is told what became of it (`TopicFacts…`, through
`WithNotices`); the «daily» task picks up what no event announced, such as holidays loaded by a task.

**Notices.** [notices.go](../notices.go) turns the coming holidays and closures (`ClosedDays`) and the place's own notices
into a `landing.Board`: a window as the visitor enters, once per visit, and a line at the top that opens it again. The page
carries every notice with its dates and the visitor's browser shows the ones of the day, so none needs a new publish to
appear or to leave. A closed day shows from 7 days before, also in the opening hours, `llms.txt` and
`openingHoursSpecification`. Closed days with no opening day between them are one notice
(`closedRuns`), which says when the place opens again; the other lists keep one row per day. A reason is public exactly as
typed; empty, the notice says none.

**Order of the sections.** `Section.Position` has no input: the editor shows «Position 2 / 6» with «Move up» and «Move
down» (`view.WithManualOrder`), a new section goes last, and the preview follows the section that moved. Server and
preview order through the same `SortByPosition`.

**Drafts.** A section is a draft until «Ready to publish» (`is_visible`) is ticked: the list says «Draft», the published site
and the preview's menu leave it out, and the preview draws it only while it is the one being edited (`landing.Section.AsDraft`).

**Who owns the site.** `WorkerPublisher` stores the name of the copy that published (`PUBLISHED_FROM`, a text binding
of the Worker). Another copy gets `ErrSiteOwnedByAnotherCopy` unless its `TakesOverFrom` names the owner.

## 4. Constraints

- Private by default: only fields with a `PublicRole` enter the snapshot (`model.ValidatePublic`, judged by
  `definitioncheck`).
- No client data in this repository: demo data lives in [seed/](../seed/).
- The live site at `/site` may be framed only by the same origin (`frame-ancestors 'self'`).
