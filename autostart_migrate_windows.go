//go:build windows

package main

import (
	"errors"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows/registry"
)

const legacyAutostartValue = "flydog"

// migrateLegacyAutostart carries an existing "launch at login" preference
// across the rename. The old "flydog" Run value would otherwise keep
// launching the old binary (or silently vanish from the new app's settings).
func migrateLegacyAutostart() {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer key.Close()

	cmd, _, err := key.GetStringValue(legacyAutostartValue)
	if err != nil {
		return // no legacy entry
	}
	if !strings.Contains(strings.ToLower(cmd), "flydog") {
		return
	}
	// Keep the preference, now registered by MyGo under the new name.
	if !mygo.App.OpenAtLogin() {
		if err := mygo.App.SetOpenAtLogin(true); err != nil {
			log.Printf("[autostart] 迁移旧自启动项失败: %v", err)
			return
		}
	}
	if err := key.DeleteValue(legacyAutostartValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
		log.Printf("[autostart] 删除旧自启动项失败: %v", err)
	}
}
