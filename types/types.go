package types

type (
	Cargo struct {
		Name            string   `json:"name"`
		CurrentLocation string   `json:"currentLocation"`
		Route           []string `json:"route"`
		IsDone          bool     `json:"isDone"`
	}

	AllCargos struct {
		Packages map[string]*Cargo `json:"packages"`
	}
)
