package controllers

import (
	"ArmadaCMS/main/db"
	"ArmadaCMS/main/models"
	"encoding/json"
	"net/http"
	"sort"
)

// GetOrganizationEndpoint returns the organization structure with its members
// @Summary Get organization structure
// @Tags public
// @Produce json
// @Success 200 {array} models.OrganizationGroup
// @Router /organization [get]
func GetOrganizationEndpoint(w http.ResponseWriter, r *http.Request) {
	var profiles []models.Profile
	if err := db.DB.WithContext(r.Context()).Preload("Team").Find(&profiles).Error; err != nil {
		http.Error(w, "Failed to fetch organization", http.StatusInternalServerError)
		return
	}
	teams := make(map[string][]models.Person)
	teamNamesSv := make(map[string]*string)
	for _, profile := range profiles {
		if profile.Team == nil || profile.TeamID == nil || profile.Team.TeamName == "" {
			continue
		}

		teamNamesSv[profile.Team.TeamName] = profile.Team.TeamNameSv
		members := teams[profile.Team.TeamName]
		members = append(members, models.ConvertProfileToPerson(profile))
		teams[profile.Team.TeamName] = members
	}
	groups := make([]models.OrganizationGroup, 0, len(teams))
	for teamName, people := range teams {
		groups = append(groups, models.OrganizationGroup{
			Name:   teamName,
			NameSv: teamNamesSv[teamName],
			People: people,
		})
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Name < groups[j].Name
	})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}
