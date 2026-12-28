package integration

import "testing"

func TestValidate(t *testing.T) {
	valid := Submission{ExternalID: "94b472a2-24e5-4bda-9f32-c227c803e15a", Series: "monthly_applications", Records: []Record{{Month: "2026-01", Count: 42}}}
	if !Validate(valid) {
		t.Fatal("valid submission rejected")
	}
	cases := []Submission{
		{ExternalID: "person-name", Series: valid.Series, Records: valid.Records},
		{ExternalID: valid.ExternalID, Series: "unknown", Records: valid.Records},
		{ExternalID: valid.ExternalID, Series: valid.Series},
		{ExternalID: valid.ExternalID, Series: valid.Series, Records: []Record{{Month: "2026-01", Count: 4}}},
		{ExternalID: valid.ExternalID, Series: valid.Series, Records: []Record{{Month: "2026-13", Count: 42}}},
		{ExternalID: valid.ExternalID, Series: valid.Series, Records: []Record{{Month: "2026-01", Count: 42}, {Month: "2026-01", Count: 43}}},
	}
	for _, input := range cases {
		if Validate(input) {
			t.Errorf("invalid submission accepted: %+v", input)
		}
	}
}
