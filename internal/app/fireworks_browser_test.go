package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/razzie-cloud/gomoku/internal/game"
	"github.com/razzie-cloud/gomoku/internal/store"
	"github.com/razzie-cloud/gomoku/tests/browser"
	"github.com/razzie-cloud/gomoku/tests/testdb"
)

func TestBrowserWinFireworks(t *testing.T) {
	s := store.New(testdb.Open(t, 4))
	s.Bot = func(ctx context.Context, p game.Position, _ int) (int, error) { return game.TacticalReply(ctx, p) }
	f := newHTTPFixture(t, s)
	for _, tc := range []struct {
		name, color, opponent                      string
		guest, remote, lose, viewer, reduced, draw bool
	}{
		{name: "black bot win", color: "b", opponent: "bot"},
		{name: "white bot win", color: "w", opponent: "bot"},
		{name: "owner guest win", color: "b", opponent: "guest"},
		{name: "guest player win", color: "w", opponent: "guest", guest: true},
		{name: "remote resignation win", color: "b", opponent: "guest", remote: true},
		{name: "loss", color: "b", opponent: "guest", remote: true, lose: true},
		{name: "bot loss", color: "b", opponent: "bot", lose: true},
		{name: "draw", color: "b", opponent: "bot", draw: true},
		{name: "viewer", color: "b", opponent: "guest", remote: true, viewer: true},
		{name: "reduced motion", color: "b", opponent: "bot", reduced: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			position := game.Empty(9)
			position.Turn = tc.color
			if tc.guest {
				position.Turn = game.Other(tc.color)
			}
			position.Cells = position.Turn + position.Turn + position.Turn + position.Turn + position.Cells[4:]
			cell := 4
			if tc.lose && !tc.remote {
				stone := game.Other(tc.color)
				position.Cells = stone + stone + stone + stone + position.Cells[4:]
				cell = 40
			}
			if tc.draw {
				cells := []byte(position.Cells)
				for i := range cells {
					cells[i] = 'b'
					if (i%9+2*(i/9))%4 >= 2 {
						cells[i] = 'w'
					}
				}
				cell = 80
				cells[cell] = '.'
				position.Cells = string(cells)
			}
			setup := store.Setup{Name: "Bob", CreatorName: "Alice", Color: tc.color, Opponent: tc.opponent, Initial: position}
			if tc.opponent == "bot" {
				setup.Level = 1
			}
			created, err := s.Create(t.Context(), f.owner, uuid.NewString(), setup)
			if err != nil {
				t.Fatal(err)
			}
			var session string
			if tc.opponent == "guest" && !tc.guest {
				_, session, err = s.Exchange(t.Context(), created.PlayToken)
				if err != nil {
					t.Fatal(err)
				}
			}
			b := browserFixture(t, f)
			if tc.reduced {
				b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
			}
			url := f.cfg.Origin + "/matches/" + created.ID
			if tc.guest {
				b.Call("Page.navigate", map[string]any{"url": f.cfg.ShareOrigin + "/g#" + created.PlayToken})
				waitPage(t, b, `document.querySelector('#guest-continue')!==null`)
				b.Run(`el('#guest-continue').click();`)
				waitPage(t, b, `document.querySelector('#match')!==null`)
				url = f.cfg.ShareOrigin + "/play/" + created.ID
			} else {
				if tc.viewer {
					url = f.cfg.ShareOrigin + "/watch/" + created.ViewToken
				}
				b.Navigate(url)
			}
			b.Run(`assert(!document.querySelector('.fireworks'),'unfinished game celebrated');window.bursts=0;const play=fireworks.play;fireworks.play=()=>{bursts++;play()};window.board=el('.board');`)
			if tc.remote {
				auth := store.Auth{Session: session}
				if tc.lose {
					auth = store.Auth{Owner: f.owner}
				}
				snap, err := s.Read(t.Context(), created.ID, auth)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = s.Mutate(t.Context(), created.ID, auth, store.Mutation{RequestID: uuid.NewString(), Revision: snap.Revision, Action: "resign"}); err != nil {
					t.Fatal(err)
				}
			} else {
				if tc.name == "owner guest win" {
					f.dropNextMutation.Store(true)
				}
				b.Run(fmt.Sprintf(`el('[data-cell="%d"]').click();`, cell))
				if tc.name == "owner guest win" {
					b.Run(`await wait(()=>!el('#retry-request').hidden);assert(bursts===0,'uncertain response celebrated');el('#retry-request').click();`)
				}
			}
			b.Run(`await wait(()=>el('#game-state').dataset.status==='completed',10000);assert(el('.board')===board,'win replaced board');`)
			if tc.remote || tc.draw {
				b.Run(`assert(!document.querySelector('.winning'),'resignation or draw marked a line');`)
			} else {
				b.Run(`assert([...document.querySelectorAll('.cell.winning')].map(c=>c.dataset.cell).join(',')==='0,1,2,3,4','winning five missing');`)
			}
			if tc.lose || tc.viewer || tc.reduced || tc.draw {
				b.Run(`assert(!document.querySelector('.fireworks'),'loss, draw, viewer or reduced motion animated');`)
			} else {
				b.Run(`const canvas=el('.fireworks');assert(bursts===1,'win celebrated more than once');assert(canvas.getAttribute('aria-hidden')==='true','decorative canvas exposed');assert(getComputedStyle(canvas).pointerEvents==='none','canvas blocks controls');await frame();assert(canvas.getContext('2d').getImageData(0,0,canvas.width,canvas.height).data.some(value=>value!==0),'fireworks did not draw');await new Promise(r=>setTimeout(r,150));assert(bursts===1,'unchanged state replayed fireworks');`)
			}
			b.Run(`assert(cspErrors.length===0,'fireworks violated CSP');`)
			if tc.name == "black bot win" {
				b.Run(`el('[popovertarget="game-menu"]').click();await frame();el('[data-undo]').click();await wait(()=>el('#game-state').dataset.result==='');assert(!document.querySelector('.winning'),'undo kept winning line');assert(!document.querySelector('.fireworks'),'undo kept fireworks');el('[data-cell="4"]').click();await wait(()=>el('#game-state').dataset.status==='completed');assert(bursts===2,'second win after undo did not celebrate');await wait(()=>!document.querySelector('.fireworks'));assert(bursts===2,'unchanged poll replayed fireworks');`)
			}
			b.Navigate(url)
			b.Run(`assert(!document.querySelector('.fireworks'),'reopened game celebrated');`)
			if tc.name == "black bot win" {
				b.Call("Network.enable", nil)
				for _, language := range []string{"en", "hu"} {
					b.Call("Network.setExtraHTTPHeaders", map[string]any{"headers": map[string]string{"Accept-Language": language}})
					b.Navigate(url)
					for _, theme := range []string{"light", "dark"} {
						b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": theme}}})
						for _, width := range []int{390, 768, 1440} {
							b.Viewport(width, 1000)
							b.Run(`el('[data-style-choice="' + (innerWidth===768?'ox':'stones') + '"]').click();
assert(document.querySelectorAll('.winning').length===5,'winning line lost after reload or style change');
await frame();const trigger=el('[popovertarget="game-menu"]');trigger.focus();const before=el('.board').getBoundingClientRect();fireworks.play();await frame();const canvas=el('.fireworks'),box=canvas.getBoundingClientRect(),board=el('.board').getBoundingClientRect();assert(box.width===document.documentElement.clientWidth&&box.height===innerHeight,'canvas size differs from viewport');assert(document.documentElement.scrollWidth<=innerWidth,'fireworks overflow');assert(document.activeElement===trigger,'fireworks stole focus');assert(board.left===before.left&&board.top===before.top&&board.width===before.width,'fireworks changed layout');assert(Math.abs(board.width-board.height)<2,'board aspect');assert(Math.abs(trigger.getBoundingClientRect().right-el('#match').getBoundingClientRect().right)<2,'menu right edge');`)
							b.Run(`await new Promise(resolve=>setTimeout(resolve,700));`)
							fireworksScreenshot(t, b, fmt.Sprintf("fireworks-%s-%s-%d", language, theme, width))
						}
						b.AssertNoErrors()
					}
				}
				b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
				b.Run(`await wait(()=>!document.querySelector('.fireworks'));fireworks.play();assert(!document.querySelector('.fireworks'),'reduced motion started fireworks');`)
				b.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "no-preference"}}})
				b.Run(`fireworks.play();assert(document.querySelector('.fireworks'),'motion preference did not update');el('.app-nav a[href="/matches"]').click();await wait(()=>location.pathname==='/matches'&&!document.querySelector('#match'));assert(!document.querySelector('.fireworks'),'navigation kept fireworks');assert(cspErrors.length===0,'fireworks violated CSP');`)
			}
			b.AssertNoErrors()
		})
	}
}

func fireworksScreenshot(t *testing.T, b *browser.Browser, name string) {
	t.Helper()
	// Avoid resizing the viewport during capture, which stops the animation.
	var result struct{ Data string }
	if err := json.Unmarshal(b.Call("Page.captureScreenshot", map[string]any{"format": "png", "captureBeyondViewport": false}), &result); err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(result.Data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("..", "..", "docs", "screenshots", name+".png"), data, 0644); err != nil {
		t.Fatal(err)
	}
}
