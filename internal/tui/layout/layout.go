package layout

const PaneGap = 1

type Dimensions struct {
	HeaderH, FooterH, PreviewH int
	GroupsW, NodesW, BodyH     int
	ShowPreview                bool
	CompactHeader              bool
	Stacked                    bool
	HideType                   bool
	HideStatus                 bool
	Refuse                     bool
}

// Compatibility aliases retain descriptive names for consumers that render panes.
func (d Dimensions) GroupsWidth() int   { return d.GroupsW }
func (d Dimensions) NodesWidth() int    { return d.NodesW }
func (d Dimensions) ContentHeight() int { return d.BodyH }

func Compute(w, h int) Dimensions {
	d := Dimensions{HeaderH: 3, FooterH: 2}
	if w < 60 || h < 15 {
		d.Refuse = true
	}
	switch {
	case w >= 120:
		d.GroupsW = 28
	case w >= 100:
		d.GroupsW = 24
	case w >= 80:
		d.GroupsW = 22
	default:
		d.Stacked = true
		d.GroupsW = w
	}
	if d.Stacked {
		d.NodesW = w
	} else {
		d.NodesW = w - d.GroupsW - PaneGap
		if d.NodesW < 1 {
			d.NodesW = 1
		}
	}
	if w >= 120 && h >= 30 {
		d.ShowPreview = true
		d.PreviewH = 3
	}
	if w >= 100 && w < 120 {
		d.HideType = true
	} else if w >= 80 && w < 100 {
		d.HideType = true
		d.HideStatus = true
	}
	if h < 30 {
		d.ShowPreview = false
		d.PreviewH = 0
	}
	if h < 20 {
		d.CompactHeader = true
		d.HeaderH = 2
	}
	d.BodyH = h - d.HeaderH - d.FooterH - d.PreviewH
	if d.BodyH < 0 {
		d.BodyH = 0
	}
	return d
}
