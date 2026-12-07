package styles

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

var (
	ProgressCard = goxstyles.Style{
		Padding: "22px 24px 17px",
		Border:  "1px solid rgba(255,255,255,.75)",
		Radius:  "22px",
		Bg:      "rgba(255,255,255,.5)",
		Shadow:  "0 12px 40px rgba(60,70,150,.13), inset 0 1px 0 rgba(255,255,255,.9)",
		Margin:  "0 0 40px",
		Extra: map[string]string{
			"backdrop-filter":         "blur(18px) saturate(160%)",
			"-webkit-backdrop-filter": "blur(18px) saturate(160%)",
			"animation":               "dm-rise .8s .45s cubic-bezier(.2,.8,.2,1) backwards",
		},
		Dark: &goxstyles.Style{
			Border: "1px solid rgba(255,255,255,.12)",
			Bg:     "rgba(255,255,255,.06)",
			Shadow: "0 12px 40px rgba(0,0,0,.35), inset 0 1px 0 rgba(255,255,255,.08)",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	ProgressTop = goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		FontSize:       "12px",
	}
	ProgressNumber = goxstyles.Style{
		FontFamily: "Georgia, serif",
		FontSize:   "26px",
		FontWeight: "500",
		LineHeight: "1",
	}
	ProgressMuted   = goxstyles.Style{Color: "#5b6785"}
	ProgressPercent = goxstyles.Style{
		Color:      "#4a63d8",
		FontSize:   "10px",
		FontWeight: "750",
		Dark:       &goxstyles.Style{Color: "#c3ceff"},
	}
	ProgressTrack = goxstyles.Style{
		Height: "8px",
		Margin: "14px 0 9px",
		Radius: "99px",
		Bg:     "rgba(120,130,190,.18)",
		Shadow: "inset 0 1px 2px rgba(40,50,120,.15)",
		Extra:  map[string]string{"overflow": "hidden"},
		Dark:   &goxstyles.Style{Bg: "rgba(255,255,255,.1)"},
	}
	progressFillBase = goxstyles.Style{
		Display:    "block",
		Height:     "100%",
		Radius:     "99px",
		Bg:         "#5b7cff",
		Shadow:     "0 0 14px rgba(106,92,246,.55)",
		Transition: "width .8s cubic-bezier(.2,.8,.2,1)",
		Extra: map[string]string{
			"background-image": "linear-gradient(90deg, #5b7cff, #8a5cf6, #ff9a8b, #8a5cf6, #5b7cff)",
			"background-size":  "300% 100%",
			"animation":        "dm-shimmer 6s linear infinite",
		},
		ReducedMotion: goxstyles.ReducedMotionNone(),
	}
	ProgressFoot = goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Color:          "#5b6785",
		FontSize:       "10px",
	}
)

func ProgressFill(width string) goxstyles.Style {
	return progressFillBase.Merge(goxstyles.Style{Width: width})
}
