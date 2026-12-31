<h1 align="center">
  <img src="cmd/nsicon-gui/assets/nsicon.svg" width="64" height="64" alt=""><br>
  NSIcon
</h1>

<p align="center">
  Find Nintendo Switch games by name or Title ID and save original eShop icons from Nintendo’s CDN.
</p>

<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#language">Language</a> ·
  <a href="#desktop-app">Desktop app</a> ·
  <a href="#command-line">Command line</a> ·
  <a href="#storage">Storage</a> ·
  <a href="#development">Development</a>
</p>

![NSIcon library with game artwork, Title IDs, region labels and download buttons](docs/screenshots/en/library.png)

Browse and download icons in batches with the **native desktop app**. The **Go CLI** also supports batch downloads and Title ID exports. Both share a local catalog built from [TitleDB](https://github.com/blawar/titledb).

- **Keep the original JPEG.** NSIcon validates each image from `img-eshop.cdn.nintendo.net` and saves the bytes without resizing or re-encoding.
- **Collect regional variants.** Save different artwork for the same Title ID in separate region folders.
- **Repeat a download safely.** NSIcon skips valid files and downloads missing or damaged images again.

## Quick start

Clone the repository and run the commands below from its root. You only need to build the interface you plan to use.

```sh
git clone https://github.com/aydencharles/NSIcon.git
cd NSIcon
```

| Interface | Requirements | Build | Run |
| --- | --- | --- | --- |
| Desktop app | Go 1.27.3+ | `make gui` | `./bin/nsicon-gui -dir ./data` |
| Command line | Go 1.23+ | `make cli` | `./bin/nsicon sync -regions HK.zh,CN.zh,US.en` |

The CLI uses region codes that pair a market with a language. The example prioritizes Hong Kong (`HK.zh`), then mainland China (`CN.zh`), then the United States (`US.en`).

> [!IMPORTANT]
> Each successful sync **replaces the entire catalog** and keeps your downloaded images. Include every region you want to browse. Running `sync` without `-regions` selects only `HK.zh`.

## Language

Open **Settings → General → Language** from the bottom of the sidebar and choose **English**, **简体中文** or **System default**. The app remembers your choice. Use `-lang` to override the language for one run.

```sh
./bin/nsicon -lang en list -h
./bin/nsicon list -lang zh-CN -h
./bin/nsicon-gui -lang en
```

Both tools accept `NSICON_LANG=en` or `NSICON_LANG=zh-CN`. An explicit `-lang` takes priority. Otherwise the CLI checks `LC_ALL`, `LC_MESSAGES` and `LANG` in order and falls back to English. Changing the interface language leaves game names, regional artwork, JSON and TSV exports unchanged.

## Desktop app

1. On first launch, click **Choose regions** in the [welcome guide](docs/screenshots/en/welcome.png). Keep the default or [select one or more regions](docs/screenshots/en/welcome-regions.png) by name. If you select several, choose a **Preferred region**. Click **Start sync**.
2. When the catalog is ready, click **Browse icons**. To change regions later, click **Sync catalog**.
3. Select a region in the sidebar. Press <kbd>⌘</kbd> + <kbd>F</kbd> on macOS and search for a name or Title ID, such as `01007EF00011E000`.
4. Click the **down arrow** to save the JPEG. Click the **green check** to reveal it on disk, or click the Title ID to copy it.

| Choose regions and a preferred version | Compare Hong Kong and US artwork for the same Title ID |
| :---: | :---: |
| [![Sync dialog with three regions](docs/screenshots/en/sync.png)](docs/screenshots/en/sync.png) | [![Two downloaded editions of Breath of the Wild](docs/screenshots/en/regions.png)](docs/screenshots/en/regions.png) |

**All icons** shows one result per Title ID. **Downloaded** shows each saved regional variant that matches the current catalog. Browsing uncached previews requires a network connection.

### Catalog status

The card below **Settings** shows the current region during a sync and the time since the last successful update afterwards. Click **Catalog synced** to see [catalog details](docs/screenshots/en/index.png), manage regions or sync again.

If a background sync fails, you can keep using the previous catalog. Click **Try again** in the dialog to retry the same regions in the same order. If you dismiss the dialog, click **Sync failed** in the sidebar to retry.

| Background sync in the sidebar | Retry a failed sync |
| :---: | :---: |
| [![Sidebar showing the second of three regions syncing](docs/screenshots/en/sync-progress.png)](docs/screenshots/en/sync-progress.png) | [![Sync failure dialog with Cancel and Try again buttons](docs/screenshots/en/sync-error.png)](docs/screenshots/en/sync-error.png) |

### Select multiple icons

1. Click **Select** in the toolbar, then click game cards or use **Select page**. Saved icons and pending downloads are skipped.
2. Browse other pages, search or switch regions to add more icons. Your selection stays intact, so you can include several regional editions of the same game.
3. Click **Download selected** to queue the icons in selection order. **Clear selection** lets you start over. Press <kbd>Esc</kbd> to exit without downloading.

[![Two icons selected for download and saved icons dimmed](docs/screenshots/en/batch.png)](docs/screenshots/en/batch.png)

### Download center

Click the down arrow on a game to queue its original icon. The thumbnail flies to **Download center** above Settings, where the badge counts active and queued items. You can keep browsing while the queue runs.

Open the [download center](docs/screenshots/en/downloads.png) to cancel a task, retry a failure or locate a saved file. **Clear finished** removes completed and canceled rows from this session. Your files stay on disk.

### Settings

Click **Settings** at the bottom of the sidebar or press <kbd>⌘</kbd> + <kbd>,</kbd> on macOS. Changes take effect immediately and are saved automatically.

- **General** lets you change the language, follow the system appearance, choose light or dark mode, and reduce motion.
- **Icon library** lets you show 10, 20 or 50 icons per page, manage regions and open the download folder.
- **About** lets you reopen the welcome guide and visit the project on GitHub.

[![General settings with language, appearance and motion controls](docs/screenshots/en/settings.png)](docs/screenshots/en/settings.png)

<details>
<summary><strong>Build a macOS app bundle</strong></summary>

```sh
make mac
open bin/NSIcon.app
```

The local build is ad hoc signed and has not been notarized. The app in `bin/` shares the project’s `data/` folder. Moving it to `/Applications` changes its default folder to `~/Library/Application Support/NSIcon/data`. Existing files stay in the project.

</details>

## Command line

### Find and download an icon

After the initial sync, search the US catalog and download *The Legend of Zelda: Breath of the Wild* from two regions. You can pass multiple space-separated Title IDs after the flags.

```sh
./bin/nsicon list -region US.en -query Zelda -limit 5
./bin/nsicon download -region US.en 01007EF00011E000
./bin/nsicon download -region HK.zh 01007EF00011E000
```

Both downloads use the same Title ID. The region determines which JPEG you get. Without `-region`, NSIcon picks the first matching version in sync order for each ID. To download the exact version shown in a search, pass its region to `download`.

### Export Title IDs and image URLs

```sh
./bin/nsicon list -limit 0 -json > titles.json
./bin/nsicon list -region US.en -query 01007EF00011E000 -json
```

By default, `list` prints up to 20 tab-separated rows with the Title ID, region, name and image URL. The first command uses `-limit 0` to export all matches, with one JSON object per Title ID. The second looks up a single US title. Here’s the result, formatted for readability.

```json
[
  {
    "id": "01007EF00011E000",
    "name": "The Legend of Zelda™: Breath of the Wild",
    "iconUrl": "https://img-eshop.cdn.nintendo.net/i/d3c210e61e8487200fc4c344987243a60257838187a69a6a81c42d7447d5d192.jpg",
    "region": "US.en"
  }
]
```

### Download in batches

Try ten icons with four concurrent downloads.

```sh
./bin/nsicon download -all -limit 10 -jobs 4
```

> [!WARNING]
> Omitting `-limit` with `download -all` downloads one icon per matching Title ID and can consume tens of gigabytes of storage and bandwidth.

| Task | Option |
| --- | --- |
| Save every variant across regions | Run `download -all -region HK.zh` once per synced region, changing the region code each time. |
| Control concurrency | `-jobs` accepts 1–12 and defaults to 4. |
| Recover from an interruption | Rerun the command. Incomplete images restart from the beginning. Any failed downloads produce a nonzero exit code. |
| Refresh existing files | Add `-force` to `download`. |
| Import local TitleDB files | Use `sync -regions HK.zh,US.en -from /path/to/titledb` with `HK.zh.json` and `US.en.json` in that directory. |

## Storage

The CLI and desktop executable default to `./data`. Set `-dir` on each command to share a different folder. Restart the desktop app after updating the catalog or files through the CLI.

```text
data/
├── catalog.json
└── icons/
    ├── HK.zh/
    │   └── 01007EF00011E000.jpg
    └── US.en/
        └── 01007EF00011E000.jpg
```

<details>
<summary><strong>Why is a title missing or its artwork different?</strong></summary>

- Search matches part of a name or Title ID, ignores case and preserves the distinction between Simplified and Traditional Chinese. Try the Title ID if the localized name differs.
- NSIcon requires a 16-digit hexadecimal base application ID matching `0100…000` and a supported Nintendo CDN JPEG URL. It skips Switch 2-only IDs and entries without a valid URL. Demos and non-game apps may appear.
- eShop artwork can differ from the icon on the console’s HOME Menu.

</details>

## Development

The CLI uses the Go standard library. The desktop module in [cmd/nsicon-gui](cmd/nsicon-gui) uses [MyGo](https://github.com/egoist/mygo) and the bundled [Kubai Icons adapter](third_party/kubai-mygo/README.md). Keep `third_party/kubai-mygo` in place when building the GUI.

```sh
make test
go test -race ./...
(cd cmd/nsicon-gui && go test -race ./...)
```

`make test` runs tests and `go vet` across all three modules. Tests use fixtures and mock HTTP responses, so they do not need a live Nintendo CDN connection.

[Translation catalogs](internal/i18n) · [Architecture](docs/architecture.md) · [UI components and motion](docs/design/README.md)
