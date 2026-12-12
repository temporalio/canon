package booking

import "fmt"

type Booking struct{ GuestID, TermID, Zone string }

func (r *Booking) GetGuestID() string {
	return r.GuestID // want "read GuestID through the Resolved\\* accessors"
}

func (r *Booking) ResolvedGuestID() string { return r.GuestID }

func use(r *Booking) string {
	r.GuestID = "x"
	_ = r.Zone
	_ = fmt.Sprint
	return r.TermID // want "read TermID through the Resolved"
}

func get(r *Booking) string {
	return r.GetGuestID() // want "read GetGuestID through the Resolved"
}

type Other struct{ GuestID string }

func (o Other) ResolvedX() string { return o.GuestID }
