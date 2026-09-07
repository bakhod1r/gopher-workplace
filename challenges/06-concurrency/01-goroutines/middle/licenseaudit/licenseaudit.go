// Package licenseaudit — Gopher Workplace challenge.
package licenseaudit

// Team is one team in the directory and the members assigned to it.
type Team struct {
	Name    string
	Members []string
}

// AuditSeats checks every member of every team against the licence server — one
// goroutine per team, one nested goroutine per member — and returns the
// unlicensed members per team name, each list sorted. Teams with nobody
// unlicensed are omitted; two rows naming the same team are merged.
//
// Examples:
//
//	AuditSeats([]Team{{"core", []string{"ana"}}}, licensed)          => map[]
//	AuditSeats([]Team{{"core", []string{"ana", "bo"}}}, licensed)    => map[core:[bo]]
//	AuditSeats(nil, licensed)                                        => map[]
func AuditSeats(teams []Team, licensed func(team, member string) bool) map[string][]string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
