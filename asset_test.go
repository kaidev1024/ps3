package ps3

import (
	"strings"
	"testing"
)

// These URLs end up in sent email, where a 404 is permanent: the message is
// already delivered by the time anyone notices the broken image. Nothing at
// runtime checks that a key exists in the bucket, so the tests here pin the
// URL shapes and, more importantly, keep the named getters consistent with
// the iconNames set that GetIconURL validates against.

func TestGetLogoURL(t *testing.T) {
	if got, want := GetLogoURL(), "https://assets.buddiesnearby.com/logo.png"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestBuildIconURL(t *testing.T) {
	if got, want := buildIconURL("arena"), "https://assets.buddiesnearby.com/icons/arena.png"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGetIconURL(t *testing.T) {
	t.Run("every name in the set resolves", func(t *testing.T) {
		for name := range iconNames {
			got := GetIconURL(name)
			if want := buildIconURL(name); got != want {
				t.Errorf("%q: expected %q, got %q", name, want, got)
			}
		}
	})

	t.Run("known names", func(t *testing.T) {
		cases := []struct {
			name string
			want string
		}{
			{"address", "https://assets.buddiesnearby.com/icons/address.png"},
			{"arena", "https://assets.buddiesnearby.com/icons/arena.png"},
			{"time", "https://assets.buddiesnearby.com/icons/time.png"},
		}
		for _, c := range cases {
			if got := GetIconURL(c.name); got != c.want {
				t.Errorf("%q: expected %q, got %q", c.name, c.want, got)
			}
		}
	})

	t.Run("unknown names return empty", func(t *testing.T) {
		// The point of the set: a typo surfaces as an empty string at the
		// call site rather than a URL that 404s inside a sent email.
		cases := []string{
			"",
			"arenas",
			"Arena",
			"arena.png",
			"icons/arena",
			"../logo",
		}
		for _, name := range cases {
			if got := GetIconURL(name); got != "" {
				t.Errorf("%q: expected an empty string, got %q", name, got)
			}
		}
	})

	t.Run("the set is the pinned list", func(t *testing.T) {
		want := []string{
			"address",
			"arena",
			"city",
			"event",
			"game",
			"leaderboard",
			"market",
			"ping",
			"post",
			"team",
			"time",
		}
		if iconNames.Len() != len(want) {
			t.Errorf("expected %d icon names, got %d", len(want), iconNames.Len())
		}
		for _, name := range want {
			if !iconNames.Has(name) {
				t.Errorf("%q is missing from iconNames", name)
			}
		}
	})
}

// TestNamedIconGettersAreInIconNames closes the gap between the two ways
// this package builds icon URLs. The named getters call buildIconURL
// directly, bypassing iconNames, so dropping a name from the set would
// leave GetIconURL returning "" for an icon a getter still links to -
// two functions disagreeing about whether the same file exists.
func TestNamedIconGettersAreInIconNames(t *testing.T) {
	getters := []struct {
		name string
		get  func() string
	}{
		{"ping", GetPingImageURL},
		{"team", GetTeamImageURL},
		{"leaderboard", GetLeaderboardImageURL},
		{"event", GetEventImageURL},
		{"market", GetMarketImageURL},
	}
	for _, g := range getters {
		if !iconNames.Has(g.name) {
			t.Errorf("%q has a named getter but is not in iconNames", g.name)
		}
		got := g.get()
		if want := buildIconURL(g.name); got != want {
			t.Errorf("%q: expected %q, got %q", g.name, want, got)
		}
		if viaSet := GetIconURL(g.name); viaSet != got {
			t.Errorf("%q: getter returned %q but GetIconURL returned %q", g.name, got, viaSet)
		}
	}
}

func TestGetInterestImageURL(t *testing.T) {
	got := GetInterestImageURL("sports", "soccer")
	if want := "https://assets.buddiesnearby.com/interests/sports/soccer.png"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGetInterestCategoryImageURL(t *testing.T) {
	got := GetInterestCategoryImageURL("sports")
	if want := "https://assets.buddiesnearby.com/interests/categories/sports.png"; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestAssetURLsAreWellFormed(t *testing.T) {
	urls := []string{
		GetLogoURL(),
		GetIconURL("arena"),
		GetPingImageURL(),
		GetInterestImageURL("sports", "soccer"),
		GetInterestCategoryImageURL("sports"),
	}
	for _, url := range urls {
		if !strings.HasPrefix(url, assetsPublicURL+"/") {
			t.Errorf("%q: expected the %s prefix", url, assetsPublicURL)
			continue
		}
		path := strings.TrimPrefix(url, assetsPublicURL)
		if strings.Contains(path, "//") {
			t.Errorf("%q: contains an empty path segment", url)
		}
		if !strings.HasSuffix(url, ".png") {
			t.Errorf("%q: expected a .png suffix", url)
		}
	}
}
