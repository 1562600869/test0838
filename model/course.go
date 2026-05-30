package model

import (
	"database/sql"
	"errors"
	"time"
)

var (
	ErrScheduleConflict = errors.New("schedule conflict")
	ErrTeacherInactive  = errors.New("teacher is not active")
)

func CheckConflict(teacherID int64, date string, timeSlot string, excludeCourseID int64) (bool, *Course, error) {
	var c Course
	var err error

	if excludeCourseID > 0 {
		err = DB.QueryRow(`
			SELECT c.id, c.teacher_id, c.student_name, c.language, c.date, c.time_slot, c.duration, t.name
			FROM courses c
			LEFT JOIN teachers t ON c.teacher_id = t.id
			WHERE c.teacher_id = ? AND c.date = ? AND c.time_slot = ? AND c.id != ?`,
			teacherID, date, timeSlot, excludeCourseID).
			Scan(&c.ID, &c.TeacherID, &c.StudentName, &c.Language, &c.Date, &c.TimeSlot, &c.Duration, &c.TeacherName)
	} else {
		err = DB.QueryRow(`
			SELECT c.id, c.teacher_id, c.student_name, c.language, c.date, c.time_slot, c.duration, t.name
			FROM courses c
			LEFT JOIN teachers t ON c.teacher_id = t.id
			WHERE c.teacher_id = ? AND c.date = ? AND c.time_slot = ?`,
			teacherID, date, timeSlot).
			Scan(&c.ID, &c.TeacherID, &c.StudentName, &c.Language, &c.Date, &c.TimeSlot, &c.Duration, &c.TeacherName)
	}

	if err == sql.ErrNoRows {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return true, &c, nil
}

func CreateCourse(c *Course) (int64, error) {
	result, err := DB.Exec(`
		INSERT INTO courses (teacher_id, student_name, language, date, time_slot, duration)
		VALUES (?, ?, ?, ?, ?, ?)`,
		c.TeacherID, c.StudentName, c.Language, c.Date, c.TimeSlot, c.Duration)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func UpdateCourse(c *Course) error {
	_, err := DB.Exec(`
		UPDATE courses SET teacher_id = ?, student_name = ?, language = ?, date = ?, time_slot = ?, duration = ?
		WHERE id = ?`,
		c.TeacherID, c.StudentName, c.Language, c.Date, c.TimeSlot, c.Duration, c.ID)
	return err
}

func DeleteCourse(id int64) error {
	_, err := DB.Exec("DELETE FROM courses WHERE id = ?", id)
	return err
}

func GetCourseByID(id int64) (*Course, error) {
	var c Course
	err := DB.QueryRow(`
		SELECT c.id, c.teacher_id, c.student_name, c.language, c.date, c.time_slot, c.duration, t.name
		FROM courses c
		LEFT JOIN teachers t ON c.teacher_id = t.id
		WHERE c.id = ?`, id).
		Scan(&c.ID, &c.TeacherID, &c.StudentName, &c.Language, &c.Date, &c.TimeSlot, &c.Duration, &c.TeacherName)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func GetTodayCourses() (map[string][]Course, error) {
	today := time.Now().Format("2006-01-02")
	rows, err := DB.Query(`
		SELECT c.id, c.teacher_id, c.student_name, c.language, c.date, c.time_slot, c.duration, t.name
		FROM courses c
		LEFT JOIN teachers t ON c.teacher_id = t.id
		WHERE c.date = ?
		ORDER BY t.name, c.time_slot`, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]Course)
	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.TeacherID, &c.StudentName, &c.Language, &c.Date, &c.TimeSlot, &c.Duration, &c.TeacherName)
		if err != nil {
			return nil, err
		}
		result[c.TeacherName] = append(result[c.TeacherName], c)
	}
	return result, nil
}

func GetMonthlyHours(teacherID int64) (float64, error) {
	now := time.Now()
	year, month, _ := now.Date()
	startDate := time.Date(year, month, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	endDate := time.Date(year, month+1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	var totalHours float64
	err := DB.QueryRow(`
		SELECT COALESCE(SUM(duration), 0)
		FROM courses
		WHERE teacher_id = ? AND date >= ? AND date < ?`,
		teacherID, startDate, endDate).Scan(&totalHours)
	if err != nil {
		return 0, err
	}
	return totalHours, nil
}

func GetAllCourses() ([]Course, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.teacher_id, c.student_name, c.language, c.date, c.time_slot, c.duration, t.name
		FROM courses c
		LEFT JOIN teachers t ON c.teacher_id = t.id
		ORDER BY c.date DESC, c.time_slot`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.TeacherID, &c.StudentName, &c.Language, &c.Date, &c.TimeSlot, &c.Duration, &c.TeacherName)
		if err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, nil
}

func CreateCourseWithTx(c *Course) (int64, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var status string
	err = tx.QueryRow("SELECT status FROM teachers WHERE id = ?", c.TeacherID).Scan(&status)
	if err == sql.ErrNoRows {
		return 0, errors.New("teacher not found")
	}
	if err != nil {
		return 0, err
	}
	if status != "在职" {
		return 0, ErrTeacherInactive
	}

	var existingID int64
	err = tx.QueryRow(`
		SELECT id FROM courses
		WHERE teacher_id = ? AND date = ? AND time_slot = ?`,
		c.TeacherID, c.Date, c.TimeSlot).Scan(&existingID)
	if err != nil && err != sql.ErrNoRows {
		return 0, err
	}
	if err == nil {
		return 0, ErrScheduleConflict
	}

	result, err := tx.Exec(`
		INSERT INTO courses (teacher_id, student_name, language, date, time_slot, duration)
		VALUES (?, ?, ?, ?, ?, ?)`,
		c.TeacherID, c.StudentName, c.Language, c.Date, c.TimeSlot, c.Duration)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func UpdateCourseWithTx(c *Course) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	err = tx.QueryRow("SELECT status FROM teachers WHERE id = ?", c.TeacherID).Scan(&status)
	if err == sql.ErrNoRows {
		return errors.New("teacher not found")
	}
	if err != nil {
		return err
	}
	if status != "在职" {
		return ErrTeacherInactive
	}

	var existingID int64
	err = tx.QueryRow(`
		SELECT id FROM courses
		WHERE teacher_id = ? AND date = ? AND time_slot = ? AND id != ?`,
		c.TeacherID, c.Date, c.TimeSlot, c.ID).Scan(&existingID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		return ErrScheduleConflict
	}

	_, err = tx.Exec(`
		UPDATE courses SET teacher_id = ?, student_name = ?, language = ?, date = ?, time_slot = ?, duration = ?
		WHERE id = ?`,
		c.TeacherID, c.StudentName, c.Language, c.Date, c.TimeSlot, c.Duration, c.ID)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}
