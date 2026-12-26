# Window and host work

- Start at `app/app.go` for lifecycle, `host/selection` for selection and `host/internal/hostutil` for shared host policy. See `host/x11` and `host/wayland` for native implementations.
- Keep platform services on the host and text selection in the editor and selection widgets. Preserve UI thread ownership, wakeups and shutdown order. External loop drivers close the app after the loop returns.
- Test selection headlessly with `scripts/test ./host/selection`. Use `scripts/virtual-desktop -race` then `scripts/test --live` for Linux presentation. See `docs/guide/hosts.md` for other platforms.
