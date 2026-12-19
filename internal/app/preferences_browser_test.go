package app

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/internal/web"
	"github.com/razzie-cloud/gomoku/tests/browser"
)

// Render production templates/assets without requiring a database for display preferences.
func TestBrowserBoardPreferences(t *testing.T) {
	if os.Getenv("CHROMIUM_EXECUTABLE_PATH") == "" {
		t.Skip("set CHROMIUM_EXECUTABLE_PATH for browser acceptance")
	}
	b := browser.Start(func(req browser.Request) browser.Response {
		u, _ := url.Parse(req.URL)
		r := httptest.NewRequest(req.Method, req.URL, strings.NewReader(req.PostData))
		if strings.HasPrefix(u.Path, "/static/") {
			w := httptest.NewRecorder()
			web.ServeStatic(w, r)
			return browser.Response{Body: w.Body.Bytes(), Status: w.Code, Type: w.Header().Get("Content-Type")}
		}
		n, _ := strconv.Atoi(u.Query().Get("size"))
		if !game.ValidSize(n) {
			n = 15
		}
		acceptLanguage := u.Query().Get("lang")
		if acceptLanguage == "" {
			for key, value := range req.Headers {
				if strings.EqualFold(key, "Accept-Language") {
					acceptLanguage = value
				}
			}
		}
		p := Page{Language: web.SelectLanguage(acceptLanguage), User: identity{ID: "preferences-test", Name: "Alice"}, Title: "New game", Active: "new", Editor: true, RestoreSize: !u.Query().Has("size"), Position: game.Empty(n), BotEnabled: true}
		if u.Query().Has("other") {
			p.User.ID = "other-user"
		}
		if u.Query().Has("error") {
			p.RestoreSize = false
			p.Position.Cells = "bw" + p.Position.Cells[2:]
			p.Error = "Retained fixture draft"
		}
		p.Setup = store.Setup{Color: "b", Opponent: "guest", Initial: p.Position, Level: 3}
		page := "setup"
		if u.Path == "/puzzles" {
			page = "puzzles"
			p.Active = "puzzles"
			p.Puzzles = puzzle.All[:6]
			if u.Query().Has("all") {
				p.Puzzles = puzzle.All
			}
		} else if strings.HasPrefix(u.Path, "/puzzles/") {
			page = "puzzle"
			p.Active = "puzzles"
			p.Puzzle = &puzzle.All[0]
			p.Base = "/puzzles/test"
			p.PuzzleState = puzzle.InitialState(*p.Puzzle)
			for _, board := range p.PuzzleState.Boards {
				p.PuzzleBranches = append(p.PuzzleBranches, PuzzleBranch{Language: p.Language, Board: board, Base: p.Base})
			}
		} else if strings.HasPrefix(u.Path, "/matches/test") || strings.HasPrefix(u.Path, "/play/test") || strings.HasPrefix(u.Path, "/watch/test") {
			page = "match"
			p.Active = "sessions"
			p.Base = strings.TrimSuffix(u.Path, "/state")
			p.Position.Cells = "bw" + p.Position.Cells[2:]
			p.Match = &store.Snapshot{Match: store.Match{ID: "test", CreatorName: "Alice", GuestName: "Black & White", CreatorColor: "b", Opponent: "guest", Position: p.Position, Initial: p.Position, Revision: 1, Status: "active", Moves: []game.Move{{Color: "b", Cell: 0}, {Color: "w", Cell: 1}}}, Role: "owner", Color: "b"}
			if strings.HasPrefix(u.Path, "/play/") || strings.HasPrefix(u.Path, "/watch/") {
				p.User = identity{}
				p.Match.Role = "guest"
				p.Match.Color = "w"
				if strings.HasPrefix(u.Path, "/watch/") {
					p.Match.Role = "viewer"
				}
			}
			if strings.HasSuffix(u.Path, "/state") {
				if !strings.Contains(u.Path, "test-poll") || (u.Query().Get("revision") != "1" && u.Query().Get("revision") != "2") {
					return browser.Response{Status: 204}
				}
				page = "match-state"
				p.Match.Revision = 2
				p.Position.Turn = "w"
				p.Match.Position = p.Position
				if u.Query().Get("revision") == "2" {
					p.Match.Revision = 3
					p.Match.Result = "w"
				}
			}
		} else if u.Path == "/matches" || u.Path == "/matches/archive" {
			page = "list"
			p.Active = "sessions"
			if strings.HasSuffix(u.Path, "/archive") {
				p.Active = "archive"
			}
			for i, state := range []struct{ turn, result, status, undo string }{
				{"b", "", "active", ""}, {"w", "", "active", ""},
				{"b", "b", "complete", ""}, {"w", "w", "complete", ""},
				{"b", "draw", "complete", ""}, {"b", "", "pending", ""},
				{"w", "", "active", "pending"},
			} {
				position := game.Empty(9)
				position.Cells = "bw" + position.Cells[2:]
				position.Turn = state.turn
				p.Matches = append(p.Matches, store.Match{ID: "test", GuestName: "Black & White", CreatorColor: []string{"b", "w"}[i%2], Position: position, Result: state.result, Status: state.status, UndoStatus: state.undo})
			}
		}
		var out bytes.Buffer
		if err := web.Render(&out, page, p); err != nil {
			panic(err)
		}
		return browser.Response{Body: out.Bytes(), Type: "text/html", Headers: map[string]string{"Content-Security-Policy": `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'`}}
	})
	defer b.Close()
	b.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.cspErrors=[];addEventListener('securitypolicyviolation',e=>cspErrors.push(e.violatedDirective));`})
	b.Navigate("https://gomoku.example/matches/new")
	b.Run(`assert(el('[data-board-style]').value==='stones','default style');el('[data-board-style]').value='ox';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));el('[data-size]').value='9';el('[data-size]').dispatchEvent(new Event('change',{bubbles:true}));assert(el('.board').children.length===81,'size changed');`)
	b.Navigate("https://gomoku.example/matches/new")
	b.Run(`assert(el('[data-board-style]').value==='ox','saved style');assert(el('[data-size]').value==='9'&&el('.board').children.length===81,'saved size');assert(!document.querySelector('[data-symbol-key]'),'obsolete color key');`)
	b.Navigate("https://gomoku.example/matches/new?size=13&error=1")
	b.Run(`assert(el('[data-size]').value==='13','error size overwritten');assert(el('[name=cells]').value.startsWith('bw'),'error position lost');`)
	b.Navigate("https://gomoku.example/matches/new?other=1")
	b.Run(`assert(el('[data-board-style]').value==='stones'&&el('[data-size]').value==='15','preferences leaked between users');`)
	for _, language := range []string{"en", "hu"} {
		b.Call("Network.enable", nil)
		b.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language}})
		for _, theme := range []string{"light", "dark"} {
			b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
			for _, width := range []int{390, 768, 1440} {
				b.Viewport(width, 1000)
				b.Navigate("https://gomoku.example/matches/new?lang=" + language)
				b.Run(`const paintLabels=()=>[...document.querySelectorAll('[data-paint-label]')].map(e=>e.textContent).join(',');assert(paintLabels()==='X,O','symbol placement labels');el('[name=paint][value=w]').click();const turn=el('select[name=turn]');assert([...turn.options].map(o=>o.textContent).join(',')==='X,O','symbol turn options');turn.value='w';el('[data-board-style]').value='stones';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));assert([...turn.options].map(o=>o.textContent).join(',')===` + browser.Quote(map[string]string{"en": "Black,White", "hu": "Fekete,Fehér"}[language]) + `,'localized stone turn options');assert(turn.value==='w','style changed selected turn');assert(paintLabels()===[...turn.options].map(o=>o.textContent).join(','),'localized placement labels');assert(el('[name=paint]:checked').value==='w','style changed placement tool');el('[data-board-style]').value='ox';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));assert([...turn.options].map(o=>o.textContent).join(',')==='X,O'&&turn.value==='w','symbol options and selected turn after switch');assert(new FormData(el('#setup')).get('turn')==='w','submitted turn changed');assert(paintLabels()==='X,O','placement labels after switch');assert(new FormData(el('#setup')).get('paint')==='w','submitted placement changed');el('[name=paint][value=b]').click();`)
				b.Run(`assert(el('[data-board-style]').value==='ox','style on reload');assert(document.documentElement.scrollWidth<=innerWidth,'overflow');const style=el('[data-board-style]').getBoundingClientRect(),size=el('[data-size]').getBoundingClientRect();assert(!document.querySelector('.setup-position-panel'),'game type box remains');assert(!document.querySelector('#new-game-menu, a[href="/create"]'),'duplicate creator UI');assert(el('.app-nav [data-nav=new]').getAttribute('href')==='/matches/new','new game destination');assert(size.top>=el('#match-details-heading').getBoundingClientRect().bottom&&style.top>=size.bottom&&style.bottom<=el('[data-opponent]').getBoundingClientRect().top,'board options order');assert(Math.abs(style.left-size.left)<1&&Math.abs(style.width-size.width)<1,'board option edges');assert(Math.abs(style.left-el('.setup-create').getBoundingClientRect().left)<1&&Math.abs(style.width-el('.setup-create').getBoundingClientRect().width)<1,'creator selector edges');assert(Math.abs(style.height-size.height)<1,'selector heights '+JSON.stringify({style:style.height,size:size.height}));el('[data-cell="40"]').click();el('[name=paint][value=w]').click();el('[data-cell="41"]').click();assert(el('[data-cell="40"]').dataset.stone==='b'&&el('[data-cell="41"]').dataset.stone==='w','paint');const cell=el('[data-cell="40"]'),piece=cell.querySelector('.stone'),c=cell.getBoundingClientRect(),s=piece.getBoundingClientRect();assert(Math.abs(c.x+c.width/2-s.x-s.width/2)<1&&Math.abs(c.y+c.height/2-s.y-s.height/2)<1,'icon center');assert(getComputedStyle(el('.board')).backgroundImage==='none','intersection grid remained');assert(getComputedStyle(piece).maskImage.includes('piece-x.svg'),'X icon');assert(getComputedStyle(piece).backgroundColor=== (matchMedia('(prefers-color-scheme: dark)').matches?'rgb(219, 229, 239)':'rgb(38, 54, 75)'),'piece contrast');assert(getComputedStyle(el('[data-cell="41"] .stone')).maskImage.includes('piece-o.svg'),'O icon');assert(!cspErrors.length,'CSP violation '+cspErrors);`)
				b.Run(`assert([...document.querySelectorAll('.setup-color [data-player-color]')].map(e=>e.textContent).join(',')==='X,O','your side choices');assert(el('[data-cell="40"]').title.endsWith(' · X')&&el('[data-cell="41"]').getAttribute('aria-label').endsWith(' · O'),'painted cell labels');el('[data-board-style]').value='stones';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));assert(el('[data-cell="40"]').title.endsWith(' · '+` + browser.Quote(map[string]string{"en": "Black", "hu": "Fekete"}[language]) + `),'cell labels after style switch');assert([...document.querySelectorAll('.setup-color [data-player-color]')].map(e=>e.textContent).join(',')===` + browser.Quote(map[string]string{"en": "Black,White", "hu": "Fekete,Fehér"}[language]) + `,'stone side choices');el('[data-board-style]').value='ox';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));`)
				b.Run(`const style=el('[data-board-style]');
                  for(const value of ['stones','ox']){
                    style.value=value;style.dispatchEvent(new Event('change',{bubbles:true}));
                    const cells=[...document.querySelectorAll('.board .cell')].map(c=>c.getBoundingClientRect());
                    for(const [i,c] of cells.entries()){
                      assert(Math.abs(c.width-cells[0].width)<.1,'equal cell widths');
                      if(i&&cells[i-1].top===c.top)assert(Math.abs(c.left-cells[i-1].right)<.1,'adjacent cells meet '+value+' '+i);
                    }
                  }`)
				screenshot(t, b, fmt.Sprintf("board-ox-%s-%s-%d", language, theme, width))
				// Avoid the unsaved-position guard while leaving the fixture.
				b.Run(`el('#setup').dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));`)
				for _, page := range []string{"match", "puzzle", "puzzles", "sessions", "archive"} {
					path := "/matches/test"
					if page == "puzzle" {
						path = "/puzzles/test"
					}
					if page == "puzzles" {
						path = "/puzzles"
					}
					if page == "sessions" {
						path = "/matches"
					}
					if page == "archive" {
						path = "/matches/archive"
					}
					b.Navigate("https://gomoku.example" + path + "?lang=" + language)
					if page == "puzzles" {
						assertThumbnailCirclesEqual(t, b)
						b.Run(`assert(!document.querySelector('[data-board-style]'),'overview selector');assert(document.documentElement.scrollWidth<=innerWidth,'preview overflow');for(const board of document.querySelectorAll('.puzzle-card .preview')) { const cells=[...board.children], n=Math.sqrt(cells.length);assert(Number.isInteger(n),'cropped square');const piece=board.querySelector('[data-stone=b] .stone'), cell=piece.parentElement.getBoundingClientRect(), icon=piece.getBoundingClientRect();assert(icon.width>=(cell.width-1)*.85,'thumbnail icon too small'); }assert(!cspErrors.length,'overview CSP');`)
					} else if page == "sessions" || page == "archive" {
						assertListPlayerText(t, b, web.SelectLanguage(language), true)
						b.Run(`localStorage.setItem('gomoku:preferences-test',JSON.stringify({style:'stones',size:9}));`)
						b.Navigate("https://gomoku.example" + path + "?lang=" + language)
						assertListPlayerText(t, b, web.SelectLanguage(language), false)
						screenshot(t, b, fmt.Sprintf("player-labels-stones-%s-%s-%s-%d", page, language, theme, width))
						b.Run(`localStorage.setItem('gomoku:preferences-test',JSON.stringify({style:'ox',size:9}));`)
						b.Navigate("https://gomoku.example" + path + "?lang=" + language)
					} else {
						assertBoardPlayerText(t, b, web.SelectLanguage(language), true)
						b.Run(`assert(el('[data-style-choice=ox]').getAttribute('aria-pressed')==='true','saved style');
assert(el('.style-choices').getBoundingClientRect().bottom<=el('.board').getBoundingClientRect().top,'style below board');
el('[data-style-choice=stones]').click();`)
						assertBoardPlayerText(t, b, web.SelectLanguage(language), false)
						screenshot(t, b, fmt.Sprintf("player-labels-stones-%s-%s-%s-%d", page, language, theme, width))
						if page == "puzzle" {
							b.Run(`const previous=el('#puzzle-form');el('.cell:not(:disabled)').click();await wait(()=>el('#puzzle-form')!==previous);
 assert(el('[data-style-choice=stones]').getAttribute('aria-pressed')==='true','style reset after puzzle response');
`)
						}
						b.Run(`el('[data-style-choice=ox]').click();`)
						assertBoardPlayerText(t, b, web.SelectLanguage(language), true)
						b.Run(`assert(document.documentElement.scrollWidth<=innerWidth,'page overflow');`)
					}
					screenshot(t, b, fmt.Sprintf("board-ox-%s-%s-%s-%d", page, language, theme, width))
				}
				b.Navigate("https://gomoku.example/matches/new?lang=" + language)

			}
		}
	}
	for _, language := range []web.Language{web.English, web.Hungarian} {
		b.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language.Tag()}})
		for _, style := range []string{"stones", "ox"} {
			b.Navigate("https://gomoku.example/matches/new")
			b.Run(`el('[data-board-style]').value=` + browser.Quote(style) + `;el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));window.savedHeader=el('header');el('a[href="/matches"]').click();await wait(()=>document.querySelector('.game-card'));assert(el('header')===savedHeader,'list replaced header');`)
			assertListPlayerText(t, b, language, style == "ox")
			b.Run(`el('a[href="/matches/archive"]').click();await wait(()=>el('#content').dataset.active==='archive');assert(el('header')===savedHeader,'archive replaced header');`)
			assertListPlayerText(t, b, language, style == "ox")
			b.Navigate("https://gomoku.example/matches/test-poll")
			assertBoardPlayerText(t, b, language, style == "ox")
			_, white := playerNames(language, style == "ox")
			b.Run(`const board=el('.board');await wait(()=>el('#game-state').dataset.revision==='2');assert(el('.turn').textContent===` + browser.Quote(language.T("%s to move", white)) + `,'polled turn label');await wait(()=>el('#game-state').dataset.revision==='3');assert(el('.board')===board,'poll replaced board');assert(el('.turn').textContent===` + browser.Quote(language.T("%s wins", white)) + `,'polled winner label');assert(el('.history [data-player-color="w"]').textContent===` + browser.Quote(white) + `,'polled history label');localStorage.setItem('gomoku:guest',JSON.stringify({style:` + browser.Quote(style) + `}));`)
			for _, role := range []string{"play", "watch"} {
				b.Navigate("https://gomoku.example/" + role + "/test")
				black, _ := playerNames(language, style == "ox")
				b.Run(`assert(el('.turn').textContent===` + browser.Quote(language.T("%s to move", black)) + `,'public turn label');assert(el('.history [data-player-color="w"]').textContent===` + browser.Quote(white) + `,'public history label');`)
				if role == "play" {
					b.Run(`assert(el('#game-state .hint').textContent===` + browser.Quote(language.T("You play %s", white)) + `,'guest side label');`)
				}
			}
		}
	}
	b.Navigate("https://gomoku.example/matches/new")
	// Navigation through HTMX must restore preferences without replacing the shell.
	b.Run(`window.savedHeader=el('header');el('a[href="/matches/new"]').click();await wait(()=>el('#setup')&&el('[name=cells]').value[40]==='.');assert(el('header')===savedHeader,'header replaced');assert(el('[data-size]').value==='9'&&el('[data-board-style]').value==='ox','swap preferences');`)
	b.Navigate("https://gomoku.example/puzzles?all=1")
	original := make([]string, len(puzzle.All))
	for i, p := range puzzle.All {
		original[i] = p.Initial.Cells
	}
	originalJSON, _ := json.Marshal(original)
	b.Run(`const originals=` + string(originalJSON) + `;document.querySelectorAll('.puzzle-card .preview').forEach((board,j)=>{const shown=[...board.children].map(c=>c.dataset.stone).join(''),original=originals[j];assert(shown.replaceAll('.','')===original.replaceAll('.',''),'cropping lost or reordered pieces');const size=Math.sqrt(shown.length),fullSize=Math.sqrt(original.length),offsets=[];for(let i=0;i<shown.length;i++)if(shown[i]!=='.')offsets.push([i%size,Math.floor(i/size)]);const full=[];for(let i=0;i<original.length;i++)if(original[i]!=='.')full.push([i%fullSize,Math.floor(i/fullSize)]);for(let i=1;i<offsets.length;i++)assert(offsets[i][0]-offsets[0][0]===full[i][0]-full[0][0]&&offsets[i][1]-offsets[0][1]===full[i][1]-full[0][1],'cropping changed position');});`)
	b.Navigate("https://gomoku.example/matches")
	b.Run(`assert(!document.querySelector('[data-board-style]'),'sessions selector');`)
	// Explicit sizes override defaults; every supported grid retains N × N positions.
	for _, n := range []int{9, 13, 15, 19} {
		b.Navigate(fmt.Sprintf("https://gomoku.example/matches/new?size=%d", n))
		b.Run(fmt.Sprintf(`assert(el('.board').children.length===%d,'explicit board size');assert(el('[data-size]').value==='%d','explicit selector size');el('[data-cell="0"]').focus();el('[data-cell="0"]').dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true}));assert(document.activeElement.dataset.cell==='1','keyboard navigation');`, n*n, n))
	}
	b.Run(`el('[data-cell="0"]').click();el('[data-size]').value='13';el('[data-size]').dispatchEvent(new Event('change',{bubbles:true}));await frame();assert(el('[data-size]').value==='19'&&el('[name=cells]').value[0]==='b','cancel resize preserves draft');el('#setup').dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));`)
	b.Navigate("https://gomoku.example/matches/new")
	b.Run(`assert(el('[data-size]').value==='9','canceled resize changed preference');el('[data-board-style]').value='stones';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));assert(getComputedStyle(el('.board')).backgroundImage.includes('board9'),'stone grid restore');el('[data-board-style]').value='ox';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));`)
	// Invalid/unavailable storage must leave the board usable.
	b.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `Storage.prototype.getItem=()=>{throw Error('blocked')};Storage.prototype.setItem=()=>{throw Error('blocked')};`})
	b.Navigate("https://gomoku.example/matches/new")
	b.Run(`assert(el('[data-board-style]').value==='stones','blocked storage fallback');el('[data-board-style]').value='ox';el('[data-board-style]').dispatchEvent(new Event('change',{bubbles:true}));assert(document.documentElement.dataset.pieceStyle==='ox','blocked storage style');assert(!el('[data-preference-error]').hidden,'storage failure feedback');`)
	b.AssertNoErrors()
}

// Compare the actual rasterized rings, since equal CSS sizes alone missed the bug.
func assertThumbnailCirclesEqual(t *testing.T, b *browser.Browser) {
	t.Helper()
	var rects []struct{ X, Y, Width, Height float64 }
	if err := json.Unmarshal(b.Eval(`[...document.querySelectorAll('.puzzle-card:nth-child(2) [data-stone="w"] .stone')].map(e=>{const r=e.getBoundingClientRect();return {X:r.x,Y:r.y,Width:r.width,Height:r.height}})`), &rects); err != nil {
		t.Fatal(err)
	}
	if len(rects) < 2 {
		t.Fatal("fixture must include repeated circles")
	}
	var capture struct{ Data string }
	if err := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png"}), &capture); err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(capture.Data)
	if err != nil {
		t.Fatal(err)
	}
	shot, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	first := rects[0]
	if math.Abs(first.Width-first.Height) > .02 {
		t.Fatalf("circle box is not square: %+v", first)
	}
	for _, r := range rects[1:] {
		if math.Abs(r.Width-first.Width) > .02 || math.Abs(r.Height-first.Height) > .02 {
			t.Fatalf("circle sizes differ: %+v vs %+v", first, r)
		}
		for y := 0; y < int(math.Ceil(first.Height)); y++ {
			for x := 0; x < int(math.Ceil(first.Width)); x++ {
				a := shot.At(int(math.Floor(first.X))+x, int(math.Floor(first.Y))+y)
				z := shot.At(int(math.Floor(r.X))+x, int(math.Floor(r.Y))+y)
				if a != z {
					t.Fatalf("circle raster differs at (%d,%d): %+v vs %+v, colors %v vs %v", x, y, first, r, a, z)
				}
			}
		}
	}
}

func playerNames(language web.Language, symbols bool) (string, string) {
	if symbols {
		return "X", "O"
	}
	return language.T("Black"), language.T("White")
}

func assertListPlayerText(t *testing.T, b *browser.Browser, language web.Language, symbols bool) {
	t.Helper()
	black, white := playerNames(language, symbols)
	statuses, _ := json.Marshal([]string{
		language.T("%s to move", black), language.T("%s to move", white),
		language.T("%s wins", black), language.T("%s wins", white),
		language.T("Draw"), language.T("Waiting for guest"), language.T("Waiting for undo approval"),
	})
	players, _ := json.Marshal([]string{language.T("You play %s", black), language.T("You play %s", white)})
	b.Run(`const expected=` + string(statuses) + `,players=` + string(players) + `,cards=[...document.querySelectorAll('.game-card')];assert(cards.length===expected.length,'list fixtures');for(let i=0;i<cards.length;i++){assert(cards[i].querySelector('.match-status').textContent===expected[i],'list status '+i);assert(cards[i].querySelector('small').textContent===players[i%2],'list side '+i);assert(cards[i].querySelector('strong').textContent==='Black & White','opponent name changed');}assert(!document.querySelector('[data-board-style]'),'list selector');assert(document.documentElement.scrollWidth<=innerWidth,'list overflow');for(const status of document.querySelectorAll('.match-status:has(.turn-stone)')) {const icon=status.querySelector('.turn-stone').getBoundingClientRect(),text=status.querySelector('[data-player-color]').getBoundingClientRect();assert(Math.abs(icon.y+icon.height/2-text.y-text.height/2)<2,'list status alignment');}assert(!cspErrors.length,'list CSP');`)
}

func assertBoardPlayerText(t *testing.T, b *browser.Browser, language web.Language, symbols bool) {
	t.Helper()
	black, white := playerNames(language, symbols)
	b.Run(`assert(el('.turn, .puzzle-turn [data-player-color]').textContent===` + browser.Quote(language.T("%s to move", black)) + `,'board turn label');
if(document.querySelector('#puzzle-form')){
 const active=el('.puzzle-turn [data-active=true] .turn-stone');
 assert(active.dataset.stone==='b' && document.querySelectorAll('.puzzle-turn .turn-stone').length===2,'wrong puzzle side');
 const icons=el('.style-choices').getBoundingClientRect(),restart=el('.flip').getBoundingClientRect();
 assert(Math.abs(icons.top-restart.top)<1 && Math.abs(icons.bottom-restart.bottom)<1,'style and restart alignment');
 const center=e=>{const box=e.getBoundingClientRect();return box.top+box.height/2};
 assert(Math.abs(center(active)-center(el('.puzzle-turn > span'))) < 1,'turn alignment');
 if(innerWidth>=768)assert(Math.abs(center(active)-center(el('.flip')))<1 && Math.abs(center(active)-center(el('h2')))<1,'puzzle row alignment');
}
for(const [color,name] of [['b',` + browser.Quote(black) + `],['w',` + browser.Quote(white) + `]]){const cell=el('button[data-stone="'+color+'"]');assert(cell.title.endsWith(' · '+name)&&cell.getAttribute('aria-label')===cell.title,'board cell label');}if(document.querySelector('#game-state')){assert(el('#game-state .hint').textContent===` + browser.Quote(language.T("You play %s", black)) + `,'match side');assert([...document.querySelectorAll('.history [data-player-color]')].map(e=>e.textContent).join(',')===` + browser.Quote(black+","+white) + `,'move history');assert(el('.match-heading h1').textContent==='Alice · Black & White','match name changed');}for(const status of document.querySelectorAll('.turn:has(.turn-stone)')){const icon=status.querySelector('.turn-stone').getBoundingClientRect(),text=status.querySelector('[data-player-color]').getBoundingClientRect();assert(Math.abs(icon.y+icon.height/2-text.y-text.height/2)<2,'board status alignment');}`)
}
