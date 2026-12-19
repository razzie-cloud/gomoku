package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/tests/browser"
	"github.com/razzie-cloud/gomoku/tests/testdb"
)

func browserFixture(t *testing.T, f *httpFixture) *browser.Browser {
	t.Helper()
	if os.Getenv("CHROMIUM_EXECUTABLE_PATH") == "" {
		t.Skip("set CHROMIUM_EXECUTABLE_PATH for browser acceptance")
	}
	b := browser.Start(func(req browser.Request) browser.Response {
		if strings.Contains(req.URL, "chess.example") {
			return chessReference(t, req)
		}
		r := httptest.NewRequest(req.Method, req.URL, strings.NewReader(req.PostData))
		for k, v := range req.Headers {
			r.Header.Set(k, v)
		}
		if r.Host == "gomoku.example" {
			f.sign(r, f.owner, true)
		}
		w := response(f.handler, r)
		if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/moves") && w.Code == 200 && f.dropNextMutation.CompareAndSwap(true, false) {
			return browser.Response{Status: 200, Type: "text/html", Body: []byte("incomplete fixture response")}
		}
		headers := map[string]string{}
		for k, v := range w.Header() {
			if len(v) > 0 {
				headers[k] = v[0]
			}
		}
		return browser.Response{Body: w.Body.Bytes(), Status: w.Code, Type: w.Header().Get("Content-Type"), Headers: headers}
	})
	t.Cleanup(b.Close)
	b.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.cspErrors=[];addEventListener('securitypolicyviolation',e=>cspErrors.push(e.violatedDirective));`})
	return b
}
func screenshot(t *testing.T, b *browser.Browser, name string) {
	t.Helper()
	var result struct {
		Data string `json:"data"`
	}
	var extent struct{ Width, Height float64 }
	if e := json.Unmarshal(b.Eval(`({Width:innerWidth,Height:document.documentElement.scrollHeight})`), &extent); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png", "captureBeyondViewport": true, "clip": map[string]any{"x": 0, "y": 0, "width": extent.Width, "height": extent.Height, "scale": 1}}), &result); e != nil {
		t.Fatal(e)
	}
	data, e := base64.StdEncoding.DecodeString(result.Data)
	if e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join("..", "..", "docs", "screenshots")
	if e = os.MkdirAll(dir, 0755); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, name+".png"), data, 0644); e != nil {
		t.Fatal(e)
	}
}
func TestBrowserSetupLayoutsAndNavigation(t *testing.T) {
	s := store.New(testdb.Open(t, 4))
	s.Bot = func(ctx context.Context, p game.Position, _ int) (int, error) { return game.TacticalReply(ctx, p) }
	f := newHTTPFixture(t, s)
	b := browserFixture(t, f)
	for _, language := range []string{"en", "hu"} {
		b.Call("Network.enable", nil)
		b.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language}})
		for _, theme := range []string{"light", "dark"} {
			b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
			for _, width := range []int{390, 768, 1440} {
				b.Viewport(width, 1000)
				reference := ""
				if _, err := os.Stat("../../../chess/internal/web/templates.html"); err == nil {
					b.Navigate("https://chess.example/")
					reference = string(b.Eval(`['.brand-mark','.brand>strong','.app-nav ul','.topbar','.service-name'].map(selector=>{const r=document.querySelector(selector).getBoundingClientRect();return {selector,left:r.left-document.querySelector('.topbar').getBoundingClientRect().left,top:r.top,height:r.height}})`))
				}
				b.Navigate(f.cfg.Origin + "/create")
				if reference != "" {
					b.Run(`const reference=JSON.parse(` + browser.Quote(reference) + `);for(const expected of reference){const actual=el(expected.selector).getBoundingClientRect();assert(Math.abs(actual.left-el('.topbar').getBoundingClientRect().left-expected.left)<2&&Math.abs(actual.top-expected.top)<2&&Math.abs(actual.height-expected.height)<2,'Chess alignment '+expected.selector+' '+JSON.stringify({actual,expected}));}`)
				}

				b.AssertNoErrors()
				b.Run(`assert(document.documentElement.lang===` + browser.Quote(language) + `,'language');assert(document.documentElement.scrollWidth<=innerWidth,'overflow');const board=el('.board').getBoundingClientRect();assert(Math.abs(board.width-board.height)<2,'board aspect');const bounds=el('main').getBoundingClientRect();assert(board.right<=bounds.right+1,'board right alignment '+JSON.stringify({board,bounds}));for(const input of document.querySelectorAll('input:not([type=hidden],[type=radio],[type=range]),select')){const box=input.getBoundingClientRect();if(!box.height)continue;assert(Math.abs(box.height-el('select[name=size]').getBoundingClientRect().height)<2,'control heights '+JSON.stringify({name:input.name,height:box.height,select:el('select[name=size]').getBoundingClientRect().height}));}const shield=el('.identity svg').getBoundingClientRect(),name=el('.identity strong').getBoundingClientRect();assert(Math.abs(shield.top+shield.height/2-name.top-name.height/2)<4,'identity center '+JSON.stringify({shield,name,identity:el('.identity').getBoundingClientRect()}));assert(window.cspErrors.length===0,JSON.stringify(cspErrors));`)
				screenshot(t, b, fmt.Sprintf("editor-%s-%s-%d", language, theme, width))
				b.Run(`el('[data-cell="112"]').click();assert(el('input[name=cells]').value[112]==='b','editor stone '+JSON.stringify({editor:el('#setup').elements.editor.value,disabled:el('[data-cell="112"]').disabled,stone:el('[data-cell="112"]').dataset.stone,cells:el('input[name=cells]').value.length,paint:el('#setup').elements.paint.value,form:el('[data-cell="112"]').closest('form')?.id}));assert(!document.querySelector('[data-flip]'),'flip control removed');el('[data-cell="112"]').focus();el('[data-cell="112"]').dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true}));assert(document.activeElement===el('[data-cell="113"]'),'arrow navigation');el('input[value=w][name=paint]').click();el('[data-cell="113"]').click();assert(el('input[name=cells]').value[113]==='w','white paint');el('#setup').dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));`)
				b.Navigate(f.cfg.Origin + "/matches/new")
				b.Run(`const source=el('a[href="https://github.com/dhbloo/rapfi"]');assert(!source.getBoundingClientRect().height,'guest source visible');assert(!document.querySelector('footer a'),'footer source link');el('[data-opponent]').value='bot';el('[data-opponent]').dispatchEvent(new Event('change',{bubbles:true}));assert(source.getBoundingClientRect().height>0,'bot source hidden');assert(source.target==='_blank'&&source.rel==='noopener noreferrer','source link behavior');el('[data-opponent]').value='guest';el('[data-opponent]').dispatchEvent(new Event('change',{bubbles:true}));assert(!source.getBoundingClientRect().height,'source remained visible');el('[data-opponent]').value='bot';el('[data-opponent]').dispatchEvent(new Event('change',{bubbles:true}));const slider=el('#setup-bot-level');slider.value='4';slider.dispatchEvent(new Event('input',{bubbles:true}));assert(slider.type==='range'&&el('#setup-bot-difficulty').value.startsWith('4 · '),'slider label');assert(getComputedStyle(el('.board')).backgroundColor===` + browser.Quote(map[string]string{"light": "rgb(255, 255, 255)", "dark": "rgb(24, 39, 55)"}[theme]) + `,'Sudoku board palette');assert(document.documentElement.scrollWidth<=innerWidth,'normal setup overflow');`)
				screenshot(t, b, fmt.Sprintf("setup-bot-%s-%s-%d", language, theme, width))
				b.Run(`el('#setup').dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));`)

			}
		}
	}
	b.Viewport(320, 900)
	b.Navigate(f.cfg.Origin + "/matches/new?size=19")
	b.Run(`assert(document.documentElement.scrollWidth<=innerWidth,'320 overflow');assert(document.querySelectorAll('.cell').length===361,'19 board');window.header=el('header');el('.app-nav a[href="/matches"]').click();await wait(()=>el('#content').dataset.active==='sessions');assert(el('header')===header,'header replaced');el('.app-nav a[data-nav="new"]').click();await wait(()=>document.querySelector('#setup'));assert(el('header')===header,'header replaced on return');el('[data-opponent]').value='bot';el('[data-opponent]').dispatchEvent(new Event('change',{bubbles:true}));assert(el('[data-guest-name]').hidden,'guest field not hidden');assert(!el('[data-bot-level]').hidden,'bot level hidden');const slider=el('#setup-bot-level');assert(slider.type==='range'&&!slider.disabled,'difficulty must be enabled slider');slider.value='5';slider.dispatchEvent(new Event('input',{bubbles:true}));assert(el('#setup-bot-difficulty').value.startsWith('5 · '),'difficulty output');assert(slider.getAttribute('aria-valuetext')===el('#setup-bot-difficulty').value,'difficulty accessible name');`)
	b.AssertNoErrors()
}
func TestBrowserHumanMovesUndoAndGuest(t *testing.T) {
	s := store.New(testdb.Open(t, 4))
	f := newHTTPFixture(t, s)
	ctx := t.Context()
	out, e := s.Create(ctx, f.owner, uuid.NewString(), store.Setup{Name: "Bob", CreatorName: "Alice", Color: "b", Opponent: "guest", Initial: game.Empty(15)})
	if e != nil {
		t.Fatal(e)
	}
	owner := browserFixture(t, f)
	guest := browserFixture(t, f)
	guest.Call("Page.navigate", map[string]any{"url": f.cfg.ShareOrigin + "/g#" + out.PlayToken})
	waitPage(t, guest, `document.querySelector("#guest-continue")!==null`)
	guest.Run(`assert(location.hash==='','fragment retained');assert(!document.querySelector('.identity'),'guest identity');el('#guest-continue').click();`)
	waitPage(t, guest, `document.querySelector('#match')!==null`)
	guest.Run(`assert(document.querySelector('.badge').textContent==='Guest','guest badge');`)
	owner.Navigate(f.cfg.Origin + "/matches/" + out.ID)
	f.dropNextMutation.Store(true)
	owner.Run(`window.board=el('.board');el('[data-cell="112"]').click();await wait(()=>!el('#retry-request').hidden);assert(el('#game-state').dataset.revision==='2','uncertain response changed client state');el('#retry-request').click();await wait(()=>el('#game-state').dataset.revision==='3');assert(el('.history').children.length===1,'retry duplicated move');assert(el('.board')===board,'board replaced on move');assert(el('[data-cell="112"]').dataset.stone==='b','stone missing');`)
	guest.Run(`await wait(()=>el('#game-state').dataset.revision==='3');el('[data-cell="113"]').click();await wait(()=>el('#game-state').dataset.revision==='4');`)
	owner.Run(`await wait(()=>el('#game-state').dataset.revision==='4');el('[popovertarget="game-menu"]').click();await frame();el('form[action$="/undo"] button').click();await wait(()=>el('#game-state').dataset.revision==='5');assert(el('[data-cell="114"]').disabled,'move allowed while pending');`)
	guest.Run(`await wait(()=>document.querySelector('form[action$="/undo-approve"]'));el('form[action$="/undo-approve"] button').click();await wait(()=>el('#game-state').dataset.revision==='6');assert(el('[data-cell="112"]').dataset.stone==='.'&&el('[data-cell="113"]').dataset.stone==='.' ,'undo failed');`)
	owner.Run(`await wait(()=>el('#game-state').dataset.revision==='6');assert(el('.board')===board,'board replaced on undo');`)
	owner.Run(`el('[data-cell="112"]').click();await wait(()=>el('#game-state').dataset.revision==='7');`)
	guest.Run(`await wait(()=>el('#game-state').dataset.revision==='7');el('[data-cell="113"]').click();await wait(()=>el('#game-state').dataset.revision==='8');`)
	owner.Call("Network.enable", nil)
	for _, language := range []string{"en", "hu"} {
		owner.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language}})
		for _, theme := range []string{"light", "dark"} {
			owner.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
			for _, width := range []int{390, 768, 1440} {
				owner.Viewport(width, 1000)
				owner.Navigate(f.cfg.Origin + "/matches/" + out.ID)
				owner.Run(`await frame();assert(document.documentElement.scrollWidth<=innerWidth,'game overflow');const board=el('.board').getBoundingClientRect();if(innerWidth>760)assert(Math.abs(board.left-el('h1').getBoundingClientRect().left)<2,'shared left edge');assert(document.querySelectorAll('.cell[data-stone=b],.cell[data-stone=w]').length===2,'stored stones');assert(window.cspErrors.length===0,JSON.stringify(cspErrors));`)
				screenshot(t, owner, fmt.Sprintf("game-%s-%s-%d", language, theme, width))
				owner.Run(`const trigger=el('[popovertarget="game-menu"]');trigger.click();await frame();const a=trigger.getBoundingClientRect(),menu=el('#game-menu').getBoundingClientRect();assert(Math.abs(menu.left-a.left)<2||Math.abs(menu.right-a.right)<2,'game menu horizontal alignment');assert(Math.abs(menu.top-a.bottom)<2||Math.abs(menu.bottom-a.top)<2,'game menu vertical alignment');assert(menu.left>=0&&menu.right<=innerWidth&&menu.top>=0&&menu.bottom<=innerHeight,'game menu outside viewport');`)
				screenshot(t, owner, fmt.Sprintf("menu-%s-%s-%d", language, theme, width))
				owner.Run(`el('#game-menu').hidePopover();`)

				for _, path := range []string{"/matches", "/matches/archive", "/puzzles"} {
					owner.Navigate(f.cfg.Origin + path)
					owner.Run(`assert(document.documentElement.scrollWidth<=innerWidth,'list overflow');for(const card of document.querySelectorAll('.card-link,.puzzle-card')){const box=card.getBoundingClientRect();assert(box.left>=0&&box.right<=innerWidth,'card bounds');}assert(window.cspErrors.length===0,JSON.stringify(cspErrors));`)
					if width == 390 || width == 1440 {
						screenshot(t, owner, fmt.Sprintf("%s-%s-%s-%d", strings.ReplaceAll(path[1:], "/", "-"), language, theme, width))
					}
				}
			}
		}
	}

	owner.AssertNoErrors()
	guest.AssertNoErrors()
}
func TestBrowserBotAndPuzzle(t *testing.T) {
	s := store.New(testdb.Open(t, 4))
	s.Bot = func(ctx context.Context, p game.Position, _ int) (int, error) { return game.TacticalReply(ctx, p) }
	f := newHTTPFixture(t, s)
	b := browserFixture(t, f)
	b.Navigate(f.cfg.Origin + "/matches/new")
	b.Run(`el('[data-opponent]').value='bot';el('[data-opponent]').dispatchEvent(new Event('change',{bubbles:true}));el('#setup').requestSubmit();`)
	waitPage(t, b, `document.querySelector('#match')!==null`)
	b.Run(`el('[data-cell="112"]').click();await wait(()=>el('#game-state').dataset.revision==='2');assert(el('.history').children.length===2,'bot reply missing');el('[popovertarget="game-menu"]').click();await frame();el('form[action$="/undo"] button').click();await wait(()=>el('#game-state').dataset.revision==='3');assert(document.querySelectorAll('.cell[data-stone=b],.cell[data-stone=w]').length===0,'bot undo');`)
	p := puzzle.All[0]
	b.Navigate(f.cfg.Origin + "/puzzles/" + p.ID)
	b.Run(`assert(!document.querySelector('.fireworks'),'unfinished puzzle celebrated');`)
	history := []int{}
	for {
		decisions := []puzzle.Decision{}
		for _, cell := range history {
			decisions = append(decisions, puzzle.Decision{Branch: "b0", Cell: cell})
		}
		state, e := puzzle.Replay(t.Context(), p, decisions)
		if e != nil {
			t.Fatal(e)
		}
		if state.Done() {
			break
		}
		pos := state.Boards[0].Position
		node := p.Proof
		for i := 0; i < len(history) && node != nil; i++ {
			node = node.Next
		}
		cell := -1
		if node != nil {
			cell = node.Move
		} else {
			wins := game.WinningCells(pos, p.Initial.Turn)
			if len(wins) > 0 {
				cell = wins[0]
			}
		}
		if cell < 0 {
			t.Fatal("puzzle fixture has no winning continuation")
		}
		history = append(history, cell)
		b.Eval(fmt.Sprintf(`document.querySelector('[data-cell="%d"]').click()`, cell))
		waitPage(t, b, fmt.Sprintf(`document.querySelector('input[name=decisions]')&&JSON.parse(document.querySelector('input[name=decisions]').value).length===%d`, len(history)))
		b.Run(`assert(!!document.querySelector('.fireworks')===(el('#puzzle-form').dataset.solved==='true'),'puzzle celebration differs from completion');`)
	}

	b.Run(`assert([...document.querySelectorAll('.cell')].every(c=>c.disabled),'solved board unlocked');assert(document.querySelectorAll('.winning').length===5 && el('.winning').title.includes('Winning line'),'puzzle winning line');assert(el('.puzzle-summary.badge.green').textContent==='Done'&&!document.querySelector('.puzzle-turn'),'win badge');`)
	b.Run(`assert(el('[data-next-puzzle]').getAttribute('href')===` + browser.Quote("/puzzles/"+puzzle.All[1].ID) + `,'next unfinished destination');window.puzzleShell=el('header');el('[data-next-puzzle]').click();await wait(()=>location.pathname===` + browser.Quote("/puzzles/"+puzzle.All[1].ID) + `&&document.querySelector('#puzzle-form'));assert(el('header')===puzzleShell,'next puzzle replaced shell');`)
	done, e := s.Completed(t.Context(), f.owner)
	if e != nil || !done[p.ID] {
		t.Fatal("completion not persisted", e)
	}
	b.Navigate(f.cfg.Origin + "/puzzles")
	b.Run(`assert(!document.querySelector('.fireworks'),'fireworks survived navigation');assert(document.querySelectorAll('.puzzle-card').length===` + fmt.Sprint(len(puzzle.All)) + `,'puzzle count');assert(document.querySelector('.puzzle-card.completed'),'completion marker');`)
	b.Navigate(f.cfg.Origin + "/puzzles/" + p.ID)
	b.Run(`assert(!document.querySelector('.fireworks'),'reopened puzzle celebrated');assert(cspErrors.length===0,'puzzle fireworks violated CSP');`)
	b.AssertNoErrors()
}

func waitPage(t *testing.T, b *browser.Browser, expression string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if string(b.Eval(`document.readyState==='complete'&&(`+expression+`)`)) == "true" {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Log(string(b.Eval(`JSON.stringify({text:document.body.innerText.slice(0,300),csp:window.cspErrors})`)))
	b.AssertNoErrors()
	t.Fatal("page did not reach expected state: ", expression)
}
