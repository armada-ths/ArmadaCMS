package controllers

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"ArmadaCMS/main/db"
	"ArmadaCMS/main/models"
	"ArmadaCMS/main/utils"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const recruitmentPageResource = "recruitment-page-contents"

type recruitmentPageResponse struct {
	models.RecruitmentPageContent
	PMProfile *models.Person `json:"pmProfile,omitempty"`
}

func findRecruitmentPageContent(kind models.RecruitmentType) (*recruitmentPageResponse, error) {
	var record models.RecruitmentPageContent
	err := db.DB.First(&record, "id = ?", kind).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && record.Content == nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := &recruitmentPageResponse{RecruitmentPageContent: record}
	if record.PMProfileID != nil {
		var profile models.Profile
		err := db.DB.First(&profile, *record.PMProfileID).Error
		if err == nil {
			person := models.ConvertProfileToPerson(profile)
			result.PMProfile = &person
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	return result, nil
}

// GetRecruitmentPageContents lists the editable recruitment variants.
// @Summary List recruitment page content
// @Tags recruitment-page-contents
// @Produce json
// @Param range query string false "Pagination range"
// @Success 200 {array} models.RecruitmentPageContent
// @Security BearerAuth
// @Router /recruitment-page-contents [get]
func GetRecruitmentPageContents(w http.ResponseWriter, r *http.Request) {
	params, _ := utils.ParseListParams(r.URL.Query())
	start, end := params.Range[0], params.Range[1]
	var records []models.RecruitmentPageContent
	query := db.DB.Model(&models.RecruitmentPageContent{})
	var total int64
	if err := query.Count(&total).Error; err != nil {
		http.Error(w, "Failed to fetch recruitment content", http.StatusInternalServerError)
		return
	}
	if err := query.Order("id").Offset(start).Limit(end - start + 1).Find(&records).Error; err != nil {
		http.Error(w, "Failed to fetch recruitment content", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Access-Control-Expose-Headers", "Content-Range")
	w.Header().Set("Content-Range", fmt.Sprintf("%s %d-%d/%d", recruitmentPageResource, start, end, total))
	writeJSONResponse(w, http.StatusOK, records)
}

// GetRecruitmentPageContent returns one editable recruitment variant.
// @Summary Get recruitment page content
// @Tags recruitment-page-contents
// @Produce json
// @Param id path string true "Recruitment variant" Enums(pg,ot,host)
// @Success 200 {object} models.RecruitmentPageContent
// @Security BearerAuth
// @Router /recruitment-page-contents/{id} [get]
func GetRecruitmentPageContent(w http.ResponseWriter, r *http.Request) {
	kind := models.RecruitmentType(mux.Vars(r)["id"])
	var record models.RecruitmentPageContent
	if err := db.DB.First(&record, "id = ?", kind).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.NotFound(w, r)
		} else {
			http.Error(w, "Failed to fetch recruitment content", http.StatusInternalServerError)
		}
		return
	}
	writeJSONResponse(w, http.StatusOK, record)
}

// UpdateRecruitmentPageContent updates the editorial content and optional images.
// @Summary Update recruitment page content
// @Tags recruitment-page-contents
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Recruitment variant" Enums(pg,ot,host)
// @Param content formData string false "JSON recruitment editorial content"
// @Param pmProfileId formData integer false "Organizational profile ID"
// @Param pmImageUrl formData file false "Project manager image override"
// @Param testimonialImageUrl formData file false "Testimonial image"
// @Success 200 {object} models.RecruitmentPageContent
// @Failure 400 {string} string "Invalid recruitment content"
// @Security BearerAuth
// @Router /recruitment-page-contents/{id} [put]
func UpdateRecruitmentPageContent(w http.ResponseWriter, r *http.Request) {
	kind := models.RecruitmentType(mux.Vars(r)["id"])
	if !kind.Valid() {
		http.NotFound(w, r)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 34<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "Invalid recruitment content", http.StatusBadRequest)
		return
	}
	defer func() {
		if err := r.MultipartForm.RemoveAll(); err != nil {
			log.Printf("Failed to remove recruitment page multipart temporary files: %v", err)
		}
	}()

	fields := r.MultipartForm.Value
	updates := make(map[string]any)
	if values, ok := fields["content"]; ok {
		var content *models.RecruitmentEditorial
		if err := json.Unmarshal([]byte(values[0]), &content); err != nil || content == nil {
			http.Error(w, "Invalid recruitment content", http.StatusBadRequest)
			return
		}
		if err := validateRecruitmentEditorial(kind, content); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		encoded, err := json.Marshal(content)
		if err != nil {
			http.Error(w, "Failed to encode recruitment content", http.StatusInternalServerError)
			return
		}
		updates["content"] = string(encoded)
	}
	if kind == models.RecruitmentTypePG {
		if values, ok := fields["pmProfileId"]; ok {
			value := strings.TrimSpace(values[0])
			updates["pm_profile_id"] = nil
			if value != "" {
				id, err := strconv.ParseUint(value, 10, 63)
				if err != nil || id == 0 {
					http.Error(w, "Invalid project manager profile", http.StatusBadRequest)
					return
				}
				var profile models.Profile
				err = db.DB.Select("id").First(&profile, id).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					http.Error(w, "Project manager profile not found", http.StatusBadRequest)
					return
				}
				if err != nil {
					http.Error(w, "Failed to fetch project manager profile", http.StatusInternalServerError)
					return
				}
				updates["pm_profile_id"] = id
			}
		}
		for field, column := range map[string]string{
			"pmImageUrl":          "pm_image_url",
			"testimonialImageUrl": "testimonial_image_url",
		} {
			file, header, err := r.FormFile(field)
			if errors.Is(err, http.ErrMissingFile) {
				if values, ok := fields[field]; ok && values[0] == "" {
					updates[column] = ""
				}
				continue
			}
			if err != nil {
				http.Error(w, "Invalid recruitment image", http.StatusBadRequest)
				return
			}
			imageURL, err := utils.UploadImage(file, header)
			_ = file.Close()
			if err != nil {
				if errors.Is(err, utils.ErrFileTooLarge) || errors.Is(err, utils.ErrUnsupportedImageFormat) {
					http.Error(w, "Unsupported recruitment image or image too large", http.StatusBadRequest)
				} else {
					http.Error(w, "Failed to upload recruitment image", http.StatusBadGateway)
				}
				return
			}
			updates[column] = imageURL
		}
	}

	var record models.RecruitmentPageContent
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&record, "id = ?", kind).Error; err != nil {
			return err
		}
		if len(updates) == 0 {
			return nil
		}
		before := record
		return updateWithAuditInTransaction(tx, r, recruitmentPageResource, kind, before, &record, func(tx *gorm.DB) error {
			return tx.Model(&record).Updates(updates).Error
		}, func(tx *gorm.DB) error {
			return tx.First(&record, "id = ?", kind).Error
		})
	})
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		http.NotFound(w, r)
	case err != nil:
		http.Error(w, "Failed to save recruitment content", http.StatusInternalServerError)
	default:
		if len(updates) > 0 {
			go utils.RevalidateTag("recruitment")
		}
		writeJSONResponse(w, http.StatusOK, record)
	}
}

func validateRecruitmentEditorial(kind models.RecruitmentType, content *models.RecruitmentEditorial) error {
	if kind != models.RecruitmentTypePG && (content.PM != nil || content.Testimonial != nil) {
		return errors.New("profile and testimonial are only available for project group recruitment")
	}
	ids := make(map[string]struct{}, len(content.FAQ))
	for i := range content.FAQ {
		item := &content.FAQ[i]
		if strings.TrimSpace(item.Question.En) == "" || strings.TrimSpace(item.Answer.En) == "" {
			return fmt.Errorf("FAQ item %d requires an English question and answer", i+1)
		}
		if item.ID == "" {
			item.ID = rand.Text()
		}
		if _, exists := ids[item.ID]; exists {
			return fmt.Errorf("duplicate FAQ item ID at item %d", i+1)
		}
		ids[item.ID] = struct{}{}
	}
	return nil
}
