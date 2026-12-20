package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// telegramURL is Telegram Web (K). The whole messenger — login, private
// chats, groups and channels — runs inside the embedded WebView; MyDouyin
// only supplies the window, a persistent session, and the small toolbar.
const telegramURL = "https://web.telegram.org/k/"

const telegramSessionName = "mydouyin-telegram"

// telegramApp is the desktop Telegram webview mode. It holds the WebView and
// the session that keeps the login across restarts. All fields belong to the
// UI goroutine.
type telegramApp struct {
	a       *app
	view    *mygo.WebView
	session *mygo.Session
	err     string // last load error, shown in the toolbar
}

// tgEnsure creates the WebView and its session on first entry. The session is
// created by name so WebKit keeps Telegram's login even across restarts.
func (a *app) tgEnsure() {
	if a.tg == nil {
		a.tg = &telegramApp{a: a}
	}
	t := a.tg
	if t.view != nil || a.win == nil || !mygo.WebViewAvailable() {
		return
	}
	if t.session == nil {
		t.session = mygo.NewSession(telegramSessionName)
	}
	v, err := a.win.NewWebView(mygo.WebViewOptions{
		URL: telegramURL,
		Page: mygo.PageOptions{
			Untrusted: true, // third-party site: isolate from Douyin's own scripts
			Session:   t.session,
		},
	})
	if err != nil {
		t.err = err.Error()
		return
	}
	t.view = v
	t.err = ""
}

// tgSuspend lets the WebView go when the mode leaves the window. The session
// stays, so the login is still there on the next entry.
func (a *app) tgSuspend() {
	if a.tg == nil {
		return
	}
	if a.tg.view != nil {
		a.tg.view.Destroy()
		a.tg.view = nil
	}
}

// tgReload reopens the current mode's page from the start.
func (a *app) tgReload() {
	if a.tg == nil || a.tg.view == nil {
		return
	}
	_ = a.tg.view.Page().LoadURL(telegramURL)
}

// tgView renders the WebView filling the window below the app's own top bar.
func (a *app) tgView(c *ui.Context) {
	a.tgEnsure()
	t := a.tg
	if t == nil {
		return
	}
	if t.view == nil {
		msg := t.err
		if msg == "" {
			msg = "正在打开 Telegram 网页版…"
		}
		ui.Text(c, tl(msg)).FontSize(14).TextColor(pal.muted)
		return
	}
	ui.WebView(c.Key("telegram-webview"), t.view).FillWidth().Grow(1).MinHeight(0)
}
