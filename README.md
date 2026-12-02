<p align="center">
  <img src="assets/demo.gif" alt="Pulse: flat warm audio visualizer themes" width="640">
</p>

<h1 align="center">Pulse</h1>

<p align="center"><a href="https://github.com/lumiocraft/pulse/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/pulse/actions/workflows/ci.yml/badge.svg" alt="CI"></a> <a href="https://github.com/lumiocraft/pulse/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/pulse?color=555555" alt="Release"></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-2ea44f.svg" alt="License: MIT"></a></p>

<p align="center">
  A small, flat, warm audio visualizer for your Windows desktop.<br>
  Twelve themes, six modes, one to three panels. Light on CPU, no account, no network. Windows 10 and 11. Free and open source (MIT).
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download for Windows</b></a>
  &nbsp;|&nbsp;
  <a href="#install-and-uninstall">Install</a>
  &nbsp;|&nbsp;
  <a href="#use-it">Use it</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---

<p align="center"><img src="assets/themes.png" alt="Every theme in every mode" width="720"></p>

## Design

Solid fills only: warm charcoal panels, one hue family per theme, hard edges. No gradients, glow, blur or fading halos. Default is Flame (orange), warm and energetic for something that moves with music.

## Install and uninstall

1. Open [Releases](../../releases/latest) and download the ZIP for your PC: `amd64` for most Windows PCs, `arm64` for Windows on ARM.
2. Optional check: compare the ZIP's SHA-256 with `SHA256SUMS.txt` from the same release. In PowerShell: `Get-FileHash .\Pulse-1.2.0-windows-amd64.zip -Algorithm SHA256`.
3. Extract the ZIP and run `pulse.exe`. No installer, login or internet needed.
4. The executable is unsigned, so Windows SmartScreen may warn. Only run downloads you trust.

To uninstall: choose **Quit** in the tray menu, then delete the extracted folder. If you turned on **Start with Windows**, switch it off in the menu first (it writes a `Pulse` value (older versions used `LumioPulse`, which 1.2.0 cleans up) under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`). To remove saved settings too, delete `%AppData%\Pulse` (and `%AppData%\Lumio\Pulse` if you used 1.1.x).

## Step by step

1. **Play any audio.** One panel reacts to the beat (Rings shown).
   ![Step 1: one panel](assets/step1.png)
2. **Right-click, set Panels to 2 or 3.** Each panel can use its own theme and mode.
   ![Step 2: panels side by side](assets/step2.png)
3. **Pick themes and modes**, for example Sunset and Fern next to Rings.
   ![Step 3: three themes](assets/step3.png)

These are frames of `assets/demo.gif`, drawn by the app's own renderer (`pulse.exe --export-gif`). They are not captures of a real Windows desktop.

## What it does

- Play any music or video audio. A transparent, always-on-top panel reacts on the beat.
- **Themes:** Flame, Honey, Void (pure black and white), Cut (red and cream, slices on the drop), Sunset (flat sun and stripes), Fern (falling green dashes), Coal, Sand, Phonk (black and red), Rose, Lime, Gold.
- **Modes:** Bars, Mirror, Radial, Wave, Rings (a ring leaves the centre on every beat), Dots (LED grid), or "Surprise me" (changes every 16 beats).
- One, two or three panels side by side, each in a different theme.
- Hides itself in full-screen games and videos, click-through option, drag it anywhere, remembers its place.
- Silence dims it. It never covers what you are watching when you do not want it to.

## Use it

| Action | What happens |
| --- | --- |
| Play music | The panel moves with the beat |
| Click the panel | A manual kick |
| Drag the panel | Moves it, position is saved |
| Right-click the panel or tray icon | Menu: Pause, Theme, Panels, Mode, Size, Hide in full-screen, Click-through, Reduced motion, Demo mode, Filming stage, Start with Windows, Quit |

Command line (all optional): `pulse.exe --scale 1.4`, `--export-gif x.gif`, `--export-sheet x.png`, `--version`, `--selftest`.

Settings live in `%AppData%\Pulse\config.json`.

## Privacy

Pulse does **not** record or analyse your audio. It asks Windows for one number, the current peak volume of your default speakers (the Windows audio meter, `IAudioMeterInformation`), and turns the ups and downs of that number into beats. It never reads the sound itself and never opens a microphone. There is no network code in the app. See [`internal/overlay/audio_windows.go`](internal/overlay/audio_windows.go) and [`internal/beat/detector.go`](internal/beat/detector.go).

## Honest limits

- **Not a real spectrum analyser.** Because only the loudness is read, the 32 bands are a motion model shaped by loudness and beats (bass bands kick on the beat, high bands flutter). They look like a visualizer but do not show the actual frequencies of the song. Tools such as cava do real FFT analysis; Pulse trades that for no audio capture, no permissions and tiny CPU use.
- Beat detection works best on music with a clear pulse. Dense or irregular music can give half or double tempo or missed beats.
- Unit tests cover every theme in every mode, silence, bad input and the stage. CI runs the real overlay on a Windows runner and uploads a screenshot. The runner has no speakers, so live audio and several-monitor behaviour are not tested by CI. If something is off on your machine, please open an issue.
- The pictures in this README are drawn by the same renderer the app uses (`--export-sheet`, `--export-gif`), not screen captures.

## Filming (9:16)

Open **Portrait filming stage** in the tray menu. Pick warm charcoal, black, green-screen or transparent, then capture the 360x640 window with your own screen recorder. Optional captions (LOCKED IN, DROP, STANDBY) and a combo counter of detected beats. Pulse does not record or upload video.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.26.6 or newer.

```
go test ./internal/...
sh build.sh          # Linux, macOS, Git Bash
./build.ps1          # Windows PowerShell
```

The result is `dist/Pulse-1.2.0-windows-amd64.zip`. Pure Go, no cgo.

## License

MIT, see [LICENSE](LICENSE). Code and art are original; see [NOTICE.md](NOTICE.md). The beat finder and window shell are reused from the author's own BeatPet.

---

Made by Lumiocraft - https://github.com/lumiocraft
