package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"scheduling/model"
)

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}

func parseID(r *http.Request) (int64, error) {
	parts := strings.Split(r.URL.Path, "/")
	idStr := parts[len(parts)-1]
	return strconv.ParseInt(idStr, 10, 64)
}

func TeachersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		teachers, err := model.GetAllTeachers()
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, teachers, http.StatusOK)

	case http.MethodPost:
		var t model.Teacher
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		if t.Name == "" {
			errorResponse(w, "姓名不能为空", http.StatusBadRequest)
			return
		}
		if t.NativeLanguage == "" {
			errorResponse(w, "母语不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidateLanguages(t.TeachingLanguages) {
			errorResponse(w, "教授语言必须是预定义值：英语、日语、韩语、法语、德语、西班牙语", http.StatusBadRequest)
			return
		}
		if !model.ValidateStatus(t.Status) {
			errorResponse(w, "签约状态必须是：在职、离职", http.StatusBadRequest)
			return
		}

		id, err := model.CreateTeacher(&t)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		t.ID = id
		jsonResponse(w, t, http.StatusCreated)

	default:
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func TeacherHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		errorResponse(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		t, err := model.GetTeacherByID(id)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if t == nil {
			errorResponse(w, "teacher not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, t, http.StatusOK)

	case http.MethodPut:
		var t model.Teacher
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		if t.Name == "" {
			errorResponse(w, "姓名不能为空", http.StatusBadRequest)
			return
		}
		if t.NativeLanguage == "" {
			errorResponse(w, "母语不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidateLanguages(t.TeachingLanguages) {
			errorResponse(w, "教授语言必须是预定义值：英语、日语、韩语、法语、德语、西班牙语", http.StatusBadRequest)
			return
		}
		if !model.ValidateStatus(t.Status) {
			errorResponse(w, "签约状态必须是：在职、离职", http.StatusBadRequest)
			return
		}

		t.ID = id
		if err := model.UpdateTeacher(&t); err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, t, http.StatusOK)

	case http.MethodDelete:
		if err := model.DeleteTeacher(id); err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func CoursesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		courses, err := model.GetAllCourses()
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, courses, http.StatusOK)

	case http.MethodPost:
		var c model.Course
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		if c.TeacherID == 0 {
			errorResponse(w, "外教ID不能为空", http.StatusBadRequest)
			return
		}
		if c.StudentName == "" {
			errorResponse(w, "学员姓名不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidLanguages[c.Language] {
			errorResponse(w, "语言必须是预定义值：英语、日语、韩语、法语、德语、西班牙语", http.StatusBadRequest)
			return
		}
		if c.Date == "" {
			errorResponse(w, "日期不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidateTimeSlot(c.TimeSlot) {
			errorResponse(w, "时段必须是：上午、下午、晚上", http.StatusBadRequest)
			return
		}
		if c.Duration <= 0 {
			errorResponse(w, "时长必须大于0", http.StatusBadRequest)
			return
		}

		id, err := model.CreateCourseWithTx(&c)
		if err != nil {
			if err == model.ErrScheduleConflict {
				jsonResponse(w, map[string]interface{}{
					"error":   "schedule conflict",
					"message": "该外教此时段已有课程安排",
				}, http.StatusConflict)
				return
			}
			if err == model.ErrTeacherInactive {
				errorResponse(w, "该外教已离职，不能安排课程", http.StatusBadRequest)
				return
			}
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		c.ID = id
		jsonResponse(w, c, http.StatusCreated)

	default:
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func CourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		errorResponse(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		c, err := model.GetCourseByID(id)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if c == nil {
			errorResponse(w, "course not found", http.StatusNotFound)
			return
		}
		jsonResponse(w, c, http.StatusOK)

	case http.MethodPut:
		var c model.Course
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		if c.TeacherID == 0 {
			errorResponse(w, "外教ID不能为空", http.StatusBadRequest)
			return
		}
		if c.StudentName == "" {
			errorResponse(w, "学员姓名不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidLanguages[c.Language] {
			errorResponse(w, "语言必须是预定义值：英语、日语、韩语、法语、德语、西班牙语", http.StatusBadRequest)
			return
		}
		if c.Date == "" {
			errorResponse(w, "日期不能为空", http.StatusBadRequest)
			return
		}
		if !model.ValidateTimeSlot(c.TimeSlot) {
			errorResponse(w, "时段必须是：上午、下午、晚上", http.StatusBadRequest)
			return
		}
		if c.Duration <= 0 {
			errorResponse(w, "时长必须大于0", http.StatusBadRequest)
			return
		}

		c.ID = id
		err = model.UpdateCourseWithTx(&c)
		if err != nil {
			if err == model.ErrScheduleConflict {
				jsonResponse(w, map[string]interface{}{
					"error":   "schedule conflict",
					"message": "该外教此时段已有课程安排",
				}, http.StatusConflict)
				return
			}
			if err == model.ErrTeacherInactive {
				errorResponse(w, "该外教已离职，不能安排课程", http.StatusBadRequest)
				return
			}
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, c, http.StatusOK)

	case http.MethodDelete:
		if err := model.DeleteCourse(id); err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func TodayCoursesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	courses, err := model.GetTodayCourses()
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, courses, http.StatusOK)
}

func MonthlyHoursHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseID(r)
	if err != nil {
		errorResponse(w, "invalid teacher id", http.StatusBadRequest)
		return
	}

	hours, err := model.GetMonthlyHours(id)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	t, err := model.GetTeacherByID(id)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	name := ""
	if t != nil {
		name = t.Name
	}

	jsonResponse(w, map[string]interface{}{
		"teacher_id":    id,
		"teacher_name":  name,
		"monthly_hours": hours,
	}, http.StatusOK)
}

func CheckConflictHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	teacherID, _ := strconv.ParseInt(r.URL.Query().Get("teacher_id"), 10, 64)
	date := r.URL.Query().Get("date")
	timeSlot := r.URL.Query().Get("time_slot")
	excludeID, _ := strconv.ParseInt(r.URL.Query().Get("exclude_id"), 10, 64)

	if teacherID == 0 || date == "" || timeSlot == "" {
		errorResponse(w, "missing required parameters: teacher_id, date, time_slot", http.StatusBadRequest)
		return
	}

	conflict, conflictCourse, err := model.CheckConflict(teacherID, date, timeSlot, excludeID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{
		"has_conflict": conflict,
		"conflict":     conflictCourse,
	}, http.StatusOK)
}
