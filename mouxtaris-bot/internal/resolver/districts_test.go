package resolve

import (
	"strings"
	"testing"

	"mouxtaris.com/dispatcher/internal/outages"
)

// TestAllDistrictsCoverEveryPlace: a country-wide ("Pankypria") outage goes
// to the subtrees of AllDistricts, so together they must hold every area
// anyone can subscribe to.
func TestAllDistrictsCoverEveryPlace(t *testing.T) {
	r := testResolver(t)
	ds := r.AllDistricts()
	if len(ds) != 5 {
		t.Fatalf("AllDistricts() = %v, want 5 districts", ds)
	}
	covered := map[string]bool{}
	for _, d := range ds {
		for _, k := range r.Subtree(d) {
			covered[k] = true
		}
	}
	for _, p := range r.places {
		if !covered[p.key] {
			t.Errorf("%s (%s) is under no district subtree", p.key, displayName(p))
		}
	}
	for _, town := range []string{"Mouttagiaka", "Parekklisia", "Agios Tychonas", "Limassol"} {
		key, _, _, ok := r.Resolve(outages.OutageReport{District: "Lemesos", TownVillage: town})
		if !ok || !covered[key] {
			t.Errorf("%s (%q, ok=%v) not covered", town, key, ok)
		}
	}
}

// TestDistrictArea: every EAC district spelling maps to its district key.
func TestDistrictArea(t *testing.T) {
	r := testResolver(t)
	seen := map[string]bool{}
	for _, d := range []string{"Lefkosia", "Lemesos", "Larnaka", "Pafos", "Ammochostos"} {
		k, name, ok := r.DistrictArea(d)
		if !ok || seen[k] || r.DistrictKey(k) != foldDistrict(d) || !strings.HasSuffix(name, " District") {
			t.Errorf("DistrictArea(%q) = %q, %q, %v", d, k, name, ok)
		}
		seen[k] = true
	}
	if k, name, ok := r.DistrictArea("Πάφος"); !ok || r.DistrictKey(k) != "pafos" || name != "Paphos District" {
		t.Errorf("DistrictArea(Πάφος) = %q, %q, %v", k, name, ok)
	}
	if _, _, ok := r.DistrictArea("Pankypria"); ok {
		t.Error("Pankypria must not map to a single district")
	}
}
