package styles

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

var (
	BrandHeader = goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Width:          "calc(100% - 48px)",
		MaxWidth:       "1080px",
		Height:         "64px",
		Margin:         "14px auto 0",
		Padding:        "0 14px 0 16px",
		Border:         "1px solid rgba(255,255,255,.7)",
		Radius:         "18px",
		Bg:             "rgba(255,255,255,.45)",
		Shadow:         "0 8px 30px rgba(60,70,150,.12), inset 0 1px 0 rgba(255,255,255,.85)",
		Extra: map[string]string{
			"backdrop-filter":         "blur(20px) saturate(160%)",
			"-webkit-backdrop-filter": "blur(20px) saturate(160%)",
			"animation":               "dm-rise .6s cubic-bezier(.2,.8,.2,1) both",
			"box-sizing":              "border-box",
		},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.12)",
			Bg:     "rgba(255,255,255,.06)",
			Shadow: "0 8px 30px rgba(0,0,0,.35), inset 0 1px 0 rgba(255,255,255,.08)",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	BrandWordmark = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "9px",
		Color:      "#1f2a44",
		FontSize:   "16px",
		FontWeight: "750",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#eef1ff"},
	}
	BrandMark = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "30px",
		Height:         "30px",
		Radius:         "10px 10px 10px 3px",
		Bg:             "#5b7cff",
		Color:          "#ffffff",
		FontFamily:     "Georgia, serif",
		FontSize:       "20px",
		FontWeight:     "700",
		Extra: map[string]string{
			"background-image": "linear-gradient(135deg, #5b7cff, #8a5cf6)",
			"animation":        "dm-glow 3.5s ease-in-out infinite",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	BrandTools = goxstyles.Style{Display: "flex", AlignItems: "center", Gap: "16px"}
	BrandSaved = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "7px",
		Color:      "#5b6785",
		FontSize:   "11px",
	}
	BrandDot = goxstyles.Style{
		Width:         "7px",
		Height:        "7px",
		Radius:        "50%",
		Bg:            "#4d987a",
		Extra:         map[string]string{"animation": "dm-pulse 2.2s infinite"},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	ThemeToggle = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "36px",
		Height:         "36px",
		Border:         "1px solid rgba(255,255,255,.75)",
		Radius:         "50%",
		Bg:             "rgba(255,255,255,.6)",
		Color:          "#1f2a44",
		Cursor:         "pointer",
		FontSize:       "16px",
		Transition:     "transform .4s cubic-bezier(.2,.9,.3,1.3), background .2s",
		Hover: &goxstyles.Style{
			Bg:    "rgba(255,255,255,.95)",
			Extra: map[string]string{"transform": "rotate(180deg) scale(1.08)"},
		},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.16)",
			Bg:     "rgba(255,255,255,.08)",
			Color:  "#eef1ff",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
)

var (
	Hero = goxstyles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "flex-start",
		Gap:           "20px",
	}
	HeroEyebrow = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
		Color:      "#5b7cff",
		FontSize:   "10px",
		FontWeight: "800",
		Extra: map[string]string{
			"letter-spacing": "1.15px",
			"animation":      "dm-rise .7s .1s cubic-bezier(.2,.8,.2,1) backwards",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	HeroSpark = goxstyles.Style{
		Display:       "inline-block",
		Color:         "#e97660",
		FontSize:      "16px",
		Extra:         map[string]string{"animation": "dm-spin 9s linear infinite"},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	HeroTitle = goxstyles.Style{
		Margin:     "14px 0 8px",
		FontFamily: "Iowan Old Style, Palatino Linotype, Georgia, serif",
		FontSize:   "42px",
		FontWeight: "500",
		LineHeight: "1.05",
		Extra: map[string]string{
			"background-image":        "linear-gradient(120deg, #1f2a44 0%, #3d4f9f 55%, #8a5cf6 100%)",
			"background-clip":         "text",
			"-webkit-background-clip": "text",
			"-webkit-text-fill-color": "transparent",
			"animation":               "dm-rise .8s .18s cubic-bezier(.2,.8,.2,1) backwards",
		},
		Sm: &goxstyles.Style{FontSize: "54px"},
		Dark: &goxstyles.Style{
			Extra: map[string]string{
				"background-image": "linear-gradient(120deg, #ffffff 0%, #b9c6ff 55%, #d6a8ff 100%)",
			},
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	HeroNote = goxstyles.Style{
		Margin:   "0",
		Color:    "#5b6785",
		FontSize: "13px",
		Extra: map[string]string{
			"animation": "dm-rise .8s .3s cubic-bezier(.2,.8,.2,1) backwards",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
)

var (
	PageFooter = goxstyles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "flex-start",
		JustifyContent: "space-between",
		Gap:            "12px",
		Margin:         "40px 12px 0",
		Padding:        "15px 0 0",
		Color:          "#5b6785",
		FontSize:       "9px",
		Extra:          map[string]string{"border-top": "1px solid rgba(120,130,180,.22)"},
		Sm:             &goxstyles.Style{FlexDirection: "row", AlignItems: "center"},
	}
	PageFooterNote = goxstyles.Style{
		FontFamily: "Georgia, serif",
		FontSize:   "13px",
		Extra:      map[string]string{"font-style": "italic"},
	}
	PageFooterLabel = goxstyles.Style{
		FontSize:   "8px",
		FontWeight: "700",
		Extra:      map[string]string{"letter-spacing": ".8px"},
	}
)
