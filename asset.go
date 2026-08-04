package ps3

import "fmt"

const assetsPublicURL = "https://assets.buddiesnearby.com"

const logoKey = "logo.webp"

func GetLogoURL() string {
	return assetsPublicURL + "/" + logoKey
}

func GetInterestImageURL(categoryType, interestType string) string {
	return fmt.Sprintf("%s/interests/%s/%s.webp", assetsPublicURL, categoryType, interestType)
}
