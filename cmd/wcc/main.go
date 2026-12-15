package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/app"
	"gioui.org/unit"

	"github.com/sanixmon/wcc/internal/ui"
	"github.com/sanixmon/wcc/internal/waybar"
)

var version = "0.1.0"

func main() {
	cfgDirFlag := flag.String("config-dir", "", "Path to Waybar config directory (default: $XDG_CONFIG_HOME/waybar)")
	noToggle := flag.Bool("no-toggle", false, "Do not toggle-close an existing wcc instance")
	checkOnly := flag.Bool("check", false, "Validate Waybar config files and exit without launching GUI")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("wcc %s\n", version)
		return
	}

	if *checkOnly {
		configDir, err := waybar.DiscoverConfigDir(*cfgDirFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wcc: failed to locate Waybar config directory: %v\n", err)
			os.Exit(1)
		}
		ws, err := waybar.LoadWorkspace(configDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wcc: failed to load Waybar config in %s: %v\n", configDir, err)
			os.Exit(1)
		}
		if err := waybar.ValidateWorkspace(ws); err != nil {
			fmt.Fprintf(os.Stderr, "wcc: validation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("OK: %s (%d JSONC, %d CSS, %d bar(s))\n", ws.Dir, len(ws.AllJSONC), len(ws.AllCSS), ws.BarCount())
		return
	}

	sockPath := instanceSocketPath()
	if !*noToggle && tryToggleRunningInstance(sockPath) {
		return
	}

	configDir, err := waybar.DiscoverConfigDir(*cfgDirFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wcc: failed to locate Waybar config directory: %v\n", err)
		os.Exit(1)
	}

	ws, err := waybar.LoadWorkspace(configDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "wcc: failed to load Waybar config in %s: %v\n", configDir, err)
		os.Exit(1)
	}

	quitCh, cleanupSocket := startInstanceListener(sockPath)
	defer cleanupSocket()

	application := ui.NewApp(ws)

	go func() {
		win := new(app.Window)
		win.Option(
			app.Title("Waybar Control Center"),
			app.Size(unit.Dp(1120), unit.Dp(760)),
			app.MinSize(unit.Dp(820), unit.Dp(540)),
		)
		if err := application.Run(win, quitCh); err != nil {
			fmt.Fprintf(os.Stderr, "wcc: window error: %v\n", err)
			os.Exit(1)
		}
		cleanupSocket()
		os.Exit(0)
	}()

	app.Main()
}

func instanceSocketPath() string {
	if rt := os.Getenv("XDG_RUNTIME_DIR"); rt != "" {
		return filepath.Join(rt, "wcc-instance.sock")
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("wcc-%d.sock", os.Getuid()))
}

func tryToggleRunningInstance(sockPath string) bool {
	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return false
	}
	defer func() { _ = conn.Close() }()
	_, _ = conn.Write([]byte("TOGGLE_CLOSE\n"))
	return true
}

func startInstanceListener(sockPath string) (<-chan struct{}, func()) {
	_ = os.Remove(sockPath)
	ln, err := net.Listen("unix", sockPath)
	quitCh := make(chan struct{}, 1)
	if err != nil {
		return quitCh, func() {}
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			buf := make([]byte, 64)
			n, _ := conn.Read(buf)
			_ = conn.Close()
			if strings.Contains(string(buf[:n]), "TOGGLE_CLOSE") {
				close(quitCh)
				return
			}
		}
	}()
	return quitCh, func() {
		_ = ln.Close()
		_ = os.Remove(sockPath)
	}
}
