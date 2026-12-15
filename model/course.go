package model

import "go.mongodb.org/mongo-driver/v2/bson"

// Course is a course saved in MongoDB.
type Course struct {
	CourseId    bson.ObjectID `json:"id" bson:"_id,omitempty"`
	CourseName  string        `json:"coursename"  bson:"coursename"`
	CoursePrice int           `json:"price"       bson:"price"`
	Author      *Author       `json:"author"      bson:"author"`
	OwnerID     string        `json:"ownerId"     bson:"ownerId"` // Keycloak user id ("Sub" in  token)
}

// Check if coursename got no name
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}
