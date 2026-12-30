# Go Report Card

**Grade: A+** (98.4%)

| Metric | Value |
| ------ | ----- |
| Files | 446 |
| Issues | 59 |

## Checks

| Check | Score |
| ----- | ----- |
| go_vet | 100% |
| gofmt | 100% |
| ineffassign | 100% |
| gocyclo | 86% |
| license | 100% |
| misspell | 100% |

## Issues

### gocyclo

- `internal/pages/editor/transfer.go`
  - Line 188: cyclomatic complexity 27 for function commitTransfer
- `config/define/theme_store.go`
  - Line 89: cyclomatic complexity 21 for function StoreUserTheme
- `config/data/visible_navigation_test.go`
  - Line 75: cyclomatic complexity 16 for function TestVisibleNavigationPairRemainsCoherentDuringEditorPublish
- `internal/auth/persistent.go`
  - Line 62: cyclomatic complexity 45 for function RequestHandleWithSecurity
- `internal/pages/home/bookmark.go`
  - Line 173: cyclomatic complexity 38 for function renderBookmarkIndexGroupsRead
- `internal/settings/appearance/appearance.go`
  - Line 50: cyclomatic complexity 20 for function updateAppearanceOptions
- `internal/server/theme_layout_test.go`
  - Line 71: cyclomatic complexity 19 for function readLayoutPage
- `config/define/theme_user.go`
  - Line 553: cyclomatic complexity 19 for function (*userThemeScan).resolveThemes
  - Line 357: cyclomatic complexity 16 for function scanUserThemes
- `config/model/theme_extends_test.go`
  - Line 175: cyclomatic complexity 47 for function TestThemeFileOnAnotherTheme
- `internal/settings/theme/theme_archive_test.go`
  - Line 23: cyclomatic complexity 21 for function TestThemeArchiveIsNotStoredForARevokedSession
- `internal/server/theme_files_test.go`
  - Line 113: cyclomatic complexity 17 for function readThemeFilePage
- `config/model/theme_option_test.go`
  - Line 477: cyclomatic complexity 33 for function TestThemeWithOptions
  - Line 424: cyclomatic complexity 21 for function TestThemeColorOptionLeavesTheThemeUntilAColorIsPicked
- `internal/pages/home/home.go`
  - Line 243: cyclomatic complexity 23 for function renderSearch
- `internal/server/asset_cache_test.go`
  - Line 22: cyclomatic complexity 20 for function TestPersistentStorePublicAssetCacheAndPrivateResponses
- `internal/security/inspect.go`
  - Line 56: cyclomatic complexity 20 for function Inspect
- `config/model/theme_archive.go`
  - Line 91: cyclomatic complexity 18 for function ThemeArchiveEntry
- `config/data/editor_document.go`
  - Line 155: cyclomatic complexity 20 for function commitEditorDocumentChecked
- `config/define/theme_custom_test.go`
  - Line 39: cyclomatic complexity 18 for function TestCustomThemeUsesStoredPalette
- `config/data/theme_mode_test.go`
  - Line 11: cyclomatic complexity 16 for function TestSaveThemeModeStoresTheSetting
- `config/define/theme_archive.go`
  - Line 312: cyclomatic complexity 40 for function StoreUserThemeArchive
  - Line 526: cyclomatic complexity 20 for function ExportThemeArchive
  - Line 452: cyclomatic complexity 16 for function unpackThemeArchive
- `internal/requestsource/policy.go`
  - Line 173: cyclomatic complexity 28 for function (*Policy).active
  - Line 50: cyclomatic complexity 21 for function New
  - Line 287: cyclomatic complexity 16 for function (*Policy).diagnoseSource
- `config/data/theme_templates_test.go`
  - Line 12: cyclomatic complexity 26 for function TestSaveThemeTemplates
  - Line 116: cyclomatic complexity 19 for function TestWithdrawThemeTemplates
- `internal/settings/weather/weather_test.go`
  - Line 30: cyclomatic complexity 17 for function TestWeatherSaveFailurePreservesInputAndReportsError
- `config/model/theme_requires_test.go`
  - Line 9: cyclomatic complexity 17 for function TestThemeFileNamesTheReleaseItNeeds
- `config/data/theme_custom_test.go`
  - Line 11: cyclomatic complexity 17 for function TestSaveThemeCustomStoresAndSelectsThePalette
- `cmd/security_startup.go`
  - Line 413: cyclomatic complexity 47 for function PrepareSecurity
  - Line 291: cyclomatic complexity 32 for function migrationSnapshot
  - Line 61: cyclomatic complexity 18 for function inspectContentWith
  - Line 189: cyclomatic complexity 16 for function readCredential
- `config/model/theme_file.go`
  - Line 295: cyclomatic complexity 36 for function ReadThemeFileFor
  - Line 616: cyclomatic complexity 32 for function (ThemeFile).validate
- `config/model/theme_file_test.go`
  - Line 444: cyclomatic complexity 30 for function TestThemeFileModes
  - Line 149: cyclomatic complexity 25 for function TestReadThemeFileReportsWhatItDoesNotUse
  - Line 202: cyclomatic complexity 19 for function TestThemeFileRejectionNamesItsSubject
  - Line 320: cyclomatic complexity 17 for function TestThemeNameInLanguages
  - Line 265: cyclomatic complexity 17 for function TestThemeFileTexts
- `config/model/theme_stylesheet.go`
  - Line 268: cyclomatic complexity 29 for function (*cssScanner).next
  - Line 407: cyclomatic complexity 16 for function (*cssScanner).consumeAddress
- `internal/server/theme_chooser_test.go`
  - Line 37: cyclomatic complexity 16 for function readChoiceControl
- `internal/themetemplate/compile.go`
  - Line 316: cyclomatic complexity 38 for function (*parser).start
  - Line 220: cyclomatic complexity 29 for function (*parser).parse
- `internal/auth/login_footer.go`
  - Line 13: cyclomatic complexity 27 for function loginFooter
- `internal/yamlutil/bookmarks.go`
  - Line 13: cyclomatic complexity 24 for function DecodeBookmarks
  - Line 130: cyclomatic complexity 23 for function MergeBookmarks
- `internal/pages/editor/document.go`
  - Line 44: cyclomatic complexity 23 for function saveEditorDocument
- `internal/pages/home/navigation_cache_benchmark_test.go`
  - Line 64: cyclomatic complexity 16 for function BenchmarkNativeHomepageFragmentCache
- `internal/themerepo/check.go`
  - Line 100: cyclomatic complexity 23 for function Check
- `internal/security/buffered_read_test.go`
  - Line 198: cyclomatic complexity 21 for function TestBufferedReadKilledTentativeProcess
  - Line 105: cyclomatic complexity 20 for function TestBufferedReadFinalDecisionRejectsRevocationExpiryRollbackAndFault
- `config/data/theme_settings_test.go`
  - Line 28: cyclomatic complexity 21 for function TestSaveAppearanceStoresIgnoredThemeLayout
- `internal/settings/theme_layout_test.go`
  - Line 12: cyclomatic complexity 19 for function TestLayoutLabels
- `tools/themecheck/main.go`
  - Line 31: cyclomatic complexity 16 for function run
- `internal/security/store.go`
  - Line 137: cyclomatic complexity 40 for function Open
  - Line 596: cyclomatic complexity 16 for function (*Store).GuardSession
- `config/data/theme_options_test.go`
  - Line 14: cyclomatic complexity 40 for function TestSaveThemeOptions
- `internal/settings/theme/theme.go`
  - Line 694: cyclomatic complexity 31 for function renderTheme
  - Line 473: cyclomatic complexity 20 for function importRefusal
  - Line 108: cyclomatic complexity 19 for function updateThemes
  - Line 964: cyclomatic complexity 16 for function themeFileCards
- `internal/security/inspect_test.go`
  - Line 11: cyclomatic complexity 22 for function TestInspectReadOnlyValidation
- `internal/server/theme_options_test.go`
  - Line 69: cyclomatic complexity 28 for function readThemeOptionsPage
- `config/model/theme_asset_test.go`
  - Line 25: cyclomatic complexity 21 for function TestThemeAssetKinds
- `internal/yamlutil/bookmark_aliases.go`
  - Line 63: cyclomatic complexity 17 for function (*permissionResolver).value
- `cmd/security_command.go`
  - Line 21: cyclomatic complexity 86 for function ExecuteSecurityCommand
- `internal/themetemplate/item_test.go`
  - Line 83: cyclomatic complexity 18 for function TestItemValueSets
- `internal/themefetch/fetch.go`
  - Line 164: cyclomatic complexity 18 for function (*Fetcher).Fetch
- `internal/settings/weather/weather.go`
  - Line 112: cyclomatic complexity 16 for function updateWeatherOptions
- `internal/bookmarks/transfer.go`
  - Line 159: cyclomatic complexity 18 for function Build
- `config/define/theme_assets_test.go`
  - Line 706: cyclomatic complexity 18 for function TestThemeAssetsAreSafeForConcurrentPages
- `internal/settings/theme/theme_directory_test.go`
  - Line 32: cyclomatic complexity 16 for function TestThemeDirectoryOnTheThemePage
- `config/model/theme_option.go`
  - Line 398: cyclomatic complexity 25 for function validateThemeOptions
  - Line 251: cyclomatic complexity 25 for function readThemeOption
  - Line 158: cyclomatic complexity 16 for function (Theme).WithOptions
- `internal/settings/theme/theme_templates_test.go`
  - Line 142: cyclomatic complexity 24 for function TestThemeTemplatesAreNotAllowedOrConfirmedForARevokedSession
- `internal/settings/theme/theme_files_test.go`
  - Line 578: cyclomatic complexity 22 for function TestThemeIsExported
  - Line 466: cyclomatic complexity 21 for function TestThemeFileIsImported
  - Line 298: cyclomatic complexity 20 for function TestThemeModeIsSavedAndApplied
  - Line 42: cyclomatic complexity 18 for function TestThemeFileIsSelectedAndStored
- `config/model/theme_layout_test.go`
  - Line 73: cyclomatic complexity 16 for function TestWithThemeLayout
- `internal/security/recovery_process_test.go`
  - Line 16: cyclomatic complexity 29 for function TestRecoveryKilledWriter

---

_Generated by [Go Report Card](https://github.com/soulteary/goreportcard-action)._
