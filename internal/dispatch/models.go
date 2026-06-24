package dispatch

import "time"

type Order struct {
	Id         int       `json:"id"`
	Restaurant string    `json:"restaurant"`
	Item       string    `json:"item"`
	Status     string    `json:"status"`
	DriverID   *int      `json:"driver_id,omitempty"`
	OrderedAt  time.Time `json:"ordered_at"`
}

type DispatchRequest struct {
	Restaurant string `json:"restaurant"`
	Item       string `json:"item"`
}
