package styles

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

var (
	TaskBody      = goxstyles.Style{Flex: "1", MinWidth: "0"}
	taskTitleBase = goxstyles.Style{
		Margin:     "0",
		FontSize:   "12px",
		FontWeight: "650",
		LineHeight: "1.5",
	}
	taskTitleDone = taskTitleBase.Merge(
		goxstyles.Style{
			Color: "#8a94b0",
			Extra: map[string]string{"text-decoration": "line-through"},
		},
	)
	TaskNote = goxstyles.Style{
		Margin:     "3px 0 9px",
		Color:      "#5b6785",
		FontSize:   "10px",
		LineHeight: "1.45",
	}
	TaskMeta = goxstyles.Row("6px")
	TaskTag  = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		MinHeight:  "20px",
		Padding:    "2px 9px",
		Radius:     "99px",
		FontSize:   "9px",
		LineHeight: "1.2",
	}
	taskPriorityBase = goxstyles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		MinHeight:  "20px",
		Padding:    "2px 9px",
		Radius:     "99px",
		Bg:         "rgba(120,130,190,.14)",
		Color:      "#5b6785",
		FontSize:   "9px",
		LineHeight: "1.2",
		Extra:      map[string]string{"text-transform": "capitalize"},
	}
	taskPriorityHigh = taskPriorityBase.Merge(
		goxstyles.Style{
			Bg:    "#fff0ec",
			Color: "#e97660",
			Dark:  &goxstyles.Style{Bg: "#482e29", Color: "#ff907d"},
		},
	)
	TaskDue = goxstyles.Style{Color: "#5b6785", FontSize: "9px", Padding: "2px 0"}
)

func TaskTitle(done bool) goxstyles.Style {
	if done {
		return taskTitleDone
	}
	return taskTitleBase
}

func TaskCategoryTag(category string) goxstyles.Style {
	switch category {
	case "work":
		return TaskTag.Merge(
			goxstyles.Style{
				Bg:    "#eaf0fc",
				Color: "#5272bd",
				Dark:  &goxstyles.Style{Bg: "#2d374e", Color: "#a8bdff"},
			},
		)
	case "home":
		return TaskTag.Merge(
			goxstyles.Style{
				Bg:    "#fff0ec",
				Color: "#e97660",
				Dark:  &goxstyles.Style{Bg: "#482e29", Color: "#ff907d"},
			},
		)
	case "health":
		return TaskTag.Merge(
			goxstyles.Style{
				Bg:    "#e6f4ee",
				Color: "#4d987a",
				Dark:  &goxstyles.Style{Bg: "#294338", Color: "#9bd8bb"},
			},
		)
	default:
		return TaskTag.Merge(
			goxstyles.Style{
				Bg:    "#fbf1d8",
				Color: "#b48635",
				Dark:  &goxstyles.Style{Bg: "#443a25", Color: "#e9c779"},
			},
		)
	}
}

func TaskPriorityTag(priority string) goxstyles.Style {
	if priority == "high" {
		return taskPriorityHigh
	}
	return taskPriorityBase
}
