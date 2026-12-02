# Changelog

## 1.2.0

Renamed everywhere from "Lumio Pulse" to "Pulse" (window title, tray tip, menu, executable `pulse.exe`, ZIP names `Pulse-<version>-windows-<arch>.zip`, autostart value `Pulse`, settings folder `%AppData%\Pulse`). Existing settings are read from the old folder on first run, and the old autostart value is removed when you toggle Start with Windows. No change to beat detection or looks.

## 1.1.1

Restyle. Beat detection and the motion model are unchanged.

- Removed every glow, halo, soft backdrop light and fading ring. Panels are now opaque, with flat shapes only.
- Themes renamed and recolored (warm or green only): Flame, Honey, Cut, Sunset, Fern, Coal, Sand, Rose, Lime join Void, Phonk and Gold. The theme in a given menu slot keeps its position, so a saved theme number now shows the matching new theme (for example slot 0 is Flame, not Neon).
- Sunset now has a flat half sun on the horizon. Fern has fixed-length falling dashes. Rings keep a constant opacity and thin out as they grow. Dots are flat.
- Filming stage background is warm charcoal instead of deep blue, with cream captions. The green screen option is unchanged on purpose, it is a chroma key.
- Flat icon. README images redrawn.

## 1.1.0

- Four new themes: Phonk, Vapor, Toxic, Gold.
- Two new modes: Rings (beat-synced) and Dots (LED grid).
- Tests now cover every theme in every mode.

## 1.0.0

- First release. Eight dark, glowing themes: Neon, Aura, Void, Glitch, Synthwave, Matrix, Ember, Ice.
- Four modes: Bars, Mirror, Radial, Wave, or "Surprise me".
- One to three panels, 9:16 filming stage, reduced motion, click-through, auto-hide in full-screen, demo mode.
- Beat finder, Windows audio meter code and overlay shell shared with Lumio BeatPet (same author, MIT).
