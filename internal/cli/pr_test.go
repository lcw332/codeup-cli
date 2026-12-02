package cli

import (
	"strings"
	"testing"
)

func TestSetWIPTitle(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		enabled     bool
		wantTitle   string
		wantChanged bool
		wantErr     bool
	}{
		{name: "enable plain title", title: "feat: demo", enabled: true, wantTitle: "[wip] feat: demo", wantChanged: true},
		{name: "enable already wip", title: "[WIP] feat: demo", enabled: true, wantTitle: "[WIP] feat: demo"},
		{name: "disable wip", title: "[wip] feat: demo", enabled: false, wantTitle: "feat: demo", wantChanged: true},
		{name: "disable uppercase wip without space", title: "[WIP]feat: demo", enabled: false, wantTitle: "feat: demo", wantChanged: true},
		{name: "disable non wip", title: "feat: demo", enabled: false, wantTitle: "feat: demo"},
		{name: "enable empty title", title: "  ", enabled: true, wantErr: true},
		{name: "disable marker only", title: "[wip]  ", enabled: false, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTitle, gotChanged, err := setWIPTitle(tt.title, tt.enabled)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotTitle != tt.wantTitle || gotChanged != tt.wantChanged {
				t.Errorf("setWIPTitle() = (%q, %v), want (%q, %v)", gotTitle, gotChanged, tt.wantTitle, tt.wantChanged)
			}
		})
	}
}

func TestParsePRIDRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"", "0", "-1", "abc"} {
		t.Run(strings.ReplaceAll(value, "/", "_"), func(t *testing.T) {
			if _, err := parsePRID(value); err == nil {
				t.Fatalf("parsePRID(%q) expected error", value)
			}
		})
	}
}
