package models

// RecruitmentCopy holds editable copy with English as the fallback language.
type RecruitmentCopy struct {
	En string `json:"en"`
	Sv string `json:"sv"`
}

type RecruitmentFAQItem struct {
	ID       string          `json:"id"`
	Question RecruitmentCopy `json:"question"`
	Answer   RecruitmentCopy `json:"answer"`
}

type RecruitmentPersonContent struct {
	Name string          `json:"name"`
	Role RecruitmentCopy `json:"role"`
	Body RecruitmentCopy `json:"body"`
}

type RecruitmentEditorial struct {
	Heading     *RecruitmentCopy          `json:"heading,omitempty"`
	Intro       *RecruitmentCopy          `json:"intro,omitempty"`
	Lead        *RecruitmentCopy          `json:"lead,omitempty"`
	RolesIntro  *RecruitmentCopy          `json:"rolesIntro,omitempty"`
	PM          *RecruitmentPersonContent `json:"pm,omitempty"`
	Testimonial *RecruitmentPersonContent `json:"testimonial,omitempty"`
	FAQ         []RecruitmentFAQItem      `json:"faq"`
}

type RecruitmentPageContent struct {
	ID                  RecruitmentType       `gorm:"primaryKey" json:"id" enums:"pg,ot,host"`
	Content             *RecruitmentEditorial `gorm:"serializer:json;type:jsonb" json:"content"`
	PMProfileID         *uint                 `gorm:"column:pm_profile_id" json:"pmProfileId"`
	PMImageURL          string                `gorm:"column:pm_image_url" json:"pmImageUrl"`
	TestimonialImageURL string                `gorm:"column:testimonial_image_url" json:"testimonialImageUrl"`
}
