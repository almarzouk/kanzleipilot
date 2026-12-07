package domain

import (
	"sort"
)

// AssessmentField describes a figure that is compared between return and notice.
type AssessmentField struct {
	Key   string
	Label string
}

// AssessmentFields lists the compared figures per tax type, in display order.
var AssessmentFields = map[string][]AssessmentField{
	"est": {
		{"einkuenfte_gewerbe", "Einkünfte aus Gewerbebetrieb"},
		{"einkuenfte_selbststaendig", "Einkünfte aus selbständiger Arbeit"},
		{"einkuenfte_nichtselbststaendig", "Einkünfte aus nichtselbständiger Arbeit"},
		{"einkuenfte_vermietung", "Einkünfte aus Vermietung und Verpachtung"},
		{"sonderausgaben", "Sonderausgaben"},
		{"zu_versteuerndes_einkommen", "Zu versteuerndes Einkommen"},
		{"festgesetzte_est", "Festgesetzte Einkommensteuer"},
		{"solidaritaetszuschlag", "Solidaritätszuschlag"},
		{"kirchensteuer", "Kirchensteuer"},
	},
	"kst": {
		{"einkommen", "Zu versteuerndes Einkommen"},
		{"festgesetzte_kst", "Festgesetzte Körperschaftsteuer"},
		{"solidaritaetszuschlag", "Solidaritätszuschlag"},
	},
	"gewst": {
		{"gewerbeertrag", "Gewerbeertrag"},
		{"messbetrag", "Steuermessbetrag"},
	},
	"ust": {
		{"umsaetze_19", "Steuerpflichtige Umsätze 19 %"},
		{"umsaetze_7", "Steuerpflichtige Umsätze 7 %"},
		{"vorsteuer", "Abziehbare Vorsteuer"},
		{"zahllast", "Umsatzsteuer-Zahllast"},
	},
}

type AssessmentDiff struct {
	Field    string
	Label    string
	Declared int64
	Assessed int64
	Diff     int64
	Severity string // info | warning | critical
}

// CompareAssessment compares declared and assessed figures (cents). A difference
// of up to 1 € is informational (rounding), up to 2 % of the declared value or
// 500 € a warning, anything above critical. Missing figures on either side are
// treated as zero and reported when the other side is non-zero.
func CompareAssessment(taxType string, declared, assessed map[string]int64) []AssessmentDiff {
	var diffs []AssessmentDiff
	for _, f := range AssessmentFields[taxType] {
		dv, dok := declared[f.Key]
		av, aok := assessed[f.Key]
		if !dok && !aok {
			continue
		}
		diff := av - dv
		if diff == 0 {
			continue
		}
		abs := diff
		if abs < 0 {
			abs = -abs
		}
		sev := "critical"
		base := dv
		if base < 0 {
			base = -base
		}
		switch {
		case abs <= 100:
			sev = "info"
		case abs <= 50000 || (base > 0 && abs*100 <= base*2):
			sev = "warning"
		}
		diffs = append(diffs, AssessmentDiff{Field: f.Key, Label: f.Label, Declared: dv, Assessed: av, Diff: diff, Severity: sev})
	}
	rank := map[string]int{"critical": 0, "warning": 1, "info": 2}
	sort.SliceStable(diffs, func(i, j int) bool { return rank[diffs[i].Severity] < rank[diffs[j].Severity] })
	return diffs
}
