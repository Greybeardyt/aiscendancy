package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/rewk/aiscendancy/assets"
	"github.com/rewk/aiscendancy/game"
	"github.com/rewk/aiscendancy/ui"
)

// The quit prompt (Esc on a root system, or another root with nothing
// to back out of): a prompt plus quick save (F5), quick load (F9),
// Save..., Load... (the slots screen), Screenshot (F12), Settings (F2)
// and, in a game, Main menu, so the game plays with the mouse alone.
// The second line warns that leaving unsaved will lose the game; Quick
// save and Save… are on the same dialog.

// quitPrompt is the question; quitSave, quitLoad its buttons' first row,
// quitSaveAs, quitLoadAs the second, quitShot and quitSet the third,
// quitMenu the fourth (full width), between the title and the answers.
// layoutQuit recentres these whenever the logical canvas changes: the
// frame and the buttons share one origin, in 4:3 and in 16:9. (A one-time
// init from dlgBox left the buttons on the 4:3 x while the frame followed
// the widescreen pad.)
var (
	quitPrompt               = prompt{[]string{"Quit AIscendancy?", "Unsaved progress will be lost."}, "Yes (Enter)", "No (Esc)"}
	quitBox, quitYes, quitNo rect
	quitSave, quitLoad       rect
	quitSaveAs, quitLoadAs   rect
	quitShot, quitSet        rect
	quitMenu                 rect
)

const (
	quitButtonRows = 4
	quitBoxW       = (488 - 152) * zoom
	quitBarInset   = 8 * zoom
	quitBarH       = 31 * zoom
	quitPad        = 3 * discGap
	// quitTitlePad is the gap under the last title line: half quitPad,
	// since a text line's box already carries slack below the glyphs,
	// so the space above the buttons looks the same as below them.
	quitTitlePad = quitPad / 2
	// help.shp frame 0 (336x256 original px): the footer's stone rim
	// starts at row 209, the dark Yes/No bar runs 217..247, the bottom
	// rim 248..255. A taller dialog is split at the rim (dlgFootOrigY),
	// so the whole footer, rim included, stays at the bottom.
	dlgFootOrigY = 209
	dlgFootH     = (256 - dlgFootOrigY) * zoom // the footer's height, native px
)

func init() { layoutQuit() }

func quitRects() (box, yes, no rect) { return quitBox, quitYes, quitNo }

// layoutQuit sizes the quit/menu dialog so the title, the four button
// rows and the Yes/No bar fit with even padding, then centres the
// frame on the logical canvas. Called from applyLayout.
func layoutQuit() {
	lines := len(quitPrompt.lines)
	titleH := dlgTitleY + zoom*promptLineH*lines
	block := quitButtonRows*discOKH + (quitButtonRows-1)*2*discGap
	h := titleH + quitTitlePad + block + quitPad + dlgFootH
	if minH := (376 - 120) * zoom; h < minH {
		h = minH
	}
	w := quitBoxW
	x0 := (screenW - w) / 2
	y0 := (screenH - h) / 2
	quitBox = rect{x0, y0, x0 + w, y0 + h}
	bar := rect{
		quitBox.X0 + quitBarInset,
		quitBox.Y1 - quitBarInset - quitBarH,
		quitBox.X1 - quitBarInset,
		quitBox.Y1 - quitBarInset,
	}
	mid := (bar.X0 + bar.X1) / 2
	quitYes = rect{bar.X0, bar.Y0, mid, bar.Y1}
	quitNo = rect{mid, bar.Y0, bar.X1, bar.Y1}
	quitSave, quitLoad = quitButtons(0)
	quitSaveAs, quitLoadAs = quitButtons(1)
	quitShot, quitSet = quitButtons(2)
	quitMenu = quitMenuRect()
}

// quitButtons lays row k of the buttons out: discOKW x discOKH, 2 x
// discGap apart, the four rows' block centred between the title lines
// and the footer's rim, with quitPad above and below.
func quitButtons(k int) (left, right rect) {
	cx := (quitBox.X0 + quitBox.X1) / 2
	titleBottom := quitBox.Y0 + dlgTitleY + zoom*promptLineH*len(quitPrompt.lines)
	availTop := titleBottom + quitTitlePad
	availBot := quitBox.Y1 - dlgFootH - quitPad // above the footer's rim
	block := quitButtonRows*discOKH + (quitButtonRows-1)*2*discGap
	y0 := availTop + (availBot-availTop-block)/2 + k*(discOKH+2*discGap)
	y1 := y0 + discOKH
	return rect{cx - discGap - discOKW, y0, cx - discGap, y1}, rect{cx + discGap, y0, cx + discGap + discOKW, y1}
}

// quitMenuRect is the full-width Main menu button on the last row.
func quitMenuRect() rect {
	left, right := quitButtons(3)
	return rect{left.X0, left.Y0, right.X1, left.Y1}
}

// back is Esc or the back button: the top screen's mode is cancelled,
// else on the galaxy map (not a Navigate pick) or a system view the
// quit/menu dialog opens (A / the galaxy key still switch those
// screens). Other screens pop, with a climb due (navDue) run from the
// screen below if a system leaves that way. On a root with nothing left
// to back out of, the same dialog comes up.
func (a *app) back() error {
	if c, ok := a.top().(interface{ cancel() bool }); ok && c.cancel() {
		a.uiCancel()
		return nil
	}
	if a.inGame() {
		switch s := a.top().(type) {
		case *starmapScreen:
			if s.nav == nil {
				a.quitting = true
				a.uiCancel()
				return nil
			}
		case *systemScreen:
			a.quitting = true
			a.uiCancel()
			return nil
		}
	}
	if len(a.stack) <= 1 {
		if _, ok := a.top().(*openingScreen); ok {
			return nil // Esc does nothing on the title
		}
		a.quitting = true
		a.uiCancel()
		return nil
	}
	v, ok := a.top().(*systemScreen)
	var due []game.Event
	if ok && v.replay != nil {
		due = v.replay.navDue
	}
	if err := a.pop(); err != nil {
		return err
	}
	a.uiCancel()
	if len(due) == 0 {
		return nil
	}
	a.navigate(due)
	return nil
}

// answerQuit closes the prompt: quit (ebiten.Termination) or stay.
func (a *app) answerQuit(yes bool) error {
	a.quitting = false
	if yes {
		return ebiten.Termination
	}
	return nil
}

// quitUpdate reads the prompt's keys and clicks while it is up.
func (a *app) quitUpdate() error {
	click := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	x, y := a.mouse()
	if a.quitSaveLoad(inpututil.IsKeyJustPressed(ebiten.KeyF5) || click && quitSave.has(x, y),
		inpututil.IsKeyJustPressed(ebiten.KeyF9) || click && quitLoad.has(x, y)) {
		return nil
	}
	if click && a.openSlots(quitSaveAs.has(x, y), quitLoadAs.has(x, y)) {
		return nil
	}
	if click && quitShot.has(x, y) { // F12 is Update's, everywhere
		a.snapDue = true
		return nil
	}
	if click && quitSet.has(x, y) {
		a.quitting = false
		a.openSettings()
		return nil
	}
	if click && a.inGame() && quitMenu.has(x, y) {
		a.goMainMenu()
		return nil
	}
	if ok, yes := quitPrompt.update(a); ok {
		return a.answerQuit(yes)
	}
	return nil
}

// clearGame drops the current game and session state so a new game or
// the main menu starts clean: fleets, the research queue, groups, the
// last system, popups and the stack.
func (a *app) clearGame() {
	if a.music != nil && a.music.held {
		a.music.hold(false)
	}
	a.quitting = false
	a.warn = nil
	a.g, a.player, a.e, a.cl = nil, 0, nil, nil
	a.bots, a.log, a.greeted = nil, nil, nil
	a.discoveries, a.discTotal, a.discStory, a.charged, a.victory = nil, 0, false, false, game.NoVictory
	a.explored, a.colReports, a.contacts, a.proposals = nil, nil, nil, nil
	a.resQueue = nil
	a.fleetGroups = [9][]*game.Starship{}
	a.fleetJumpN, a.fleetJumpT = 0, 0
	a.lastSystem, a.lastSystemSet = 0, false
	a.orbitSlots = nil
	a.endTxt, a.winTxt, a.winFor = nil, nil, game.NoVictory
	a.toast, a.toastErr, a.toastUntil = "", false, 0
	a.spaceHoldFrom, a.spaceHoldDue, a.spaceHoldLock = 0, 0, false
	a.planetsIdleFirst, a.planetsProjectsFirst, a.planetsSort = false, false, 0
	clear(a.stack)
	a.stack = nil
}

// goMainMenu tears the current game down and opens the title menu
// (the opening screen when its art is loaded, else New Game).
func (a *app) goMainMenu() {
	a.clearGame()
	a.uiCancel()
	if a.opening != nil {
		a.open([]screen{newOpeningScreen()})
		return
	}
	a.open([]screen{newNewGameScreen()})
}

// quitSaveLoad is the quick save (the prompt stays) or load (it closes
// once loaded), without Ebiten; true when one was pressed.
func (a *app) quitSaveLoad(save, load bool) bool {
	switch {
	case save:
		if a.inGame() {
			a.save()
		}
	case load:
		if a.load() {
			a.quitting = false
		}
	default:
		return false
	}
	return true
}

// openSlots closes the prompt over the slots screen, Save (in a game) or
// Load; true when one was pressed.
func (a *app) openSlots(saving, loading bool) bool {
	switch {
	case saving && a.inGame(), loading:
		a.quitting = false
		a.push(newSlotsScreen(saving))
	case !saving:
		return false
	}
	return true
}

// drawQuit paints the prompt and its buttons.
func (a *app) drawQuit(frame *ebiten.Image) {
	p := quitPrompt
	if !a.inGame() {
		p.lines = []string{"Quit AIscendancy?"}
	}
	p.draw(a, frame)
	mx, my := a.mouse()
	if a.inGame() {
		drawButton(frame, quitSave, "Quick save (F5)", quitSave.has(mx, my))
		drawButton(frame, quitSaveAs, "Save…", quitSaveAs.has(mx, my))
	} else {
		drawButtonOff(frame, quitSave, "Quick save (F5)")
		drawButtonOff(frame, quitSaveAs, "Save…")
	}
	drawButton(frame, quitLoad, "Quick load (F9)", quitLoad.has(mx, my))
	drawButton(frame, quitLoadAs, "Load…", quitLoadAs.has(mx, my))
	drawButton(frame, quitShot, "Screenshot (F12)", quitShot.has(mx, my))
	drawButton(frame, quitSet, "Settings (F2)", quitSet.has(mx, my))
	if a.inGame() {
		drawButton(frame, quitMenu, "Main menu", quitMenu.has(mx, my))
	}
}

// prompt is a yes/no question drawn as the structure dialog: help.shp's
// box at dlgBox, a line every promptLineH original px, the answers the
// button bar's halves (no "": yes alone, the whole bar). Enter/Y yes,
// Esc/N/back button no. Its owner routes Update to it: the screen under
// it gets no input.
type prompt struct {
	lines   []string
	yes, no string
}

const promptLineH = 20

// rects are the box and its two buttons, native px.
func (p prompt) rects() (box, yes, no rect) {
	if len(p.lines) > 0 && p.lines[0] == "Quit AIscendancy?" {
		return quitRects()
	}
	if p.no == "" {
		return dlgBox, dlgBar, rect{}
	}
	mid := (dlgBar.X0 + dlgBar.X1) / 2
	return dlgBox, rect{dlgBar.X0, dlgBar.Y0, mid, dlgBar.Y1}, rect{mid, dlgBar.Y0, dlgBar.X1, dlgBar.Y1}
}

// update reads the keys and clicks: answered, and the answer. A yes
// chimes, a no ticks (uiOK, uiCancel).
func (p prompt) update(a *app) (answered, yes bool) {
	switch {
	case keyJustPressed(ebiten.KeyEnter), keyJustPressed(ebiten.KeyY):
		answered, yes = true, true
	case keyJustPressed(ebiten.KeyEscape), keyJustPressed(ebiten.KeyN),
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButton3):
		answered, yes = true, false
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		x, y := a.mouse()
		_, by, bn := p.rects()
		switch {
		case by.has(x, y):
			answered, yes = true, true
		case bn.has(x, y):
			answered, yes = true, false
		}
	}
	if answered {
		if yes {
			a.uiOK()
		} else {
			a.uiCancel()
		}
	}
	return answered, yes
}

// lineAt is the line under (x, y), −1 none: its row promptLineH tall
// from where draw prints it, across the box, cut at the button bar (no
// row overlaps an answer). An owner with clickable lines reads it before
// update.
func (p prompt) lineAt(x, y float64) int {
	b, _, _ := p.rects()
	for k := range p.lines {
		y0 := b.Y0 + dlgTitleY + zoom*promptLineH*k
		r := rect{b.X0, y0, b.X1, min(y0+zoom*promptLineH, dlgBar.Y0)}
		if r.Y0 < r.Y1 && r.has(x, y) {
			return k
		}
	}
	return -1
}

// draw paints the prompt: the lines centred, the hovered answer yellow.
func (p prompt) draw(a *app, frame *ebiten.Image) { p.drawHot(a, frame, -1) }

// drawHot is draw with line hot yellow (a clickable line hovered), −1
// none.
func (p prompt) drawHot(a *app, frame *ebiten.Image, hot int) {
	mx, my := a.mouse()
	b, by, bn := p.rects()
	drawDlgFrame(frame, a.spr(dlgBank, 0), b)
	centre := func(r rect, s string, y float64, c color.RGBA) {
		s = fitWidth(s, float64(r.X1-r.X0-4*padX), bigFace)
		ui.Print(frame, s, bigFace, float64(r.X0+r.X1)/2-ui.Width(s, bigFace)/2, y, c)
	}
	for k, l := range p.lines {
		c := textColour
		if k == hot {
			c = yellow
		}
		centre(b, l, float64(b.Y0+dlgTitleY+zoom*promptLineH*k), c)
	}
	for _, btn := range []struct {
		r   rect
		txt string
	}{{by, p.yes}, {bn, p.no}} {
		if btn.txt == "" {
			continue
		}
		c := textColour
		if btn.r.has(mx, my) {
			c = yellow
		}
		centre(btn.r, btn.txt, float64(btn.r.Y0+btn.r.Y1)/2-bigFace.Size*0.6, c)
	}
}

// drawDlgFrame paints the help.shp dialog frame in box. A box the
// sprite's size is drawn as-is; a taller one keeps the top and the
// Yes/No bar, filling the gap so the quit menu's extra rows fit.
func drawDlgFrame(dst *ebiten.Image, sp *assets.Sprite, box rect) {
	fillRectWith(dst, box, dlgFill)
	if sp == nil || sp.Image == nil {
		vector.StrokeRect(dst, float32(box.X0), float32(box.Y0), float32(box.X1-box.X0), float32(box.Y1-box.Y0), zoom, btnLight, false)
		return
	}
	src := sp.Image.Bounds()
	natW, natH := src.Dx()*zoom, src.Dy()*zoom
	if box.X1-box.X0 == natW && box.Y1-box.Y0 == natH {
		drawSprite(dst, sp, float64(box.X0), float64(box.Y0))
		return
	}
	split := dlgFootOrigY
	if split <= 0 || split >= src.Dy() {
		drawSprite(dst, sp, float64(box.X0), float64(box.Y0))
		return
	}
	topH := split * zoom
	botH := (src.Dy() - split) * zoom
	// Clip the destination and draw the whole sprite: the top keeps the
	// title, the bottom keeps the Yes/No bar, both with the same origin
	// rule as a normal prompt (drawSprite).
	drawSprite(clipped(dst, rect{box.X0, box.Y0, box.X1, box.Y0 + topH}), sp, float64(box.X0), float64(box.Y0))
	drawSprite(clipped(dst, rect{box.X0, box.Y1 - botH, box.X1, box.Y1}), sp, float64(box.X0), float64(box.Y1-natH))
	// The gap between: the frame's band just above the footer (side
	// rims and the starfield inside), tiled down, so the stretch shows
	// no seam.
	gap := rect{box.X0, box.Y0 + topH, box.X1, box.Y1 - botH}
	band := min(64, split)
	if gap.Y1 > gap.Y0 && band > 0 {
		src0 := src.Min.Y + split - band
		strip := sp.Image.SubImage(image.Rect(src.Min.X, src0, src.Max.X, src0+band)).(*ebiten.Image)
		gdst := clipped(dst, gap)
		for y := gap.Y0; y < gap.Y1; y += band * zoom {
			var op ebiten.DrawImageOptions
			op.GeoM.Scale(zoom, zoom)
			op.GeoM.Translate(float64(box.X0), float64(y))
			gdst.DrawImage(strip, &op)
		}
	}
}
