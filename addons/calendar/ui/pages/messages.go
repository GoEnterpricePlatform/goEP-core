package pages

import (
	"encoding/json"
	"sync"

	calendarMessages "github.com/GoEnterpricePlatform/goEP-core/addons/calendar/i18n"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

var (
	calendarBundleOnce sync.Once
	calendarBundle     *goi18n.Bundle
)

func calendarText(locale, messageID string) string {
	calendarBundleOnce.Do(func() {
		calendarBundle = goi18n.NewBundle(language.English)
		calendarBundle.RegisterUnmarshalFunc("json", json.Unmarshal)
		for _, file := range []string{"en.json", "es.json"} {
			if _, err := calendarBundle.LoadMessageFileFS(calendarMessages.Messages, file); err != nil {
				panic(err)
			}
		}
	})
	if locale != "es" {
		locale = "en"
	}
	message, err := goi18n.NewLocalizer(calendarBundle, locale).Localize(&goi18n.LocalizeConfig{MessageID: messageID})
	if err != nil {
		return messageID
	}
	return message
}
