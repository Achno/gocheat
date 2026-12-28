package components

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestListItemSpacing(t *testing.T) {
	style := lipgloss.NewStyle()
	for _, tt := range []struct {
		width int
		want  string
	}{
		{10, "title  tag"},
		{8, "titletag"},
		{5, "titletag"},
	} {
		got := listItemImpl(tt.width, "title", "tag", style, style)
		if got != tt.want {
			t.Errorf("width %d: got %q, want %q", tt.width, got, tt.want)
		}
	}
}
