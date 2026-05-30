package main

import (
	"flag"
	"log"
	"net/http"
	"strings"

	"scheduling/handler"
	"scheduling/model"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	port := flag.String("port", "4900", "server port")
	flag.Parse()

	model.InitDB()
	defer model.DB.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/static/") {
			http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))).ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/teachers", handler.TeachersHandler)
	mux.HandleFunc("/api/teachers/", handler.TeacherHandler)
	mux.HandleFunc("/api/courses", handler.CoursesHandler)
	mux.HandleFunc("/api/courses/", handler.CourseHandler)
	mux.HandleFunc("/api/today-courses", handler.TodayCoursesHandler)
	mux.HandleFunc("/api/monthly-hours/", handler.MonthlyHoursHandler)
	mux.HandleFunc("/api/check-conflict", handler.CheckConflictHandler)

	handler := corsMiddleware(mux)

	log.Printf("Server starting on port %s...", *port)
	log.Printf("Open http://localhost:%s in your browser", *port)
	log.Fatal(http.ListenAndServe(":"+*port, handler))
}
