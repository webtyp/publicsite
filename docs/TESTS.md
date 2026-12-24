# Tests

| Test | Rule |
|---|---|
| [TestSettings_OnlyOnePerTenant](../tests/publicsite_test.go) | A tenant can create public site settings only once; a second create is rejected with conflict |
| [TestSection_ValidatesKind](../tests/publicsite_test.go) | Section create/update rejects unsupported section kinds and accepts declared kinds |
| [TestNew_ValidatesDeps](../tests/publicsite_test.go) | New rejects nil DB, nil ID generator, or empty tenant ID |
| [TestBuildArtifacts_EmitsAllFiles](../tests/publish_test.go) | BuildArtifacts emits index.html, style.css, llms.txt and schema.json from public Snapshot |
| [TestPublishNow_RespectsIsPublishedFlag](../tests/publish_test.go) | PublishNow is a no-op when unpublished and delivers all artifacts when IsPublished is true |
| [TestWatchPublicModules_ReactsOnlyToPublicEntities](../tests/publish_test.go) | WatchPublicModules subscribes only to entities declaring PublicKind != PublicNone and ignores private tables |
| [TestPreview_RedrawsWhenASectionSaveIsConfirmed](../tests/preview_test.go) | Saving a section redraws the site preview once the save is confirmed, without reopening the screen |
| [TestRenderLanding_FollowsPositionAndTemplate](../tests/sections_test.go) | Sections render in position order, each by its template, with its own photos only |
| [TestSectionWithPhotos_IsNotDeleted](../tests/sections_test.go) | A section that still has photos is refused on delete; one without photos is deleted |
| [TestPublishNow_ShipsEverySectionPhoto](../tests/sections_test.go) | The published static site carries every uploaded photo under img/ and index.html points at it |
| [TestSectionPhotos_ListOnlyTheirOwn](../tests/sections_test.go) | A read filtered by section returns only its photos; an unfiltered read returns every photo of the site |
| [TestSitePage_FramedByItsOwnOriginOnly](../tests/serve_test.go) | The site page may be framed by the app's own origin (the panel's live preview) and by no other: frame-ancestors 'self' with X-Frame-Options SAMEORIGIN |
