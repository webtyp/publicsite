# Tests

| Test | Rule |
|---|---|
| [TestSettings_OnlyOnePerTenant](../tests/publicsite_test.go) | A tenant can create public site settings only once; a second create is refused by crud (`OneRecordPerTenant`, `crud.ErrOneRecordOnly`) |
| [TestPublishButton_PublishesAndSavesWhereTheSiteWent](../tests/publish_button_test.go) | Publish (an update of `publish_requested_at`) publishes once and saves when, from which copy and to which address in `last_publication` |
| [TestPublishButton_RefusesWhenThePublishCannotHappen](../tests/publish_button_test.go) | No destination, Published off, or a refusing destination: the press is refused with the cause and nothing is saved |
| [TestSection_ValidatesKind](../tests/publicsite_test.go) | Section create/update rejects unsupported section kinds and accepts declared kinds |
| [TestNew_ValidatesDeps](../tests/publicsite_test.go) | New rejects nil DB, nil ID generator, or empty tenant ID |
| [TestBuildArtifacts_EmitsAllFiles](../tests/publish_test.go) | BuildArtifacts emits index.html, style.css, llms.txt and schema.json from public Snapshot |
| [TestPublishNow_RespectsIsPublishedFlag](../tests/publish_test.go) | PublishNow is a no-op when unpublished and delivers all artifacts when IsPublished is true, returning the publisher's Publication |
| [TestWatchPublicModules_ReactsOnlyToPublicEntities](../tests/publish_test.go) | WatchPublicModules subscribes only to public entities, records pending change rows with actor/section/label, and never auto-publishes |
| [TestWatchPublicModules_RecordsImageAndClearsOnPublish](../tests/publish_test.go) | Photo changes are recorded against their section, publish-only Settings updates are ignored, and PublishNow clears all pending changes |
| [TestSectionBody_AcceptsMarkdownSyntax](../tests/publish_test.go) | Section body validation accepts Markdown syntax (`##`, `**`, `*`, links, lists, `¡ ¿`) |
| [TestPublishNow_TheStaticSiteCarriesItsLogoAndLinksHomeToItsRoot](../tests/publish_test.go) | Brand with `LogoURL` + `LogoFile` → the logo file is published at that path and the name links to `/`, not `/site/` |
| [TestPublishNow_WithoutTheLogoFileThePageShowsNoLogo](../tests/publish_test.go) | `LogoURL` without `LogoFile` → the static page shows no logo rather than a broken one |
| [TestWorkerPublisher_TheFirstCopyThatPublishesOwnsTheSite](../tests/worker_publisher_test.go) | First publish to a new Worker → files deployed, domain attached, Worker keeps `PUBLISHED_FROM` = this copy; the same copy publishes again |
| [TestWorkerPublisher_AnotherCopyIsRefusedUntilItTakesTheSiteOver](../tests/worker_publisher_test.go) | Worker published by `office-server`, copy `demo-vps` publishes → ErrSiteOwnedByAnotherCopy and nothing uploaded; with `TakesOverFrom: "office-server"` → published, owner `demo-vps` |
| [TestWorkerPublisher_NeedsAClientAndACopyName](../tests/worker_publisher_test.go) | No Cloudflare client → ErrNoCloudflareClient; no copy name → ErrNoCopyName |
| [TestPreview_RedrawsWhenASectionSaveIsConfirmed](../tests/preview_test.go) | Saving a section redraws the site preview once the save is confirmed, without reopening the screen |
| [TestPreview_ShowsPendingBadgeAndList](../tests/preview_test.go) | Pending changes populate the red menu badge count and appear in the preview pending-changes summary |
| [TestRenderLanding_FollowsPositionAndTemplate](../tests/sections_test.go) | Sections render in position order, each by its template, with its own photos only |
| [TestSectionWithPhotos_IsNotDeleted](../tests/sections_test.go) | A section that still has photos is refused on delete; one without photos is deleted |
| [TestPublishNow_ShipsEverySectionPhoto](../tests/sections_test.go) | The published static site carries every uploaded photo under img/ and index.html points at it |
| [TestSectionPhotos_ListOnlyTheirOwn](../tests/sections_test.go) | A read filtered by section returns only its photos; an unfiltered read returns every photo of the site |
| [TestRenderLanding_RendersMarkdownBodySafely](../tests/sections_test.go) | Section Markdown body renders bold, italic, lists and safe links as DOM elements while escaping raw HTML and blocking unsafe URLs |
| [TestSitePage_FramedByItsOwnOriginOnly](../tests/serve_test.go) | The site page may be framed by the app's own origin and by no other: frame-ancestors 'self' with X-Frame-Options SAMEORIGIN |
| [TestSiteSnapshotJSON_RoundTripsPublicData](../tests/serve_test.go) | `/site/snapshot.json` serves the public Snapshot JSON and decodes cleanly with `webtyp/json` for the in-browser preview |
| [TestModulesSource_ProjectsDeclaredPublicFieldsAndRespectsShownWhenTrue](../tests/from_modules_test.go) | `ModulesSource` reads only declared `PublicKind` entities, filters rows by `PublicShownWhenTrue`, and maps `PublicRole` fields without module imports |
| [TestSectionTemplates_OpenKindValidationRenderAndSubpages](../tests/templates_test.go) | Registered open `SectionTemplate` kinds pass Section validation, render on the landing page, and emit extra static `PublicPage` artifacts |
| [TestKnownAsNameReachesTheHeaderTitleAndSearchEngines](../tests/known_as_test.go) | Settings `KnownAs: "El Hospitalito"` → under the brand in the header, page title `Name · El Hospitalito`, JSON-LD `alternateName`, llms.txt; without it the title is the name alone |
| [TestSectionUpdate_ChecksTheTypeOnlyWhenItChanges](../tests/section_update_test.go) | A text-only update (`Fields: ["body"]`, empty `Kind`) passes; changing `kind` to one that does not exist → error |
| [TestSiteScript_ServedLinkedAndPublished](../tests/site_script_test.go) | `WithScript(code)` → `/site/site.js` serves it as text/javascript and the live page links it; `PublishNow` ships `site.js` and `index.html` links `/site.js`; without a script `/site/site.js` → 404 |
| [TestScriptCarriesTheMenuToggle](../backend/siteassets/siteassets_test.go) | `siteassets.Script()` contains the sitenav menu toggle (`__sitenavInit`, `sitenav-menu`) |
| [TestStylesheetAndSpriteAreBuilt](../backend/siteassets/siteassets_test.go) | `siteassets.Stylesheet()` is not empty and `siteassets.Sprite()` is a hidden `<svg>` |
| [TestStylesheetCarriesTheBaseReset](../backend/siteassets/siteassets_test.go) | The site sheet carries the base reset (`[hidden]`, `body`, `--font-sans`): no serif text, no visible sprite band |
