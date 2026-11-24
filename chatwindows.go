package main

import (
	"net/url"
	"sync"

	"github.com/egoist/mygo"
)

// chatWindows tracks the separate conversation windows opened by OpenChat, so a
// second double-click focuses the existing window instead of stacking another.
var chatWindows = struct {
	sync.Mutex
	m map[string]*mygo.Window
}{m: map[string]*mygo.Window{}}

// OpenChat opens a separate chat window for peer ("ip:port") just to the right
// of the friend-list window, or focuses the one already open for that peer.
func (a *App) OpenChat(peer string) {
	if peer == "" {
		return
	}
	chatWindows.Lock()
	defer chatWindows.Unlock()
	if w := chatWindows.m[peer]; w != nil {
		w.Show()
		w.Focus()
		return
	}
	// Place the popup to the right of the main window.
	x, y := 0, 0
	if a.window != nil {
		if r := a.window.Bounds(); r.Width > 0 {
			x, y = r.X+r.Width+8, r.Y
		}
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     "发送讯息",
		Width:     560,
		Height:    640,
		MinWidth:  380,
		MinHeight: 360,
		X:         x,
		Y:         y,
		URL:       "/?chat=" + url.QueryEscape(peer),
	})
	chatWindows.m[peer] = w
	w.OnClose(func(*mygo.CloseEvent) {
		chatWindows.Lock()
		delete(chatWindows.m, peer)
		chatWindows.Unlock()
	})
	w.Show()
}
