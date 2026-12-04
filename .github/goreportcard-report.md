# Go Report Card

**Grade: A+** (98.2%)

| Metric | Value |
| ------ | ----- |
| Files | 442 |
| Issues | 64 |

## Checks

| Check | Score |
| ----- | ----- |
| gofmt | 100% |
| go_vet | 99% |
| ineffassign | 100% |
| gocyclo | 85% |
| license | 100% |
| misspell | 100% |

## Issues

### go_vet

- `internal/resources/assets/favicon_theme.go`
  - Line 21: undefined: themeFavicons
  - Line 30: undefined: themeFavicons
  - Line 34: undefined: themeFavicons
- `vet: internal/resources/assets/favicon_theme.go`
  - Line 21: undefined: themeFavicons

### gocyclo

- `config/define/theme_user.go`
  - Line 553: cyclomatic complexity 19 for function (*userThemeScan).resolveThemes
  - Line 357: cyclomatic complexity 16 for function scanUserThemes
- `internal/server/theme_chooser_test.go`
  - Line 37: cyclomatic complexity 16 for function readChoiceControl
- `internal/auth/persistent.go`
  - Line 62: cyclomatic complexity 45 for function RequestHandleWithSecurity
- `internal/server/theme_files_test.go`
  - Line 113: cyclomatic complexity 17 for function readThemeFilePage
- `config/data/transfer.go`
  - Line 98: cyclomatic complexity 16 for function CommitBookmarkImportChecked
- `internal/pages/home/home.go`
  - Line 243: cyclomatic complexity 23 for function renderSearch
- `internal/pages/home/navigation_cache_benchmark_test.go`
  - Line 64: cyclomatic complexity 16 for function BenchmarkNativeHomepageFragmentCache
- `internal/pages/editor/transfer.go`
  - Line 188: cyclomatic complexity 27 for function commitTransfer
- `config/model/theme_requires_test.go`
  - Line 9: cyclomatic complexity 17 for function TestThemeFileNamesTheReleaseItNeeds
- `tools/themecheck/main.go`
  - Line 31: cyclomatic complexity 16 for function run
- `config/data/theme_settings_test.go`
  - Line 28: cyclomatic complexity 21 for function TestSaveAppearanceStoresIgnoredThemeLayout
- `cmd/cli.go`
  - Line 100: cyclomatic complexity 20 for function parseCLI
- `config/data/navigation_view.go`
  - Line 94: cyclomatic complexity 17 for function (NavigationView).Matches
- `config/data/theme_options_test.go`
  - Line 14: cyclomatic complexity 40 for function TestSaveThemeOptions
- `internal/security/inspect_test.go`
  - Line 11: cyclomatic complexity 22 for function TestInspectReadOnlyValidation
- `config/model/theme_layout_test.go`
  - Line 73: cyclomatic complexity 16 for function TestWithThemeLayout
- `config/model/theme_extends_test.go`
  - Line 175: cyclomatic complexity 47 for function TestThemeFileOnAnotherTheme
- `internal/themetemplate/compile.go`
  - Line 316: cyclomatic complexity 38 for function (*parser).start
  - Line 220: cyclomatic complexity 29 for function (*parser).parse
- `internal/settings/theme/theme.go`
  - Line 694: cyclomatic complexity 31 for function renderTheme
  - Line 473: cyclomatic complexity 20 for function importRefusal
  - Line 108: cyclomatic complexity 19 for function updateThemes
  - Line 964: cyclomatic complexity 16 for function themeFileCards
- `internal/settings/theme/theme_templates_test.go`
  - Line 142: cyclomatic complexity 24 for function TestThemeTemplatesAreNotAllowedOrConfirmedForARevokedSession
- `internal/themerepo/check.go`
  - Line 100: cyclomatic complexity 23 for function Check
- `internal/server/theme_layout_test.go`
  - Line 71: cyclomatic complexity 19 for function readLayoutPage
- `internal/themetemplate/item_test.go`
  - Line 83: cyclomatic complexity 18 for function TestItemValueSets
- `config/model/theme_file_test.go`
  - Line 444: cyclomatic complexity 30 for function TestThemeFileModes
  - Line 149: cyclomatic complexity 25 for function TestReadThemeFileReportsWhatItDoesNotUse
  - Line 202: cyclomatic complexity 19 for function TestThemeFileRejectionNamesItsSubject
  - Line 320: cyclomatic complexity 17 for function TestThemeNameInLanguages
  - Line 265: cyclomatic complexity 17 for function TestThemeFileTexts
- `internal/server/asset_cache_test.go`
  - Line 22: cyclomatic complexity 20 for function TestPersistentStorePublicAssetCacheAndPrivateResponses
- `internal/bookmarks/transfer.go`
  - Line 159: cyclomatic complexity 18 for function Build
- `internal/pages/home/bookmark.go`
  - Line 173: cyclomatic complexity 38 for function renderBookmarkIndexGroupsRead
- `config/model/theme_file.go`
  - Line 295: cyclomatic complexity 36 for function ReadThemeFileFor
  - Line 616: cyclomatic complexity 32 for function (ThemeFile).validate
- `config/model/theme_option.go`
  - Line 398: cyclomatic complexity 25 for function validateThemeOptions
  - Line 251: cyclomatic complexity 25 for function readThemeOption
  - Line 158: cyclomatic complexity 16 for function (Theme).WithOptions
- `internal/security/buffered_read_test.go`
  - Line 198: cyclomatic complexity 21 for function TestBufferedReadKilledTentativeProcess
  - Line 105: cyclomatic complexity 20 for function TestBufferedReadFinalDecisionRejectsRevocationExpiryRollbackAndFault
- `config/model/theme_asset_test.go`
  - Line 25: cyclomatic complexity 21 for function TestThemeAssetKinds
- `config/data/editor_document.go`
  - Line 155: cyclomatic complexity 20 for function commitEditorDocumentChecked
- `internal/themefetch/fetch.go`
  - Line 164: cyclomatic complexity 18 for function (*Fetcher).Fetch
- `internal/settings/weather/weather.go`
  - Line 112: cyclomatic complexity 16 for function updateWeatherOptions
- `config/define/theme_archive.go`
  - Line 299: cyclomatic complexity 40 for function StoreUserThemeArchive
  - Line 98: cyclomatic complexity 30 for function themeArchiveFiles
  - Line 513: cyclomatic complexity 20 for function ExportThemeArchive
  - Line 439: cyclomatic complexity 16 for function unpackThemeArchive
- `internal/security/inspect.go`
  - Line 56: cyclomatic complexity 20 for function Inspect
- `config/data/theme_mode_test.go`
  - Line 11: cyclomatic complexity 16 for function TestSaveThemeModeStoresTheSetting
- `cmd/security_startup.go`
  - Line 413: cyclomatic complexity 47 for function PrepareSecurity
  - Line 291: cyclomatic complexity 32 for function migrationSnapshot
  - Line 61: cyclomatic complexity 18 for function inspectContentWith
  - Line 189: cyclomatic complexity 16 for function readCredential
- `internal/requestsource/policy.go`
  - Line 173: cyclomatic complexity 28 for function (*Policy).active
  - Line 50: cyclomatic complexity 21 for function New
  - Line 287: cyclomatic complexity 16 for function (*Policy).diagnoseSource
- `internal/yamlutil/bookmarks.go`
  - Line 13: cyclomatic complexity 24 for function DecodeBookmarks
  - Line 130: cyclomatic complexity 23 for function MergeBookmarks
- `config/data/theme_custom_test.go`
  - Line 11: cyclomatic complexity 17 for function TestSaveThemeCustomStoresAndSelectsThePalette
- `internal/pages/editor/document.go`
  - Line 44: cyclomatic complexity 23 for function saveEditorDocument
- `internal/settings/appearance/appearance.go`
  - Line 50: cyclomatic complexity 20 for function updateAppearanceOptions
- `internal/settings/theme_layout_test.go`
  - Line 12: cyclomatic complexity 19 for function TestLayoutLabels
- `config/model/theme_archive.go`
  - Line 91: cyclomatic complexity 18 for function ThemeArchiveEntry
- `internal/settings/weather/weather_test.go`
  - Line 30: cyclomatic complexity 17 for function TestWeatherSaveFailurePreservesInputAndReportsError
- `internal/server/theme_options_test.go`
  - Line 69: cyclomatic complexity 28 for function readThemeOptionsPage
- `config/define/theme_custom_test.go`
  - Line 39: cyclomatic complexity 18 for function TestCustomThemeUsesStoredPalette
- `config/model/theme_stylesheet.go`
  - Line 268: cyclomatic complexity 29 for function (*cssScanner).next
  - Line 407: cyclomatic complexity 16 for function (*cssScanner).consumeAddress
- `internal/security/store.go`
  - Line 137: cyclomatic complexity 40 for function Open
  - Line 596: cyclomatic complexity 16 for function (*Store).GuardSession
- `config/model/theme_option_test.go`
  - Line 477: cyclomatic complexity 33 for function TestThemeWithOptions
  - Line 424: cyclomatic complexity 21 for function TestThemeColorOptionLeavesTheThemeUntilAColorIsPicked
- `config/define/theme_store.go`
  - Line 89: cyclomatic complexity 21 for function StoreUserTheme
- `config/define/theme_assets_test.go`
  - Line 706: cyclomatic complexity 18 for function TestThemeAssetsAreSafeForConcurrentPages
- `internal/yamlutil/bookmark_aliases.go`
  - Line 63: cyclomatic complexity 17 for function (*permissionResolver).value
- `config/data/visible_navigation_test.go`
  - Line 75: cyclomatic complexity 16 for function TestVisibleNavigationPairRemainsCoherentDuringEditorPublish
- `internal/security/recovery_process_test.go`
  - Line 16: cyclomatic complexity 29 for function TestRecoveryKilledWriter
- `config/data/theme_templates_test.go`
  - Line 12: cyclomatic complexity 26 for function TestSaveThemeTemplates
  - Line 116: cyclomatic complexity 19 for function TestWithdrawThemeTemplates
- `internal/settings/theme/theme_archive_test.go`
  - Line 23: cyclomatic complexity 21 for function TestThemeArchiveIsNotStoredForARevokedSession
- `internal/settings/theme/theme_directory_test.go`
  - Line 32: cyclomatic complexity 16 for function TestThemeDirectoryOnTheThemePage
- `cmd/security_command.go`
  - Line 21: cyclomatic complexity 86 for function ExecuteSecurityCommand
- `internal/auth/login_footer.go`
  - Line 13: cyclomatic complexity 27 for function loginFooter
- `internal/settings/theme/theme_files_test.go`
  - Line 578: cyclomatic complexity 22 for function TestThemeIsExported
  - Line 466: cyclomatic complexity 21 for function TestThemeFileIsImported
  - Line 298: cyclomatic complexity 20 for function TestThemeModeIsSavedAndApplied
  - Line 42: cyclomatic complexity 18 for function TestThemeFileIsSelectedAndStored

---

_Generated by [Go Report Card](https://github.com/soulteary/goreportcard-action)._
