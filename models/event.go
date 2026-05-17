package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Attendee struct {
	UserID      primitive.ObjectID `bson:"userId,omitempty" json:"userId,omitempty"`
	Name        string             `bson:"name" json:"name"`
	Role        string             `bson:"role" json:"role"`
	TicketType  string             `bson:"ticketType,omitempty" json:"ticketType,omitempty"`
	CheckedIn   bool               `bson:"checkedIn" json:"checkedIn"`
}

type Event struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Title        string             `bson:"title" json:"title" binding:"required"`
	Description  string             `bson:"description" json:"description" binding:"required"`
	OrganizerID  primitive.ObjectID `bson:"organizerId,omitempty" json:"organizerId,omitempty"`
	Venue        string             `bson:"venue" json:"venue" binding:"required"`
	EventDate    time.Time          `bson:"eventDate" json:"eventDate" binding:"required"`
	Category     string             `bson:"category" json:"category" binding:"required"`
	Attendees    []Attendee         `bson:"attendees" json:"attendees"`
	Price        float64            `bson:"price" json:"price" binding:"required"`
	BannerImage  string             `bson:"bannerImage,omitempty" json:"bannerImage,omitempty"`
	Status       string             `bson:"status" json:"status"`
	MaxAttendees float64              `bson:"maxAttendees" json:"maxAttendees" binding:"required"`
	Tags         []string           `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt    time.Time          `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt    time.Time          `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}
