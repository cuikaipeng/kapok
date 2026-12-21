package app

import "github.com/egoist/mygo/ui"

type iconKey uint8

const (
	icSidebar iconKey = iota
	icInspector
	icPlus
	icClose
	icFolder
	icFile
	icSplit
	icDiff
	icPalette
	icSettings
	icSearch
	icCommand
	icCheck
	icWarning
	icWrap
	icGlobe
	icRefresh
	icType
	icToolbar
	icArrowUp
	icArrowDown
	icLock
	icGrip
	icCount
)

var iconBodies = [icCount]string{
	icSidebar:   `<rect x="2" y="2.5" width="12" height="11" rx="2" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="6" y1="2.5" x2="6" y2="13.5" stroke="currentColor" stroke-width="1.35"/>`,
	icInspector: `<rect x="2" y="2.5" width="12" height="11" rx="2" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="10" y1="2.5" x2="10" y2="13.5" stroke="currentColor" stroke-width="1.35"/>`,
	icPlus:      `<path d="M8 3.2v9.6M3.2 8h9.6" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>`,
	icClose:     `<path d="M4.2 4.2l7.6 7.6M11.8 4.2l-7.6 7.6" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>`,
	icFolder:    `<path d="M2 4.5a1.5 1.5 0 0 1 1.5-1.5h3l1.3 1.5h4.7A1.5 1.5 0 0 1 14 6v5.5a1.5 1.5 0 0 1-1.5 1.5h-9A1.5 1.5 0 0 1 2 11.5z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/>`,
	icFile:      `<path d="M4 2.2h5.2L12.5 5.5v8.3a1 1 0 0 1-1 1h-7.5a1 1 0 0 1-1-1V3.2a1 1 0 0 1 1-1z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/><path d="M9 2.3V5.7h3.4" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/>`,
	icSplit:     `<rect x="2" y="2.5" width="12" height="11" rx="2" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="8" y1="2.5" x2="8" y2="13.5" stroke="currentColor" stroke-width="1.35"/>`,
	icDiff:      `<path d="M5 3.5v4M3 5.5h4M3 11.5h4M9.5 4.5h3.5M9.5 8h3.5M9.5 11.5h3.5" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/>`,
	icPalette:   `<circle cx="8" cy="8" r="5.8" fill="none" stroke="currentColor" stroke-width="1.35"/><circle cx="6" cy="6.2" r="1" fill="currentColor"/><circle cx="9.8" cy="6.2" r="1" fill="currentColor"/><circle cx="6.2" cy="9.8" r="1" fill="currentColor"/>`,
	// Clean horizontal preferences sliders icon (unmistakable at 15px, never confused with a sun).
	icSettings:  `<line x1="2.2" y1="4.2" x2="6.2" y2="4.2" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><line x1="9.6" y1="4.2" x2="13.8" y2="4.2" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><circle cx="7.9" cy="4.2" r="1.6" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="2.2" y1="8" x2="9.4" y2="8" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><line x1="12.8" y1="8" x2="13.8" y2="8" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><circle cx="11.1" cy="8" r="1.6" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="2.2" y1="11.8" x2="3.6" y2="11.8" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><line x1="7.0" y1="11.8" x2="13.8" y2="11.8" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><circle cx="5.3" cy="11.8" r="1.6" fill="none" stroke="currentColor" stroke-width="1.35"/>`,
	icSearch:    `<circle cx="7.2" cy="7.2" r="4.3" fill="none" stroke="currentColor" stroke-width="1.4"/><path d="M10.5 10.5l3 3" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>`,
	icCommand:   `<path d="M5.5 5.5h5v5h-5zM5.5 5.5V4a1.5 1.5 0 1 0-1.5 1.5h1.5zm5 0V4a1.5 1.5 0 1 1 1.5 1.5h-1.5zm-5 5V12a1.5 1.5 0 1 1-1.5-1.5h1.5zm5 0V12a1.5 1.5 0 1 0 1.5-1.5h-1.5z" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linejoin="round"/>`,
	icCheck:     `<path d="M3.2 8.2l3.2 3.2 6.4-6.6" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`,
	icWarning:   `<path d="M8 2.4l6 10.8H2z" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round"/><line x1="8" y1="6.4" x2="8" y2="9.6" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/><circle cx="8" cy="11.4" r="0.8" fill="currentColor"/>`,
	icWrap:      `<path d="M2.5 4h11M2.5 8h8.5a2 2 0 0 1 0 4H8.5M10 10.5L8.2 12l1.8 1.5M2.5 12h3.5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"/>`,
	icGlobe:     `<circle cx="8" cy="8" r="5.6" fill="none" stroke="currentColor" stroke-width="1.3"/><ellipse cx="8" cy="8" rx="2.6" ry="5.6" fill="none" stroke="currentColor" stroke-width="1.2"/><line x1="2.6" y1="8" x2="13.4" y2="8" stroke="currentColor" stroke-width="1.2"/>`,
	icRefresh:   `<path d="M13.2 8a5.2 5.2 0 1 1-1.3-3.4" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round"/><path d="M12.2 2.4v2.6H9.6" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round"/>`,
	icType:      `<path d="M3.2 3.8h9.6M8 3.8v9M5.8 12.8h4.4" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"/>`,
	icToolbar:   `<rect x="2" y="2.8" width="12" height="10.4" rx="2" fill="none" stroke="currentColor" stroke-width="1.35"/><line x1="2" y1="6.4" x2="14" y2="6.4" stroke="currentColor" stroke-width="1.25"/><circle cx="10.2" cy="4.6" r="0.7" fill="currentColor"/><circle cx="12.1" cy="4.6" r="0.7" fill="currentColor"/>`,
	icArrowUp:   `<path d="M8 12V4.2M4.8 7.2L8 4l3.2 3.2" fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"/>`,
	icArrowDown: `<path d="M8 4v7.8M4.8 8.8L8 12l3.2-3.2" fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"/>`,
	icLock:      `<rect x="3.5" y="7.2" width="9" height="6.2" rx="1.5" fill="none" stroke="currentColor" stroke-width="1.3"/><path d="M5.5 7.2V5.3a2.5 2.5 0 0 1 5 0v1.9" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/>`,
	icGrip:      `<circle cx="5.8" cy="4.2" r="1.1" fill="currentColor"/><circle cx="10.2" cy="4.2" r="1.1" fill="currentColor"/><circle cx="5.8" cy="8" r="1.1" fill="currentColor"/><circle cx="10.2" cy="8" r="1.1" fill="currentColor"/><circle cx="5.8" cy="11.8" r="1.1" fill="currentColor"/><circle cx="10.2" cy="11.8" r="1.1" fill="currentColor"/>`,
}

var parsedIcons *[icCount]*ui.SVG

func getIcon(k iconKey) *ui.SVG {
	if parsedIcons == nil {
		var out [icCount]*ui.SVG
		for i, body := range iconBodies {
			out[i] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16">` + body + `</svg>`))
		}
		parsedIcons = &out
	}
	return parsedIcons[k]
}
