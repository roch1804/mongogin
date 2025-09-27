package model

type Netflix struct {
	ID      string `json:"customer_id,omitempty" bson:"customer_id,omitempty"`
	Movie   string `json:"movie,omitempty"`
	Watched bool   `json:"watched,omitempty"`
}
