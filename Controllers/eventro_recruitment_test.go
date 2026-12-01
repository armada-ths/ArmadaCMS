package controllers

import (
	"ArmadaCMS/main/models"
	"testing"
)

func TestInferRecruitmentType(t *testing.T) {
	for name, want := range map[string]models.RecruitmentType{
		"Armada HOST recruitment 2027":    models.RecruitmentTypeHost,
		"Armada VÄRDREKRYTERING":          models.RecruitmentTypeHost,
		"Hosts / Värdar":                  models.RecruitmentTypeHost,
		"Operations—Team":                 models.RecruitmentTypeOT,
		"Armada (ot) 2027":                models.RecruitmentTypeOT,
		"Project Group (PG)":              models.RecruitmentTypePG,
		"Rekrytering till projektgruppen": models.RecruitmentTypePG,
		"GHOST PILOT JPG":                 "",
		"Armada recruitment 2027":         "",
		"Project group / OT":              "",
		"":                                "",
	} {
		t.Run(name, func(t *testing.T) {
			got := inferRecruitmentType(name)
			if want == "" {
				if got != nil {
					t.Fatalf("got %q, want no inferred variant", *got)
				}
			} else if got == nil || *got != want {
				t.Fatalf("got %v, want %q", got, want)
			}
		})
	}
}
