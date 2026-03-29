package job

import (
	"job-radar/internal/models"
	"strings"
)

var badCompanies = []string{
	"dice",
	"jobot",
	"robert half",
	"cognizant",
	"turing",
	"toptal",
	"upwork",
	"lensa",
	"revature",
	"the muse",
	"cybercoders",
	"underdog.io",
	"remotehunter",
	"best job tool",
	"dataannotation",
	"hirenza",
	"fetchjobs.co",
	"quik hire staffing",
	"mentor talent acquisition",
	"mercor",
	"wiraa",
}

var badTitles = []string{
	"staff",
	"lead",
	"principal",
	"head of",
	"vp",
	"cto",
	"president",
}

func IsAllowed(job models.Job) bool {
	lowerCompany := strings.ToLower(job.Company)
	lowerTitle := strings.ToLower(job.Title)

	for _, badCompany := range badCompanies {
		if strings.Contains(lowerCompany, badCompany) {
			return false
		}
	}
	for _, badTitle := range badTitles {
		if strings.Contains(lowerTitle, badTitle) {
			return false
		}
	}

	return true
}