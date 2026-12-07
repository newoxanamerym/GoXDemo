package styles

import (
	"strconv"

	goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"
)

var (
	Main = goxstyles.Style{
		Width: "calc(100% - 48px)", MaxWidth: "840px", Margin: "0 auto", Padding: "62px 0 24px",
		Sm: &goxstyles.Style{Padding: "70px 0 28px"},
	}
	HeroRow = goxstyles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "flex-start",
		JustifyContent: "space-between",
		Gap:            "20px",
		Padding:        "0 12px 30px",
		Sm:             &goxstyles.Style{FlexDirection: "row", AlignItems: "flex-end"},
	}
	AddButton = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "9px",
		Height:     "44px",
		Padding:    "0 16px",
		Border:     "1px solid rgba(255,255,255,.4)",
		Radius:     "14px",
		Bg:         "#5b7cff",
		Color:      "#ffffff",
		Cursor:     "pointer",
		FontSize:   "12px",
		FontWeight: "650",
		Shadow:     "0 8px 22px rgba(91,124,255,.4), inset 0 1px 0 rgba(255,255,255,.35)",
		Transition: "transform .2s, box-shadow .2s",
		Extra: map[string]string{
			"background-image": "linear-gradient(135deg, #5b7cff, #8a5cf6)",
			"animation":        "dm-rise .8s .35s cubic-bezier(.2,.8,.2,1) backwards",
		},
		Hover: &goxstyles.Style{
			Shadow: "0 12px 30px rgba(106,92,246,.55), inset 0 1px 0 rgba(255,255,255,.4)",
			Extra:  map[string]string{"transform": "translateY(-3px) scale(1.03)"},
		},
		Active:        &goxstyles.Style{Extra: map[string]string{"transform": "scale(.97)"}},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	AddPlus     = goxstyles.Style{FontSize: "20px", FontWeight: "400", LineHeight: "1"}
	ListSection = goxstyles.Style{Padding: "0 12px"}
	ListHeading = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "10px",
		Margin:     "0 0 17px",
	}
	ListEyebrow = goxstyles.Style{
		Color:      "#5b7cff",
		FontSize:   "9px",
		FontWeight: "800",
		Extra:      map[string]string{"letter-spacing": "1.1px"},
	}
	ListTitle = goxstyles.Style{
		Margin:     "1px 0 0",
		FontFamily: "Iowan Old Style, Palatino Linotype, Georgia, serif",
		FontSize:   "27px",
		FontWeight: "500",
		LineHeight: "1.2",
	}
	ListCount = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		MinWidth:       "22px",
		Height:         "22px",
		Margin:         "10px 0 0",
		Padding:        "0 6px",
		Radius:         "50%",
		Bg:             "rgba(91,124,255,.16)",
		Color:          "#4a63d8",
		FontSize:       "10px",
		FontWeight:     "700",
		Dark:           &goxstyles.Style{Bg: "rgba(138,160,255,.2)", Color: "#c3ceff"},
	}
	ListControls = goxstyles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "stretch",
		Gap:           "12px",
		Margin:        "0 0 12px",
		Sm: &goxstyles.Style{
			FlexDirection:  "row",
			AlignItems:     "center",
			JustifyContent: "space-between",
		},
	}
	Filters = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "3px",
		Padding:    "4px",
		Border:     "1px solid rgba(255,255,255,.75)",
		Radius:     "14px",
		Bg:         "rgba(255,255,255,.45)",
		Width:      "fit-content",
		Shadow:     "0 4px 18px rgba(60,70,150,.08), inset 0 1px 0 rgba(255,255,255,.8)",
		Extra: map[string]string{
			"backdrop-filter":         "blur(18px) saturate(160%)",
			"-webkit-backdrop-filter": "blur(18px) saturate(160%)",
		},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.12)",
			Bg:     "rgba(255,255,255,.06)",
			Shadow: "none",
		},
	}
	filterBase = goxstyles.Style{
		Display:       "flex",
		AlignItems:    "center",
		Gap:           "6px",
		MinHeight:     "30px",
		Padding:       "0 10px",
		Border:        "0",
		Radius:        "10px",
		Bg:            "transparent",
		Color:         "#5b6785",
		Cursor:        "pointer",
		FontSize:      "10px",
		Transition:    "background .25s, color .25s, box-shadow .25s",
		Hover:         &goxstyles.Style{Color: "#4a63d8", Bg: "rgba(255,255,255,.5)"},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	filterActive = filterBase.Merge(
		goxstyles.Style{
			Bg:         "rgba(255,255,255,.9)",
			Color:      "#4a63d8",
			FontWeight: "700",
			Shadow:     "0 3px 10px rgba(91,124,255,.2)",
			Dark: &goxstyles.Style{
				Bg:     "rgba(138,160,255,.25)",
				Color:  "#d3dbff",
				Shadow: "none",
			},
		},
	)
	SearchBox = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
		Width:      "100%",
		Height:     "36px",
		Padding:    "0 12px",
		Border:     "1px solid rgba(255,255,255,.75)",
		Radius:     "14px",
		Bg:         "rgba(255,255,255,.45)",
		Color:      "#5b6785",
		Shadow:     "inset 0 1px 0 rgba(255,255,255,.8)",
		Transition: "width .3s ease, background .2s, box-shadow .2s",
		Extra: map[string]string{
			"backdrop-filter":         "blur(18px) saturate(160%)",
			"-webkit-backdrop-filter": "blur(18px) saturate(160%)",
		},
		Sm:    &goxstyles.Style{Width: "208px"},
		Hover: &goxstyles.Style{Bg: "rgba(255,255,255,.7)"},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.12)",
			Bg:     "rgba(255,255,255,.06)",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	SearchGlyph = goxstyles.Style{FontSize: "20px", LineHeight: "1", Color: "#5b6785"}
	SearchInput = goxstyles.Style{
		Width:    "100%",
		MinWidth: "0",
		Border:   "0",
		Bg:       "transparent",
		Color:    "#1f2a44",
		FontSize: "10px",
		Extra:    map[string]string{"outline": "none"},
		Dark:     &goxstyles.Style{Color: "#eef1ff"},
	}
	TaskList = goxstyles.Col("10px")
	TaskCard = goxstyles.Style{
		Display:    "flex",
		AlignItems: "flex-start",
		Gap:        "13px",
		Padding:    "16px 16px",
		Border:     "1px solid rgba(255,255,255,.75)",
		Radius:     "18px",
		Bg:         "rgba(255,255,255,.5)",
		Shadow:     "0 6px 24px rgba(60,70,150,.09), inset 0 1px 0 rgba(255,255,255,.85)",
		Transition: "transform .3s cubic-bezier(.2,.8,.2,1), border-color .25s, box-shadow .3s, background .25s",
		Hover: &goxstyles.Style{
			Bg:     "rgba(255,255,255,.72)",
			Border: "1px solid rgba(255,255,255,.95)",
			Shadow: "0 14px 36px rgba(70,80,170,.18), inset 0 1px 0 rgba(255,255,255,.95)",
			Extra:  map[string]string{"transform": "translateY(-3px)"},
		},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.12)",
			Bg:     "rgba(255,255,255,.06)",
			Shadow: "0 6px 24px rgba(0,0,0,.3), inset 0 1px 0 rgba(255,255,255,.07)",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	TaskCheck = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "20px",
		Height:         "20px",
		Margin:         "1px 0 0",
		Padding:        "0",
		Border:         "1.5px solid #a9b4d6",
		Radius:         "50%",
		Bg:             "rgba(255,255,255,.5)",
		Color:          "#ffffff",
		Cursor:         "pointer",
		FontSize:       "12px",
		Transition:     "transform .2s, border-color .2s, background .2s",
		Hover: &goxstyles.Style{
			Border: "1.5px solid #5b7cff",
			Extra:  map[string]string{"transform": "scale(1.15)"},
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	TaskChecked = TaskCheck.Merge(
		goxstyles.Style{
			Border: "1.5px solid #4d987a",
			Bg:     "#4d987a",
			Shadow: "0 4px 12px rgba(77,152,122,.4)",
			Extra:  map[string]string{"animation": "dm-check .4s cubic-bezier(.2,.9,.3,1.4)"},
		},
	)
	TaskActions = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "2px",
		Margin:     "-4px -5px 0 0",
	}
	IconButton = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "30px",
		Height:         "30px",
		Border:         "0",
		Radius:         "10px",
		Bg:             "transparent",
		Color:          "#5b6785",
		Cursor:         "pointer",
		FontSize:       "15px",
		Transition:     "background .2s, color .2s, transform .2s",
		Hover: &goxstyles.Style{
			Bg:    "rgba(91,124,255,.16)",
			Color: "#4a63d8",
			Extra: map[string]string{"transform": "scale(1.12)"},
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	DeleteIconButton = IconButton.Merge(
		goxstyles.Style{
			Hover: &goxstyles.Style{
				Bg:    "rgba(255,120,96,.18)",
				Color: "#e97660",
				Extra: map[string]string{"transform": "scale(1.12)"},
			},
		},
	)
	EmptyState = goxstyles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		Padding:       "42px 20px",
		Border:        "1px dashed rgba(120,130,190,.45)",
		Radius:        "18px",
		Bg:            "rgba(255,255,255,.35)",
		TextAlign:     "center",
		Extra: map[string]string{
			"backdrop-filter":         "blur(18px) saturate(160%)",
			"-webkit-backdrop-filter": "blur(18px) saturate(160%)",
			"animation":               "dm-rise .5s ease both",
		},
		Dark: &goxstyles.Style{
			Border: "1px dashed rgba(255,255,255,.2)",
			Bg:     "rgba(255,255,255,.05)",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	EmptyMark = goxstyles.Style{
		Display:        "grid",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "36px",
		Height:         "36px",
		Radius:         "50%",
		Bg:             "#ffe49a",
		Color:          "#8f6421",
		FontSize:       "20px",
		Extra:          map[string]string{"animation": "dm-spin 9s linear infinite"},
		ReducedMotion:  goxstyles.ReducedMotionNone(),
	}
	EmptyTitle = goxstyles.Style{
		Margin:     "13px 0 3px",
		FontFamily: "Georgia, serif",
		FontSize:   "20px",
		FontWeight: "500",
	}
	EmptyNote = goxstyles.Style{Margin: "0", Color: "#5b6785", FontSize: "11px"}
)

func FilterButton(active bool) goxstyles.Style {
	if active {
		return filterActive
	}
	return filterBase
}

func TaskCardFor(index int) goxstyles.Style {
	return TaskCard.Merge(goxstyles.Style{
		Extra: map[string]string{
			"animation": "dm-rise .55s " + strconv.Itoa(
				index*55,
			) + "ms cubic-bezier(.2,.8,.2,1) backwards",
		},
	})
}
