package main

import "testing"

func TestDemoChecklist(t *testing.T) {
	out, err := compute(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if out.TotalValue != 960000 {
		t.Fatalf("total=%v", out.TotalValue)
	}
	if len(out.Missing) != 3 { // documents, executor, digital
		t.Fatalf("missing=%v", out.Missing)
	}
	if out.ReadinessScore < 30 || out.ReadinessScore > 85 {
		t.Fatalf("score=%d", out.ReadinessScore)
	}
}
func TestCompleteIsReady(t *testing.T) {
	in := demoInput()
	in.AssetsWithDocuments = in.TotalAssets
	in.HasExecutor = true
	in.HasDigitalWishes = true
	out, _ := compute(in)
	if len(out.Missing) != 0 || out.ReadinessLevel != "ready for a professional" {
		t.Fatalf("%+v", out)
	}
}
func TestGuardianOnlyNeededWithDependents(t *testing.T) {
	in := demoInput()
	in.Dependents = 0
	in.HasGuardian = false
	out, _ := compute(in)
	for _, m := range out.Missing {
		if m == "guardian chosen for dependents" {
			t.Fatal("guardian should not be missing without dependents")
		}
	}
}
func TestValidation(t *testing.T) {
	in := demoInput()
	in.AssetsWithDocuments = in.TotalAssets + 1
	if _, err := compute(in); err == nil {
		t.Fatal("expected error")
	}
	in = demoInput()
	in.BankValue = -1
	if _, err := compute(in); err == nil {
		t.Fatal("expected error")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
