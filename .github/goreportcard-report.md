# Go Report Card

**Grade: A+** (98.3%)

| Metric | Value |
| ------ | ----- |
| Files | 442 |
| Issues | 61 |

## Checks

| Check | Score |
| ----- | ----- |
| gofmt | 100% |
| go_vet | 99% |
| ineffassign | 100% |
| gocyclo | 86% |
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

- `internal/settings/weather/weather_test.go`
  - Line 30: cyclomatic complexity 17 for function TestWeatherSaveFailurePreservesInputAndReportsError
- `config/data/theme_custom_test.go`
  - Line 11: cyclomatic complexity 17 for function TestSaveThemeCustomStoresAndSelectsThePalette
- `config/model/theme_extends_test.go`
  - Line 175: cyclomatic complexity 47 for function TestThemeFileOnAnotherTheme
- `internal/auth/persistent.go`
  - Line 62: cyclomatic complexity 45 for function RequestHandleWithSecurity
- `internal/auth/login_footer.go`
  - Line 13: cyclomatic complexity 27 for function loginFooter
- `internal/bookmarks/transfer.go`
  - Line 159: cyclomatic complexity 18 for function Build
- `internal/themetemplate/compile.go`
  - Line 316: cyclomatic complexity 38 for function (*parser).start
  - Line 220: cyclomatic complexity 29 for function (*parser).parse
- `internal/settings/theme/theme.go`
  - Line 694: cyclomatic complexity 31 for function renderTheme
  - Line 473: cyclomatic complexity 20 for function importRefusal
  - Line 108: cyclomatic complexity 19 for function updateThemes
  - Line 964: cyclomatic complexity 16 for function themeFileCards
- `config/model/theme_file_test.go`
  - Line 444: cyclomatic complexity 30 for function TestThemeFileModes
  - Line 149: cyclomatic complexity 25 for function TestReadThemeFileReportsWhatItDoesNotUse
  - Line 202: cyclomatic complexity 19 for function TestThemeFileRejectionNamesItsSubject
  - Line 320: cyclomatic complexity 17 for function TestThemeNameInLanguages
  - Line 265: cyclomatic complexity 17 for function TestThemeFileTexts
- `internal/settings/theme_layout_test.go`
  - Line 12: cyclomatic complexity 19 for function TestLayoutLabels
- `config/define/theme_custom_test.go`
  - Line 39: cyclomatic complexity 18 for function TestCustomThemeUsesStoredPalette
- `config/define/theme_archive.go`
  - Line 299: cyclomatic complexity 40 for function StoreUserThemeArchive
  - Line 98: cyclomatic complexity 30 for function themeArchiveFiles
  - Line 513: cyclomatic complexity 20 for function ExportThemeArchive
  - Line 439: cyclomatic complexity 16 for function unpackThemeArchive
- `config/model/theme_requires_test.go`
  - Line 9: cyclomatic complexity 17 for function TestThemeFileNamesTheReleaseItNeeds
- `internal/settings/theme/theme_templates_test.go`
  - Line 142: cyclomatic complexity 24 for function TestThemeTemplatesAreNotAllowedOrConfirmedForARevokedSession
- `internal/pages/home/home.go`
  - Line 243: cyclomatic complexity 23 for function renderSearch
- `config/define/theme_store.go`
  - Line 89: cyclomatic complexity 21 for function StoreUserTheme
- `internal/security/inspect.go`
  - Line 56: cyclomatic complexity 20 for function Inspect
- `internal/server/theme_layout_test.go`
  - Line 71: cyclomatic complexity 19 for function readLayoutPage
- `internal/settings/theme/theme_files_test.go`
  - Line 578: cyclomatic complexity 22 for function TestThemeIsExported
  - Line 466: cyclomatic complexity 21 for function TestThemeFileIsImported
  - Line 298: cyclomatic complexity 20 for function TestThemeModeIsSavedAndApplied
  - Line 42: cyclomatic complexity 18 for function TestThemeFileIsSelectedAndStored
- `internal/yamlutil/bookmark_aliases.go`
  - Line 63: cyclomatic complexity 17 for function (*permissionResolver).value
- `config/data/theme_options_test.go`
  - Line 14: cyclomatic complexity 40 for function TestSaveThemeOptions
- `internal/server/theme_options_test.go`
  - Line 69: cyclomatic complexity 28 for function readThemeOptionsPage
- `tools/themecheck/main.go`
  - Line 31: cyclomatic complexity 16 for function run
- `config/model/theme_option.go`
  - Line 398: cyclomatic complexity 25 for function validateThemeOptions
  - Line 251: cyclomatic complexity 25 for function readThemeOption
  - Line 158: cyclomatic complexity 16 for function (Theme).WithOptions
- `internal/yamlutil/bookmarks.go`
  - Line 13: cyclomatic complexity 24 for function DecodeBookmarks
  - Line 130: cyclomatic complexity 23 for function MergeBookmarks
- `internal/pages/home/bookmark.go`
  - Line 173: cyclomatic complexity 38 for function renderBookmarkIndexGroupsRead
- `config/model/theme_stylesheet.go`
  - Line 268: cyclomatic complexity 29 for function (*cssScanner).next
  - Line 407: cyclomatic complexity 16 for function (*cssScanner).consumeAddress
- `internal/pages/editor/document.go`
  - Line 44: cyclomatic complexity 23 for function saveEditorDocument
- `internal/settings/appearance/appearance.go`
  - Line 50: cyclomatic complexity 20 for function updateAppearanceOptions
- `config/data/editor_document.go`
  - Line 155: cyclomatic complexity 20 for function commitEditorDocumentChecked
- `internal/server/theme_files_test.go`
  - Line 113: cyclomatic complexity 17 for function readThemeFilePage
- `config/model/theme_asset_test.go`
  - Line 25: cyclomatic complexity 21 for function TestThemeAssetKinds
- `config/data/theme_settings_test.go`
  - Line 28: cyclomatic complexity 21 for function TestSaveAppearanceStoresIgnoredThemeLayout
- `internal/server/asset_cache_test.go`
  - Line 22: cyclomatic complexity 20 for function TestPersistentStorePublicAssetCacheAndPrivateResponses
- `config/model/theme_archive.go`
  - Line 91: cyclomatic complexity 18 for function ThemeArchiveEntry
- `config/define/theme_assets_test.go`
  - Line 706: cyclomatic complexity 18 for function TestThemeAssetsAreSafeForConcurrentPages
- `internal/settings/theme/theme_directory_test.go`
  - Line 32: cyclomatic complexity 16 for function TestThemeDirectoryOnTheThemePage
- `config/data/visible_navigation_test.go`
  - Line 75: cyclomatic complexity 16 for function TestVisibleNavigationPairRemainsCoherentDuringEditorPublish
- `cmd/security_command.go`
  - Line 21: cyclomatic complexity 86 for function ExecuteSecurityCommand
- `config/model/theme_file.go`
  - Line 295: cyclomatic complexity 36 for function ReadThemeFileFor
  - Line 616: cyclomatic complexity 32 for function (ThemeFile).validate
- `internal/security/inspect_test.go`
  - Line 11: cyclomatic complexity 22 for function TestInspectReadOnlyValidation
- `internal/settings/theme/theme_archive_test.go`
  - Line 23: cyclomatic complexity 21 for function TestThemeArchiveIsNotStoredForARevokedSession
- `internal/themetemplate/item_test.go`
  - Line 83: cyclomatic complexity 18 for function TestItemValueSets
- `internal/settings/weather/weather.go`
  - Line 112: cyclomatic complexity 16 for function updateWeatherOptions
- `internal/server/theme_chooser_test.go`
  - Line 37: cyclomatic complexity 16 for function readChoiceControl
- `internal/security/store.go`
  - Line 137: cyclomatic complexity 40 for function Open
  - Line 596: cyclomatic complexity 16 for function (*Store).GuardSession
- `config/model/theme_option_test.go`
  - Line 477: cyclomatic complexity 33 for function TestThemeWithOptions
  - Line 424: cyclomatic complexity 21 for function TestThemeColorOptionLeavesTheThemeUntilAColorIsPicked
- `internal/security/recovery_process_test.go`
  - Line 16: cyclomatic complexity 29 for function TestRecoveryKilledWriter
- `internal/requestsource/policy.go`
  - Line 173: cyclomatic complexity 28 for function (*Policy).active
  - Line 50: cyclomatic complexity 21 for function New
  - Line 287: cyclomatic complexity 16 for function (*Policy).diagnoseSource
- `internal/pages/editor/transfer.go`
  - Line 188: cyclomatic complexity 27 for function commitTransfer
- `config/data/theme_templates_test.go`
  - Line 12: cyclomatic complexity 26 for function TestSaveThemeTemplates
  - Line 116: cyclomatic complexity 19 for function TestWithdrawThemeTemplates
- `internal/themerepo/check.go`
  - Line 100: cyclomatic complexity 23 for function Check
- `internal/security/buffered_read_test.go`
  - Line 198: cyclomatic complexity 21 for function TestBufferedReadKilledTentativeProcess
  - Line 105: cyclomatic complexity 20 for function TestBufferedReadFinalDecisionRejectsRevocationExpiryRollbackAndFault
- `internal/pages/home/navigation_cache_benchmark_test.go`
  - Line 64: cyclomatic complexity 16 for function BenchmarkNativeHomepageFragmentCache
- `config/model/theme_layout_test.go`
  - Line 73: cyclomatic complexity 16 for function TestWithThemeLayout
- `config/data/theme_mode_test.go`
  - Line 11: cyclomatic complexity 16 for function TestSaveThemeModeStoresTheSetting
- `cmd/security_startup.go`
  - Line 413: cyclomatic complexity 47 for function PrepareSecurity
  - Line 291: cyclomatic complexity 32 for function migrationSnapshot
  - Line 61: cyclomatic complexity 18 for function inspectContentWith
  - Line 189: cyclomatic complexity 16 for function readCredential
- `config/define/theme_user.go`
  - Line 553: cyclomatic complexity 19 for function (*userThemeScan).resolveThemes
  - Line 357: cyclomatic complexity 16 for function scanUserThemes
- `internal/themefetch/fetch.go`
  - Line 164: cyclomatic complexity 18 for function (*Fetcher).Fetch

---

_Generated by [Go Report Card](https://github.com/soulteary/goreportcard-action)._
