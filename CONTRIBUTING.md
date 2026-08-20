# Contributing

Contributions should target `features/wails3` and preserve the user-visible behavior of Moreno Mail.

## Development checks

Run the following before submitting a change:

```powershell
gofmt -w *.go
go test ./...
go vet ./...
wails3 build
```

The application is a Windows WebView2 client, so changes affecting navigation, the raw page bridge, tray behavior, registry handling, IPC, window state, or injected scripts should be validated on Windows with the target WebView2 runtime when possible.

## Change guidelines

- Keep the Wails 3 backend and frontend behavior aligned with the existing application contract.
- Preserve upstream notices and headers in `filters/easylist.txt` and `filters/easyprivacy.txt`.
- Do not commit credentials, private endpoint data, registry exports, generated executables, or local `op.txt` files.
- Describe the behavior changed and the checks performed in the pull request.
- Keep changes focused and avoid adding compatibility paths that remove or alter existing features.
