package validator

import "testing"

func TestRequiredString(t *testing.T) {
	if err := RequiredString("  ", "email"); err == nil {
		t.Fatal("expected empty required string to fail")
	}
	if err := RequiredString(" finance@example.com ", "email"); err != nil {
		t.Fatalf("expected non-empty string to pass, got %v", err)
	}
}

func TestSlug(t *testing.T) {
	valid := []string{"billing", "invoices", "finance_manager", "user-management", "action1"}
	for _, value := range valid {
		if err := Slug(value, "slug"); err != nil {
			t.Fatalf("expected slug %q to pass, got %v", value, err)
		}
	}

	invalid := []string{"invoice approve", "billing.invoices"}
	for _, value := range invalid {
		if err := Slug(value, "slug"); err == nil {
			t.Fatalf("expected slug %q to fail", value)
		}
	}
}

func TestEmail(t *testing.T) {
	if err := Email("finance@example.com"); err != nil {
		t.Fatalf("expected valid email to pass, got %v", err)
	}
	if err := Email("not-an-email"); err == nil {
		t.Fatal("expected invalid email to fail")
	}
}

func TestPagination(t *testing.T) {
	limit, offset := Pagination(0, -10)
	if limit != 20 || offset != 0 {
		t.Fatalf("expected default limit and offset, got limit=%d offset=%d", limit, offset)
	}

	limit, offset = Pagination(250, 5)
	if limit != 100 || offset != 5 {
		t.Fatalf("expected capped limit and kept offset, got limit=%d offset=%d", limit, offset)
	}
}
