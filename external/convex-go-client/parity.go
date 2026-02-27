package convexclient

type ParityItem struct {
	Name        string
	Description string
	Completed   bool
}

func ParityChecklist() []ParityItem {
	return []ParityItem{
		{Name: "queries", Description: "Session validation, mapping/policy queries, and active-port listing", Completed: true},
		{Name: "mutations", Description: "Active-port lifecycle, lease renewal, and policy/revocation publish mutations", Completed: true},
		{Name: "subscriptions", Description: "Realtime subscribe with scope and cursor replay", Completed: true},
		{Name: "auth", Description: "Token-based auth propagated on every operation", Completed: true},
		{Name: "error-mapping", Description: "Transport errors normalized to typed client errors", Completed: true},
	}
}
