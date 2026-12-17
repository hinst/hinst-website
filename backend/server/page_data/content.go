package page_data

import "html/template"

type Content struct {
	Base
	Navigation
	Path        string
	PublicURL   string
	Title       string
	Description string
	LanguageTag string
	Header      template.HTML
	Content     template.HTML
}

type Navigation struct {
	Home, Projects, Diary, InteractiveDiary, Contact, Menu string
}

type Profile struct {
	Base
	Navigation
	Roles, Intro, Expertise, Source, Connection, Journals, ContactText string
	Skills                                                             []struct{ Title, Detail string }
	Work                                                               []struct{ Title, Stack, Detail, URL string }
}
