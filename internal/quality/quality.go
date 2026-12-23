// Package quality matches a resolution as a person says it to a quality profile.
package quality

import (
	"regexp"
	"strings"
)

var inName = map[string]*regexp.Regexp{
	"2160p": regexp.MustCompile(`2160|4k|uhd|ultra[ -]?hd`),
	"1080p": regexp.MustCompile(`1080|fhd|full[ -]?hd`),
	"720p":  regexp.MustCompile(`720`),
}

var spoken = map[string]string{
	"4k": "2160p", "uhd": "2160p", "ultra hd": "2160p", "ultrahd": "2160p", "2160p": "2160p", "2160": "2160p",
	"1080p": "1080p", "1080": "1080p", "full hd": "1080p", "fullhd": "1080p", "fhd": "1080p",
	"720p": "720p", "720": "720p",
}

// Match returns the index of the one profile whose name is about the asked
// resolution and no other: "HD - 720p/1080p" answers neither. With none or
// several it reports false, so the caller refuses instead of guessing.
func Match(names []string, asked string) (int, bool) {
	res, ok := spoken[strings.ReplaceAll(strings.ToLower(strings.TrimSpace(asked)), "-", " ")]
	if !ok {
		return 0, false
	}

	found := -1
	for i, name := range names {
		if !only(name, res) {
			continue
		}
		if found >= 0 {
			return 0, false
		}
		found = i
	}
	return found, found >= 0
}

func only(name, res string) bool {
	name = strings.ToLower(name)
	for r, re := range inName {
		if re.MatchString(name) != (r == res) {
			return false
		}
	}
	return true
}
