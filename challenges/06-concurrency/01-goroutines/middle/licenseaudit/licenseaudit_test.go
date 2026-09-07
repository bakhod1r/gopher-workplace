package licenseaudit

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// licenceServer reports a seat as licensed unless the member is on the revoked list.
func licenceServer(revoked []string, calls *int64) func(string, string) bool {
	set := map[string]bool{}
	for _, m := range revoked {
		set[m] = true
	}
	return func(team, member string) bool {
		atomic.AddInt64(calls, 1)
		return !set[member]
	}
}

func TestAuditSeats(t *testing.T) {
	cases := []struct {
		name    string
		teams   []Team
		revoked []string
		want    map[string][]string
	}{
		{"everyone_licensed", []Team{{"core", []string{"ana", "bo"}}}, nil, map[string][]string{}},
		{"one_unlicensed", []Team{{"core", []string{"ana", "bo"}}}, []string{"bo"},
			map[string][]string{"core": {"bo"}}},
		{"members_sorted", []Team{{"core", []string{"zoe", "ana"}}}, []string{"zoe", "ana"},
			map[string][]string{"core": {"ana", "zoe"}}},
		{"clean_team_omitted", []Team{{"core", []string{"ana"}}, {"ops", []string{"bo"}}},
			[]string{"bo"}, map[string][]string{"ops": {"bo"}}},
		{"duplicate_team_rows_merged", []Team{{"core", []string{"zoe"}}, {"core", []string{"ana"}}},
			[]string{"zoe", "ana"}, map[string][]string{"core": {"ana", "zoe"}}},
		{"empty_team", []Team{{"core", nil}}, nil, map[string][]string{}},
		{"no_teams", nil, nil, map[string][]string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := AuditSeats(tc.teams, licenceServer(tc.revoked, &calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("AuditSeats(%v) = %v, want %v", tc.teams, got, tc.want)
			}
			var want int64
			for _, team := range tc.teams {
				want += int64(len(team.Members))
			}
			if calls != want {
				t.Errorf("licensed called %d times, want %d", calls, want)
			}
		})
	}
}
