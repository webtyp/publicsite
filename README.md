# publicsite
<img src="docs/img/badges.svg">

## Why This Exists

Every app has to show itself outside: a website with its services, team, hours and address. `publicsite` builds that
site from data the app already holds and publishes it as static files, so the site is a **compiled product of the
public part of the data**, never a window into the database.

- **Without it:** each app writes its own landing page, copies its data into it by hand and forgets to update it.
- **With it:** modules mark which fields are public ([`PublicKind` / `PublicRole`](https://github.com/webtyp/model/blob/main/public.go)),
  the admin edits sections and settings in the app, and [`PublishNow`](publish.go) uploads the result to a static host;
  opening hours, closed days and notices go out as soon as they are saved ([`WatchPublicModules`](publish.go)), the rest
  waits for the **Publish** button. Details: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Before You Start

- A `crud` app built with `appkit` (the module has its own tables: settings, sections, notices, their photos and the unpublished changes).
- To publish: a `SitePublisher`. The one shipped is [`backend.WorkerPublisher`](backend/worker_publisher.go) (a Cloudflare
  Worker with static assets, client `webtyp.com/cloudflareapi`); its token is a secret created by the deploy wizard
  (`goflare.SiteToken`), never written in `.env`.
- Only one copy of the app publishes a given site: the Worker remembers which copy did (`CopyName`), and another copy is
  refused unless it names the previous one in `TakesOverFrom`.

## Step-by-Step Guide

1. **Build the module** and tell it where the public data comes from ([`Source`](snapshot.go)):

```go
site, err := publicsite.New(db, ids, tenantID)
if err != nil {
	return err
}
site.WithSource(clinicSource{}) // LoadPublicSnapshot() (publicsite.Snapshot, error)
```

2. **Serve the live site** inside the app at `/site` (the admin preview frames it):

```go
site.MountPublicSite(router)
```

3. **Publish to a Worker**, and let the facts go out by themselves:

```go
site.WithPublisher(backend.WorkerPublisher{
	Client:     cloudflareapi.New(token),
	AccountID:  accountID,
	WorkerName: "clinic-site",
	Domains:    []string{"example.com", "www.example.com"},
	CopyName:   "office-server",
}, siteassets.Stylesheet).WithLog(log).WithNotices(d.Events, d.Notices) // tells people what became of what they saved
site.WatchPublicModules(subscriber, organization.Definition, businesscalendar.Definition)
```

4. **Screens:** the browser side lives in [`ui/`](ui/module.go): the preview and its drawer (sections, notices, settings,
   search engines), and at the foot of the drawer the **Publish** button with «Last publication» under it.

## Documentation Map

| Document | What it covers |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Data flow, publishing, who owns the site, the screens |
| [docs/TESTS.md](docs/TESTS.md) | Every test and the rule it proves |
| [docs/ui-reference/](docs/ui-reference/) | Mockups of screens not built yet |
