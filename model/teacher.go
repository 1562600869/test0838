package model

import (
	"database/sql"
	"strings"
)

func GetAllTeachers() ([]Teacher, error) {
	rows, err := DB.Query("SELECT id, name, native_language, teaching_languages, status FROM teachers ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teachers []Teacher
	for rows.Next() {
		var t Teacher
		var langs string
		err := rows.Scan(&t.ID, &t.Name, &t.NativeLanguage, &langs, &t.Status)
		if err != nil {
			return nil, err
		}
		t.TeachingLanguages = strings.Split(langs, ",")
		teachers = append(teachers, t)
	}
	return teachers, nil
}

func GetTeacherByID(id int64) (*Teacher, error) {
	var t Teacher
	var langs string
	err := DB.QueryRow("SELECT id, name, native_language, teaching_languages, status FROM teachers WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.NativeLanguage, &langs, &t.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.TeachingLanguages = strings.Split(langs, ",")
	return &t, nil
}

func CreateTeacher(t *Teacher) (int64, error) {
	langs := strings.Join(t.TeachingLanguages, ",")
	result, err := DB.Exec("INSERT INTO teachers (name, native_language, teaching_languages, status) VALUES (?, ?, ?, ?)",
		t.Name, t.NativeLanguage, langs, t.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func UpdateTeacher(t *Teacher) error {
	langs := strings.Join(t.TeachingLanguages, ",")
	_, err := DB.Exec("UPDATE teachers SET name = ?, native_language = ?, teaching_languages = ?, status = ? WHERE id = ?",
		t.Name, t.NativeLanguage, langs, t.Status, t.ID)
	return err
}

func DeleteTeacher(id int64) error {
	_, err := DB.Exec("DELETE FROM teachers WHERE id = ?", id)
	return err
}
