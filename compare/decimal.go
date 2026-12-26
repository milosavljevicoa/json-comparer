package compare

import (
	"strconv"
	"strings"
)

// decimal is the canonical form of a JSON number: 0.digits × 10^exponent.
// Two numbers are mathematically equal exactly when their decimals are ==.
// Zero is the zero value.
type decimal struct {
	negative bool
	digits   string // no leading or trailing zeros
	exponent string // canonical decimal integer, which can exceed any int type
}

// parseDecimal converts a valid JSON number literal.
func parseDecimal(literal string) decimal {
	unsigned, negative := strings.CutPrefix(literal, "-")
	mantissa, exponent := unsigned, "0"
	if e := strings.IndexAny(unsigned, "eE"); e >= 0 {
		mantissa, exponent = unsigned[:e], unsigned[e+1:]
	}
	integer, fraction, _ := strings.Cut(mantissa, ".")

	allDigits := integer + fraction
	digits := strings.TrimLeft(allDigits, "0")
	if digits == "" {
		return decimal{}
	}
	leadingZeros := len(allDigits) - len(digits)
	return decimal{
		negative: negative,
		digits:   strings.TrimRight(digits, "0"),
		exponent: shiftExponent(exponent, len(integer)-leadingZeros),
	}
}

// smallExponentBits leaves room to add any shift without int64 overflow.
const smallExponentBits = 62

// shiftExponent returns exponent + shift in canonical form.
func shiftExponent(exponent string, shift int) string {
	if small, err := strconv.ParseInt(exponent, 10, smallExponentBits); err == nil {
		return strconv.FormatInt(small+int64(shift), 10)
	}
	// The exponent is out of range, so it is larger than any shift and the
	// result keeps its sign.
	if magnitude, negative := strings.CutPrefix(exponent, "-"); negative {
		return "-" + addToDigits(magnitude, -shift)
	}
	return addToDigits(strings.TrimPrefix(exponent, "+"), shift)
}

// addToDigits returns number + delta without leading zeros. The sum must be
// positive. It is used instead of big.Int, which takes quadratic time to parse
// long numbers.
func addToDigits(number string, delta int) string {
	sum := []byte("0" + number)
	for i := len(sum) - 1; delta != 0; i-- {
		delta += int(sum[i] - '0')
		digit := (delta%10 + 10) % 10
		sum[i] = '0' + byte(digit)
		delta = (delta - digit) / 10
	}
	return strings.TrimLeft(string(sum), "0")
}
