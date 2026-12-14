package ps3

import "fmt"

const assetsPublicURL = "https://assets.buddiesnearby.com"

const logoKey = "logo.png"

func GetLogoURL() string {
	return assetsPublicURL + "/" + logoKey
}

// The feature icons the web app's promo card shows, kept under landing/ in
// the assets bucket so email renders the same art the landing page does.
// Named getters rather than one keyed by string: the set is fixed, and a
// typo in a key is a broken image in a sent email, which nothing catches.
func GetPingImageURL() string        { return landingImageURL("ping") }
func GetTeamImageURL() string        { return landingImageURL("team") }
func GetLeaderboardImageURL() string { return landingImageURL("leaderboard") }
func GetEventImageURL() string       { return landingImageURL("event") }
func GetMarketImageURL() string      { return landingImageURL("market") }

func landingImageURL(name string) string {
	return fmt.Sprintf("%s/landing/%s.png", assetsPublicURL, name)
}

// landingNames is every file under landing/ in the assets bucket. GetSvgByName
// refuses names outside this set so a typo surfaces as a missing icon at the
// call site instead of a URL that 404s inside a sent email.
var landingNames = map[string]bool{
	"address":     true,
	"arena":       true,
	"city":        true,
	"event":       true,
	"game":        true,
	"leaderboard": true,
	"market":      true,
	"ping":        true,
	"post":        true,
	"team":        true,
	"time":        true,
}

// GetSvgByName returns the URL of a landing/ icon by its file base name
// (e.g. "arena", "address", "time"), or the empty string for a name not in
// the bucket.
func GetSvgByName(name string) string {
	if !landingNames[name] {
		return ""
	}
	return landingImageURL(name)
}

func GetInterestImageURL(categoryType, interestType string) string {
	return fmt.Sprintf("%s/interests/%s/%s.png", assetsPublicURL, categoryType, interestType)
}

func GetInterestCategoryImageURL(categoryType string) string {
	return fmt.Sprintf("%s/interests/categories/%s.png", assetsPublicURL, categoryType)
}
