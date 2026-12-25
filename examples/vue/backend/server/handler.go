// Package server shows how a Go backend references generated message
// variables and translates them at the response boundary.
package server

import (
	"strings"

	"github.com/FachengG/ai18n/examples/vue/backend/i18n"
)

// LoanNotice returns the localized loan notice for a request locale.
func LoanNotice(locale string) string {
	return i18n.Translate(locale, i18n.M(i18n.M_EN_repay_shareholder_loan__DrFj))
}

// WelcomeNotice returns the localized greeting with {name} interpolated.
func WelcomeNotice(locale, name string) string {
	message := i18n.Translate(locale, i18n.M(i18n.M_EN_welcome_name__JF34))
	return strings.ReplaceAll(message, "{name}", name)
}
