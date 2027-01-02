package text

import "strings"

var technicalMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true,
	"HEAD": true, "OPTIONS": true, "TRACE": true, "CONNECT": true,
}

var technicalCurrencies = map[string]bool{
	"CNY": true, "USD": true, "EUR": true, "JPY": true, "GBP": true, "HKD": true, "TWD": true,
	"KRW": true, "AUD": true, "CAD": true, "SGD": true, "CHF": true, "INR": true, "RUB": true,
	"BRL": true, "MXN": true, "NZD": true, "SEK": true, "NOK": true, "DKK": true, "PLN": true,
	"THB": true, "IDR": true, "MYR": true, "PHP": true, "VND": true, "TRY": true, "ZAR": true,
}

var timezoneRegions = map[string]bool{
	"Africa": true, "America": true, "Antarctica": true, "Arctic": true, "Asia": true,
	"Atlantic": true, "Australia": true, "Europe": true, "Indian": true, "Pacific": true,
	"Etc": true, "GMT": true, "UTC": true,
}

var mapTechnicalKeys = map[string]bool{
	"method": true, "mode": true, "path": true, "url": true, "uri": true, "href": true,
	"src": true, "headers": true, "header": true, "query": true, "params": true,
	"options": true, "color": true, "background": true, "backgroundcolor": true,
	"fontweight": true, "fontsize": true, "fontfamily": true, "border": true, "margin": true,
	"padding": true, "display": true, "position": true, "width": true, "height": true,
	"class": true, "classname": true, "style": true, "type": true, "status": true, "code": true,
	"id": true, "key": true, "token": true, "locale": true, "lang": true, "language": true,
	"timezone": true, "currency": true, "direction": true, "format": true, "date": true,
	"time": true, "event": true, "action": true, "channel": true, "endpoint": true,
	"host": true, "port": true, "protocol": true, "scheme": true, "accept": true,
	"contenttype": true, "cache": true, "credentials": true, "redirect": true, "referrer": true,
}

// LooksLikeTechnicalMapValue reports whether a map/template value is
// structural data rather than user-facing copy: empty, locale code, dotted key,
// direction, GMT/UTC offset, HTTP method, currency code or IANA timezone name.
func LooksLikeTechnicalMapValue(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return true
	}
	if LooksLikeTechnicalLiteral(v) {
		return true
	}
	switch strings.ToLower(v) {
	case "ltr", "rtl":
		return true
	}
	if strings.HasPrefix(v, "GMT") || strings.HasPrefix(v, "UTC") {
		return true
	}
	if technicalMethods[v] || technicalCurrencies[v] {
		return true
	}
	if !strings.ContainsAny(v, " \t\r\n") {
		if idx := strings.IndexByte(v, '/'); idx > 0 {
			if timezoneRegions[v[:idx]] {
				return true
			}
		}
	}
	return false
}

// MapKeyIsTechnical reports whether a map key names technical/configuration
// data (for example method, url, className, content-type) rather than copy.
// Matching ignores case, hyphens and underscores.
func MapKeyIsTechnical(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	k = strings.ReplaceAll(k, "-", "")
	k = strings.ReplaceAll(k, "_", "")
	return mapTechnicalKeys[k]
}
