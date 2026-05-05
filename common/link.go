package common

type Link struct {
	Text        string
	Destination string
	Title       string
}

func NewLink(text, destination, title string) *Link {
	return &Link{
		Text:        text,
		Destination: destination,
		Title:       title,
	}
}
