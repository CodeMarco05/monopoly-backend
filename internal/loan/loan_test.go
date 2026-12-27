package loan

import "testing"

func TestCalculate(t *testing.T) {
	q, err := Calculate(101, 3, Terms{BasePercent: 10})
	if err != nil {
		t.Fatal(err)
	}
	if q.Total != 112 || q.Payments[0] != 38 || q.Payments[2] != 37 {
		t.Fatalf("unexpected quote: %+v", q)
	}
}
