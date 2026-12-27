package dispatch

import "mouxtaris.com/dispatcher/internal/outages"

type Resolver interface {
	Resolve(outage outages.OutageReport) (areaKey, displayName string, matchedSubdistrict, ok bool)
	Audience(areaKey string) []string

	// For country-wide ("Pankypria") rows, which carry no area cells.
	AllDistricts() []string
	Subtree(areaKey string) []string

	// For district-wide rows: a real district, no place names.
	DistrictArea(district string) (areaKey, displayName string, ok bool)
}
