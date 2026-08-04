package ps3

import "fmt"

const assetsPublicURL = "https://assets.buddiesnearby.com"

const logoKey = "logo.png"

func GetLogoURL() string {
	return assetsPublicURL + "/" + logoKey
}

func GetInterestImageURL(categoryType, interestType string) string {
	return fmt.Sprintf("%s/interests/%s/%s.png", assetsPublicURL, categoryType, interestType)
}

func GetInterestCategoryImageURL(categoryType string) string {
	return fmt.Sprintf("%s/interests/categories/%s.png", assetsPublicURL, categoryType)
}
