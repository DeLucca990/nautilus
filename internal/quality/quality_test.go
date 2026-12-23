package quality

import "testing"

func TestMatch(t *testing.T) {
	stock := []string{"Any", "SD", "HD-720p", "HD-1080p", "Ultra-HD", "HD - 720p/1080p"}

	for _, tc := range []struct {
		names []string
		asked string
		want  string
	}{
		{stock, "4k", "Ultra-HD"},
		{stock, " 4K ", "Ultra-HD"},
		{stock, "2160p", "Ultra-HD"},
		{stock, "ultra hd", "Ultra-HD"},
		{stock, "1080p", "HD-1080p"},
		{stock, "Full-HD", "HD-1080p"},
		{stock, "720p", "HD-720p"},
		{[]string{"HD-1080p", "UHD-2160p"}, "4k", "UHD-2160p"},
		{[]string{"HD-1080p", "Filmes 4K"}, "uhd", "Filmes 4K"},

		{stock, "HD", ""},
		{stock, "best", ""},
		{[]string{"HD-1080p", "SD"}, "4k", ""},
		{[]string{"Ultra-HD", "4K Remux"}, "4k", ""},
		{[]string{"HD - 720p/1080p"}, "1080p", ""},
	} {
		got := ""
		if i, ok := Match(tc.names, tc.asked); ok {
			got = tc.names[i]
		}
		if got != tc.want {
			t.Errorf("Match(%q, %q) = %q, want %q", tc.names, tc.asked, got, tc.want)
		}
	}
}
