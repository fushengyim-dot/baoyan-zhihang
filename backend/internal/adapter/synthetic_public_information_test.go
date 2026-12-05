package adapter

import (
	"strings"
	"testing"
)

func TestPublicSeedHasNoDemoInstitutions(t *testing.T) {
	fixture := NewSyntheticPublicInformation()
	demo := []string{"示例大学", "东岭示范大学", "北川演示学院"}
	for _, inst := range fixture.Institutions {
		for _, d := range demo {
			if strings.Contains(inst.Name, d) {
				t.Errorf("public seed still contains demo institution %q", inst.Name)
			}
		}
	}
}

func TestPublicSeedItemsMatchVerifiableDirectory(t *testing.T) {
	fixture := NewSyntheticPublicInformation()
	names := map[string]bool{}
	compliant := 0
	for _, inst := range fixture.Institutions {
		names[inst.Name] = true
		for _, college := range inst.CollegeDirectory {
			for _, entry := range college.Entries {
				if entry.VerifiedAt != nil && strings.HasPrefix(entry.SourceURL, "https://") {
					compliant++
				}
			}
		}
	}
	if len(fixture.Items) != compliant {
		t.Errorf("items = %d, compliant directory entries = %d; search/calendar must share the same verifiable set", len(fixture.Items), compliant)
	}
	for _, item := range fixture.Items {
		if !names[item.InstitutionName] {
			t.Errorf("item institution %q not in public institution list", item.InstitutionName)
		}
		if !strings.HasPrefix(item.RegistrationURL, "https://") {
			t.Errorf("item %s registration url %s is not https", item.ID, item.RegistrationURL)
		}
		if item.ExpectedPublicationOn == nil || *item.ExpectedPublicationOn == "" {
			t.Errorf("item %s missing reference date", item.ID)
		}
	}
}
