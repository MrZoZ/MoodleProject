package model

// Author is the person who made the course.
type Author struct {
	Fullname string `json:"fullname" bson:"fullname"`
	Website  string `json:"website"  bson:"website"`
}
