package resolve

import "sort"

// District-level helpers for EAC "Pankypria" (Παγκύπρια) fault rows: EAC
// files an all-of-Cyprus fault under that pseudo-province with every area
// cell empty, so it goes to the subscribers of every district.

// AllDistricts returns the area keys of every covered district.
func (r *Resolver) AllDistricts() []string {
	var out []string
	for _, p := range r.places {
		if p.level == 5 && foldDistrict(p.nameEL+" "+p.nameEN) != "" {
			out = append(out, p.key)
		}
	}
	sort.Strings(out)
	return out
}

// DistrictArea returns the area key and display name ("Paphos District") of
// the district named district (any spelling foldDistrict knows, e.g.
// "Pafos", "Paphos", "Πάφος").
func (r *Resolver) DistrictArea(district string) (key, name string, ok bool) {
	want := foldDistrict(district)
	if want == "" {
		return "", "", false
	}
	for _, p := range r.places {
		if p.level == 5 && foldDistrict(p.nameEL+" "+p.nameEN) == want {
			return p.key, displayName(p), true
		}
	}
	return "", "", false
}

// Subtree returns areaKey and every area beneath it.
func (r *Resolver) Subtree(areaKey string) []string {
	out := []string{areaKey}
	seen := map[string]bool{areaKey: true}
	var walk func(k string)
	walk = func(k string) {
		for _, c := range r.children[k] {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
				walk(c)
			}
		}
	}
	walk(areaKey)
	return out
}
