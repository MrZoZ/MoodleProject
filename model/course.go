package model

import "go.mongodb.org/mongo-driver/v2/bson"

type Course struct {
	CourseId    bson.ObjectID `json:"id" bson:"_id,omitempty"` // matches MongoDB's _id type (12 bytes)
	CourseName  string        `json:"coursename"  bson:"coursename"`
	CorusePrice int           `json:"price"       bson:"price"`
	Author      *Author       `json:"author"      bson:"author"`
}

// IsEmpty reports whether the course has no name.
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}
