package ps3

import (
	"fmt"

	"github.com/kaidev1024/pugo/puset"
)

const assetsPublicURL = "https://assets.buddiesnearby.com"

const logoKey = "logo.png"

func GetLogoURL() string {
	return assetsPublicURL + "/" + logoKey
}

// The feature icons the web app's promo card shows, kept under icons/ in
// the assets bucket so email renders the same art the landing page does.
// Named getters rather than one keyed by string: the set is fixed, and a
// typo in a key is a broken image in a sent email, which nothing catches.
func GetPingImageURL() string        { return buildIconURL("ping") }
func GetTeamImageURL() string        { return buildIconURL("team") }
func GetLeaderboardImageURL() string { return buildIconURL("leaderboard") }
func GetEventImageURL() string       { return buildIconURL("event") }
func GetMarketImageURL() string      { return buildIconURL("market") }

func buildIconURL(name string) string {
	return fmt.Sprintf("%s/icons/%s.png", assetsPublicURL, name)
}

// iconNames is every file under icons/ in the assets bucket. GetIconURL
// refuses names outside this set so a typo surfaces as a missing icon at the
// call site instead of a URL that 404s inside a sent email.
var iconNames = puset.New(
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
)

// GetIconURL returns the URL of an icons/ image by its file base name
// (e.g. "arena", "address", "time"), or the empty string for a name not in
// the bucket.
func GetIconURL(name string) string {
	if !iconNames.Has(name) {
		return ""
	}
	return buildIconURL(name)
}

func GetInterestImageURL(categoryType, interestType string) string {
	return fmt.Sprintf("%s/interests/%s/%s.png", assetsPublicURL, categoryType, interestType)
}

func GetInterestCategoryImageURL(categoryType string) string {
	return fmt.Sprintf("%s/interests/categories/%s.png", assetsPublicURL, categoryType)
}
