package pages

import "github.com/a-h/templ"

// CommunicationContent selects the page component associated with the active menu item.
func CommunicationContent(activePage string) templ.Component {
	switch activePage {
	case "example-group":
		return CommunicationExampleGroupPage()
	case "example":
		return CommunicationExamplePage()
	default:
		return CommunicationOverviewPage()
	}
}
