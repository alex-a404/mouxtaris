package dispatch

import (
	"context"
	"sort"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"mouxtaris.com/dispatcher/internal/outages"
	"mouxtaris.com/dispatcher/internal/store"
)

type fakeSender struct{ sent []tgbotapi.MessageConfig }

func (f *fakeSender) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	f.sent = append(f.sent, c.(tgbotapi.MessageConfig))
	return tgbotapi.Message{}, nil
}

// fakeResolver: two districts, LIM (with suburb MOU) and NIC.
type fakeResolver struct{}

func (fakeResolver) Resolve(outages.OutageReport) (string, string, bool, bool) {
	return "", "", false, false
}
func (fakeResolver) Audience(k string) []string { return []string{k} }
func (fakeResolver) AllDistricts() []string     { return []string{"LIM", "NIC"} }
func (fakeResolver) DistrictArea(d string) (string, string, bool) {
	switch d {
	case "Lemesos":
		return "LIM", "Limassol District", true
	case "Lefkosia":
		return "NIC", "Nicosia District", true
	}
	return "", "", false
}
func (fakeResolver) Subtree(k string) []string {
	if k == "LIM" {
		return []string{"LIM", "MOU"}
	}
	return []string{k}
}

// fakeUsers: one subscriber per area key.
type fakeUsers struct {
	store.UserRepository
	subs map[string]int64
}

func (f fakeUsers) SubscribersForAreas(_ context.Context, keys []string) ([]int64, error) {
	var ids []int64
	for _, k := range keys {
		if id, ok := f.subs[k]; ok {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func notified(t *testing.T, o outages.OutageReport) ([]int64, []string) {
	t.Helper()
	snd := &fakeSender{}
	svc := NewService(snd, fakeResolver{}, fakeUsers{subs: map[string]int64{"MOU": 1, "NIC": 2}})
	if err := svc.Notify(context.Background(), o); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	var ids []int64
	var texts []string
	for _, m := range snd.sent {
		ids = append(ids, m.ChatID)
		texts = append(texts, m.Text)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, texts
}

// TestNotifyCountryWide: a "Pankypria" row has no area cells and goes to
// every subscriber, in every district, as "All of Cyprus".
func TestNotifyCountryWide(t *testing.T) {
	for _, district := range []string{"Pankypria", "Pankypria *", "Παγκύπρια"} {
		ids, texts := notified(t, outages.OutageReport{
			OutageType: outages.OutageTypePower, OutageCause: outages.OutageCauseFault,
			District: district, FromDateTime: "2026-12-17T15:52:00+02:00",
		})
		if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
			t.Fatalf("%q: notified %v, want both subscribers [1 2]", district, ids)
		}
		for _, want := range []string{"All of Cyprus", "17 Dec 15:52", "fault reported"} {
			if !strings.Contains(texts[0], want) {
				t.Errorf("%q: message missing %q:\n%s", district, want, texts[0])
			}
		}
	}
}

func TestResolveCountryWide(t *testing.T) {
	svc := NewService(&fakeSender{}, fakeResolver{}, fakeUsers{})
	if k, name, ok := svc.Resolve(outages.OutageReport{District: "Pankypria"}); !ok || k != "" || name != "All of Cyprus" {
		t.Errorf("got (%q, %q, %v), want (\"\", \"All of Cyprus\", true)", k, name, ok)
	}
}

// TestNotifyDistrictWide: an EAC power row with a real district and no place
// names ("-" cells) goes to everyone in that district only.
func TestNotifyDistrictWide(t *testing.T) {
	for _, town := range []string{"", "-"} {
		ids, texts := notified(t, outages.OutageReport{
			OutageType: outages.OutageTypePower, OutageCause: outages.OutageCauseFault,
			District: "Lemesos", TownVillage: town, AreaSubdistrict: town,
			FromDateTime: "2026-12-27T18:51:00+02:00", ToDateTime: "2026-12-27T22:00:00+02:00",
		})
		if len(ids) != 1 || ids[0] != 1 {
			t.Fatalf("town %q: notified %v, want [1] (Lemesos subtree only)", town, ids)
		}
		for _, want := range []string{"Limassol District", "27 Dec 18:51", "27 Dec 22:00"} {
			if !strings.Contains(texts[0], want) {
				t.Errorf("message missing %q:\n%s", want, texts[0])
			}
		}
	}
}

// TestNotDistrictWide: water rows, rows with a place, and unknown
// districts must not fan out to a whole district.
func TestNotDistrictWide(t *testing.T) {
	svc := NewService(&fakeSender{}, fakeResolver{}, fakeUsers{})
	for _, o := range []outages.OutageReport{
		{OutageType: outages.OutageTypeWater, District: "Lemesos"},
		{OutageType: outages.OutageTypePower, District: "Lemesos", TownVillage: "Mouttagiaka"},
		{OutageType: outages.OutageTypePower, District: "Atlantis"},
		{OutageType: outages.OutageTypePower, District: ""},
	} {
		if k, _, ok := svc.Resolve(o); ok {
			t.Errorf("%+v resolved to %q, want unresolved", o, k)
		}
	}
	if k, name, ok := svc.Resolve(outages.OutageReport{OutageType: outages.OutageTypePower, District: "Lefkosia"}); !ok || k != "NIC" || name != "Nicosia District" {
		t.Errorf("got (%q, %q, %v), want (NIC, Nicosia District, true)", k, name, ok)
	}
}
