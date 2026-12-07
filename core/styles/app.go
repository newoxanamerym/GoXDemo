package styles

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

var AppKeyframes = []goxstyles.Keyframes{
	goxstyles.DefineKeyframes("dm-float", map[string]goxstyles.Style{
		"0%":   {Extra: map[string]string{"transform": "translate(0,0) scale(1)"}},
		"50%":  {Extra: map[string]string{"transform": "translate(60px,40px) scale(1.12)"}},
		"100%": {Extra: map[string]string{"transform": "translate(0,0) scale(1)"}},
	}),
	goxstyles.DefineKeyframes("dm-float-b", map[string]goxstyles.Style{
		"0%":   {Extra: map[string]string{"transform": "translate(0,0) scale(1.05)"}},
		"50%":  {Extra: map[string]string{"transform": "translate(-70px,-30px) scale(.92)"}},
		"100%": {Extra: map[string]string{"transform": "translate(0,0) scale(1.05)"}},
	}),
	goxstyles.DefineKeyframes("dm-rise", map[string]goxstyles.Style{
		"from": {Opacity: "0", Extra: map[string]string{"transform": "translateY(14px) scale(.985)"}},
		"to":   {Opacity: "1", Extra: map[string]string{"transform": "none"}},
	}),
	goxstyles.DefineKeyframes("dm-fade", map[string]goxstyles.Style{
		"from": {Opacity: "0"},
		"to":   {Opacity: "1"},
	}),
	goxstyles.DefineKeyframes("dm-pop", map[string]goxstyles.Style{
		"from": {Opacity: "0", Extra: map[string]string{"transform": "translateY(18px) scale(.94)"}},
		"to":   {Opacity: "1", Extra: map[string]string{"transform": "none"}},
	}),
	goxstyles.DefineKeyframes("dm-check", map[string]goxstyles.Style{
		"0%":   {Extra: map[string]string{"transform": "scale(.4)"}},
		"60%":  {Extra: map[string]string{"transform": "scale(1.25)"}},
		"100%": {Extra: map[string]string{"transform": "scale(1)"}},
	}),
	goxstyles.DefineKeyframes("dm-spin", map[string]goxstyles.Style{
		"to": {Extra: map[string]string{"transform": "rotate(360deg)"}},
	}),
	goxstyles.DefineKeyframes("dm-pulse", map[string]goxstyles.Style{
		"0%":   {Shadow: "0 0 0 0 rgba(77,152,122,.55)"},
		"70%":  {Shadow: "0 0 0 8px rgba(77,152,122,0)"},
		"100%": {Shadow: "0 0 0 0 rgba(77,152,122,0)"},
	}),
	goxstyles.DefineKeyframes("dm-shimmer", map[string]goxstyles.Style{
		"from": {Extra: map[string]string{"background-position": "200% 0"}},
		"to":   {Extra: map[string]string{"background-position": "-200% 0"}},
	}),
	goxstyles.DefineKeyframes("dm-glow", map[string]goxstyles.Style{
		"0%":   {Shadow: "0 6px 18px rgba(91,124,255,.35)"},
		"50%":  {Shadow: "0 8px 28px rgba(138,92,246,.5)"},
		"100%": {Shadow: "0 6px 18px rgba(91,124,255,.35)"},
	}),
}

var Page = goxstyles.Style{
	MinHeight: "100vh", Width: "calc(100% + 16px)", Margin: "-8px", Padding: "0 0 20px",
	Bg: "#eef1ff", Color: "#1f2a44", FontFamily: "Avenir Next, Segoe UI Variable, Segoe UI, sans-serif",
	Extra:     map[string]string{"background-image": "linear-gradient(135deg, #e6ecff 0%, #f1e8ff 45%, #ffe8e2 100%)", "background-attachment": "fixed", "position": "relative", "isolation": "isolate", "overflow-x": "hidden"},
	Dark:      &goxstyles.Style{Bg: "#0c1224", Color: "#eef1ff", Extra: map[string]string{"background-image": "linear-gradient(135deg, #0b1126 0%, #1a1238 50%, #2a1530 100%)"}},
	Keyframes: AppKeyframes,
}

func orb(size string, color string, top string, left string, anim string) goxstyles.Style {
	return goxstyles.Style{Width: size, Height: size, Bg: color, Radius: "50%", Extra: map[string]string{"position": "fixed", "z-index": "-1", "top": top, "left": left, "filter": "blur(70px)", "opacity": ".6", "pointer-events": "none", "animation": anim}, Dark: &goxstyles.Style{Extra: map[string]string{"opacity": ".35"}}, ReducedMotion: goxstyles.ReducedMotionNone()}
}

var (
	OrbA = orb("460px", "#8fa6ff", "-120px", "-100px", "dm-float 19s ease-in-out infinite")
	OrbB = orb("400px", "#d6a8ff", "35%", "62%", "dm-float-b 23s ease-in-out infinite")
	OrbC = orb("360px", "#ffb8a5", "68%", "8%", "dm-float 27s ease-in-out infinite reverse")
)

var (
	Overlay       = goxstyles.Style{Display: "grid", AlignItems: "center", JustifyContent: "center", Padding: "24px", Bg: "rgba(24,28,60,.30)", Extra: map[string]string{"position": "fixed", "z-index": "20", "inset": "0", "overflow-y": "auto", "backdrop-filter": "blur(10px)", "-webkit-backdrop-filter": "blur(10px)", "animation": "dm-fade .25s ease both"}, ReducedMotion: goxstyles.ReducedMotionNone()}
	Dialog        = goxstyles.Style{Width: "min(100%, 490px)", MaxHeight: "calc(100vh - 48px)", Padding: "25px", Border: "1px solid rgba(255,255,255,.7)", Radius: "20px", Bg: "rgba(255,255,255,.62)", Shadow: "0 30px 80px rgba(40,50,120,.28), inset 0 1px 0 rgba(255,255,255,.9)", Extra: map[string]string{"overflow-y": "auto", "backdrop-filter": "blur(28px) saturate(170%)", "-webkit-backdrop-filter": "blur(28px) saturate(170%)", "animation": "dm-pop .35s cubic-bezier(.2,.9,.3,1.2) both"}, Dark: &goxstyles.Style{Border: "1px solid rgba(255,255,255,.14)", Bg: "rgba(24,30,60,.6)", Shadow: "0 30px 80px rgba(0,0,0,.5), inset 0 1px 0 rgba(255,255,255,.1)"}, ReducedMotion: goxstyles.ReducedMotionNone()}
	DialogHeading = goxstyles.Style{Display: "flex", AlignItems: "flex-start", JustifyContent: "space-between", Margin: "0 0 22px"}
	DialogEyebrow = goxstyles.Style{Color: "#5b7cff", FontSize: "9px", FontWeight: "800", Extra: map[string]string{"letter-spacing": "1.1px"}}
	DialogTitle   = goxstyles.Style{Margin: "4px 0 0", FontFamily: "Iowan Old Style, Palatino Linotype, Georgia, serif", FontSize: "28px", FontWeight: "500", LineHeight: "1.2"}
	Close         = goxstyles.Style{Display: "grid", AlignItems: "center", JustifyContent: "center", Width: "31px", Height: "31px", Border: "1px solid rgba(255,255,255,.7)", Radius: "50%", Bg: "rgba(255,255,255,.55)", Color: "#5b6785", Cursor: "pointer", FontSize: "18px", Transition: "transform .3s, color .2s, background .2s", Hover: &goxstyles.Style{Color: "#1f2a44", Bg: "rgba(255,255,255,.9)", Extra: map[string]string{"transform": "rotate(90deg)"}}, ReducedMotion: goxstyles.ReducedMotionNone()}
	Form          = goxstyles.Col("15px")
	Field         = goxstyles.Col("6px").Merge(goxstyles.Style{Color: "#1f2a44", FontSize: "10px", FontWeight: "700", Dark: &goxstyles.Style{Color: "#eef1ff"}})
	Input         = goxstyles.Style{Width: "100%", MinWidth: "0", Padding: "10px 11px", Border: "1px solid rgba(255,255,255,.75)", Radius: "10px", Bg: "rgba(255,255,255,.5)", Color: "#1f2a44", FontSize: "11px", FontWeight: "450", Transition: "border-color .2s, box-shadow .2s, background .2s", Focus: &goxstyles.Style{Border: "1px solid #6a82ff", Bg: "rgba(255,255,255,.85)", Shadow: "0 0 0 4px rgba(106,130,255,.18)"}, Dark: &goxstyles.Style{Border: "1px solid rgba(255,255,255,.14)", Bg: "rgba(255,255,255,.06)", Color: "#eef1ff"}, ReducedMotion: goxstyles.ReducedMotionNone()}
	FieldGrid     = goxstyles.AutoGrid("180px", "12px")
	DueField      = goxstyles.Style{MaxWidth: "220px"}
	DialogActions = goxstyles.Style{Display: "flex", AlignItems: "center", JustifyContent: "flex-end", Gap: "8px", Margin: "7px 0 0", Padding: "16px 0 0", Extra: map[string]string{"border-top": "1px solid rgba(120,130,180,.2)"}}
	DialogButton  = goxstyles.Style{Display: "inline-flex", AlignItems: "center", Gap: "10px", MinHeight: "37px", Padding: "0 13px", Border: "1px solid rgba(255,255,255,.75)", Radius: "11px", Bg: "rgba(255,255,255,.55)", Cursor: "pointer", FontSize: "10px", FontWeight: "650", Transition: "transform .18s, background .2s, box-shadow .2s", Dark: &goxstyles.Style{Border: "1px solid rgba(255,255,255,.14)", Bg: "rgba(255,255,255,.07)", Color: "#eef1ff"}, ReducedMotion: goxstyles.ReducedMotionNone()}
	Cancel        = DialogButton.Merge(goxstyles.Style{Color: "#5b6785", Hover: &goxstyles.Style{Bg: "rgba(255,255,255,.9)", Color: "#1f2a44"}})
	Save          = DialogButton.Merge(goxstyles.Style{Border: "1px solid rgba(255,255,255,.35)", Bg: "#5b7cff", Color: "#ffffff", Shadow: "0 6px 18px rgba(91,124,255,.35)", Extra: map[string]string{"background-image": "linear-gradient(135deg, #5b7cff, #8a5cf6)"}, Hover: &goxstyles.Style{Shadow: "0 10px 26px rgba(106,92,246,.5)", Extra: map[string]string{"transform": "translateY(-2px)"}}})
	DeleteDialog  = goxstyles.Style{Width: "min(100%, 370px)", TextAlign: "center", Padding: "25px", Border: "1px solid rgba(255,255,255,.7)", Radius: "20px", Bg: "rgba(255,255,255,.62)", Shadow: "0 30px 80px rgba(40,50,120,.28), inset 0 1px 0 rgba(255,255,255,.9)", Extra: map[string]string{"backdrop-filter": "blur(28px) saturate(170%)", "-webkit-backdrop-filter": "blur(28px) saturate(170%)", "animation": "dm-pop .35s cubic-bezier(.2,.9,.3,1.2) both"}, Dark: &goxstyles.Style{Border: "1px solid rgba(255,255,255,.14)", Bg: "rgba(24,30,60,.6)"}, ReducedMotion: goxstyles.ReducedMotionNone()}
	DeleteSymbol  = goxstyles.Style{Display: "grid", AlignItems: "center", JustifyContent: "center", Width: "38px", Height: "38px", Margin: "0 auto 13px", Radius: "50%", Bg: "rgba(255,120,96,.16)", Color: "#e97660", FontSize: "23px"}
	DeleteTitle   = goxstyles.Style{Margin: "0", FontFamily: "Georgia, serif", FontSize: "24px", FontWeight: "500"}
	DeleteNote    = goxstyles.Style{Margin: "7px 0 20px", Color: "#79878b", FontSize: "11px"}
	DeleteButton  = DialogButton.Merge(goxstyles.Style{Border: "1px solid rgba(255,255,255,.35)", Bg: "#ee7a63", Color: "#ffffff", Shadow: "0 6px 18px rgba(238,122,99,.35)", Hover: &goxstyles.Style{Bg: "#e0624b", Extra: map[string]string{"transform": "translateY(-2px)"}}})
)
