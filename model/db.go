package model

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

var ValidLanguages = map[string]bool{
	"英语": true, "日语": true, "韩语": true, "法语": true, "德语": true, "西班牙语": true,
}

var ValidStatuses = map[string]bool{
	"在职": true, "离职": true,
}

var ValidTimeSlots = map[string]bool{
	"上午": true, "下午": true, "晚上": true,
}

func ValidateLanguages(langs []string) bool {
	if len(langs) == 0 {
		return false
	}
	for _, l := range langs {
		if !ValidLanguages[l] {
			return false
		}
	}
	return true
}

func ValidateStatus(s string) bool {
	return ValidStatuses[s]
}

func ValidateTimeSlot(s string) bool {
	return ValidTimeSlots[s]
}

type Teacher struct {
	ID              int64    `json:"id"`
	Name            string   `json:"name"`
	NativeLanguage  string   `json:"native_language"`
	TeachingLanguages []string `json:"teaching_languages"`
	Status          string   `json:"status"`
}

type Course struct {
	ID          int64   `json:"id"`
	TeacherID   int64   `json:"teacher_id"`
	TeacherName string  `json:"teacher_name,omitempty"`
	StudentName string  `json:"student_name"`
	Language    string  `json:"language"`
	Date        string  `json:"date"`
	TimeSlot    string  `json:"time_slot"`
	Duration    float64 `json:"duration"`
}

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./scheduling.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables()
}

func createTables() {
	teacherTable := `
	CREATE TABLE IF NOT EXISTS teachers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		native_language TEXT NOT NULL,
		teaching_languages TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT '在职'
	);`

	courseTable := `
	CREATE TABLE IF NOT EXISTS courses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		teacher_id INTEGER NOT NULL,
		student_name TEXT NOT NULL,
		language TEXT NOT NULL,
		date TEXT NOT NULL,
		time_slot TEXT NOT NULL,
		duration REAL NOT NULL,
		FOREIGN KEY (teacher_id) REFERENCES teachers(id)
	);`

	_, err := DB.Exec(teacherTable)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(courseTable)
	if err != nil {
		log.Fatal(err)
	}
}
