package layout

import "testing"

func TestComputeLayout(t *testing.T) {
	tests := []struct {
		name       string
		w, h       int
		groupsW    int
		show       bool
		compact    bool
		stacked    bool
		refuse     bool
		hideType   bool
		hideStatus bool
	}{
		{"120x40", 120, 40, 28, true, false, false, false, false, false},
		{"110x40", 110, 40, 24, false, false, false, false, true, false},
		{"90x40", 90, 40, 22, false, false, false, false, true, true},
		{"70x40", 70, 40, 70, false, false, true, false, false, false},
		{"100x25", 100, 25, 24, false, false, false, false, true, false},
		{"100x18", 100, 18, 24, false, true, false, false, true, false},
		{"100x14 refusal", 100, 14, 24, false, true, false, true, true, false},
		{"50x40 refusal", 50, 40, 50, false, false, true, true, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Compute(tt.w, tt.h)
			if d.GroupsW != tt.groupsW {
				t.Errorf("GroupsW = %d, want %d", d.GroupsW, tt.groupsW)
			}
			if d.ShowPreview != tt.show {
				t.Errorf("ShowPreview = %v, want %v", d.ShowPreview, tt.show)
			}
			if d.CompactHeader != tt.compact {
				t.Errorf("CompactHeader = %v, want %v", d.CompactHeader, tt.compact)
			}
			if d.Stacked != tt.stacked {
				t.Errorf("Stacked = %v, want %v", d.Stacked, tt.stacked)
			}
			if d.Refuse != tt.refuse {
				t.Errorf("Refuse = %v, want %v", d.Refuse, tt.refuse)
			}
			if d.HideType != tt.hideType {
				t.Errorf("HideType = %v, want %v", d.HideType, tt.hideType)
			}
			if d.HideStatus != tt.hideStatus {
				t.Errorf("HideStatus = %v, want %v", d.HideStatus, tt.hideStatus)
			}
			if d.NodesW != tt.w && d.NodesW <= 0 {
				t.Errorf("NodesW = %d, want positive pane width", d.NodesW)
			}
			if d.BodyH <= 0 && !d.Refuse {
				t.Errorf("BodyH = %d, want positive height", d.BodyH)
			}
		})
	}
}
