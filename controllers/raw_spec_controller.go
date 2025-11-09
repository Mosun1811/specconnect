package controllers

import (
	"encoding/json"
	"net/http"
	"specconnect/config"
	"specconnect/models"
	"specconnect/utils"
	"strconv"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func CreateRawSpec(w http.ResponseWriter, r *http.Request) {
	var spec models.RawMaterialSpec
	if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
		http.Error(w, "Invalid spec data", http.StatusBadRequest)
		return
	}

	//Get user ID from context
	userID := r.Context().Value("user_id").(uint)
	spec.CreatedBy = userID
	spec.Status = "pending"

	if err := config.DB.Create(&spec).Error; err != nil {
		http.Error(w, "Failed to create raw spec", http.StatusInternalServerError)
		return
	}

	_ = utils.LogAuditAction(r.Context(), "create", "raw_material_spec", spec.ID)

	json.NewEncoder(w).Encode(spec)

}

func GetAllRawSpecs(w http.ResponseWriter, r *http.Request) {
	var specs []models.RawMaterialSpec
	query := config.DB

	// Optional filters
	if status := r.URL.Query().Get("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if supplier := r.URL.Query().Get("supplier"); supplier != "" {
		query = query.Where("supplier_name ILIKE ?", "%"+supplier+"%")
	}
	if country := r.URL.Query().Get("country"); country != "" {
		query = query.Where("country_origin ILIKE ?", "%"+country+"%")
	}
	if keyword := r.URL.Query().Get("q"); keyword != "" {
		query = query.Where("title ILIKE ? OR ingredients ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := query.Find(&specs).Error; err != nil {
		http.Error(w, "Failed to fetch specs", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(specs)
}


// UpdateRawSpec updates an existing raw material spec
func UpdateRawSpec(w http.ResponseWriter, r *http.Request) {
	specIDParam := mux.Vars(r)["id"]
	specID, err := strconv.Atoi(specIDParam)
	if err != nil {
		http.Error(w, "Invalid spec ID", http.StatusBadRequest)
		return
	}

	var updatedSpec models.RawMaterialSpec
	if err := json.NewDecoder(r.Body).Decode(&updatedSpec); err != nil {
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}

	var existingSpec models.RawMaterialSpec
	if err := config.DB.First(&existingSpec, specID).Error; err != nil {
		http.Error(w, "Spec not found", http.StatusNotFound)
		return
	}

	// Only allow updates if status is still pending
	if existingSpec.Status != "pending" {
		http.Error(w, "Cannot update a spec that's already approved or rejected", http.StatusForbidden)
		return
	}

	// Update relevant fields
	existingSpec.Title = updatedSpec.Title
	existingSpec.SupplierName = updatedSpec.SupplierName
	existingSpec.ProductCode = updatedSpec.ProductCode
	existingSpec.Ingredients = updatedSpec.Ingredients
	existingSpec.Allergens = updatedSpec.Allergens
	existingSpec.NutritionInfo = updatedSpec.NutritionInfo
	existingSpec.CountryOrigin = updatedSpec.CountryOrigin

	if err := config.DB.Save(&existingSpec).Error; err != nil {
		http.Error(w, "Failed to update spec", http.StatusInternalServerError)
		return
	}

	_ = utils.LogAuditAction(r.Context(), "update", "raw_material_spec", existingSpec.ID)
	_ = utils.SaveSpecVersion(existingSpec, "raw", existingSpec.ID, userID)


	json.NewEncoder(w).Encode(existingSpec)

}

func DeleteRawSpec(w http.ResponseWriter, r *http.Request) {
	specIDParam := mux.Vars(r)["id"]
	specID, err := strconv.Atoi(specIDParam)
	if err != nil {
		http.Error(w, "Invalid spec ID", http.StatusBadRequest)
		return
	}

	role := r.Context().Value("role").(string)
	if role != "admin" {
		http.Error(w, "Only admins can delete specs", http.StatusForbidden)
		return
	}

	var spec models.RawMaterialSpec
	if err := config.DB.First(&spec, specID).Error; err != nil {
		http.Error(w, "Spec not found", http.StatusNotFound)
		return
	}

	if err := config.DB.Delete(&spec).Error; err != nil {
		http.Error(w, "Failed to delete spec", http.StatusInternalServerError)
		return
	}

	_ = utils.LogAuditAction(r.Context(), "delete", "raw_material_spec", spec.ID)

	w.WriteHeader(http.StatusNoContent)
}

func ApproveRawSpec(w http.ResponseWriter, r *http.Request) {
	specIDParam := mux.Vars(r)["id"]
	specID, err := strconv.Atoi(specIDParam)
	if err != nil {
		http.Error(w, "Invalid spec ID", http.StatusBadRequest)
		return
	}

	role := r.Context().Value("role").(string)
	if role != "admin" && role != "qa" {
		http.Error(w, "Only QA or Admin can approve or reject specs", http.StatusForbidden)
		return
	}

	var payload struct {
		Status string `json:"status"` // expected values: "approved" or "rejected"
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if payload.Status != "approved" && payload.Status != "rejected" {
		http.Error(w, "Status must be 'approved' or 'rejected'", http.StatusBadRequest)
		return
	}

	var spec models.RawMaterialSpec
	if err := config.DB.First(&spec, specID).Error; err != nil {
		http.Error(w, "Spec not found", http.StatusNotFound)
		return
	}

	if spec.Status != "pending" {
		http.Error(w, "Spec already approved or rejected", http.StatusConflict)
		return
	}

	spec.Status = payload.Status

	if err := config.DB.Save(&spec).Error; err != nil {
		http.Error(w, "Failed to update status", http.StatusInternalServerError)
		return
	}

	_ = utils.LogAuditAction(r.Context(), "approve", "raw_material_spec", spec.ID)
	_ = utils.SaveSpecVersion(existingSpec, "raw", existingSpec.ID, userID)


	json.NewEncoder(w).Encode(spec)
}

func GetRawSpecHistory(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var history []models.SpecVersion
	config.DB.Where("spec_type = ? AND spec_id = ?", "raw", id).Order("created_at desc").Find(&history)
	json.NewEncoder(w).Encode(history)
}

