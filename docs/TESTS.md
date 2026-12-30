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
| [TestDraft_TheListSaysItAndTheSiteLeavesItOut](../tests/drafts_test.go) | A section not «Ready to publish» → «Draft» in the editor's list, absent from the published site and from the preview's menu |
| [TestPreview_ShowsPendingBadgeAndList](../tests/preview_test.go) | Pending changes populate the red menu badge count and appear in the preview pending-changes summary |
| [TestRenderLanding_FollowsPositionAndTemplate](../tests/sections_test.go) | Sections render in position order, each by its template, with its own photos only |
| [TestSectionWithPhotos_IsNotDeleted](../tests/sections_test.go) | A section that still has photos is refused on delete; one without photos is deleted |
| [TestPublishNow_ShipsEveryPhoto](../tests/sections_test.go) | The published static site carries every uploaded photo under img/ and index.html points at it |
| [TestSectionPhotos_ListOnlyTheirOwn](../tests/sections_test.go) | A read filtered by section returns only its photos; an unfiltered read returns every photo of the site |
| [TestRenderLanding_RendersMarkdownBodySafely](../tests/sections_test.go) | Section Markdown body renders bold, italic, lists and safe links as DOM elements while escaping raw HTML and blocking unsafe URLs |
| [TestSitePage_FramedByItsOwnOriginOnly](../tests/serve_test.go) | The site page may be framed by the app's own origin and by no other: frame-ancestors 'self' with X-Frame-Options SAMEORIGIN |
| [TestSiteSnapshotJSON_RoundTripsPublicData](../tests/serve_test.go) | `/site/snapshot.json` serves the public Snapshot JSON and decodes cleanly with `webtyp/json` for the in-browser preview |
| [TestModulesSource_ProjectsDeclaredPublicFieldsAndRespectsShownWhenTrue](../tests/from_modules_test.go) | `ModulesSource` reads only declared `PublicKind` entities, filters rows by `PublicShownWhenTrue`, and maps `PublicRole` fields without module imports |
| [TestSectionTemplates_OpenKindValidationRenderAndSubpages](../tests/templates_test.go) | Registered open `SectionTemplate` kinds pass Section validation, render on the landing page, and emit extra static `PublicPage` artifacts |
| [TestKnownAsNameReachesTheHeaderTitleAndSearchEngines](../tests/known_as_test.go) | Settings `KnownAs: "El Hospitalito"` → under the brand in the header, page title `Name (El Hospitalito)`, JSON-LD `alternateName`, llms.txt; without it the title is the name alone |
| [TestSectionUpdate_ChecksTheTypeOnlyWhenItChanges](../tests/section_update_test.go) | A text-only update (`Fields: ["body"]`, empty `Kind`) passes; changing `kind` to one that does not exist → error |
| [TestSiteScript_ServedLinkedAndPublished](../tests/site_script_test.go) | `WithScript(code)` → `/site/site.js` serves it as text/javascript and the live page links it; `PublishNow` ships `site.js` and `index.html` links `/site.js`; without a script `/site/site.js` → 404 |
| [TestScriptCarriesTheMenuToggle](../backend/siteassets/siteassets_test.go) | `siteassets.Script()` contains the sitenav menu toggle (`__sitenavInit`, `sitenav-menu`) |
| [TestStylesheetAndSpriteAreBuilt](../backend/siteassets/siteassets_test.go) | `siteassets.Stylesheet()` is not empty and `siteassets.Sprite()` is a hidden `<svg>` |
| [TestStylesheetCarriesTheBaseReset](../backend/siteassets/siteassets_test.go) | The site sheet carries the base reset (`[hidden]`, `body`, `--font-sans`): no serif text, no visible sprite band |
| [TestSearchEngines_ReadTheNamesTheCityAndThePlace](../tests/search_test.go) | A clinic with two other names, city, hours, photo and guide answers → title `Name (First other name) en City`, `og:image`, `og:site_name`, Google's code, photo text; JSON-LD is a `MedicalClinic` with its address in parts, map, profile and only the hours that say a day and both times, plus a `WebSite`; no text closes the `<script>` |
| [TestSearchEngines_FindTheSitemapFromRobotsTxt](../tests/search_test.go) | With a domain → `robots.txt` names `sitemap.xml`, which lists the home page; without one → neither file |
| [TestSearchEngines_NeverGetAnIncompleteAddress](../tests/search_test.go) | `javascript:` or an address without `https://` → no `hasMap` nor `sameAs`; a place with no address is an `Organization` |
| [TestSearchPanel_ShowsTheResultWhileTypingAndSavesOnLeaving](../tests/search_panel_wasm_test.go) | Typing the description changes the search result at once; it is saved on leaving the box, not before |
| [TestSearchPanel_AddsAndRemovesTheNamesPeopleUse](../tests/search_panel_wasm_test.go) | A typed name is added trimmed and the box empties; removing the first one leaves the next as the name in the title |
| [TestSearchPanel_TakesTheCodeOutOfWhatGoogleGives](../tests/search_panel_wasm_test.go) | The whole `<meta>` tag → only its code; `javascript:alert(1)` as a map → refused; `maps.app.goo.gl/abc` → saved with `https://` |
| [TestDemo_ChangesAndPublishesLikeTheApp](../tests/demo_test.go) | The demo's settings hold the colours it shows and a last publication; a colour change is stored and counted as unpublished; publishing clears the count and says where the site went |
| [TestSettings_RefuseAnUnknownThemeOrColor](../tests/demo_test.go) | A theme nothing draws, or a colour that is not `#RRGGBB`, is refused; no colour is accepted |
| [TestPublishButton_SaysTheLastPublicationUnderIt](../tests/publish_footer_wasm_test.go) | «Last publication» is a line under «Publish», hidden while there is none, and says the new one at once |
| [TestUnpublishedChanges_TheListOpensAndCloses](../tests/publish_footer_wasm_test.go) | The list of unpublished changes opens over its button and closes with the same button, Esc, a press outside, or publishing |
| [TestSettings_AnEmptyColorShowsTheOneTheSiteHas](../tests/demo_test.go) | A colour field left empty shows the colour the site has then: the framework theme's |
| [TestClosedDays](../tests/closed_days_test.go) | Coming holidays and closures → one closed day per date, sorted; past days, weekdays that never open and bad dates are left out |
| [TestClosedDay_IsSaidEverywhere](../tests/closed_days_test.go) | A closure → the window, the line at the top, a «Cerrado» row in the hours, `llms.txt` and `openingHoursSpecification` for search engines all say it |
| [TestClosedDays_InARowAreOneNotice](../tests/closed_days_test.go) | Closed days in a row → one notice with the span, the reasons and the day it opens again; an opening day between makes two; without hours, no promise |
| [TestNotices_NoneDrawNothing](../tests/closed_days_test.go) | No closed day and no notice → neither window nor line on the page |
| [TestNotices_InTheEditorOnlyTheOnesOfToday](../tests/closed_days_test.go) | The editor's page draws only the notices a visitor would see today |
| [TestSnapshot_KnowsItsDay](../tests/closed_days_test.go) | A snapshot says which day it was built, for the editor and the page |
| [TestFacts_GoOutWhenSavedAndTakeNothingElseWithThem](../tests/facts_test.go) | A closure saved by somebody who may publish → on the site at once; an unpublished text stays unpublished |
| [TestFacts_WaitForApprovalAndGoOutAlone](../tests/facts_test.go) | Saved by somebody who may not publish → waits and says so; approved → goes out, and only that one |
| [TestFacts_AnUnapprovedDeletionChangesNothing](../tests/facts_test.go) | A closure deleted without approval stays on the site |
| [TestPendingChange_OnlyAFactIsApproved](../tests/facts_test.go) | Approving a text or changing any other field of a pending change → refused |
| [TestFacts_AreTriedAgainWhenTheDestinationIsDown](../tests/facts_test.go) | The destination does not answer → the person is told, and the «facts» task publishes it later |
| [TestFacts_NeverPublishASiteForTheFirstTimeWithOtherChanges](../tests/facts_test.go) | A site that never went out, with other changes waiting → a fact does not publish it |
| [TestFacts_TheDailyTaskFindsWhatNobodyAnnounced](../tests/facts_test.go) | A holiday stored with no event → the «daily» task publishes it; nothing new → no publish |
| [TestNotice_GoesOutWithItsPhoto](../tests/facts_test.go) | A notice and its photo go out by themselves; the photos of unpublished sections do not |
| [TestDemo_ApprovingLetsOutOnlyThatChange](../tests/notices_tab_test.go) | Approving the demo's waiting closure clears that change and leaves the others waiting for Publish |
| [TestNotices_TheListSaysWhenVisitorsSeeEachOne](../tests/notices_tab_test.go) | A notice of today, a coming one and one that is over → the list says «now», «from» and «over» |
