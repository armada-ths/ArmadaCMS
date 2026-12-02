package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"ArmadaCMS/main/db"
	"ArmadaCMS/main/models"
	"ArmadaCMS/main/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:embed content.json
var seedJSON []byte

type seed struct {
	Pages map[models.RecruitmentType]models.RecruitmentEditorial `json:"pages"`
	Teams []teamSeed                                             `json:"teams"`
}

type teamSeed struct {
	Name string `json:"name"`
	models.RecruitmentCopy
}

type options struct {
	apply       bool
	profileID   uint
	year        int
	testimonial string
}

func main() {
	var opts options
	flag.BoolVar(&opts.apply, "apply", false, "Write the reported changes")
	flag.UintVar(&opts.profileID, "pm-profile-id", 0, "ID of the organisation profile for the initial PG page")
	flag.IntVar(&opts.year, "pm-year", 0, "Verified year for the project manager's introduction")
	flag.StringVar(&opts.testimonial, "testimonial-image", "", "Path to the existing testimonial image")
	flag.Parse()

	if !opts.apply {
		fmt.Println("Preview only")
	}

	var content seed
	if err := json.Unmarshal(seedJSON, &content); err != nil {
		log.Fatal(err)
	}
	db.ConnectDB()
	if err := db.DB.Transaction(func(tx *gorm.DB) error {
		return backfill(tx, content, opts)
	}); err != nil {
		log.Fatal(err)
	}
	if opts.apply {
		fmt.Println("Backfill complete")
	}
}

func backfill(tx *gorm.DB, data seed, opts options) error {
	var pages []models.RecruitmentPageContent
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("id").Find(&pages).Error; err != nil {
		return err
	}
	if len(pages) != len(data.Pages) {
		return errors.New("expected the PG, OT and Host records from the schema migration")
	}

	teamUpdates := make(map[uint]map[string]any, len(data.Teams))
	for _, item := range data.Teams {
		var teams []models.Team
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("team_name = ?", item.Name).Find(&teams).Error; err != nil {
			return err
		}
		if len(teams) != 1 {
			return fmt.Errorf("%s matched %d teams, expected exactly one", item.Name, len(teams))
		}
		team := teams[0]
		updates := make(map[string]any)
		if team.RecruitmentDescription == nil {
			updates["recruitment_description"] = item.En
		}
		if team.RecruitmentDescriptionSv == nil {
			updates["recruitment_description_sv"] = item.Sv
		}
		teamUpdates[team.ID] = updates
		fmt.Printf("Team %d (%s): %d language fields to fill\n", team.ID, item.Name, len(updates))
	}

	for _, page := range pages {
		if page.Content != nil {
			fmt.Printf("%s: existing content preserved\n", page.ID)
			continue
		}
		content, ok := data.Pages[page.ID]
		if !ok {
			return fmt.Errorf("unknown recruitment variant %s", page.ID)
		}
		if err := backfillPage(tx, page, content, opts); err != nil {
			return err
		}
	}

	if opts.apply {
		for id, updates := range teamUpdates {
			if len(updates) == 0 {
				continue
			}
			if err := tx.Model(&models.Team{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func backfillPage(tx *gorm.DB, page models.RecruitmentPageContent, content models.RecruitmentEditorial, opts options) error {
	updates := make(map[string]any)
	if page.ID == models.RecruitmentTypePG {
		profileID := opts.profileID
		if page.PMProfileID != nil {
			profileID = *page.PMProfileID
		}
		if profileID == 0 || opts.year < 2000 || opts.year > 2100 {
			return errors.New("the initial PG backfill requires a verified -pm-profile-id and -pm-year")
		}
		var profile models.Profile
		if err := tx.First(&profile, profileID).Error; err != nil {
			return fmt.Errorf("PM profile %d: %w", profileID, err)
		}
		fmt.Printf("PG profile: %d (%s), year %d\n", profile.ID, profile.Title, opts.year)
		updates["pm_profile_id"] = profile.ID
		pm := *content.PM
		pm.Body.En = strings.ReplaceAll(pm.Body.En, "{{backfillYear}}", strconv.Itoa(opts.year))
		pm.Body.Sv = strings.ReplaceAll(pm.Body.Sv, "{{backfillYear}}", strconv.Itoa(opts.year))
		content.PM = &pm

		if page.TestimonialImageURL == "" {
			if opts.testimonial == "" {
				return errors.New("the initial PG backfill requires -testimonial-image")
			}
			image, err := os.Open(opts.testimonial)
			if err != nil {
				return err
			}
			defer func() { _ = image.Close() }()
			info, err := image.Stat()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return errors.New("testimonial image must be a regular file")
			}
			if opts.apply {
				url, err := utils.UploadImage(image, &multipart.FileHeader{
					Filename: filepath.Base(opts.testimonial),
					Size:     info.Size(),
				})
				if err != nil {
					return fmt.Errorf("upload testimonial image: %w", err)
				}
				updates["testimonial_image_url"] = url
			}
			fmt.Printf("PG testimonial image: %s (%d bytes)\n", info.Name(), info.Size())
		}
	}

	fmt.Printf("%s: bilingual page and %d FAQ items\n", page.ID, len(content.FAQ))
	if !opts.apply {
		return nil
	}
	encoded, err := json.Marshal(content)
	if err != nil {
		return err
	}
	updates["content"] = string(encoded)
	return tx.Model(&page).Updates(updates).Error
}
