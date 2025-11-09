package controllers

import (
	"encoding/json"
	"net/http"
	"specconnect/config"
	"specconnect/models"
	"specconnect/utils"

	"github.com/gorilla/mux"
)

func CreatePackSpec(w http.ResponseWriter, r *http.Request) {
	var spec models.PackagingSpec
	if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
		http.Error(w, "Invalid packaging spec data", http.StatusBadRequest)
		return
	}

	//Get user ID from context
	userID := r.Context().Value("user_id").(uint)
	_ = utils.SaveSpecVersion(existingSpec, "pack", existingSpec.ID, userID)
	spec.CreatedBy = userID
	spec.Status = "pending"

	if err := config.DB.Create(&spec).Error; err != nil {
		http.Error(w, "Failed to create raw spec", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(spec)

}

func GetAllPackSpecs(w http.ResponseWriter, r *http.Request) {
	var specs []models.PackagingSpec
	query := config.DB

	if status := r.URL.Query().Get("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if material := r.URL.Query().Get("material"); material != "" {
		query = query.Where("material_type ILIKE ?", "%"+material+"%")
	}
	if chain := r.URL.Query().Get("chain"); chain != "" {
		query = query.Where("chain_of_custody ILIKE ?", "%"+chain+"%")
	}

	if err := query.Find(&specs).Error; err != nil {
		http.Error(w, "Failed to fetch packaging specs", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(specs)
}

func GetPackSpecHistory(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var history []models.SpecVersion

	config.DB.Where("spec_type = ? AND spec_id = ?", "pack", id).
		Order("created_at desc").
		Find(&history)

	json.NewEncoder(w).Encode(history)
}
