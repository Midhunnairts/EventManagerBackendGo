package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"eventmanager-backend/config"
	"eventmanager-backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetEvents(c *gin.Context) {
	collection := config.GetCollection("events")
	
	var events []models.Event
	cursor, err := collection.Find(context.TODO(), bson.M{"status": "Published"})
	if err != nil {
		log.Println("Find error in GetEvents:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error fetching events"})
		return
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &events); err != nil {
		log.Println("Decode error in GetEvents:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error decoding events"})
		return
	}

	// Just return events, we could populate organizer using aggregate, but keep it simple for now
	c.JSON(http.StatusOK, events)
}

func GetEventById(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	collection := config.GetCollection("events")
	var event models.Event
	err = collection.FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&event)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	c.JSON(http.StatusOK, event)
}

func CreateEvent(c *gin.Context) {
	var body struct {
		Title        string   `json:"title" binding:"required"`
		Description  string   `json:"description" binding:"required"`
		Venue        string   `json:"venue" binding:"required"`
		EventDate    string   `json:"eventDate" binding:"required"`
		Category     string   `json:"category" binding:"required"`
		Price        float64  `json:"price"`
		MaxAttendees float64      `json:"maxAttendees"`
		Tags         []string `json:"tags"`
		BannerImage  string   `json:"bannerImage"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Parse eventDate (frontend might send YYYY-MM-DDThh:mm without Z)
	eventDateStr := body.EventDate
	if len(eventDateStr) == 16 {
		eventDateStr += ":00Z"
	} else if len(eventDateStr) == 19 {
		eventDateStr += "Z"
	}
	parsedDate, err := time.Parse(time.RFC3339, eventDateStr)
	if err != nil {
		// Fallback parse just in case
		parsedDate, _ = time.Parse("2006-01-02T15:04", body.EventDate)
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "User not found in context"})
		return
	}
	loggedInUser := user.(models.User)

	event := models.Event{
		Title:        body.Title,
		Description:  body.Description,
		OrganizerID:  loggedInUser.ID,
		Venue:        body.Venue,
		EventDate:    parsedDate,
		Category:     body.Category,
		Price:        body.Price,
		MaxAttendees: body.MaxAttendees,
		Tags:         body.Tags,
		BannerImage:  body.BannerImage,
		Status:       "Published",
		Attendees:    []models.Attendee{},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	collection := config.GetCollection("events")
	res, err := collection.InsertOne(context.TODO(), event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create event"})
		return
	}

	event.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, event)
}
