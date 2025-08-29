package dto

type Rocket struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Flights int    `json:"flight"`
}
