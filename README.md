# Cat Cursor

[![Latest release](https://img.shields.io/github/v/release/danielc852/cat-cursor?label=Release&color=2f745d)](https://github.com/danielc852/cat-cursor/releases/latest)
[![Total downloads](https://img.shields.io/github/downloads/danielc852/cat-cursor/total?label=Downloads&color=476592&cacheSeconds=300)](https://github.com/danielc852/cat-cursor/releases)
[![Windows, macOS and Linux](https://img.shields.io/badge/Windows%20%C2%B7%20macOS%20%C2%B7%20Linux-38414b)](#download)

One of ten cats or 30 other animals follows your pointer across desktop apps. Your usual cursor stays visible, and clicks go straight through your companion.

![Cat Cursor demo: a black cat follows the pointer, runs, taps, holds on to a dragged photo, purrs, tumbles and naps, then turns into an orange tabby in Settings](docs/cat-cursor-demo.webp)

**[Download the demo with sound](docs/cat-cursor-demo.mp4?raw=true)** (MP4, 26 MB)

![A black cat and an orange tabby chase, tap and hold on to their pointers](docs/demo.gif)

*The demo shows both coats side by side and speeds up the nap. On your desktop, you pick one companion.*

![Ten cats: black, orange tabby, Siamese, calico, tuxedo, silver tabby, Persian, Scottish Fold, Sphynx and Bengal](docs/cats.png)

![Thirty animals in three rows, from a dog, fox and rabbit to an owl, frog and turtle](docs/animals.png)

## Download

**[Download for Windows x64](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor.exe)** · **[Download for Mac](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-macOS-universal.zip)** · **[Download for Linux x64](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Linux.tar.gz)**

On Windows 10 or 11 (x64), open `CatCursor.exe` to start. No installation needed.

| Desktop | Direct download | Get started |
| --- | --- | --- |
| Windows 10 or 11 | [x64 ZIP](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Windows.zip) · [ARM64 ZIP](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Windows-arm64.zip) | Extract the ZIP and open `CatCursor.exe`. Both ZIPs include optional cursor themes. |
| macOS 14 or later | [Universal ZIP](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-macOS-universal.zip) | Unzip and open **Cat Cursor.app** on Apple silicon or Intel. |
| Linux on X11 | [x64 tar.gz](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Linux.tar.gz) · [ARM64 tar.gz](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Linux-arm64.tar.gz) | Extract the archive. In the `CatCursor` folder, run `./cat-cursor --settings`. |
| GNOME 45–51 on Wayland or X11 | [Extension ZIP](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-GNOME.zip) | Keep the ZIP intact and follow the [GNOME steps](#gnome-extension). |

Choose **x64** for most Intel and AMD computers or **ARM64** for 64-bit ARM devices.

**Other Wayland desktops** can use the [cursor themes](#cursor-themes) in either Linux archive. These animate on the arrow without reacting to clicks or drags.

Windows builds are unsigned. The Mac app has no Developer ID signature or notarization, so macOS may block it.

[All releases](https://github.com/danielc852/cat-cursor/releases) · [SHA-256 checksums](https://github.com/danielc852/cat-cursor/releases/latest/download/SHA256SUMS) · [Release source ZIP](https://github.com/danielc852/cat-cursor/releases/latest/download/CatCursor-Source.zip)

## Try it

- **Move slowly, then flick the mouse.** The cat goes from a walk to a run.
- **Click or drag.** Left-click for a paw tap, right-click for a stretch, or drag to see both paws hold on. Birds use their beak and wings.
- **Double-click or triple-click.** Two clicks make the cat hop, three make it dance.
- **Wiggle the pointer from side to side.** Try a gentle wiggle for a purr or a quick shake for a tumble.
- **Rest the mouse.** After a couple of seconds the cat looks around, washes its face, stretches with a yawn, chases its tail or dances. After seven seconds it curls up for a nap.

## Choose and customize your animal

Open **Settings** from the cat icon near the Windows clock (check hidden icons), in the Mac menu bar or in the Linux system tray. On GNOME, use the presets in the top panel, which offer the black cat and orange tabby. The extension does not have the hop or the resting moves.

<img src="docs/settings.png" alt="Cat Cursor settings with a live preview, a grid of 40 animal portraits, sliders for size, gap and speed, and a sleep switch" width="360">

Pick a portrait, then move the pointer inside the preview. Adjust the animal’s size, the gap from the pointer and the maximum follow speed. Set speed to **100%** for instant tracking.

- **Keyboard** — Tab moves between controls. Arrow keys choose an animal or adjust a slider, Space picks the next animal or switches the sleep setting, and Esc closes the window.
- **Reduce motion** keeps the animal still as it follows and at rest. **Sleep when idle** controls naps.
- **Pause** hides the companion. On Windows, Ctrl+Alt+Shift+C toggles it when the shortcut is available.
- **Quit Cat Cursor** closes the app. On X11 without a StatusNotifier tray, press Ctrl+C in the terminal.

### GNOME extension

From the folder where you saved the extension ZIP, run the following command.

```sh
gnome-extensions install ./CatCursor-GNOME.zip
```

Sign out and back in, then enable the extension.

```sh
gnome-extensions enable cat-cursor@desktop.local
```

Use the cat in the top panel to change presets or toggle **Show cat**. The extension supports eight movement directions. To turn it off, run `gnome-extensions disable cat-cursor@desktop.local`.

### Cursor themes

<details>
<summary>Put the cat on the arrow without running the companion</summary>

Quit the companion first. Themes keep a fixed click point and stay active until you change them.

- **Windows** — Keep the extracted `Cursors` folder in a permanent location. Open **Mouse Properties → Pointers → Normal Select → Browse**. Choose an `.ani` file for animation or a `.cur` file for a still cat, then select **Apply**. Restore your previous scheme before deleting the files.
- **Linux** — Run `./install-themes.sh` from the extracted `CatCursor` folder. In a desktop that supports Xcursor, select **Cat Cursor Black** or **Cat Cursor Orange**. Switch back to your previous theme before removing the files.

</details>

Setup and removal guides for [Windows](packaging/windows.txt), [macOS](packaging/mac.txt) and [Linux](packaging/linux.txt).

## Privacy

The companion reads pointer position and button state to animate the cat. It does not record the screen, save input history, send telemetry or change your cursor scheme. Preferences stay in `cat-cursor-desktop/preferences.json` under your user configuration directory. GNOME uses local extension settings.

## Build from source

[Download the source from main](https://github.com/danielc852/cat-cursor/archive/refs/heads/main.zip) and extract it, or clone the repository. With **Go 1.26 or later**, run these commands from the project root to generate assets, run tests and open Settings. Go downloads the pinned dependencies on the first build.

```sh
go run ./cmd/assets
go test ./...
go run ./cmd/catcursor --settings
```

<details>
<summary>Command-line options and project structure</summary>

On X11, try a red panda without a tray icon.

```sh
go run ./cmd/catcursor --no-tray --animal red-panda --size medium --gap normal --speed quick
```

Use `--animal` with any name from the settings, `--still` to disable animation, `--no-sleep` to keep the animal awake or `--smoke` for a two-second run without saving preferences.

The Go renderer in [internal/cat](internal/cat) draws a three-dimensional rig at the requested angle and size. The other animals in [internal/zoo](internal/zoo) share its camera, gait and eyes. [cmd/catcursor](cmd/catcursor) hosts the cat in native Windows, AppKit and X11 windows. The [GNOME extension](gnome) uses frames from the same rig. [internal/cursor](internal/cursor) writes CUR, ANI and Xcursor data.

</details>

<details>
<summary>Build and verify release packages</summary>

If you edit the GNOME schema, regenerate the included cache on Linux first with `glib-compile-schemas --strict gnome/schemas`.

```sh
go run ./cmd/release
go vet ./...
go test ./...
node --test tests/motion.mjs
python3 tests/packages.py
```

The release command regenerates icons, poses, preview images and Windows resources. It builds all six OS and CPU combinations and writes the desktop packages, universal Mac app, GNOME extension, themes, source archive and `SHA256SUMS` to `dist/`.

The motion tests require Node.js 22.7 or later. The archive tests require Python 3.10 or later.

- On Linux, run `python3 tests/xcursor.py` to check all theme sizes with libXcursor.
- To test the tray menu on a private Xvfb display, run `CAT_CURSOR_TEST_XVFB=1 python3 tests/tray.py` with PyGObject and dbus-run-session.
- Set `CAT_CURSOR_NATIVE_TEST=1` before running the Go tests to exercise native windows on Windows or a private X11 display.

</details>

**Testing coverage** — The Windows x64 app was tested on Windows, Linux x64 on a private X11 server, and the extension on a virtual GNOME 46 Wayland desktop. The macOS and ARM64 builds were cross-compiled and inspected. They still need testing on those devices.

## Design credits

The orange and black cats in [0xlau’s CatCursor](https://github.com/0xlau/CatCursor), credited there to [@bitan_builds](https://x.com/bitan_builds), inspired the two coats. [brocketdesign/cat-cursor](https://github.com/brocketdesign/cat-cursor) was another desktop reference.

This project has its own artwork, rig and motion code. The [upstream notice](https://github.com/0xlau/CatCursor/blob/main/THIRD_PARTY_NOTICES.md) reserves the original designs and animation code separately from the Mac integration. The [original Mac download](https://github.com/0xlau/CatCursor/releases/latest) is available from 0xlau. Dependency notices accompany the release archives.
