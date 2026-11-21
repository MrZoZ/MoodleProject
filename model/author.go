package model

type Author struct {
	Fullname string `json:"fullname" bson:"fullname"`
	Website  string `json:"website"  bson:"website"`
}
