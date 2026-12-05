# AIscendancy

This is **greybord**'s public fork of [rewk/aiscendancy](https://github.com/rewk/aiscendancy), Mathieu Cuny's Claude-assisted remake of *Ascendancy* (1995) in Go and Ebiten. The remake itself is his work, released under the MIT licence. The changes in this repository are additions and interface work on top of that project, based on commit `cd6ae834`. Please give credit to the original author and the upstream repository.

*Ascendancy* (The Logic Factory, 1995) is a space 4X for DOS. The remake is inspired by the original rather than identical to it. The game's rules are reimplemented from its own data tables. The interface is redone to show in one place what the original spreads over several screens: sortable lists, build queues, a log, a research tree. Some additions are not in the original: multi-hop routes for ships and population transport by ship.

**You need your own copy of the original 1995 game.** This repository does not include Ascendancy's original data, art, music or intro video. Players bring their own copy (GOG, Steam, a CD, or a disc image). The remake reads the pictures, texts, music and intro movie from the original archives `ASCEND00.COB`, `ASCEND01.COB` and `ASCEND02.COB`. You do not need separate CD audio tracks; those archives are enough.

## Getting started

### Download the installer (the usual way)

This is the intended way to play on Windows.

1. Buy or already own *Ascendancy* (GOG or Steam are fine, as is a CD or a disc image).
2. Download **AIscendancy-Setup.exe** from the [Releases](https://github.com/Greybeardyt/aiscendancy/releases) page.
3. Run it. Windows may show a SmartScreen box saying "Windows protected your PC". That is expected for an unsigned installer. Click **More info**, then **Run anyway**.
4. The installer looks for an installed copy first (typical GOG and Steam folders, and the Windows registry). If it does not find one, browse to:
   - the folder that holds `ASCEND00.COB`, `ASCEND01.COB` and `ASCEND02.COB` (sometimes that is a subfolder such as `ASCEND` or `GAME` under the GOG or Steam install, not the install root), or
   - a disc image (`.iso`, `.bin`, `.cue`, `.img` or `.mdf`), or
   - the CD drive (you can also double-click an `.iso` in Windows to mount it, then pick that drive).
5. Finish the install and start the game from the desktop or Start menu shortcut.

If you pointed it at a CD or a disc image, the three archives are copied into the remake folder, so you do not need the disc afterwards. A GOG or Steam install is left where it is; the remake just points at it. Your original game is never changed.

### Or build from source

You need [Go](https://go.dev/dl/) 1.24 or later.

On Windows, Ebiten needs no C compiler. In a terminal, from the repository:

```bat
go build -o aiscendancy.exe ./cmd/aiscendancy
aiscendancy.exe -game C:\path\to\Ascend
```

On Linux you also need a C compiler and the libraries Ebiten links against (see [Ebiten's install guide](https://ebitengine.org/en/documents/install.html), or the Debian packages listed under "Build and run on Linux" below):

```bash
go build -o aiscendancy ./cmd/aiscendancy
./aiscendancy -game /path/to/Ascend
```

`-game` must be the folder that *directly* contains the three `.COB` files. You can also:

- set the `ASCEND_DIR` environment variable to that folder, or
- put a `"game"` path in `aiscendancy.json` in the folder you start the program from (copy `aiscendancy.json.example` to begin; in JSON, double the backslashes: `{ "game": "C:\\GOG Games\\Ascendancy\\ASCEND" }`), or
- if you set neither, the program looks in `%USERPROFILE%\dosbox\Ascend` on Windows, or `~/dosbox/Ascend` on Linux.

After you build, copy the `hd/` and `voiceover/` folders from the repository next to the executable, so the HD portraits and the intro voice-over are found. (The HD title art is already built into the program.)

The installer source, and a script that rebuilds `AIscendancy-Setup.exe`, are in `installer/` (`./installer/build.sh`). The installer never bundles the original `.COB` files.

### If the game files are not found

There is no in-game folder picker. If the remake cannot see the archives, it exits at once with a message such as `no ascend*.cob in C:\Users\you\dosbox\Ascend`. On Windows that message can flash in a console and vanish; run the program from a terminal to read it.

- Check that `-game`, `ASCEND_DIR`, or the `"game"` key in `aiscendancy.json` points at the folder that actually holds the three `.COB` files, not only the GOG or Steam root if they live in a subfolder.
- `aiscendancy.json` is read from the current working directory, so start the program from the folder that contains that file (the installer shortcuts already do this).
- Use the [Windows installer](https://github.com/Greybeardyt/aiscendancy/releases) if you would rather browse to the folder or image in a window.

### What this fork adds

On top of the upstream remake, this **greybord** build includes HD race portraits and title art (with an Original art switch in Settings), the introduction voice-over, the Hard AI option on the new-game screen, a recently built bar on the colony screen, Build all for every free shipyard, combat skip (next round / skip to 30), orbit multi-select (plain click, Ctrl+click, Ctrl+A, double-click, then L to leave orbit), COL and INV tags on the fleet list, auto-attack, group Navigate, and the other interface work described below.

## What's new in this version

Here is what you get when you install this fork, on top of the upstream remake.

### Menus, Esc, and leaving a game

The title screen now has **Load Saved Game**, **Settings**, and **Exit to Desktop**, as well as New Game and Resume Last Game. You can change sound, video and keys before you start playing, and leave the program cleanly from the menu.

During a game, **Esc** on the galaxy map or a system view opens a proper menu instead of only asking whether to quit. From that dialog you can:

- quick-save (F5) and quick-load (F9)
- open the full Save or Load screen
- take a screenshot (F12)
- open Settings (F2)
- return to the **Main menu** (the current game is closed)
- or quit the program

If you are about to leave unsaved progress, the dialog tells you so. **Yes** and **No** still confirm or cancel. The dialog is sized to fit its buttons, with even margins and the Yes/No bar kept clear at the bottom. Esc on other screens still goes back, and on the title screen it does nothing, so you don't close the game by accident. Defeat and victory screens can also send you to a new game or out to the desktop.

### Load and save

The load and save screen now works like a normal list. Click a slot to **select** it and see its preview, then press **Load** or **Save**. A double-click still opens or writes that slot straight away.

You can **delete** a save from this screen: select it and press Delete (or the Del key). A confirmation asks first, and it cannot be undone. Empty "New save" rows are left alone. Broken or leftover files can be removed the same way.

### New game

There is a **Random** row under the 21 species. Choose it and the game rolls your race when you begin, from the same seed as the rest of the setup, so a given seed is repeatable. While Random is selected, the right-hand panel hides the species name, ability and home world, so the surprise stays intact.

Each species also shows a short **Focus** line: the playstyle its special ability leans toward, without repeating the ability text.

### System view

Planets in the system view are drawn smaller, and stars a little larger, so the star no longer looks tiny next to its worlds and there is more space between bodies. Relative sizes between planet types, and between star types, are kept. Very small worlds stay easy to click.

### Introduction voice-over

The introduction can play an optional voice-over from `voiceover/intro_vo.ogg` next to the program. That file is in this repository (James's recording; it is not baked into the binary). After you build, copy the `voiceover/` folder next to the executable. If the file is missing, the intro plays as usual, with no error message.

When the file is present and the setting is on, it starts with the first frame of the movie. The intro uses a locked mix (music and voice each at a fixed level) so your usual sliders don't throw it off, and the music ducks under the speech, then comes back between lines. The last title frame is held until the take finishes, so the closing line can land on the title. Your everyday volume settings return when the movie ends. A click or most keys still skip back to the menu; F3 and F12 remain available during the intro. You can turn the voice-over off in Settings.

### Keys and settings

Settings (F2) now has three tabs: **Sound**, **Video**, and **Controls**.

**Sound** still has music on/off, music and effects volume, and the silence between tunes. It also has a toggle (and volume) for the introduction voice-over. Changes apply at once.

**Video** lets you choose:

- fullscreen (also F11 or Alt+Enter, and the choice is remembered)
- original 4:3 or widescreen 16:9 (a 1708×960 canvas)
- how the game is scaled to the window: Fit, Integer, or Stretch
- nearest or linear filtering
- VSync
- a windowed size

In widescreen, the system view, galaxy map, list views, research tree and planet screen grow into the extra width. Screens that stay 4:3 are centred on a starfield.

**Controls** lets you rebind almost every key. The defaults are a left-hand cluster around WASD:

- **C** planets (colonies)
- **W** ships (warships)
- **R** research
- **S** species
- **A** galaxy map (on the galaxy map, this returns to the last system you opened)

Click a row and press a key to bind it; Esc cancels. If the key is already used in the same context, the two bindings swap. **Defaults** restores the cluster. The number keys 1–9 stay reserved for fleet groups. Bindings are stored in `aiscendancy.json`.

F1 or **?** still shows the full key help, which follows the current bindings.

### Fleets and movement

You can select several of your ships at once, in the fleet list or the system's ships tab, using ordinary Windows list behaviour: a plain click selects one ship, Ctrl+click toggles, Shift+click selects a range. The list stays open while you add to the group. A destination then orders every selected ship; each one finds its own path. Enter or a double-click still opens a single ship in the fleet list. On the system's ships tab, ships in orbit are hidden from the 3D view, so you pick them in the list or on the planet's orbit slots: a plain click selects one (it no longer jumps straight to that ship's options), a double-click selects every one of your ships in that same orbit, Ctrl+click adds or drops a ship, and Ctrl+A with an orbit context (a selected planet, or a selection already in that orbit) takes every friendly ship there — otherwise Ctrl+A still takes every ship in the system. A later click on the same lone selection opens its ship dialog. **L** (Leave orbit), or the Leave orbit button under the ships list (and in the fleet list's order box), takes every selected ship out of orbit at once, the same way the planet dialog's Leave Orbit button does, and keeps the group selected so you can move or Navigate them together. **N** (Navigate), or the Navigate… button under the ships list, sends every selected ship that can get there to one system, as a convoy when they start together (see below). A ship already at the destination stays put and does not block the others; ships that cannot route there are skipped, and a toast like "2 ships en route, 1 already there" sums it up. **X** cancels the group's orders and disarms their shots.

**Ctrl+1–9** saves the current selection as a session group (from the fleet list or the system view). **1–9** recalls it, dropping ships that have been destroyed or scrapped. Press the same number again quickly to jump to the first living ship in that group.

### Combat and fleets: auto-attack, group orders and convoys

Fights no longer need a click for every gun.

- **Auto-attack** (on by default). Each round your ships at the fight fire every gun they can at enemy ships in range, using as many weapons as their generators and energy allow. Each gun goes for the enemy with the least hull left after the shots already aimed at it. So the fleet finishes off damaged ships and spreads the extra shots, instead of piling everything onto one wreck. With no ship in range, a gun fires at a hostile planet it can reach. Auto-attack never moves a ship. A ship you have ordered to move keeps a generator and the energy it needs for the move. Shots you arm by hand are kept, and auto-attack only fills the guns you left free. Ending the day with auto-attack on fights out the remaining rounds automatically, without the "combat waits" warning. Toggle it with **K** (rebindable in Settings → Controls) or with the **Auto-attack: ON/OFF** button under the combat banner. The setting is saved as `auto-attack` in `aiscendancy.json`.
- **Select all ships**: **Ctrl+A**, or the **Select all ships** button in combat, selects every one of your ships in the system, including ships in orbit (they can be moved or sent elsewhere, but ships in orbit do not fire).
- **Skip quiet combat rounds**. When everything is out of power you no longer have to click through to round 30 by hand. **End Turn**, **Space**, or the combat banner's **Next round** still plays one round. **Skip to 30** (the banner's second row, or the top-right **Auto** button during combat) plays every remaining quiet round in one go, up to 30. The AI still takes its turn and auto-attack still fires each of those rounds. If a skipped round actually does something — a ship moves, someone shoots, auto-attack finds a target — that round is played and the skip stops, so a hit on your ships is never skipped past. Power comes back when you end the day after hitting 30, not at 30 itself. The original Auto and Repeat Move buttons in the top-right panel are movement commands (the same as the A and M keys); in combat they used to do nothing but toast "moves play in the rounds", which made Auto look like a broken skip control. Auto now skips to 30 in combat, with a caption on the panel that says so. Repeat Move is still refused in a fight.
- **Ctrl+click a ship in the 3D view** to add it to the selection or drop it, the same as Ctrl+click in the ships list.
- **Group orders**: with several ships selected, a destination still sends them all. Now **F** at a hovered enemy, or a **click on an enemy ship**, also makes every selected ship fire all the guns that can reach it, each ship using its own weapons and range.

- **Navigate a group as a convoy.** With several ships selected, the ships list now shows **Navigate…** and **Stop** buttons under it, like the single-ship panel. **N** does the same. Navigate… opens the starmap pick ("Navigate 4 ships: click a system"). Pick a star and every selected ship gets the auto-routed, multi-jump trip there. Ships that start in the same system fly as a **convoy**: they all take the slowest ship's route and regroup at every stop, so faster ships wait for slower ones and the group arrives at the slowest ship's pace. A ship's order line shows "convoy of N". Any new order for a ship takes it out of the convoy; the rest carry on. Stop cancels every selected ship's order and shots. This works from the fleet list's multi-select too.
- The ships list and fleet list mark selected rows with a dark teal tint and a thin outline, instead of the old harsh yellow.

None of this changes the combat rules. Convoys are the one movement addition: they only hold faster ships back at stops, and never move a ship faster than its own drive. The other bindings ignore their key while Ctrl is held, so Ctrl+A no longer opens the galaxy map.

### Fleet list filters and status colours

The fleet list (**W**) has filters in the two spare boxes on the right:

- **System** (click, or **F6**): All, or one of the systems where you have ships or builds. A ship in a lane counts under the system it's heading to.
- **Size** (click, or **F7**): All, Small, Medium, Large or Enormous.
- **Status** (click, or **F8**): All, Idle, Combat, Moving, In orbit, Building, Refitting or Colony / Invade. Colony / Invade shows only ships (or ships being built) that carry a Colonizer or an Invasion Module. Those ships also show a small **COL** or **INV** tag on their row in this list and in the system's ships tab, in a soft teal or terracotta, so you can spot them without opening each one.
- **Name**: click the box or press **Ctrl+F** and type. It matches any part of the name and ignores case. Enter or Esc stops typing; Backspace erases, Ctrl+Backspace clears it.

Right click or Shift with the key steps backwards. The filters combine, and "showing X of Y" counts what's left. **[clear]** or **F4** resets them all. **[select all]** or **Ctrl+A** selects every ship shown, and Shift+click ranges only cover the rows shown. So you can, for example, filter the idle ships in one system, select them all and press **N** to send them off as a convoy. Changing a filter drops any selected ships it hides, so N never sends ships you can't see. The filters stay set while the program is open (the system resets when you load or start a game).

Each ship's status line is coloured: **idle** is yellow, and an idle ship out of the lanes in a system where you can see a ship at war with you reads **combat** in red-orange. That uses the same hostile-ship check as combat itself, and the Combat filter matches exactly those ships. Ships with orders keep their order text.

### Several ships at once from several Shipyards

A colony with more than one Shipyard builds more than one ship at a time. The main project works as before: it builds anything, a ship included. Each Shipyard past the first adds a **yard** that builds ships only. So N Shipyards build up to N ships at once, or N−1 ships while the main project builds a structure. One Shipyard plays exactly like the original.

Each ship under construction gets the colony's **full** daily industry, so more yards means more ships. You still pay for each yard (240 industry and an orbit slot), and each ship reserves its crew from the start and takes a free orbit slot while it's built. Every ship in progress counts toward the fleet cap. A blockade stops every yard, as it stops the main project in orbit, and an ongoing project (Endless Party and so on) switches the industry off for the yards too. You can't abandon a Shipyard that the ships under construction need.

The colony screen shows a **SHIPYARDS** box with one row per Shipyard: each ship's name and days left, then the free yards. Click a free yard to open the ship designer, and Build starts the ship there. **Build all** (on the box's title row) opens the same designer once: Build then starts that design in every free yard at the planet, leaving busy yards alone. The first ship takes the name you type; the rest are named as usual (Scout I, Scout II, and so on). Click a ship's row, or its orbit slot, to cancel it. The ships list (**W**) shows every ship under construction as its own "being built, N days" row. The computer players are unchanged: they never build a second Shipyard.

### Recent buildings bar

The colony screen has a small grid of icons on the right, under the planet-wide project buttons: the surface buildings you last started or queued, most recent first (8 at most, kept across colonies and games as `"recent-builds"` in aiscendancy.json). Click one to arm it (a soft blue frame), then click as many squares as you like: each accepting square starts it or queues it, exactly as the square's own build menu would. Click the armed icon again, right click or press Esc to stop. A faded icon has no free square that takes it here; hovering shows its name and why. The queue stack under it gives up a few rows to make room.

### HD race portraits, title backdrop and the Original art setting

The race portraits and the large race pictures are 4x upscales of the original 1995 art. They live in this repository at `hd/portraits/<Species>.png` and `hd/portraits/large/<Species>.png`. After you build, copy the `hd/` folder next to the executable (a release should ship it there too). The game reads them at run time and draws each one smoothly at the original's exact size and position. If a file is missing, it draws the original instead.

The title screen's HD backdrop is a painting after the 1995 title, at `cmd/aiscendancy/art/title-hd.jpg`. It is embedded in the binary. The menu frame and the ASCENDANCY lettering are still taken from your own game files at load.

**Settings → Video → Original art** (`"original-art"` in aiscendancy.json, off by default) switches back to the original portraits, large pictures and title backdrop. It takes effect immediately.

### App icon

The game has its own icon: a stone alien head in a teal stone frame, an original image made for this fork (not the 1995 game's art). It shows on the .exe, the window's title bar and the taskbar, the Start menu and Desktop shortcuts, and the installer. The sources are in `cmd/aiscendancy/icon/`. The exe's icon and version info come from `cmd/aiscendancy/winres/winres.json`, built into the committed `rsrc_windows_*.syso` files with `go-winres make --arch amd64,386` (run in `cmd/aiscendancy`). A plain `go build` picks them up, so only rerun it if the icon changes.

### Research

The research tree now shows **every** technology: known, available, the current topic, and locked ones. Locked techs are dimmed and labelled, with their cost and prerequisites in the right-hand box, so you can plan ahead.

**T** toggles a table of the whole tree. **Ctrl+click** or **Q** queues a tech and any missing prerequisites, in a valid order; a second Ctrl+click removes it. When the current topic finishes, the next available item in the queue starts on its own. **[** and **]** move the selected queued item. The queue is saved with the game. The rules for what you may actually study are unchanged.

### Day-to-day play

**Hold Space** to let days keep passing. A tap still ends one day. After a short pause, held Space advances a day at a steady pace, and **stops** on an event, a popup, a warning, or defeat. After a stop it does not resume until you release Space and press it again.

The interface now has quiet **click, confirm and cancel** sounds. The click is the original's button sound when that file is available; otherwise a short synthesized one. They play more softly than the music and combat cues, and not on every mouse motion or auto-advanced day.

### Windows installer

The prebuilt **AIscendancy-Setup.exe** is on the [Releases](https://github.com/Greybeardyt/aiscendancy/releases) page (see Getting started above). This repository keeps the installer **source** in `installer/` and a rebuild script, `installer/build.sh`. It installs only the remake, plus the HD portraits and intro voice-over from this repository. It first looks for an installed copy of Ascendancy, and can also use a CD or a disc image (`.iso`, `.bin`/`.cue`, `.img` or `.mdf`). From a disc or image, the three game archives are copied into the remake's own folder, so you do not need the disc after setup. The original game data is never bundled in the installer or the GitHub release.

## Build and run on Linux

For the short version, see [Getting started](#or-build-from-source). You need [Go](https://go.dev/dl/) 1.24 or later, a C compiler and the
development headers Ebiten links against. On Debian or Ubuntu:

```bash
sudo apt install gcc pkg-config libc6-dev libgl1-mesa-dev libxcursor-dev \
    libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev
```

For other distributions, see [Ebiten's install guide](https://ebitengine.org/en/documents/install.html).

Build and start the game:

```bash
go build -o aiscendancy ./cmd/aiscendancy
./aiscendancy -game /path/to/Ascend
```

`/path/to/Ascend` is the directory that holds `ascend00.cob`,
`ascend01.cob` and `ascend02.cob`. Without `-game`, the program looks in
`$ASCEND_DIR`, then in `~/dosbox/Ascend`.

F5 saves to `~/.local/share/aiscendancy/quick.json.gz`. Use `-save` to
choose another file.

To avoid typing the same flags every time, put them in an
`aiscendancy.json` file in the directory you start the game from. Copy
`aiscendancy.json.example` to begin. The flags you type on the command line
take precedence over the file.

```json
{ "game": "/path/to/Ascend" }
```

`./aiscendancy -h` lists every flag.

## Build and run on Windows

Most players should use the [installer on Releases](https://github.com/Greybeardyt/aiscendancy/releases). To build from source, Ebiten needs no C compiler on Windows. Install Go 1.24 or later, then run
in a terminal from the repository:

```bat
go build -o aiscendancy.exe ./cmd/aiscendancy
aiscendancy.exe -game C:\path\to\Ascend
```

You can also build the Windows binary from Linux:

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o aiscendancy.exe ./cmd/aiscendancy
```

This fork has been built and played on Windows. The `aiscendancy.json` file
works the same way as on Linux. In JSON, double the backslashes:
`{ "game": "C:\\Games\\Ascend" }`. F5 saves to
`%LOCALAPPDATA%\aiscendancy\quick.json.gz`.

In the game:

- The mouse is enough to play everything.
- Space or the mouse's forward button ends the day; hold Space to keep days passing.
- Esc opens the game menu on the map, or goes back on other screens.
- F5 saves and F9 loads. F2 opens Settings (sound, video and controls). F3 toggles the music. F11 or Alt+Enter toggles fullscreen.
- Optional introduction voice-over: `voiceover/intro_vo.ogg` is in this repository; copy the `voiceover/` folder next to the executable.

## What is in it

- `game/`: the rules, as a headless and deterministic model with no pixels.
- `bot/`: the computer players. A bot's behaviour is a set of weights (its genome). Its decisions use no random numbers.
- `cmd/aiscendancy`: the game itself.
- `cmd/sim`: a headless simulator.
- `cmd/fuzz`: plays many bot-only games, and evolves bot genomes with a genetic algorithm.
- `cmd/mksave`: builds saves offline.
- `cmd/savestat`: compares saves.
- `cob/`, `shp/`, `flic/`, `dip/`, `help/`, `sound/`: readers for the original's file formats.
- `sav/`, `cmd/savedump`: a reader for the original's save games. It was used to calibrate the cluster generator.
- `installer/`: source for the Windows installer and the small helper that copies the original game files from a folder, a CD or a disc image. No original data and no built binaries live here.

The `docs/` directory explains the work in detail:

- `formats.md`: the file formats.
- `rules.md`: every rule, with its source.
- `screens.md`: each screen, against the original's.
- `galaxy.md`: the cluster generator.

```bash
go test ./...      # tests that need the game's files skip without them
```

## Licence

The code is under the MIT licence (`LICENSE`). Copyright for the original
remake is held by Mathieu CUNY; changes in this fork are offered under the
same licence. *Ascendancy* and its assets belong to their owners. This
project is not affiliated with them.
