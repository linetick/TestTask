package entity

type Product struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Quantity   int     `json:"quantity"`
	Unit_coast float64 `json:"unit_coast"`
	//MeasureID  int     `json:"measure_id"`
	Measure Measure `json:"measure"`
}