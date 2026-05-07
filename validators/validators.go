package validators

import (
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

// ErrInvalid is the canonical sentinel returned by every validator
// when the input is malformed.
var ErrInvalid = errors.New("firefly/validators: invalid")

// invalid wraps a human reason while staying [errors.Is]-compatible.
func invalid(reason string) error { return fmt.Errorf("%w: %s", ErrInvalid, reason) }

// ----- IBAN (ISO 13616) -----

// IBANCountryLengths maps ISO 3166-1 country codes to their canonical
// IBAN length. Subset covering the SEPA zone + select non-SEPA states
// — extend as needed.
var IBANCountryLengths = map[string]int{
	"AD": 24, "AE": 23, "AL": 28, "AT": 20, "AZ": 28, "BA": 20, "BE": 16,
	"BG": 22, "BH": 22, "BR": 29, "CH": 21, "CR": 22, "CY": 28, "CZ": 24,
	"DE": 22, "DK": 18, "DO": 28, "EE": 20, "ES": 24, "FI": 18, "FO": 18,
	"FR": 27, "GB": 22, "GE": 22, "GI": 23, "GL": 18, "GR": 27, "GT": 28,
	"HR": 21, "HU": 28, "IE": 22, "IL": 23, "IS": 26, "IT": 27, "JO": 30,
	"KW": 30, "KZ": 20, "LB": 28, "LC": 32, "LI": 21, "LT": 20, "LU": 20,
	"LV": 21, "MC": 27, "MD": 24, "ME": 22, "MK": 19, "MR": 27, "MT": 31,
	"MU": 30, "NL": 18, "NO": 15, "PK": 24, "PL": 28, "PS": 29, "PT": 25,
	"QA": 29, "RO": 24, "RS": 22, "SA": 24, "SC": 31, "SE": 24, "SI": 19,
	"SK": 24, "SM": 27, "ST": 25, "SV": 28, "TL": 23, "TN": 24, "TR": 26,
	"UA": 29, "VA": 22, "VG": 24, "XK": 20,
}

var ibanCharRE = regexp.MustCompile(`^[A-Z0-9]+$`)

// ValidateIBAN runs the ISO 13616 mod-97 check after enforcing the
// per-country length and the [A-Z0-9] alphabet. Spaces and case are
// normalised before validation.
func ValidateIBAN(s string) error {
	in := strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if len(in) < 4 {
		return invalid("iban: too short")
	}
	if !ibanCharRE.MatchString(in) {
		return invalid("iban: alphabet")
	}
	country := in[:2]
	want, ok := IBANCountryLengths[country]
	if !ok {
		return invalid("iban: unknown country " + country)
	}
	if len(in) != want {
		return invalid(fmt.Sprintf("iban: length %d, want %d for %s", len(in), want, country))
	}
	rearranged := in[4:] + in[:4]
	var digits strings.Builder
	for _, r := range rearranged {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			digits.WriteString(fmt.Sprintf("%d", r-'A'+10))
		default:
			return invalid("iban: alphabet")
		}
	}
	n := new(big.Int)
	if _, ok := n.SetString(digits.String(), 10); !ok {
		return invalid("iban: numeric conversion")
	}
	if n.Mod(n, big.NewInt(97)).Cmp(big.NewInt(1)) != 0 {
		return invalid("iban: mod-97 mismatch")
	}
	return nil
}

// ----- BIC / SWIFT (ISO 9362) -----

var bicRE = regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)

// ValidateBIC accepts 8- or 11-character BICs.
func ValidateBIC(s string) error {
	in := strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if !bicRE.MatchString(in) {
		return invalid("bic: format")
	}
	return nil
}

// ----- Luhn / Credit Card -----

// ValidateLuhn returns nil when s passes the Luhn check (used for credit
// cards, IMEI, SIN, etc.). Spaces and dashes are stripped.
func ValidateLuhn(s string) error {
	clean := strings.NewReplacer(" ", "", "-", "").Replace(s)
	if len(clean) < 2 {
		return invalid("luhn: too short")
	}
	var sum int
	double := false
	for i := len(clean) - 1; i >= 0; i-- {
		c := clean[i]
		if c < '0' || c > '9' {
			return invalid("luhn: non-digit")
		}
		d := int(c - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	if sum%10 != 0 {
		return invalid("luhn: checksum")
	}
	return nil
}

// ValidateCreditCard is Luhn + length 12..19.
func ValidateCreditCard(s string) error {
	clean := strings.NewReplacer(" ", "", "-", "").Replace(s)
	if l := len(clean); l < 12 || l > 19 {
		return invalid("credit-card: length")
	}
	return ValidateLuhn(clean)
}

// ----- E.164 phone -----

var e164RE = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)

// ValidatePhoneE164 accepts +<country><subscriber>, total 8..16 chars.
func ValidatePhoneE164(s string) error {
	if !e164RE.MatchString(s) {
		return invalid("phone: not E.164")
	}
	return nil
}

// ----- Currency (ISO 4217) -----

var currencyRE = regexp.MustCompile(`^[A-Z]{3}$`)

// ValidateCurrency checks for a 3-letter uppercase code. Membership
// against the live ISO 4217 set is left to callers — many systems
// accept defunct or private codes (XAU, XBT) that aren't in the canonical list.
func ValidateCurrency(s string) error {
	if !currencyRE.MatchString(s) {
		return invalid("currency: format")
	}
	return nil
}

// ----- Email -----

// ValidateEmail accepts any RFC 5322 syntactically-valid address.
func ValidateEmail(s string) error {
	if _, err := mail.ParseAddress(s); err != nil {
		return invalid("email: " + err.Error())
	}
	return nil
}

// ----- Password strength -----

// PasswordPolicy is the canonical Firefly password policy: 12+ chars,
// at least one upper, one lower, one digit, one symbol.
type PasswordPolicy struct {
	MinLength    int
	RequireUpper bool
	RequireLower bool
	RequireDigit bool
	RequireSym   bool
}

// DefaultPasswordPolicy is the policy used by the IDP starter and the
// notifications email-link admin endpoint.
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{MinLength: 12, RequireUpper: true, RequireLower: true, RequireDigit: true, RequireSym: true}
}

// ValidatePassword evaluates s against p.
func ValidatePassword(s string, p PasswordPolicy) error {
	if len(s) < p.MinLength {
		return invalid(fmt.Sprintf("password: length < %d", p.MinLength))
	}
	var hasU, hasL, hasD, hasS bool
	for _, r := range s {
		switch {
		case unicode.IsUpper(r):
			hasU = true
		case unicode.IsLower(r):
			hasL = true
		case unicode.IsDigit(r):
			hasD = true
		case unicode.IsPunct(r), unicode.IsSymbol(r):
			hasS = true
		}
	}
	if p.RequireUpper && !hasU {
		return invalid("password: needs upper-case")
	}
	if p.RequireLower && !hasL {
		return invalid("password: needs lower-case")
	}
	if p.RequireDigit && !hasD {
		return invalid("password: needs digit")
	}
	if p.RequireSym && !hasS {
		return invalid("password: needs symbol")
	}
	return nil
}

// ----- Sort code (UK 6-digit) -----

var sortCodeRE = regexp.MustCompile(`^[0-9]{2}-?[0-9]{2}-?[0-9]{2}$`)

// ValidateSortCode accepts XXXXXX or XX-XX-XX.
func ValidateSortCode(s string) error {
	if !sortCodeRE.MatchString(strings.TrimSpace(s)) {
		return invalid("sort-code: format")
	}
	return nil
}

// ----- VAT -----

var vatRE = regexp.MustCompile(`^[A-Z]{2}[A-Z0-9]{2,12}$`)

// ValidateVAT accepts EU-style VAT numbers (CC + 2..12 alnum). Real
// per-country algebraic checks would require dedicated tables — kept
// out of scope, matching the .NET port.
func ValidateVAT(s string) error {
	in := strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if !vatRE.MatchString(in) {
		return invalid("vat: format")
	}
	return nil
}

// ----- Spanish DNI / NIE / NIF -----

const dniLetters = "TRWAGMYFPDXBNJZSQVHLCKE"

// ValidateDNI / NIE / NIF (Spain).
func ValidateDNI(s string) error { return spanishCheck(s, false) }

// ValidateNIE accepts NIE format (X/Y/Z + 7 digits + letter).
func ValidateNIE(s string) error { return spanishCheck(s, true) }

// ValidateNIF accepts both DNI and NIE formats.
func ValidateNIF(s string) error {
	if err := ValidateDNI(s); err == nil {
		return nil
	}
	return ValidateNIE(s)
}

func spanishCheck(s string, nie bool) error {
	in := strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if nie {
		if len(in) != 9 {
			return invalid("nie: length")
		}
		switch in[0] {
		case 'X':
			in = "0" + in[1:]
		case 'Y':
			in = "1" + in[1:]
		case 'Z':
			in = "2" + in[1:]
		default:
			return invalid("nie: prefix")
		}
	} else {
		if len(in) != 9 {
			return invalid("dni: length")
		}
	}
	digits, letter := in[:8], in[8]
	for i := 0; i < 8; i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return invalid("dni: digits")
		}
	}
	n := 0
	for i := 0; i < 8; i++ {
		n = n*10 + int(digits[i]-'0')
	}
	if dniLetters[n%23] != letter {
		return invalid("dni: checksum")
	}
	return nil
}

// ----- US SSN -----

var ssnRE = regexp.MustCompile(`^[0-9]{3}-?[0-9]{2}-?[0-9]{4}$`)

// ValidateSSN accepts 123-45-6789 or 123456789.
func ValidateSSN(s string) error {
	if !ssnRE.MatchString(strings.TrimSpace(s)) {
		return invalid("ssn: format")
	}
	return nil
}

// ----- AU BSB -----

var bsbRE = regexp.MustCompile(`^[0-9]{3}-?[0-9]{3}$`)

// ValidateBSB accepts a 6-digit Australian BSB with optional dash.
func ValidateBSB(s string) error {
	if !bsbRE.MatchString(strings.TrimSpace(s)) {
		return invalid("bsb: format")
	}
	return nil
}
