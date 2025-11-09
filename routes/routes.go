package routes

import (
	"specconnect/controllers"
	"specconnect/middleware"

	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/register", controllers.Register).Methods("POST")
	r.HandleFunc("/login", controllers.Login).Methods("POST")
	r.Handle("/raw-specs/{id}", middleware.JWTAuth(controllers.UpdateRawSpec)).Methods("PUT")
	r.Handle("/raw-specs/{id}", middleware.JWTAuth(controllers.DeleteRawSpec)).Methods("DELETE")
	r.Handle("/raw-specs/{id}/status", middleware.JWTAuth(controllers.ApproveRawSpec)).Methods("PUT")
	r.Handle("/upload", middleware.JWTAuth(controllers.UploadDocument)).Methods("POST")
	r.Handle("/pack-specs/{id}/history", middleware.JWTAuth(controllers.GetPackSpecHistory)).Methods("GET")



	r.Handle("/raw-specs", middleware.JWTAuth(controllers.CreateRawSpec)).Methods("POST")
	r.Handle("/raw-specs", middleware.JWTAuth(controllers.GetAllRawSpecs)).Methods("GET")

	r.Handle("/pack-specs", middleware.JWTAuth(controllers.CreatePackSpec)).Methods("POST")
	r.Handle("/pack-specs", middleware.JWTAuth(controllers.GetAllPackSpecs)).Methods("GET")

	r.Handle("/audit-logs", middleware.JWTAuth(controllers.GetAuditLogs)).Methods("GET")

	return r
}
