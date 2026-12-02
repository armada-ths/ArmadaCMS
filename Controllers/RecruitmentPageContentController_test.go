package controllers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"ArmadaCMS/main/models"

	"github.com/gorilla/mux"
)

func TestRecruitmentEditorialDatabaseFlow(t *testing.T) {
	database := eventroSyncTestDatabase(t)
	kind := models.RecruitmentTypePG
	profile := models.Profile{Name: "Current PM", Title: "Project Manager"}
	team := models.Team{TeamName: "Original Team", RecruitmentDescription: new("**Team copy**")}
	period := models.RecruitmentPeriod{RecruitmentType: &kind, Name: "PG"}
	for _, model := range []any{&profile, &team, &period, &models.RecruitmentPageContent{ID: kind}} {
		if err := database.Create(model).Error; err != nil {
			t.Fatal(err)
		}
	}
	role := models.RecruitmentRole{RecruitmentID: period.ID, TeamID: &team.ID, Name: "Team role"}
	if err := database.Create(&role).Error; err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	r := multipart.NewWriter(&body)
	for key, value := range map[string]string{
		"pmProfileId": strconv.FormatUint(uint64(profile.ID), 10),
		"content":     `{"pm":{"name":"Page override","body":{"en":"**Welcome**","sv":"**Välkommen**"}},"faq":[{"question":{"en":"FAQ?"},"answer":{"en":"- Answer"}}]}`,
	} {
		if err := r.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPut, "/recruitment-page-contents/pg", &body)
	request.Header.Set("Content-Type", r.FormDataContentType())
	request = mux.SetURLVars(request, map[string]string{"id": "pg"})
	edit := httptest.NewRecorder()
	UpdateRecruitmentPageContent(edit, request)
	if edit.Code != http.StatusOK {
		t.Fatalf("update status %d: %s", edit.Code, edit.Body.String())
	}
	var changes int64
	if err := database.Model(&models.AuditLog{}).Where("resource_type = ? AND resource_id = ?", recruitmentPageResource, kind).Count(&changes).Error; err != nil || changes != 1 {
		t.Fatalf("expected one audit entry, got %d: %v", changes, err)
	}

	if err := database.Model(&team).Update("team_name", "Renamed Team").Error; err != nil {
		t.Fatal(err)
	}
	read := httptest.NewRecorder()
	GetRecruitment(read, httptest.NewRequest(http.MethodGet, "/recruitment", nil))
	if read.Code != http.StatusOK {
		t.Fatalf("public response %d: %s", read.Code, read.Body.String())
	}
	var recruitment recruitmentResponse
	if err := json.Unmarshal(read.Body.Bytes(), &recruitment); err != nil {
		t.Fatal(err)
	}
	page := recruitment.PageContent
	if page == nil || page.PMProfile == nil || page.PMProfile.Name != profile.Name ||
		page.Content.PM.Name != "Page override" || page.Content.PM.Body.Sv != "**Välkommen**" ||
		len(page.Content.FAQ) != 1 || page.Content.FAQ[0].ID == "" {
		t.Fatalf("unexpected page content: %s", read.Body.String())
	}
	renamed := recruitment.GroupDescriptions["Renamed Team"]
	if renamed.En == nil || *renamed.En != "**Team copy**" || len(recruitment.Groups["Renamed Team"]) != 1 {
		t.Fatalf("missing team descriptions or roles after rename: %s", read.Body.String())
	}
}
