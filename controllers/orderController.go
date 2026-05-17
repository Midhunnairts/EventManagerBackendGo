package controllers

import (
	"context"
	"net/http"
	"time"

	"eventmanager-backend/config"
	"eventmanager-backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateOrder(c *gin.Context) {
	var body struct {
		EventID     string            `json:"eventId" binding:"required"`
		Attendees   []models.Attendee `json:"attendees" binding:"required"`
		TotalAmount float64           `json:"totalAmount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user, _ := c.Get("user")
	loggedInUser := user.(models.User)

	eventID, err := primitive.ObjectIDFromHex(body.EventID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	eventCollection := config.GetCollection("events")
	var event models.Event
	err = eventCollection.FindOne(context.TODO(), bson.M{"_id": eventID}).Decode(&event)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	// Add attendees to event
	for i := range body.Attendees {
		body.Attendees[i].UserID = loggedInUser.ID
	}
	
	event.Attendees = append(event.Attendees, body.Attendees...)
	_, err = eventCollection.UpdateOne(
		context.TODO(),
		bson.M{"_id": eventID},
		bson.M{"$set": bson.M{"attendees": event.Attendees}},
	)

	order := models.Order{
		UserID:      loggedInUser.ID,
		EventID:     eventID,
		Attendees:   body.Attendees,
		TotalAmount: body.TotalAmount,
		Status:      "Paid",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	orderCollection := config.GetCollection("orders")
	res, err := orderCollection.InsertOne(context.TODO(), order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create order"})
		return
	}

	order.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, order)
}

func GetOrderById(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid order ID"})
		return
	}

	collection := config.GetCollection("orders")
	var order models.Order
	err = collection.FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&order)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Order not found"})
		return
	}

	// We would normally populate event and user details here, 
	// but to keep the Golang version simple without complex aggregates,
	// we fetch the event separately and return it.
	eventCollection := config.GetCollection("events")
	var event models.Event
	_ = eventCollection.FindOne(context.TODO(), bson.M{"_id": order.EventID}).Decode(&event)

	userCollection := config.GetCollection("users")
	var user models.User
	_ = userCollection.FindOne(context.TODO(), bson.M{"_id": order.UserID}).Decode(&user)

	c.JSON(http.StatusOK, gin.H{
		"_id": order.ID,
		"eventId": event,
		"userId": gin.H{
			"_id": user.ID,
			"name": user.Name,
			"email": user.Email,
		},
		"attendees": order.Attendees,
		"totalAmount": order.TotalAmount,
		"status": order.Status,
		"createdAt": order.CreatedAt,
	})
}
