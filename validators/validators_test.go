package validators

import (
	"errors"
	"strings"
	"testing"
)

func TestIBAN(t *testing.T) {
	good := []string{
		"GB82 WEST 1234 5698 7654 32",
		"DE89370400440532013000",
		"FR1420041010050500013M02606",
		"ES9121000418450200051332",
	}
	for _, s := range good {
		if err := ValidateIBAN(s); err != nil {
			t.Errorf("good IBAN failed (%s): %v", s, err)
		}
	}
	bad := []string{
		"GB82WEST12345698765431", // wrong checksum
		"AA001234567890",         // unknown country
		"DE89-3704-not-numeric",
		"",
	}
	for _, s := range bad {
		if err := ValidateIBAN(s); err == nil {
			t.Errorf("bad IBAN passed: %q", s)
		}
	}
}

func TestBIC(t *testing.T) {
	for _, s := range []string{"DEUTDEFF", "deutdeff500"} {
		if err := ValidateBIC(s); err != nil {
			t.Errorf("BIC %q: %v", s, err)
		}
	}
	for _, s := range []string{"DEUT", "DEUT@@FF", "1234567X"} {
		if err := ValidateBIC(s); err == nil {
			t.Errorf("bad BIC passed: %q", s)
		}
	}
}

func TestLuhnAndCard(t *testing.T) {
	if err := ValidateLuhn("4539 1488 0343 6467"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLuhn("4539 1488 0343 6468"); err == nil {
		t.Fatal("bad checksum should fail")
	}
	if err := ValidateCreditCard("4539-1488-0343-6467"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCreditCard("0"); err == nil {
		t.Fatal("short card should fail")
	}
}

func TestE164(t *testing.T) {
	if err := ValidatePhoneE164("+34911234567"); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePhoneE164("0034911234567"); err == nil {
		t.Fatal("missing + should fail")
	}
}

func TestCurrencyEmail(t *testing.T) {
	if err := ValidateCurrency("EUR"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCurrency("eur"); err == nil {
		t.Fatal("lowercase should fail")
	}
	if err := ValidateEmail("a@b.co"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateEmail("not-an-email"); err == nil {
		t.Fatal("bad email passed")
	}
}

func TestPassword(t *testing.T) {
	p := DefaultPasswordPolicy()
	if err := ValidatePassword("Hello-World-1!", p); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"short", "alllower-lower-1!", "ALLUPPER-UPPER-1!", "NoDigit-NoDigit!"} {
		if err := ValidatePassword(bad, p); err == nil || !errors.Is(err, ErrInvalid) {
			t.Errorf("password %q should fail", bad)
		}
	}
}

func TestSortBSBSSNVAT(t *testing.T) {
	if err := ValidateSortCode("12-34-56"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBSB("062-001"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSSN("123-45-6789"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateVAT("ES X1234567L"); err != nil {
		t.Fatalf("VAT %v", err)
	}
}

func TestSpanishIDs(t *testing.T) {
	if err := ValidateDNI("12345678Z"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateNIE("X1234567L"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateNIF("12345678Z"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDNI("12345678A"); err == nil {
		t.Fatal("bad DNI letter passed")
	}
}

func TestErrorIsInvalid(t *testing.T) {
	err := ValidateIBAN("nope")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("error should be ErrInvalid: %v", err)
	}
	if !strings.Contains(err.Error(), "iban") {
		t.Fatalf("error should name validator: %v", err)
	}
}
