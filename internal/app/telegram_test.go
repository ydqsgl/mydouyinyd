package app

import (
	"testing"

	"github.com/egoist/mygo"
)

// Telegram is a built-in webview mode: it must parse from the CLI/startup
// name, join its own group, and expose a title/logo the brand switcher can
// show. These cover the user-visible mode wiring without a real WebView.
func TestTelegramModeWiring(t *testing.T) {
	m, ok := parseBuiltinAppMode("telegram")
	if !ok || m != modeTelegram {
		t.Fatalf("parseBuiltinAppMode(telegram) = %v, %v; want modeTelegram, true", m, ok)
	}
	for _, alias := range []string{"tg", "mytelegram", " Telegram "} {
		got, ok := parseBuiltinAppMode(alias)
		if !ok || got != modeTelegram {
			t.Errorf("parseBuiltinAppMode(%q) = %v, %v", alias, got, ok)
		}
	}
	if got := modeTelegram.String(); got != "telegram" {
		t.Errorf("modeTelegram.String() = %q", got)
	}
	if got := modeTitle(modeTelegram); got != "MyTelegram" {
		t.Errorf("modeTitle = %q", got)
	}
	if modeLogo(modeTelegram) == nil {
		t.Error("modeLogo(modeTelegram) is nil")
	}
	if got := modeGroupOf(modeTelegram); got != modeGroupChat {
		t.Errorf("modeGroupOf = %v, want modeGroupChat", got)
	}
	if got := modeAboutOf(modeTelegram).short; got != "Telegram" {
		t.Errorf("modeAboutOf.short = %q", got)
	}
	if !slicesContainsMode(builtinModes, modeTelegram) {
		t.Error("builtinModes does not contain modeTelegram")
	}
}

func slicesContainsMode(xs []appMode, want appMode) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

// Leaving the mode must release the WebView (so it stops playing audio and
// frees memory) while keeping the session, so the login survives a return.
func TestTelegramSuspendKeepsSession(t *testing.T) {
	session := mygo.NewSession("telegram-suspend-test")
	a := &app{tg: &telegramApp{a: &app{}, session: session}}
	a.tgSuspend()
	if a.tg.session != session {
		t.Error("tgSuspend dropped the login session")
	}
	if a.tg.view != nil {
		t.Error("tgSuspend left the WebView alive")
	}
}
