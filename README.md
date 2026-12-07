# YandexMusicStream

Windows application for Yandex Music, Twitch requests and OBS.

## Publishing updates

Upload `YandexMusicStream-Source.zip` to the root of the main branch. The archive must contain `VERSION`, `go.mod`, `cmd/app`, `cmd/setup` and `build.ps1`. GitHub Actions builds and tests the source, then creates a new versioned GitHub Release with `YandexMusicStream-Setup.exe`. Never overwrite a published version. Increment VERSION for each update.

Installed versions check the public GitHub Releases API for newer installers.
