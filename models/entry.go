package models

import "time"

// Entry is a guestbook entry, in the entries table that Laravel Classic's
// migration created and both apps share.
type Entry struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Message   string     `json:"message"`
	ThankedAt *time.Time `json:"thanked_at"`
	ThankedBy *string    `json:"thanked_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
