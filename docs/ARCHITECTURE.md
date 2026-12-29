# publicsite — architecture

## 1. Overview

`publicsite` turns the public part of an app's data into a static website. Three things are kept apart:

- **The source**: any copy of the app. A [`Source`](../snapshot.go) loads a [`Snapshot`](../snapshot.go) (brand,
  specialties, team, hours, holidays) holding only fields marked public; the module adds its own settings, sections and
  section photos.
- **The build**: [`BuildArtifacts`](../publish.go) renders the snapshot with `layout/landing` into `index.html`, the
  stylesheet, the script, JSON-LD, `llms.txt`, the logo and `img/<id>` photos.
- **The destination**: a [`SitePublisher`](../publish.go) fixed when the module is built
  (`Publish(files, message) (Publication, error)`). The production server does not need the data, and the site stays up
  when the server is down.

## 2. Pieces

| Piece | File | Job |
|---|---|---|
| `Settings` (one record per organization, `OneRecordPerTenant`) | [definition.go](../definition.go) | domain, theme, colours, SEO text, `published`, `publish_requested_at`, `last_publication` (server only) |
| `Section`, `Image`, `PendingChange` | [definition.go](../definition.go) | ordered sections of the landing, their photos, and unpublished changes awaiting Publish |
| `RenderLanding`, `SiteHTML`, `JSONLD`, `LLMsTxt` | [render.go](../render.go) | drawing |
| `PublishNow`, `WatchPublicModules`, `LastPublication` | [publish.go](../publish.go) | publishing |
| `backend.WorkerPublisher` | [backend/worker_publisher.go](../backend/worker_publisher.go) | upload to a Cloudflare Worker with static assets |
| screen | [ui/](../ui/module.go) | single «Website» screen: full-screen live DOM preview + floating `SideDrawer` for sections, site settings and publish |

## 3. Flows

**Publish button.** The button on «Public site» is a `view.ChosenButton` that updates the settings record with
`publish_requested_at` (texts «Publishing the site…» / «Site published», button busy while it runs). The Update rule
([rule_public_site_settings_update.go](../rule_public_site_settings_update.go)) sees that field, publishes, waits for
the result and saves `last_publication` («date · copy → address») in the same transaction. It refuses with a reason the
person can read: no publisher in this copy (`ErrNoPublisher`), `published` is off (`ErrNotPublished`), or the
destination's own refusal.

**Pending changes instead of auto-publish.** `WatchPublicModules` subscribes to the crud events of `publicsite`'s own tables (`public_site_settings`, `public_site_section`, `public_site_image`) and of every entity that declares `PublicKind`. Each change is recorded as a row in `public_site_pending_change` (module, entity, section kind, record id/label, added/updated/removed, actor `crud.Change.UserID`, timestamp) and never publishes automatically. The UI shows a red menu badge (`countbadge.Error`) and a collapsible list of pending changes; pressing **Publish** delivers the site and clears all pending change rows. An entity that does not declare `PublicKind` is never watched, even if a `Source` reads it.

**Who owns the site.** `WorkerPublisher` stores the name of the copy that published (`PUBLISHED_FROM`, a text binding
of the Worker). Another copy gets `ErrSiteOwnedByAnotherCopy` unless its `TakesOverFrom` names the owner.

## 4. Constraints

- Private by default: only fields with a `PublicRole` enter the snapshot (`model.ValidatePublic`, judged by
  `definitioncheck`).
- No client data in this repository: demo data lives in [seed/](../seed/).
- The live site at `/site` may be framed only by the same origin (`frame-ancestors 'self'`).
