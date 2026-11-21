package controller

import (
	"encoding/json"
	"os"

	"github.com/MrZoz/mymodules/database"
)

func Savecourse(path string) error {

	corusedata, err := json.MarshalIndent(database.Courses, "", "")

	if err != nil {
		return err
	}
	return os.WriteFile(path, corusedata, 0644)

}
