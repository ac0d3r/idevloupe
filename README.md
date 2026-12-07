# iDevLoupe

A native desktop iPhone manager written in Go with [MyGo](https://github.com/egoist/mygo).
For now it checks an iPhone before you buy it: connect it by cable, and iDevLoupe judges what the phone
reports about itself, item by item and on evidence alone.

![The device home of iDevLoupe](docs/screenshot-home-en.png)

- **Locks and management**: Activation Lock, supervision, MDM, configuration profiles.
- **Parts**: serials against the factory record, parts made after the device, Face ID and Touch ID self tests.
- **Identity**: model, region, unit type, and whether every source agrees on serial and model.
- **System**: jailbreak apps, the afc2 service, boot arguments, internal or beta builds, baseband and SIM.
- **Battery**: health against Apple's 80% and rated cycles, evidence of a replacement.
- **Privacy**: offline; the phone number and SIM numbers never reach a report.
- **Languages and export**: English, Simplified Chinese and German; export as text or JSON.

How each check decides, and the code layout: [docs/inspection.md](docs/inspection.md).

## Download

[GitHub Releases](https://github.com/ac0d3r/idevloupe/releases/latest) for macOS, Windows and Linux. What to install first:

- **macOS**: nothing.
- **Windows**: Apple Devices (Microsoft Store) or iTunes.
- **Linux**: `usbmuxd`, and GTK 4.14 or later (from Ubuntu 24.04 and Debian 13).

## Development

```sh
make run          # open the window
make test         # vet + tests, end-to-end against a fake usbmuxd and device
make lint         # golangci-lint v2
make build        # package for this platform, into build/<os>-<arch>/
make dist         # package for every platform; PLATFORMS=windows/amd64 picks some
make i18n         # regenerate after editing internal/locales/*.json
make screenshots  # regenerate the download page's screenshots
go run . -report  # print an inspection report (-json / -list / -lang)
```

## License

Copyright © 2026 ac0d3r. Licensed under the [GNU General Public License v3.0](LICENSE).

iDevLoupe is not affiliated with or endorsed by Apple Inc. iPhone and iOS are trademarks of Apple Inc.
Inspection results are for reference only.
