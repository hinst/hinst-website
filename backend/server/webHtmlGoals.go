package server

import (
	"fmt"
	"html/template"
	"sync/atomic"
	"time"

	"github.com/hinst/go-gophers"
	"github.com/hinst/hinst-website/server/base"
	"github.com/hinst/hinst-website/server/db_objects"
	"github.com/hinst/hinst-website/server/page_data"
	"golang.org/x/text/language"
)

type webHtmlGoals struct {
	db        *database
	webPath   string
	elementId atomic.Int64
}

func (me *webHtmlGoals) renderProfilePage(lang language.Tag) string {
	path := webStaticGoals{}.getLanguagePath(lang)
	var profile page_data.Profile
	gophers.ReadJsonFile("pages/content/"+lang.String()+".json", &profile)
	profile.Base = me.getBaseTemplate(path)
	profile.Navigation = navigation(lang.String())
	return me.wrapTemplatePage(path, page_data.Content{
		LanguageTag: lang.String(),
		Path:        "/",
		Title:       "Alexander Savinykh · " + profile.Roles,
		Description: profile.Intro,
		Content:     template.HTML(executeTemplateFile("pages/html/templates/profile.html", profile)),
	})
}

func (me *webHtmlGoals) renderDiaryPage(lang language.Tag, goalRecords []db_objects.GoalRow) string {
	var langPath = webStaticGoals{}.getLanguagePath(lang)
	var data = page_data.GoalList{Base: me.getBaseTemplate(langPath)}
	for _, goalRecord := range goalRecords {
		var item page_data.GoalCard
		item.Id = goalRecord.Id
		var imageDataUrl = getUrlBase64(goalRecord.ImageContentType, goalRecord.ImageData)
		item.Image = template.URL(imageDataUrl)
		item.Title = goalRecord.GetTranslatedTitle(lang)
		data.Goals = append(data.Goals, item)
	}
	var content = executeTemplateFile("pages/html/templates/goalList.html", data)
	return me.wrapTemplatePage(langPath, page_data.Content{
		LanguageTag: lang.String(),
		Path:        "/diary/",
		Title:       navigation(lang.String()).Diary,
		Content:     template.HTML(content),
	})
}

func (me *webHtmlGoals) renderGoalPage(lang language.Tag, goalId int64) string {
	var goalRecord = me.db.getGoal(goalId)
	gophers.AssertCondition(goalRecord != nil, func() string { return "Cannot find goal with id=" + gophers.GetStringFromInt64(goalId) })
	var goalPostRows = me.db.getPostsOfGoal(goalId, false)
	var langPath = webStaticGoals{}.getLanguagePath(lang)

	var goalPosts []page_data.GoalPostItem
	for _, post := range goalPostRows {
		var item page_data.GoalPostItem
		item.Title = post.GetTranslatedTitle(lang)
		if "" == item.Title {
			continue
		}
		item.DateTime = post.DateTime
		item.Day = time.Unix(post.DateTime, 0).UTC().Day()
		goalPosts = append(goalPosts, item)
	}

	var data = page_data.GoalPosts{Base: me.getBaseTemplate(langPath)}
	data.GoalId = goalId
	data.Load(goalPosts)

	var content = executeTemplateFile("pages/html/templates/goalPosts.html", data)
	return me.wrapTemplatePage(langPath, page_data.Content{
		LanguageTag: lang.String(),
		Title:       goalRecord.GetTranslatedTitle(lang),
		Path:        fmt.Sprintf("/personal-goals/%d.html", goalId),
		Content:     template.HTML(content),
	})
}

func (me *webHtmlGoals) renderGoalPostPage(lang language.Tag, goalId int64, dateTime time.Time) string {
	var goalRecord = me.db.getGoal(goalId)
	gophers.AssertCondition(goalRecord != nil, func() string { return "Cannot find goal with id=" + gophers.GetStringFromInt64(goalId) })
	var langPath = webStaticGoals{}.getLanguagePath(lang)

	var goalPostRecord = me.db.getGoalPost(goalId, dateTime)
	gophers.AssertCondition(goalPostRecord != nil, func() string {
		return "Cannot find goal post with id=" + gophers.GetStringFromInt64(goalId) +
			" and dateTime=" + dateTime.UTC().Format(time.DateTime)
	})

	var text = goalPostRecord.GetTranslatedText(lang)
	var data = page_data.GoalPost{
		Base:         me.getBaseTemplate(langPath),
		GoalId:       goalId,
		DateTime:     dateTime.Unix(),
		Text:         template.HTML(convertMarkdownToHtml(text)),
		LanguageName: base.GetLanguageName(lang),
	}
	if lang != base.SupportedLanguages[0] {
		if text == "" {
			data.IsTranslationPending = true
			data.Text = template.HTML(convertMarkdownToHtml(goalPostRecord.GetTranslatedText(base.SupportedLanguages[0])))
		} else {
			data.IsAutoTranslated = true
		}
	}

	var imageCount = me.db.getGoalPostImageCount(goalId, dateTime)
	for i := range imageCount {
		data.Images = append(data.Images, i)
	}

	var goalTitle = goalRecord.GetTranslatedTitle(lang)
	var pageTitle = goalTitle + " • " +
		dateTime.UTC().Format("2006-01-02") + " • " +
		goalPostRecord.GetTranslatedTitle(lang)
	var pageDescription = goalPostRecord.GetTranslatedTitle(lang)
	var content = executeTemplateFile("pages/html/templates/goalPost.html", data)
	return me.wrapTemplatePage(langPath, page_data.Content{
		LanguageTag: lang.String(),
		Title:       pageTitle,
		Path:        fmt.Sprintf("/personal-goals/%d/%d.html", goalId, dateTime.Unix()),
		Description: pageDescription,
		Content:     template.HTML(content),
	})
}

func (me *webHtmlGoals) wrapTemplatePage(langPath string, content page_data.Content) string {
	if content.Description == "" {
		content.Description = content.Title
	}
	content.Base = me.getBaseTemplate(langPath)
	content.Navigation = navigation(content.LanguageTag)
	content.PublicURL = webStaticGoals{}.getPublicBaseUrl()
	content.Header = template.HTML(executeTemplateFile("pages/html/templates/header.html", content))
	return executeTemplateFile("pages/html/templates/template.html", content)
}

func navigation(lang string) page_data.Navigation {
	switch lang {
	case "de":
		return page_data.Navigation{Home: "Startseite", Projects: "Projekte", Diary: "Tagebuch", InteractiveDiary: "Interaktives Tagebuch", Contact: "Kontakt", Menu: "Menü"}
	case "ru":
		return page_data.Navigation{Home: "Главная", Projects: "Проекты", Diary: "Дневник", InteractiveDiary: "Интерактивный дневник", Contact: "Контакты", Menu: "Меню"}
	default:
		return page_data.Navigation{Home: "Home", Projects: "Projects", Diary: "Personal Diary", InteractiveDiary: "Interactive diary", Contact: "Contact", Menu: "Menu"}
	}
}

func (me *webHtmlGoals) getBaseTemplate(langPath string) page_data.Base {
	return page_data.Base{
		Id:          me.elementId.Add(1),
		WebPath:     me.webPath,
		LangPath:    langPath,
		SettingsSvg: template.HTML(gophers.ReadTextFile("pages/static/images/settings.svg")),
		MenuSvg:     template.HTML(gophers.ReadTextFile("pages/static/images/menu.svg")),
		InfoSvg:     template.HTML(gophers.ReadTextFile("pages/static/images/info.svg")),
	}
}
