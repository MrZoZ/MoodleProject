package model

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CorusePrice int     `json:"price"`
	Author      *Author `json:"author"`
}

// IsEmpty reports whether the course has no name.
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}
