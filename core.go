package main

import "fmt"

// Will-preparation checklist. Preparation only: not a will, not legal advice.
type Input struct {
	PropertyValue       float64 `json:"propertyValue"`
	BankValue           float64 `json:"bankValue"`
	VehicleValue        float64 `json:"vehicleValue"`
	OtherValue          float64 `json:"otherValue"`
	TotalAssets         int     `json:"totalAssets"`
	AssetsWithDocuments int     `json:"assetsWithDocuments"`
	BeneficiariesNamed  int     `json:"beneficiariesNamed"`
	Dependents          int     `json:"dependents"`
	HasGuardian         bool    `json:"hasGuardian"`
	HasExecutor         bool    `json:"hasExecutor"`
	HasDigitalWishes    bool    `json:"hasDigitalWishes"`
	HasFuneralWishes    bool    `json:"hasFuneralWishes"`
}
type Item struct {
	Item   string `json:"item"`
	Done   bool   `json:"done"`
	Detail string `json:"detail"`
}
type Bar struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}
type Output struct {
	Input            Input    `json:"input"`
	TotalValue       float64  `json:"totalValue"`
	DocumentCoverage float64  `json:"documentCoveragePct"`
	ReadinessScore   int      `json:"readinessScore"`
	ReadinessLevel   string   `json:"readinessLevel"`
	Checklist        []Item   `json:"checklist"`
	Missing          []string `json:"missing"`
	Bars             []Bar    `json:"bars"`
	Notes            []string `json:"notes"`
}

func demoInput() Input {
	return Input{PropertyValue: 650000, BankValue: 180000, VehicleValue: 90000, OtherValue: 40000,
		TotalAssets: 9, AssetsWithDocuments: 6, BeneficiariesNamed: 3, Dependents: 2,
		HasGuardian: true, HasExecutor: false, HasDigitalWishes: false, HasFuneralWishes: true}
}

func compute(in Input) (Output, error) {
	for _, v := range []float64{in.PropertyValue, in.BankValue, in.VehicleValue, in.OtherValue} {
		if v < 0 {
			return Output{}, fmt.Errorf("asset values must be >= 0")
		}
	}
	if in.TotalAssets < 0 || in.AssetsWithDocuments < 0 || in.BeneficiariesNamed < 0 || in.Dependents < 0 {
		return Output{}, fmt.Errorf("counts must be >= 0")
	}
	if in.AssetsWithDocuments > in.TotalAssets {
		return Output{}, fmt.Errorf("assetsWithDocuments cannot exceed totalAssets")
	}
	total := in.PropertyValue + in.BankValue + in.VehicleValue + in.OtherValue
	coverage := 0.0
	if in.TotalAssets > 0 {
		coverage = 100 * float64(in.AssetsWithDocuments) / float64(in.TotalAssets)
	}
	guardianOK := in.HasGuardian || in.Dependents == 0
	items := []Item{
		{"asset inventory listed", in.TotalAssets > 0, fmt.Sprintf("%d assets, total %.2f", in.TotalAssets, total)},
		{"documents gathered for every asset", in.TotalAssets > 0 && in.AssetsWithDocuments == in.TotalAssets, fmt.Sprintf("%d/%d with documents", in.AssetsWithDocuments, in.TotalAssets)},
		{"beneficiaries named", in.BeneficiariesNamed > 0, fmt.Sprintf("%d named", in.BeneficiariesNamed)},
		{"guardian chosen for dependents", guardianOK, fmt.Sprintf("%d dependents", in.Dependents)},
		{"executor chosen", in.HasExecutor, "person who will carry out the will"},
		{"digital wishes written", in.HasDigitalWishes, "accounts, files and passwords plan"},
		{"funeral wishes written", in.HasFuneralWishes, "ceremony and burial/cremation wishes"},
	}
	done := 0
	missing := []string{}
	for _, it := range items {
		if it.Done {
			done++
		} else {
			missing = append(missing, it.Item)
		}
	}
	score := int(float64(done)/float64(len(items))*70 + coverage*0.30 + 0.5)
	level := "starting"
	if score >= 85 {
		level = "ready for a professional"
	} else if score >= 55 {
		level = "well under way"
	} else if score >= 30 {
		level = "in progress"
	}
	return Output{Input: in, TotalValue: total, DocumentCoverage: coverage,
		ReadinessScore: score, ReadinessLevel: level, Checklist: items, Missing: missing,
		Bars: []Bar{{"property", in.PropertyValue}, {"bank", in.BankValue},
			{"vehicles", in.VehicleValue}, {"other", in.OtherValue}},
		Notes: []string{"Preparation checklist only: not a will and not legal advice; a qualified lawyer/notary must draft or review the real document."}}, nil
}
