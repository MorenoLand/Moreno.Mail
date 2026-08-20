# Moreno Mail

Moreno Mail is a lightweight Windows desktop shell for Moreno Mail, implemented with Wails 3 and Go.

## Features

- Frameless 1280x720 mail window with a 640x400 minimum size, custom dragging, close, maximize, and restore behavior.
- System-tray show, hide, maximize, and quit controls.
- Single-instance `mailto:` handling with compose-window injection through local IPC.
- Moreno Mail endpoint and optional window title configuration through `op.txt` beside the executable.
- External links opened by the system browser.
- Dynamic Moreno Mail favicon loading for custom endpoints.
- Embedded EasyList and EasyPrivacy cosmetic filtering.

## Requirements

- Windows with the WebView2 runtime installed.
- Go 1.26.4 or newer.
- Wails 3 beta 11 (`wails3` on `PATH`) for the Windows build workflow.
- UPX 5.x (`upx` on `PATH`) for production executable compression.

The Windows shell preserves the original application's `--ignore-certificate-errors` WebView argument for compatibility with the existing deployment. Use trusted mail endpoints and understand the security implications before changing the configured URL.

## Configuration

Create `op.txt` beside `MorenoMail.exe` when a custom endpoint or title is required. The first line is the URL and the second line is an optional window title. With no file, the default endpoint is `https://mail.moreno.land`.

## Build and run

```powershell
go mod tidy
wails3 build
```

The production executable is written to `bin/MorenoMail.exe`; the production Taskfile strips symbols and compresses it with UPX using `--best --lzma`. For a development run:

```powershell
wails3 dev -config ./build/config.yml -port 9245
```

The local frontend shell is in `frontend/`; the application embeds `frontend/dist/` at build time. `task build` runs the same production build through the checked-in Taskfile when Task is installed.

## License

Application source is licensed under the ISC License; see [LICENSE](LICENSE). The embedded EasyList and EasyPrivacy filter lists remain under their upstream notices and licenses. See [EasyList's license information](https://easylist.to/pages/licence.html) for the applicable filter-list terms.
