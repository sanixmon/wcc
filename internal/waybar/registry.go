package waybar

import "strings"

// FieldType defines what widget should edit a configuration field.
type FieldType int

const (
	FieldString FieldType = iota
	FieldFormat
	FieldInt
	FieldFloat
	FieldBool
	FieldEnum
	FieldCommand
	FieldStringList
)

// FieldSpec describes a single Waybar property in beginner-friendly terms.
type FieldSpec struct {
	Key          string
	Label        string
	Description  string
	Type         FieldType
	Options      []string
	Placeholder  string
	Placeholders string // Available format placeholders e.g. "{volume}% {icon}"
}

// ModuleSpec describes a Waybar module type for the Inspector & Builder.
type ModuleSpec struct {
	TypePrefix    string
	Title         string
	Category      string
	Description   string
	Fields        []FieldSpec
	DefaultConfig map[string]any
}

// BarFields lists standard bar-level properties.
var BarFields = []FieldSpec{
	{Key: "position", Label: "Bar position", Description: "Screen edge where this bar is anchored.", Type: FieldEnum, Options: []string{"top", "bottom", "left", "right"}},
	{Key: "layer", Label: "Layer", Description: "Wayland plane (top sits below fullscreen, overlay sits above).", Type: FieldEnum, Options: []string{"top", "bottom", "overlay", "background"}},
	{Key: "width", Label: "Width (px)", Description: "Bar width in pixels (0 or unset fits the screen automatically).", Type: FieldInt, Placeholder: "0"},
	{Key: "height", Label: "Height (px)", Description: "Bar height in pixels (0 or unset fits content automatically).", Type: FieldInt, Placeholder: "32"},
	{Key: "spacing", Label: "Module spacing (px)", Description: "Gap in pixels between adjacent modules.", Type: FieldInt, Placeholder: "4"},
	{Key: "margin-top", Label: "Top margin (px)", Description: "Outer gap from the top screen edge.", Type: FieldInt, Placeholder: "0"},
	{Key: "margin-bottom", Label: "Bottom margin (px)", Description: "Outer gap from the bottom screen edge.", Type: FieldInt, Placeholder: "0"},
	{Key: "margin-left", Label: "Left margin (px)", Description: "Outer gap from the left screen edge.", Type: FieldInt, Placeholder: "0"},
	{Key: "margin-right", Label: "Right margin (px)", Description: "Outer gap from the right screen edge.", Type: FieldInt, Placeholder: "0"},
	{Key: "reload_style_on_change", Label: "Reload style on change", Description: "Reload Waybar automatically when style.css or colors.css changes.", Type: FieldBool},
	{Key: "exclusive", Label: "Reserve screen space", Description: "Push tiled and maximized windows away so they stay clear of the bar.", Type: FieldBool},
	{Key: "fixed-center", Label: "Fixed center", Description: "Keep center modules anchored strictly at the screen midpoint.", Type: FieldBool},
	{Key: "name", Label: "Bar identifier", Description: "Optional identifier used for CSS classes or waybar flags.", Type: FieldString, Placeholder: "main-bar"},
	{Key: "output", Label: "Monitor output", Description: "Monitor connectors to display on (e.g. eDP-1, DP-1).", Type: FieldStringList, Placeholder: "eDP-1"},
}

// CommonModuleFields are shared interactive fields valid across almost all modules.
var CommonModuleFields = []FieldSpec{
	{Key: "format", Label: "Format", Description: "Main display text/icon template.", Type: FieldFormat},
	{Key: "tooltip", Label: "Show Tooltip", Description: "Enable hover tooltip popup.", Type: FieldBool},
	{Key: "tooltip-format", Label: "Tooltip Format", Description: "Text template shown when hovering over the module.", Type: FieldFormat},
	{Key: "interval", Label: "Interval (sec)", Description: "Polling interval in seconds.", Type: FieldInt, Placeholder: "5"},
	{Key: "justify", Label: "Text Align", Description: "Text alignment inside the module.", Type: FieldEnum, Options: []string{"left", "center", "right"}},
	{Key: "on-click", Label: "Left Click Command", Description: "Shell command to run on left click.", Type: FieldCommand},
	{Key: "on-click-right", Label: "Right Click Command", Description: "Shell command to run on right click.", Type: FieldCommand},
	{Key: "on-click-middle", Label: "Middle Click Command", Description: "Shell command to run on middle click.", Type: FieldCommand},
	{Key: "on-scroll-up", Label: "Scroll Up Command", Description: "Shell command to run when scrolling up.", Type: FieldCommand},
	{Key: "on-scroll-down", Label: "Scroll Down Command", Description: "Shell command to run when scrolling down.", Type: FieldCommand},
}

// BuiltinModules defines all known Waybar modules for the Builder and Inspector.
var BuiltinModules = []ModuleSpec{
	{
		TypePrefix:  "clock",
		Title:       "Clock & Calendar",
		Category:    "System",
		Description: "Displays time, date, and an interactive calendar tooltip.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Description: "Strftime format string.", Type: FieldFormat, Placeholders: "{:%H:%M}  {:%a %d %b}"},
			{Key: "format-alt", Label: "Alt Format (Click)", Description: "Format toggled when clicking the clock.", Type: FieldFormat, Placeholders: "{:%Y-%m-%d}"},
			{Key: "interval", Label: "Interval (sec)", Description: "Refresh interval in seconds.", Type: FieldInt, Placeholder: "60"},
			{Key: "tooltip", Label: "Show Tooltip", Description: "Enable hover calendar tooltip.", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Description: "Tooltip template (supports {calendar}).", Type: FieldFormat, Placeholders: "{:%A, %d %B %Y} / {calendar}"},
			{Key: "timezone", Label: "Timezone", Description: "Optional IANA timezone (e.g. Asia/Jakarta).", Type: FieldString, Placeholder: "Asia/Jakarta"},
			{Key: "on-click-right", Label: "Right Click Command", Description: "Command on right click.", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format": "{:%H:%M}", "tooltip-format": "<tt><small>{calendar}</small></tt>"},
	},
	{
		TypePrefix:  "niri/workspaces",
		Title:       "Niri Workspaces",
		Category:    "Compositor",
		Description: "Shows Niri workspaces with active and urgent states.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Description: "Workspace label format.", Type: FieldFormat, Placeholders: "{index} {name} {icon}"},
			{Key: "on-click", Label: "On Click", Description: "Use 'activate' to switch workspace on click.", Type: FieldString, Placeholder: "activate"},
			{Key: "all-outputs", Label: "All Outputs", Description: "Show workspaces from every monitor.", Type: FieldBool},
			{Key: "current-only", Label: "Current Output Only", Description: "Filter workspaces to the active monitor.", Type: FieldBool},
		},
		DefaultConfig: map[string]any{"format": "{index}", "on-click": "activate"},
	},
	{
		TypePrefix:  "niri/window",
		Title:       "Niri Focused Window",
		Category:    "Compositor",
		Description: "Displays the title of the active Niri window.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Description: "Window title format.", Type: FieldFormat, Placeholders: "{title} {app_id}"},
			{Key: "max-length", Label: "Max Length", Description: "Truncate title after N characters.", Type: FieldInt, Placeholder: "45"},
			{Key: "separate-outputs", Label: "Separate Outputs", Description: "Show active window per monitor.", Type: FieldBool},
		},
		DefaultConfig: map[string]any{"format": "{title}", "max-length": 45},
	},
	{
		TypePrefix:  "hyprland/workspaces",
		Title:       "Hyprland Workspaces",
		Category:    "Compositor",
		Description: "Shows Hyprland workspaces.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{id} {name} {icon}"},
			{Key: "on-click", Label: "On Click", Type: FieldString, Placeholder: "activate"},
			{Key: "all-outputs", Label: "All Outputs", Type: FieldBool},
		},
		DefaultConfig: map[string]any{"format": "{name}", "on-click": "activate"},
	},
	{
		TypePrefix:  "sway/workspaces",
		Title:       "Sway Workspaces",
		Category:    "Compositor",
		Description: "Shows Sway workspaces.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{name} {icon}"},
			{Key: "disable-scroll", Label: "Disable Scroll", Type: FieldBool},
		},
		DefaultConfig: map[string]any{"format": "{name}"},
	},
	{
		TypePrefix:  "pulseaudio",
		Title:       "Audio (PulseAudio / PipeWire)",
		Category:    "Audio & Display",
		Description: "Controls audio output or microphone volume and mute state.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Description: "Output format.", Type: FieldFormat, Placeholders: "{volume}% {icon} {desc}"},
			{Key: "format-muted", Label: "Muted Format", Description: "Text shown when output is muted.", Type: FieldFormat},
			{Key: "format-source", Label: "Mic Format", Description: "Format when using {format_source}.", Type: FieldFormat, Placeholders: "{volume}%"},
			{Key: "format-source-muted", Label: "Mic Muted Format", Description: "Format when microphone is muted.", Type: FieldFormat},
			{Key: "scroll-step", Label: "Scroll Step (%)", Description: "Volume step per mouse wheel tick.", Type: FieldFloat, Placeholder: "5"},
			{Key: "reverse-scrolling", Label: "Reverse Scrolling", Type: FieldBool},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
			{Key: "on-click-right", Label: "Right Click Command", Type: FieldCommand},
			{Key: "on-scroll-up", Label: "Scroll Up Command", Type: FieldCommand},
			{Key: "on-scroll-down", Label: "Scroll Down Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format": "{icon} {volume}%", "format-muted": "Muted", "scroll-step": 5},
	},
	{
		TypePrefix:  "wireplumber",
		Title:       "WirePlumber Audio",
		Category:    "Audio & Display",
		Description: "Native PipeWire/WirePlumber volume module.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{volume}% {node_name}"},
			{Key: "format-muted", Label: "Muted Format", Type: FieldFormat},
			{Key: "scroll-step", Label: "Scroll Step (%)", Type: FieldFloat, Placeholder: "5"},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format": "{volume}%"},
	},
	{
		TypePrefix:  "backlight",
		Title:       "Backlight / Brightness",
		Category:    "Audio & Display",
		Description: "Displays and adjusts laptop screen brightness.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{percent}% {icon}"},
			{Key: "device", Label: "Backlight Device", Description: "Optional sysfs device name (e.g. intel_backlight).", Type: FieldString, Placeholder: "intel_backlight"},
			{Key: "scroll-step", Label: "Scroll Step (%)", Type: FieldFloat, Placeholder: "5"},
			{Key: "on-scroll-up", Label: "Scroll Up Command", Type: FieldCommand},
			{Key: "on-scroll-down", Label: "Scroll Down Command", Type: FieldCommand},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
		},
		DefaultConfig: map[string]any{"format": "{icon} {percent}%"},
	},
	{
		TypePrefix:  "network",
		Title:       "Network (Wi-Fi / Ethernet)",
		Category:    "Connectivity",
		Description: "Displays Wi-Fi signal, SSID, IP address, and bandwidth.",
		Fields: []FieldSpec{
			{Key: "format-wifi", Label: "Wi-Fi Format", Type: FieldFormat, Placeholders: "{essid} {signalStrength}% {icon}"},
			{Key: "format-ethernet", Label: "Ethernet Format", Type: FieldFormat, Placeholders: "{ifname} {ipaddr}"},
			{Key: "format-disconnected", Label: "Disconnected Format", Type: FieldFormat},
			{Key: "format-disabled", Label: "Disabled Format", Type: FieldFormat},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "5"},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat, Placeholders: "{essid} {ipaddr} {bandwidthDownBytes}"},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
			{Key: "on-click-right", Label: "Right Click Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format-wifi": "{icon} {essid}", "format-ethernet": "ETH", "format-disconnected": "Offline"},
	},
	{
		TypePrefix:  "bluetooth",
		Title:       "Bluetooth",
		Category:    "Connectivity",
		Description: "Displays Bluetooth controller state and connected devices.",
		Fields: []FieldSpec{
			{Key: "format-on", Label: "On Format", Type: FieldFormat, Placeholders: "{status}"},
			{Key: "format-off", Label: "Off Format", Type: FieldFormat},
			{Key: "format-connected", Label: "Connected Format", Type: FieldFormat, Placeholders: "{num_connections} {device_alias}"},
			{Key: "format-disabled", Label: "Disabled Format", Type: FieldFormat},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "5"},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
			{Key: "tooltip-format-connected", Label: "Connected Tooltip", Type: FieldFormat, Placeholders: "{device_enumerate}"},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
			{Key: "on-click-right", Label: "Right Click Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format-on": "BT", "format-off": "BT Off", "format-connected": "BT {num_connections}"},
	},
	{
		TypePrefix:  "cpu",
		Title:       "CPU Usage",
		Category:    "Hardware",
		Description: "Shows CPU load percentage and average clock frequency.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{usage}% {avg_frequency}"},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "4"},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format": "CPU {usage}%", "interval": 4},
	},
	{
		TypePrefix:  "memory",
		Title:       "Memory (RAM & Swap)",
		Category:    "Hardware",
		Description: "Displays RAM and swap usage.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{percentage}% {used:0.1f}/{total:0.1f}G"},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "5"},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
		},
		DefaultConfig: map[string]any{"format": "RAM {percentage}%", "interval": 5},
	},
	{
		TypePrefix:  "battery",
		Title:       "Battery",
		Category:    "Hardware",
		Description: "Displays battery percentage, charging status, and remaining time.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{capacity}% {icon} {time}"},
			{Key: "format-charging", Label: "Charging Format", Type: FieldFormat},
			{Key: "format-plugged", Label: "Plugged Format", Type: FieldFormat},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "30"},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
		},
		DefaultConfig: map[string]any{"format": "{icon} {capacity}%"},
	},
	{
		TypePrefix:  "temperature",
		Title:       "Temperature",
		Category:    "Hardware",
		Description: "Monitors CPU or thermal-zone temperature.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{temperatureC}°C"},
			{Key: "critical-threshold", Label: "Critical (°C)", Type: FieldInt, Placeholder: "80"},
			{Key: "interval", Label: "Interval (sec)", Type: FieldInt, Placeholder: "5"},
		},
		DefaultConfig: map[string]any{"format": "{temperatureC}°C", "critical-threshold": 80},
	},
	{
		TypePrefix:  "power-profiles-daemon",
		Title:       "Power Profiles",
		Category:    "Hardware",
		Description: "Switches between performance, balanced, and power-saver profiles.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{icon} {profile}"},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
		},
		DefaultConfig: map[string]any{"format": "{icon}", "tooltip": true},
	},
	{
		TypePrefix:  "tray",
		Title:       "System Tray",
		Category:    "System",
		Description: "Hosts StatusNotifierItem tray icons from background apps.",
		Fields: []FieldSpec{
			{Key: "icon-size", Label: "Icon Size (px)", Type: FieldInt, Placeholder: "18"},
			{Key: "spacing", Label: "Icon Spacing (px)", Type: FieldInt, Placeholder: "8"},
			{Key: "show-passive-items", Label: "Show Passive Items", Type: FieldBool},
		},
		DefaultConfig: map[string]any{"icon-size": 18, "spacing": 8},
	},
	{
		TypePrefix:  "mpris",
		Title:       "Media Player (MPRIS)",
		Category:    "Media",
		Description: "Controls active media players (Spotify, browser, mpv).",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{player_icon} {title} - {artist}"},
			{Key: "format-paused", Label: "Paused Format", Type: FieldFormat},
			{Key: "max-length", Label: "Max Length", Type: FieldInt, Placeholder: "35"},
		},
		DefaultConfig: map[string]any{"format": "{player_icon} {title}", "max-length": 35},
	},
	{
		TypePrefix:  "idle_inhibitor",
		Title:       "Idle Inhibitor (Caffeine)",
		Category:    "System",
		Description: "Prevents screen blanking / sleep while activated.",
		Fields: []FieldSpec{
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{icon}"},
			{Key: "tooltip-format-activated", Label: "Activated Tooltip", Type: FieldFormat},
			{Key: "tooltip-format-deactivated", Label: "Deactivated Tooltip", Type: FieldFormat},
		},
		DefaultConfig: map[string]any{"format": "{icon}"},
	},
	{
		TypePrefix:  "custom/",
		Title:       "Custom Script Module",
		Category:    "Custom",
		Description: "Runs any script or command and renders its text or JSON output.",
		Fields: []FieldSpec{
			{Key: "exec", Label: "Exec Script", Description: "Command/script executed periodically or continuously.", Type: FieldCommand},
			{Key: "exec-if", Label: "Exec Condition", Description: "Optional command; module hides if exit code != 0.", Type: FieldCommand},
			{Key: "return-type", Label: "Return Type", Description: "Use 'json' when script outputs {text, tooltip, class}.", Type: FieldEnum, Options: []string{"", "json"}},
			{Key: "interval", Label: "Interval (sec)", Description: "Re-run interval (omit or 'once' for streaming scripts).", Type: FieldInt, Placeholder: "10"},
			{Key: "format", Label: "Format", Type: FieldFormat, Placeholders: "{} {text} {percentage}%"},
			{Key: "tooltip", Label: "Show Tooltip", Type: FieldBool},
			{Key: "tooltip-format", Label: "Tooltip Format", Type: FieldFormat},
			{Key: "justify", Label: "Text Align", Type: FieldEnum, Options: []string{"left", "center", "right"}},
			{Key: "on-click", Label: "Left Click Command", Type: FieldCommand},
			{Key: "on-click-right", Label: "Right Click Command", Type: FieldCommand},
			{Key: "signal", Label: "RTMIN Signal", Description: "SIGRTMIN+N signal number for instant refresh.", Type: FieldInt, Placeholder: "8"},
		},
		DefaultConfig: map[string]any{"exec": "echo 'hi'", "interval": 10, "format": "{}"},
	},
	{
		TypePrefix:  "group/",
		Title:       "Module Group / Drawer",
		Category:    "Layout",
		Description: "Groups child modules together, optionally collapsing into a hover drawer.",
		Fields: []FieldSpec{
			{Key: "orientation", Label: "Orientation", Description: "Layout direction of child modules.", Type: FieldEnum, Options: []string{"inherit", "horizontal", "vertical", "orthogonal"}},
			{Key: "modules", Label: "Child Modules", Description: "Ordered list of modules inside this group.", Type: FieldStringList},
		},
		DefaultConfig: map[string]any{"orientation": "inherit", "modules": []string{}},
	},
}

// LookupModuleSpec finds the matching ModuleSpec for a Waybar module key (handling `#variant`, `custom/*`, `group/*`).
func LookupModuleSpec(moduleName string) ModuleSpec {
	base := moduleName
	if idx := strings.IndexByte(base, '#'); idx != -1 {
		base = base[:idx]
	}
	for _, spec := range BuiltinModules {
		if strings.HasSuffix(spec.TypePrefix, "/") {
			if strings.HasPrefix(base, spec.TypePrefix) {
				return spec
			}
		} else if base == spec.TypePrefix {
			return spec
		}
	}
	return ModuleSpec{
		TypePrefix:  base,
		Title:       moduleName,
		Category:    "Other",
		Description: "Waybar module configuration.",
		Fields:      CommonModuleFields,
	}
}

// CSSPropSpec describes common visual CSS properties editable in the Styles tab.
type CSSPropSpec struct {
	Property    string
	Label       string
	Description string
	IsColor     bool
	Placeholder string
}

// CuratedCSSProps lists beginner-friendly CSS properties shown in the Style Inspector.
var CuratedCSSProps = []CSSPropSpec{
	{Property: "color", Label: "Text and icon color", Description: "Foreground color or @token.", IsColor: true, Placeholder: "@on_surface"},
	{Property: "background", Label: "Background", Description: "Fill color, alpha(@token, 0.90), or gradient.", IsColor: true, Placeholder: "alpha(@surface, 0.90)"},
	{Property: "background-color", Label: "Background color", Description: "Solid or translucent background color.", IsColor: true, Placeholder: "@surface_container"},
	{Property: "font-family", Label: "Font family", Description: "Font stack (quotes recommended for multiword names).", Placeholder: `"Geist Mono", monospace`},
	{Property: "font-size", Label: "Font size", Description: "Text size in px or pt.", Placeholder: "12px"},
	{Property: "font-weight", Label: "Font weight", Description: "Weight (400 normal, 600 semibold, 700 bold).", Placeholder: "700"},
	{Property: "padding", Label: "Padding", Description: "Inner spacing (e.g. 6px 10px).", Placeholder: "6px 10px"},
	{Property: "margin", Label: "Margin", Description: "Outer spacing around the widget.", Placeholder: "2px 4px"},
	{Property: "border", Label: "Border", Description: "Border shorthand (e.g. 1px solid @primary).", Placeholder: "1px solid @primary"},
	{Property: "border-radius", Label: "Border radius", Description: "Corner roundness (0px for sharp edges).", Placeholder: "8px"},
	{Property: "min-width", Label: "Minimum width", Description: "Minimum widget width.", Placeholder: "32px"},
	{Property: "min-height", Label: "Minimum height", Description: "Minimum widget height.", Placeholder: "24px"},
	{Property: "opacity", Label: "Opacity", Description: "Widget opacity from 0.0 to 1.0.", Placeholder: "1.0"},
}
